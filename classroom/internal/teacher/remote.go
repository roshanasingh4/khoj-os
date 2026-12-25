package teacher

import (
	"crypto/hmac"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
)

// LANHandler serves phones and lab PCs.
func (s *Server) LANHandler() http.Handler {
	m := http.NewServeMux()
	m.Handle("GET /classroom/", httpx.Static("/classroom/", s.cfg.WWW))
	m.Handle("GET /shared/", httpx.Static("/shared/", s.cfg.Shared))
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/classroom/join/", http.StatusFound)
	})
	// khoj-os.js asks policyd for state; there is none here.
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { httpx.Error(w, 404, "not_found") })

	m.HandleFunc("POST /classroom/api/pair/hello", s.handlePairHello)
	m.HandleFunc("POST /classroom/api/pair/confirm", s.handlePairConfirm)
	m.HandleFunc("POST /classroom/api/agent/report", s.handleReport)
	m.HandleFunc("POST /classroom/api/agent/answer", s.handleAgentAnswer)

	m.HandleFunc("GET /classroom/api/join/{code}", s.handleJoinGet)
	m.HandleFunc("POST /classroom/api/join/{code}/answer", s.handleJoinAnswer)

	m.HandleFunc("POST /classroom/api/remote/claim", s.handleClaim)
	ra := func(pattern string, h func(http.ResponseWriter, *http.Request, []byte)) {
		m.HandleFunc(pattern, s.remoteAuth(h))
	}
	ra("GET /classroom/api/remote/overview", s.rOverview)
	ra("POST /classroom/api/remote/classname", s.rClassName)
	ra("POST /classroom/api/remote/pairing", s.rPairing)
	ra("POST /classroom/api/remote/seats/forget", s.rForgetSeat)
	ra("GET /classroom/api/remote/books", s.rBooks)
	ra("POST /classroom/api/remote/show", s.rShow)
	ra("POST /classroom/api/remote/lock", s.rLock)
	ra("POST /classroom/api/remote/unlock", s.rUnlock)
	ra("GET /classroom/api/remote/quizzes", s.rQuizzes)
	ra("POST /classroom/api/remote/quiz/save", s.rQuizSave)
	ra("POST /classroom/api/remote/quiz/delete", s.rQuizDelete)
	ra("POST /classroom/api/remote/quiz/start", s.rQuizStart)
	ra("POST /classroom/api/remote/quiz/end", s.rQuizEnd)
	ra("GET /classroom/api/remote/quiz/live", s.rQuizLive)
	ra("GET /classroom/api/remote/quiz/print", s.rQuizPrint)
	ra("GET /classroom/api/remote/runs", s.rRuns)
	ra("GET /classroom/api/remote/roster", s.rRoster)
	ra("POST /classroom/api/remote/roster", s.rRosterSet)
	ra("GET /classroom/api/remote/register", s.rRegister)
	ra("POST /classroom/api/remote/register", s.rRegisterMark)
	ra("POST /classroom/api/remote/register/all", s.rRegisterAll)
	ra("POST /classroom/api/remote/register/restore", s.rRegisterRestore)
	ra("GET /classroom/api/remote/register.csv", s.rRegisterCSV)
	ra("GET /classroom/api/remote/summary", s.rSummary)
	ra("GET /classroom/api/remote/summary.csv", s.rSummaryCSV)
	return m
}

// ---- phone sessions ----

func (s *Server) newClaimLocked() *claim {
	s.claim = &claim{sid: proto.RandomHex(8), secret: []byte(proto.RandomHex(16)), until: s.now().Add(claimWindow)}
	return s.claim
}

func (s *Server) claimURLLocked() string {
	c := s.claim
	if c == nil || s.now().After(c.until) {
		return ""
	}
	return s.BaseURL() + "/classroom/remote/#c=" + c.sid + "." + string(c.secret)
}

// POST /classroom/api/remote/claim {sid, wrapped, mac}: the phone that scanned the QR code becomes a remote.
func (s *Server) handleClaim(w http.ResponseWriter, r *http.Request) {
	var req struct{ Sid, Wrapped, Mac string }
	if httpx.Decode(r, 4<<10, &req) != nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.claim
	if c == nil || c.sid != req.Sid || s.now().After(c.until) {
		httpx.Error(w, 410, "code_used")
		return
	}
	wrapped, err1 := hex.DecodeString(req.Wrapped)
	mac, err2 := hex.DecodeString(req.Mac)
	if err1 != nil || err2 != nil || len(wrapped) != 16 || !hmac.Equal(mac, proto.ClaimMAC(c.secret, c.sid, req.Wrapped)) {
		httpx.Error(w, 401, "bad_claim")
		return
	}
	pad := proto.ClaimWrap(c.secret, c.sid)
	key := make([]byte, 16)
	for i := range key {
		key[i] = wrapped[i] ^ pad[i]
	}
	if len(s.st.Phones) >= 8 {
		// Keep the newest seven.
		var oldest string
		for id, p := range s.st.Phones {
			if oldest == "" || p.Created.Before(s.st.Phones[oldest].Created) {
				oldest = id
			}
		}
		delete(s.st.Phones, oldest)
	}
	s.st.Phones[c.sid] = &Phone{Key: key, Created: s.now()}
	s.recent[c.sid] = map[uint64]bool{}
	s.claim = nil
	if err := storeSave(s); err != nil {
		httpx.Error(w, 500, "failed")
		return
	}
	httpx.JSON(w, 200, map[string]any{"ok": true, "class_name": s.st.ClassName})
}

// remoteAuth checks a phone request's MAC and counter, then runs h with the body.
func (s *Server) remoteAuth(h func(http.ResponseWriter, *http.Request, []byte)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := httpx.ReadBody(r, 256<<10)
		if err != nil {
			httpx.Error(w, 413, "too_large")
			return
		}
		sid, ctrS, macS := r.Header.Get("X-Khoj-Sid"), r.Header.Get("X-Khoj-Ctr"), r.Header.Get("X-Khoj-Mac")
		ctr, err := strconv.ParseUint(ctrS, 10, 64)
		mac, err2 := hex.DecodeString(macS)
		if sid == "" || err != nil || err2 != nil {
			httpx.Error(w, 401, "unauthorized")
			return
		}
		if r.Method == http.MethodPost && !httpx.IsJSON(r) {
			httpx.Error(w, 415, "unsupported_media_type")
			return
		}
		s.mu.Lock()
		p := s.st.Phones[sid]
		if p == nil {
			s.mu.Unlock()
			httpx.Error(w, 401, "unauthorized")
			return
		}
		if !hmac.Equal(mac, proto.RemoteMAC(p.Key, r.Method, r.RequestURI, sid, ctrS, body)) {
			s.mu.Unlock()
			httpx.Error(w, 401, "unauthorized")
			return
		}
		// Counters must be new. Requests may arrive a little out of order, so recent counters within a window
		// are remembered; after a restart only counters above the saved maximum are taken.
		seen := s.recent[sid]
		if seen == nil {
			if ctr <= p.MaxCtr {
				s.mu.Unlock()
				httpx.Error(w, 401, "replayed")
				return
			}
			seen = map[uint64]bool{}
			s.recent[sid] = seen
		} else if seen[ctr] || ctr+5000 < p.MaxCtr {
			s.mu.Unlock()
			httpx.Error(w, 401, "replayed")
			return
		}
		seen[ctr] = true
		if len(seen) > 512 {
			for k := range seen {
				if k+5000 < p.MaxCtr {
					delete(seen, k)
				}
			}
		}
		if ctr > p.MaxCtr {
			p.MaxCtr = ctr
			s.dirty()
		}
		s.mu.Unlock()
		h(w, r, body)
	}
}

func decodeBody(body []byte, v any) bool { return jsonUnmarshal(body, v) == nil }

// ---- overview ----

type seatView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Online   bool     `json:"online"`
	Students []string `json:"students"`
	Locked   bool     `json:"locked"`
	Lock     bool     `json:"lock_wanted"`
	Showing  string   `json:"showing"`
	Exam     bool     `json:"exam"`
	Answered int      `json:"answered"`
}

func (s *Server) seatsLocked() []seatView {
	out := []seatView{}
	for _, a := range s.st.Agents {
		v := seatView{ID: a.ID, Name: a.Name, Students: []string{}}
		if o := s.online[a.ID]; o != nil && s.now().Sub(o.LastSeen) < onlineWithin {
			v.Online = true
			v.Locked = o.Locked
			v.Exam = o.Exam
			for _, id := range o.Students {
				v.Students = append(v.Students, s.rosterName(id))
			}
		}
		if d := s.st.Desired[a.ID]; d != nil {
			v.Lock = d.Lock != nil
			if d.Show != nil {
				v.Showing = d.Show.Title
			}
		}
		if ac := s.st.Active; ac != nil {
			if r := ac.Responses["seat:"+a.ID]; r != nil {
				v.Answered = len(r.Answers)
			}
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return naturalLess(out[i].Name, out[j].Name) })
	return out
}

// naturalLess sorts "Lab PC 2" before "Lab PC 10".
func naturalLess(a, b string) bool {
	for a != "" && b != "" {
		da, db := digitsPrefix(a), digitsPrefix(b)
		if da != "" && db != "" {
			na, _ := strconv.Atoi(da)
			nb, _ := strconv.Atoi(db)
			if na != nb {
				return na < nb
			}
			a, b = a[len(da):], b[len(db):]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digitsPrefix(s string) string {
	i := 0
	for i < len(s) && i < 9 && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}

func (s *Server) pairingViewLocked() map[string]any {
	open := s.pairingOpenLocked()
	v := map[string]any{"open": open}
	if open {
		v["code"] = s.pairCode
		v["until"] = s.pairUntil
	}
	return v
}

func (s *Server) overviewLocked() map[string]any {
	var quiz any
	if a := s.st.Active; a != nil {
		quiz = map[string]any{"run_id": a.RunID, "title": a.Quiz.Title, "title_hi": a.Quiz.TitleHi, "join_code": a.JoinCode,
			"responses": len(a.Responses), "questions": len(a.Quiz.Questions)}
	}
	return map[string]any{"class_name": s.st.ClassName, "class_id": s.classID, "pairing": s.pairingViewLocked(),
		"seats": s.seatsLocked(), "roster_count": len(s.st.Roster), "quiz": quiz, "phones": len(s.st.Phones),
		"join_url": s.BaseURL() + "/classroom/join/", "today": s.today()}
}

func (s *Server) rOverview(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	httpx.JSON(w, 200, s.overviewLocked())
}

func (s *Server) rClassName(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Name string }
	if !decodeBody(body, &req) || cleanName(req.Name, 40) == "" {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	s.st.ClassName = cleanName(req.Name, 40)
	in := s.instance()
	ps := s.pushesLocked(nil)
	s.dirty()
	s.mu.Unlock()
	if s.mdns != nil {
		s.mdns.Update(in)
	}
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) rPairing(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Open bool }
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.Open {
		s.openPairingLocked()
	} else {
		s.closePairingLocked()
	}
	httpx.JSON(w, 200, s.pairingViewLocked())
}

func (s *Server) rForgetSeat(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ ID string }
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	var ps []push
	if a := s.st.Agents[req.ID]; a != nil {
		if o := s.online[req.ID]; o != nil && o.Addr != "" {
			sy := proto.Sync{Type: "unpair", Class: s.classID, Seq: s.nextSeqLocked(), To: req.ID}
			if env, err := proto.SignSync(s.priv, sy); err == nil {
				ps = append(ps, push{url: "http://" + joinHostPort(o.Addr, o.Port) + "/v1/command", env: env})
			}
		}
		delete(s.st.Agents, req.ID)
		delete(s.st.Desired, req.ID)
		delete(s.online, req.ID)
		storeSave(s)
	}
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"ok": true})
}

// ---- show, lock, unlock ----

// validShowURL allows khoj-web pages (a path on the PC) and http(s) addresses.
func validShowURL(kind, u string) bool {
	if len(u) == 0 || len(u) > 2000 {
		return false
	}
	if kind == "book" {
		return strings.HasPrefix(u, "/books/page?")
	}
	if strings.HasPrefix(u, "/") {
		return !strings.HasPrefix(u, "//") && !strings.ContainsAny(u, "\\\r\n")
	}
	p, err := url.Parse(u)
	return err == nil && (p.Scheme == "http" || p.Scheme == "https") && p.Host != ""
}

func (s *Server) rShow(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct {
		Kind, URL, Title string
		Targets          []string
	}
	if !decodeBody(body, &req) || (req.Kind != "book" && req.Kind != "url") || !validShowURL(req.Kind, req.URL) {
		httpx.Error(w, 400, "bad_url")
		return
	}
	title := cleanName(req.Title, 120)
	if title == "" {
		title = req.URL
	}
	s.mu.Lock()
	ids := s.targetsLocked(req.Targets)
	sh := &proto.Show{ID: proto.RandomHex(6), Kind: req.Kind, URL: req.URL, Title: title}
	for _, id := range ids {
		s.desiredLocked(id).Show = sh
	}
	d := s.dayLocked(s.today())
	d.Active = true
	d.Shows++
	if req.Kind == "book" && len(d.Lessons) < 50 && !contains(d.Lessons, title) {
		d.Lessons = append(d.Lessons, title)
	}
	ps := s.pushesLocked(ids)
	s.dirty()
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"ok": true, "sent": len(ids)})
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (s *Server) rLock(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct {
		Message string
		Targets []string
	}
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	ids := s.targetsLocked(req.Targets)
	l := &proto.Lock{Message: cleanName(req.Message, 160)}
	for _, id := range ids {
		s.desiredLocked(id).Lock = l
	}
	d := s.dayLocked(s.today())
	d.Active = true
	d.Locks++
	ps := s.pushesLocked(ids)
	s.dirty()
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"ok": true, "sent": len(ids)})
}

func (s *Server) rUnlock(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ Targets []string }
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	ids := s.targetsLocked(req.Targets)
	for _, id := range ids {
		s.desiredLocked(id).Lock = nil
	}
	ps := s.pushesLocked(ids)
	s.dirty()
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, map[string]any{"ok": true, "sent": len(ids)})
}

// ---- quizzes ----

func (s *Server) rQuizzes(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	saved := s.st.Quizzes
	if saved == nil {
		saved = []Quiz{}
	}
	httpx.JSON(w, 200, map[string]any{"bank": Bank(), "saved": saved})
}

func (s *Server) rQuizSave(w http.ResponseWriter, r *http.Request, body []byte) {
	var q Quiz
	if !decodeBody(body, &q) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	if msg := validateQuiz(&q); msg != "" {
		httpx.JSON(w, 400, map[string]string{"error": "bad_quiz", "field": msg})
		return
	}
	q.Bank = false
	s.mu.Lock()
	defer s.mu.Unlock()
	if q.ID == "" || strings.HasPrefix(q.ID, "bank-") {
		q.ID = "quiz-" + proto.RandomHex(5)
	}
	replaced := false
	for i := range s.st.Quizzes {
		if s.st.Quizzes[i].ID == q.ID {
			s.st.Quizzes[i] = q
			replaced = true
		}
	}
	if !replaced {
		if len(s.st.Quizzes) >= 200 {
			httpx.Error(w, 409, "full")
			return
		}
		s.st.Quizzes = append(s.st.Quizzes, q)
	}
	storeSave(s)
	httpx.JSON(w, 200, q)
}

func (s *Server) rQuizDelete(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ ID string }
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.st.Quizzes[:0]
	for _, q := range s.st.Quizzes {
		if q.ID != req.ID {
			out = append(out, q)
		}
	}
	s.st.Quizzes = out
	storeSave(s)
	httpx.JSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) rQuizStart(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct{ ID string }
	if !decodeBody(body, &req) {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	if msg := s.startQuizLocked(req.ID); msg != "" {
		s.mu.Unlock()
		httpx.Error(w, 404, msg)
		return
	}
	live := s.liveLocked()
	ps := s.pushesLocked(nil)
	storeSave(s)
	s.mu.Unlock()
	s.send(ps)
	httpx.JSON(w, 200, live)
}

func (s *Server) rQuizEnd(w http.ResponseWriter, r *http.Request, body []byte) {
	s.mu.Lock()
	run := s.endQuizLocked()
	ps := s.pushesLocked(nil)
	storeSave(s)
	s.mu.Unlock()
	s.send(ps)
	if run == nil {
		httpx.Error(w, 409, "no_quiz")
		return
	}
	httpx.JSON(w, 200, run)
}

func (s *Server) rQuizLive(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	live := s.liveLocked()
	if live == nil {
		var last any
		if s.st.LastRun != nil {
			last = s.st.LastRun
		}
		httpx.JSON(w, 200, map[string]any{"active": false, "last": last})
		return
	}
	live["active"] = true
	live["seats"] = s.seatsLocked()
	live["join_qr_svg"] = joinQR(live) // the phone shows it first, so students scan rather than type the address
	httpx.JSON(w, 200, live)
}

func (s *Server) rQuizPrint(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q, ok := s.findQuizLocked(r.URL.Query().Get("id"))
	if !ok {
		httpx.Error(w, 404, "not_found")
		return
	}
	httpx.JSON(w, 200, map[string]any{"quiz": q, "class_name": s.st.ClassName})
}

func (s *Server) rRuns(w http.ResponseWriter, r *http.Request, _ []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Run{}
	for i := len(s.st.Runs) - 1; i >= 0 && len(out) < 20; i-- {
		out = append(out, s.st.Runs[i])
	}
	httpx.JSON(w, 200, map[string]any{"runs": out})
}

// ---- phones answering a quiz (students, through the hub) ----

func (s *Server) joinAllowedLocked(ip string) bool {
	cut := s.now().Add(-time.Minute)
	l := s.joinFails[ip][:0]
	for _, t := range s.joinFails[ip] {
		if t.After(cut) {
			l = append(l, t)
		}
	}
	s.joinFails[ip] = l
	return len(l) < 20
}

func (s *Server) activeForCodeLocked(w http.ResponseWriter, r *http.Request) *Active {
	ip := httpx.ClientIP(r)
	if !s.joinAllowedLocked(ip) {
		httpx.Error(w, 429, "rate_limited")
		return nil
	}
	a := s.st.Active
	if a == nil || !hmac.Equal([]byte(a.JoinCode), []byte(r.PathValue("code"))) {
		s.joinFails[ip] = append(s.joinFails[ip], s.now())
		httpx.Error(w, 404, "no_quiz")
		return nil
	}
	return a
}

func (s *Server) handleJoinGet(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.activeForCodeLocked(w, r)
	if a == nil {
		return
	}
	qs := []proto.QuizQuestion{}
	for _, q := range a.Quiz.Questions {
		qs = append(qs, q.QuizQuestion)
	}
	httpx.JSON(w, 200, map[string]any{"run_id": a.RunID, "title": a.Quiz.Title, "title_hi": a.Quiz.TitleHi,
		"class_name": s.st.ClassName, "questions": qs, "roster": nonNilRoster(s.st.Roster)})
}

func (s *Server) handleJoinAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Student string            `json:"student"`
		Name    string            `json:"name"`
		Answers map[string]string `json:"answers"`
	}
	if !httpx.IsJSON(r) || httpx.Decode(r, 16<<10, &req) != nil || len(req.Answers) > 30 {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.activeForCodeLocked(w, r)
	if a == nil {
		return
	}
	name := s.rosterName(req.Student)
	key := "phone:" + req.Student
	var students []string
	if name != "" {
		students = []string{req.Student}
		s.markSeenLocked(s.today(), req.Student)
	} else {
		name = cleanName(req.Name, 48)
		if name == "" {
			httpx.Error(w, 400, "name")
			return
		}
		key = "phone:name:" + strings.ToLower(name)
	}
	for qid, c := range req.Answers {
		if msg := s.recordAnswerLocked(key, "phone", name, students, a.RunID, qid, c); msg != "" {
			httpx.Error(w, 409, msg)
			return
		}
	}
	s.dirty()
	httpx.JSON(w, 200, map[string]any{"ok": true})
}
