package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/bank"
	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/report"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
	"github.com/roshanasingh4/khoj-os/exam/internal/store"
)

const (
	adminOnly = RoleAdmin
	staff     = RoleAdmin + "," + RoleInvigilator
)

func (s *Server) routes(m *http.ServeMux) {
	// School admin.
	m.HandleFunc("GET /api/v1/users", s.authed(adminOnly, s.listUsers))
	m.HandleFunc("PUT /api/v1/users/{name}", s.authed(adminOnly, s.putUser))
	m.HandleFunc("DELETE /api/v1/users/{name}", s.authed(adminOnly, s.deleteUser))
	m.HandleFunc("PUT /api/v1/school", s.authed(adminOnly, s.putSchool))
	m.HandleFunc("GET /api/v1/profiles", s.authed(staff, s.listProfiles))
	m.HandleFunc("PUT /api/v1/profiles/{id}", s.authed(adminOnly, s.putProfile))
	m.HandleFunc("DELETE /api/v1/profiles/{id}", s.authed(adminOnly, s.deleteProfile))
	m.HandleFunc("GET /api/v1/seatplans", s.authed(staff, s.listSeatPlans))
	m.HandleFunc("PUT /api/v1/seatplans/{id}", s.authed(adminOnly, s.putSeatPlan))
	m.HandleFunc("POST /api/v1/seatplans/{id}/import", s.authed(adminOnly, s.importSeatPlan))
	m.HandleFunc("DELETE /api/v1/seatplans/{id}", s.authed(adminOnly, s.deleteSeatPlan))
	m.HandleFunc("GET /api/v1/devices", s.authed(staff, s.listDevices))
	m.HandleFunc("POST /api/v1/devices/{id}/accept-key", s.authed(adminOnly, s.acceptKey))
	m.HandleFunc("GET /api/v1/audit", s.authed(adminOnly, s.getAudit))
	m.HandleFunc("GET /api/v1/tokens", s.authed(adminOnly, s.listTokens))
	m.HandleFunc("POST /api/v1/tokens", s.authed(adminOnly, s.newSummaryToken))
	m.HandleFunc("DELETE /api/v1/tokens/{id}", s.authed(adminOnly, s.deleteToken))

	// Teachers (invigilators) and the admin.
	m.HandleFunc("GET /api/v1/bank", s.authed(staff, s.listBank))
	m.HandleFunc("POST /api/v1/bank/import", s.authed(staff, s.importBank))
	m.HandleFunc("PUT /api/v1/bank/{id}", s.authed(staff, s.putQuestion))
	m.HandleFunc("DELETE /api/v1/bank/{id}", s.authed(staff, s.deleteQuestion))
	m.HandleFunc("POST /api/v1/media", s.authed(staff, s.uploadMedia))
	m.HandleFunc("GET /media/{name}", s.authed(staff, s.getMedia))
	m.HandleFunc("GET /api/v1/papers", s.authed(staff, s.listPapers))
	m.HandleFunc("PUT /api/v1/papers/{id}", s.authed(staff, s.putPaper))
	m.HandleFunc("DELETE /api/v1/papers/{id}", s.authed(staff, s.deletePaper))
	m.HandleFunc("GET /api/v1/exams", s.authed(staff, s.listExams))
	m.HandleFunc("POST /api/v1/exams", s.authed(staff, s.createExam))
	m.HandleFunc("GET /api/v1/exams/{id}", s.authed(staff, s.getExam))
	m.HandleFunc("POST /api/v1/exams/{id}/{action}", s.authed(staff, s.examAction))
	m.HandleFunc("POST /api/v1/exams/{id}/seats/{seat}/{action}", s.authed(staff, s.seatAction))
	m.HandleFunc("GET /api/v1/exams/{id}/events", s.authed(staff, s.getEvents))
	m.HandleFunc("GET /api/v1/exams/{id}/marking", s.authed(staff, s.getMarking))
	m.HandleFunc("PUT /api/v1/exams/{id}/marks", s.authed(staff, s.putMark))
	m.HandleFunc("GET /api/v1/exams/{id}/report", s.authed(staff, s.getReport))
	m.HandleFunc("GET /api/v1/exams/{id}/export/{file}", s.authed(staff, s.export))
}

func (s *Server) save(w http.ResponseWriter) bool {
	if err := s.saveConfig(); err != nil {
		jsonErr(w, 500, "save_failed")
		return false
	}
	return true
}

// ---------- Users ----------

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request, u *User) {
	out := []map[string]any{}
	for _, x := range s.cfg.Users {
		out = append(out, map[string]any{"name": x.Name, "display": x.Display, "role": x.Role, "disabled": x.Disabled, "created": x.Created})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["name"].(string) < out[j]["name"].(string) })
	writeJSON(w, 200, out)
}

func (s *Server) putUser(w http.ResponseWriter, r *http.Request, u *User) {
	name := r.PathValue("name")
	var in struct {
		Display  string `json:"display"`
		Role     string `json:"role"`
		Password string `json:"password"`
		Disabled bool   `json:"disabled"`
	}
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	x := s.cfg.Users[name]
	if x == nil {
		if err := validUser(name, in.Role, in.Password); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		x = &User{Name: name, Created: s.opt.Now().UTC()}
	}
	if in.Role != RoleAdmin && in.Role != RoleInvigilator {
		jsonErr(w, 400, "bad_role")
		return
	}
	if name == u.Name && (in.Role != RoleAdmin || in.Disabled) {
		jsonErr(w, 409, "not_yourself")
		return
	}
	if in.Password != "" {
		if err := validUser(name, in.Role, in.Password); err != nil {
			jsonErr(w, 400, err.Error())
			return
		}
		x.SetPassword(in.Password)
	}
	x.Role, x.Display, x.Disabled = in.Role, strings.TrimSpace(in.Display), in.Disabled
	s.cfg.Users[name] = x
	if x.Disabled {
		for k, ss := range s.sessions {
			if ss.User == name {
				delete(s.sessions, k)
			}
		}
	}
	s.auditBy(u, "user.set", name, map[string]any{"role": x.Role, "disabled": x.Disabled, "password_changed": in.Password != ""})
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request, u *User) {
	name := r.PathValue("name")
	if name == u.Name {
		jsonErr(w, 409, "not_yourself")
		return
	}
	if s.cfg.Users[name] == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	delete(s.cfg.Users, name)
	s.auditBy(u, "user.delete", name, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

func (s *Server) putSchool(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ School string }
	if readJSON(r, &in) != nil || len(in.School) > 120 {
		jsonErr(w, 400, "bad_request")
		return
	}
	s.cfg.School = strings.TrimSpace(in.School)
	s.auditBy(u, "school.set", s.cfg.School, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

// ---------- Profiles ----------

func (s *Server) listProfiles(w http.ResponseWriter, r *http.Request, u *User) {
	out := []*model.Profile{}
	for _, p := range s.cfg.Profiles {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name.Any() < out[j].Name.Any() })
	writeJSON(w, 200, map[string]any{"profiles": out, "apps": model.ExamApps, "default": model.DefaultProfile()})
}

func (s *Server) putProfile(w http.ResponseWriter, r *http.Request, u *User) {
	p := model.DefaultProfile()
	if err := readJSON(r, &p); err != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	p.ID = r.PathValue("id")
	if err := p.Validate(); err != nil {
		jsonErr(w, 400, "invalid", "message", err.Error())
		return
	}
	_, existed := s.cfg.Profiles[p.ID]
	s.cfg.Profiles[p.ID] = &p
	act := "profile.create"
	if existed {
		act = "profile.update"
	}
	s.auditBy(u, act, p.ID, map[string]any{"name": p.Name.Any()})
	if s.save(w) {
		writeJSON(w, 200, p)
	}
}

func (s *Server) deleteProfile(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	if s.cfg.Profiles[id] == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	for _, p := range s.cfg.Papers {
		if p.ProfileID == id {
			jsonErr(w, 409, "in_use", "paper", p.ID)
			return
		}
	}
	delete(s.cfg.Profiles, id)
	s.auditBy(u, "profile.delete", id, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

// ---------- Seat plans ----------

func (s *Server) listSeatPlans(w http.ResponseWriter, r *http.Request, u *User) {
	out := []*model.SeatPlan{}
	for _, p := range s.cfg.SeatPlans {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeJSON(w, 200, out)
}

func (s *Server) putSeatPlan(w http.ResponseWriter, r *http.Request, u *User) {
	var sp model.SeatPlan
	if readJSON(r, &sp) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	sp.ID = r.PathValue("id")
	s.storeSeatPlan(w, u, &sp)
}

func (s *Server) storeSeatPlan(w http.ResponseWriter, u *User, sp *model.SeatPlan) {
	if err := sp.Validate(); err != nil {
		jsonErr(w, 400, "invalid", "message", err.Error())
		return
	}
	s.cfg.SeatPlans[sp.ID] = sp
	s.auditBy(u, "seatplan.set", sp.ID, map[string]any{"seats": len(sp.Seats)})
	if s.save(w) {
		writeJSON(w, 200, sp)
	}
}

// importSeatPlan reads CSV: seat,row,col,device,roll,name,extra_minutes,read_aloud,large_text.
func (s *Server) importSeatPlan(w http.ResponseWriter, r *http.Request, u *User) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	rd := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff")))
	rd.FieldsPerRecord = -1
	rd.TrimLeadingSpace = true
	recs, err := rd.ReadAll()
	if err != nil || len(recs) < 2 {
		jsonErr(w, 400, "invalid", "message", "a header row and at least one seat")
		return
	}
	col := map[string]int{}
	for i, h := range recs[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	sp := &model.SeatPlan{ID: r.PathValue("id"), Name: r.URL.Query().Get("name")}
	for _, rec := range recs[1:] {
		get := func(k string) string {
			if i, ok := col[k]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if get("seat") == "" {
			continue
		}
		atoi := func(k string) int { n, _ := strconv.Atoi(get(k)); return n }
		yes := func(k string) bool {
			v := strings.ToLower(get(k))
			return v == "1" || v == "yes" || v == "y" || v == "true"
		}
		sp.Seats = append(sp.Seats, model.Seat{ID: get("seat"), Row: atoi("row"), Col: atoi("col"), Device: get("device"),
			Roll: get("roll"), Name: get("name"), ExtraMinutes: atoi("extra_minutes"), ReadAloud: yes("read_aloud"), LargeText: yes("large_text")})
	}
	s.storeSeatPlan(w, u, sp)
}

func (s *Server) deleteSeatPlan(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	if s.cfg.SeatPlans[id] == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	delete(s.cfg.SeatPlans, id)
	s.auditBy(u, "seatplan.delete", id, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

// ---------- Devices ----------

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request, u *User) {
	type dv struct {
		*Device
		Fingerprint        string `json:"fingerprint"`
		PendingFingerprint string `json:"pending_fingerprint,omitempty"`
		Online             bool   `json:"online"`
	}
	out := []dv{}
	now := s.opt.Now()
	for _, d := range s.cfg.Devices {
		x := dv{Device: d, Fingerprint: sign.Fingerprint(d.Key), Online: now.Sub(d.LastSeen) < 20*time.Second}
		if d.PendingKey != "" {
			x.PendingFingerprint = sign.Fingerprint(d.PendingKey)
		}
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Host < out[j].Host })
	writeJSON(w, 200, out)
}

func (s *Server) acceptKey(w http.ResponseWriter, r *http.Request, u *User) {
	d := s.cfg.Devices[r.PathValue("id")]
	if d == nil || d.PendingKey == "" {
		jsonErr(w, 404, "not_found")
		return
	}
	s.auditBy(u, "device.accept_key", d.ID, map[string]any{"old": sign.Fingerprint(d.Key), "new": sign.Fingerprint(d.PendingKey)})
	old := d.Key
	d.OldKeys = append(d.OldKeys, old)
	d.Key, d.PendingKey = d.PendingKey, ""
	// The PC's sittings carry on under its new key; what it signed before stays checkable with the old one.
	for _, e := range s.exams {
		for _, a := range e.attempts {
			if a.Device == d.ID && a.Key == old {
				a.Key = d.Key
				s.event(a, "key_accepted", sign.Fingerprint(d.Key), u.Name, nil)
				s.saveAttempt(e, a)
			}
		}
	}
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

func (s *Server) getAudit(w http.ResponseWriter, r *http.Request, u *User) {
	entries, ok := s.readAudit(500)
	writeJSON(w, 200, map[string]any{"entries": entries, "chain_ok": ok})
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request, u *User) {
	out := []map[string]any{}
	for h, t := range s.cfg.Tokens {
		out = append(out, map[string]any{"id": h[:12], "name": t.Name, "scope": t.Scope, "created": t.Created, "by": t.By})
	}
	writeJSON(w, 200, out)
}

func (s *Server) newSummaryToken(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct{ Name, Scope string }
	if readJSON(r, &in) != nil || strings.TrimSpace(in.Name) == "" || len(in.Name) > 64 || (in.Scope != "" && in.Scope != ScopeSchool) {
		jsonErr(w, 400, "bad_request")
		return
	}
	tok := newToken()
	h := sha256.Sum256([]byte(tok))
	s.cfg.Tokens[hex.EncodeToString(h[:])] = &Token{Name: in.Name, Scope: in.Scope, Created: s.opt.Now().UTC(), By: u.Name}
	s.auditBy(u, "token.create", in.Name, map[string]any{"scope": in.Scope})
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"token": tok})
	}
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	for h := range s.cfg.Tokens {
		if strings.HasPrefix(h, id) && len(id) >= 12 {
			delete(s.cfg.Tokens, h)
			s.auditBy(u, "token.delete", id, nil)
			if s.save(w) {
				writeJSON(w, 200, map[string]any{"ok": true})
			}
			return
		}
	}
	jsonErr(w, 404, "not_found")
}

// ---------- Question bank ----------

func (s *Server) listBank(w http.ResponseWriter, r *http.Request, u *User) {
	q := r.URL.Query()
	cls, _ := strconv.Atoi(q.Get("class"))
	subj, chap, text := q.Get("subject"), q.Get("chapter"), strings.ToLower(q.Get("q"))
	out := []*model.Question{}
	tags := map[string]map[string]bool{"subject": {}, "chapter": {}, "class": {}}
	for _, x := range s.cfg.Bank {
		tags["subject"][x.Tags.Subject] = true
		tags["chapter"][x.Tags.Chapter] = true
		tags["class"][strconv.Itoa(x.Tags.Class)] = true
		if cls != 0 && x.Tags.Class != cls || subj != "" && x.Tags.Subject != subj || chap != "" && x.Tags.Chapter != chap {
			continue
		}
		if text != "" && !strings.Contains(strings.ToLower(x.Text.En+" "+x.Text.Hi+" "+x.ID), text) {
			continue
		}
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	list := func(m map[string]bool) []string {
		l := []string{}
		for k := range m {
			if k != "" && k != "0" {
				l = append(l, k)
			}
		}
		sort.Strings(l)
		return l
	}
	writeJSON(w, 200, map[string]any{"questions": out, "subjects": list(tags["subject"]), "chapters": list(tags["chapter"]), "classes": list(tags["class"])})
}

func (s *Server) importBank(w http.ResponseWriter, r *http.Request, u *User) {
	b, err := io.ReadAll(io.LimitReader(r.Body, bank.MaxBytes+1))
	if err != nil || len(b) > bank.MaxBytes {
		jsonErr(w, 413, "too_large")
		return
	}
	format := r.URL.Query().Get("format")
	prefix := r.URL.Query().Get("prefix")
	if prefix == "" {
		prefix = "q"
	}
	n := len(s.cfg.Bank)
	qs, probs := bank.Parse(format, b, func(i int) string {
		for {
			n++
			id := fmt.Sprintf("%s-%04d", prefix, n)
			if s.cfg.Bank[id] == nil {
				return id
			}
		}
	})
	replace := r.URL.Query().Get("replace") == "1"
	added, replaced, skipped := 0, 0, []string{}
	for i := range qs {
		q := qs[i]
		if q.Image != "" {
			if _, err := os.Stat(s.path("media", q.Image)); err != nil {
				probs = append(probs, bank.Problem{Msg: q.ID + ": image " + q.Image + " is not uploaded"})
				continue
			}
		}
		if s.cfg.Bank[q.ID] != nil {
			if !replace {
				skipped = append(skipped, q.ID)
				continue
			}
			replaced++
		} else {
			added++
		}
		s.cfg.Bank[q.ID] = &q
	}
	if probs == nil {
		probs = []bank.Problem{}
	}
	s.auditBy(u, "bank.import", format, map[string]any{"added": added, "replaced": replaced, "skipped": len(skipped), "problems": len(probs)})
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"added": added, "replaced": replaced, "skipped": skipped, "problems": probs})
	}
}

func (s *Server) putQuestion(w http.ResponseWriter, r *http.Request, u *User) {
	var q model.Question
	if readJSON(r, &q) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	q.ID = r.PathValue("id")
	if err := q.Validate(); err != nil {
		jsonErr(w, 400, "invalid", "message", err.Error())
		return
	}
	s.cfg.Bank[q.ID] = &q
	s.auditBy(u, "bank.set", q.ID, nil)
	if s.save(w) {
		writeJSON(w, 200, q)
	}
}

func (s *Server) deleteQuestion(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	for _, p := range s.cfg.Papers {
		for _, q := range p.QuestionIDs {
			if q == id {
				jsonErr(w, 409, "in_use", "paper", p.ID)
				return
			}
		}
	}
	delete(s.cfg.Bank, id)
	s.auditBy(u, "bank.delete", id, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

var imageTypes = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/gif": "gif", "image/webp": "webp"}

func (s *Server) uploadMedia(w http.ResponseWriter, r *http.Request, u *User) {
	b, err := io.ReadAll(io.LimitReader(r.Body, 512<<10+1))
	if err != nil || len(b) > 512<<10 {
		jsonErr(w, 413, "too_large", "max_bytes", 512<<10)
		return
	}
	ext := imageTypes[http.DetectContentType(b)]
	if ext == "" {
		jsonErr(w, 415, "not_an_image")
		return
	}
	name := sign.SumHex(b) + "." + ext
	if err := store.WriteFile(s.path("media", name), b, 0o600); err != nil {
		jsonErr(w, 500, "save_failed")
		return
	}
	s.auditBy(u, "media.upload", name, nil)
	writeJSON(w, 200, map[string]any{"name": name})
}

func (s *Server) getMedia(w http.ResponseWriter, r *http.Request, u *User) {
	name := r.PathValue("name")
	if !model.ValidMedia(name) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.path("media", name))
}

// ---------- Papers ----------

func (s *Server) listPapers(w http.ResponseWriter, r *http.Request, u *User) {
	out := []map[string]any{}
	for _, p := range s.cfg.Papers {
		marks := 0.0
		for _, id := range p.QuestionIDs {
			if q := s.cfg.Bank[id]; q != nil {
				marks += q.Marks
			}
		}
		out = append(out, map[string]any{"paper": p, "marks": marks})
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["paper"].(*model.Paper).ID < out[j]["paper"].(*model.Paper).ID })
	writeJSON(w, 200, out)
}

// putPaper saves a paper. The body may carry "questions" too: they are added
// to the bank first (a paper imported in one file).
func (s *Server) putPaper(w http.ResponseWriter, r *http.Request, u *User) {
	var in struct {
		model.Paper
		Questions []model.Question `json:"questions"`
		Pick      *struct {
			Tags  model.Tags `json:"tags"`
			Count int        `json:"count"`
			Types []string   `json:"types"`
		} `json:"pick"`
	}
	if err := readJSON(r, &in); err != nil {
		jsonErr(w, 400, "bad_request", "message", err.Error())
		return
	}
	p := in.Paper
	p.ID = r.PathValue("id")
	for i := range in.Questions {
		q := in.Questions[i]
		if err := q.Validate(); err != nil {
			jsonErr(w, 400, "invalid", "message", err.Error())
			return
		}
		s.cfg.Bank[q.ID] = &q
		if !contains(p.QuestionIDs, q.ID) {
			p.QuestionIDs = append(p.QuestionIDs, q.ID)
		}
	}
	if in.Pick != nil && len(p.QuestionIDs) == 0 {
		p.QuestionIDs = s.pick(in.Pick.Tags, in.Pick.Types, in.Pick.Count)
	}
	if s.cfg.Profiles[p.ProfileID] == nil {
		jsonErr(w, 400, "invalid", "message", "choose an exam profile")
		return
	}
	if err := p.Validate(func(id string) bool { return s.cfg.Bank[id] != nil }); err != nil {
		jsonErr(w, 400, "invalid", "message", err.Error())
		return
	}
	if p.CreatedBy == "" {
		p.CreatedBy = u.Name
	}
	s.cfg.Papers[p.ID] = &p
	s.auditBy(u, "paper.set", p.ID, map[string]any{"questions": len(p.QuestionIDs), "profile": p.ProfileID})
	if s.save(w) {
		writeJSON(w, 200, p)
	}
}

func contains(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

// pick takes questions from the bank by tags, in id order.
func (s *Server) pick(t model.Tags, types []string, n int) []string {
	ids := []string{}
	for id, q := range s.cfg.Bank {
		if t.Class != 0 && q.Tags.Class != t.Class || t.Subject != "" && q.Tags.Subject != t.Subject || t.Chapter != "" && q.Tags.Chapter != t.Chapter {
			continue
		}
		if len(types) > 0 && !contains(types, q.Type) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if n > 0 && len(ids) > n {
		ids = ids[:n]
	}
	return ids
}

func (s *Server) deletePaper(w http.ResponseWriter, r *http.Request, u *User) {
	id := r.PathValue("id")
	if s.cfg.Papers[id] == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	delete(s.cfg.Papers, id)
	s.auditBy(u, "paper.delete", id, nil)
	if s.save(w) {
		writeJSON(w, 200, map[string]any{"ok": true})
	}
}

// ---------- Exams ----------

func (s *Server) listExams(w http.ResponseWriter, r *http.Request, u *User) {
	out := []map[string]any{}
	for _, e := range s.sortedExams() {
		counts := map[string]int{}
		for _, v := range s.seatViews(e) {
			counts[v.Status]++
		}
		out = append(out, map[string]any{"id": e.ID, "title": e.Title, "state": e.State, "profile": e.Profile.Name, "paper": e.Paper.ID,
			"seat_plan": e.SeatPlan.ID, "seats": len(e.SeatPlan.Seats), "counts": counts, "created_at": e.CreatedAt,
			"started_at": e.StartedAt, "ended_at": e.EndedAt, "released": e.Released})
	}
	writeJSON(w, 200, out)
}

// examReq is a new exam, from the console or the school dashboard.
type examReq struct {
	ID         string       `json:"id"`
	Title      model.Text   `json:"title"`
	PaperID    string       `json:"paper_id"`
	ProfileID  string       `json:"profile_id"`
	SeatPlanID string       `json:"seat_plan_id"`
	Grading    string       `json:"grading"`
	StartsAt   *time.Time   `json:"starts_at"`
	Seats      []model.Seat `json:"-"` // from the school dashboard: a seat plan of its own
}

func (s *Server) createExam(w http.ResponseWriter, r *http.Request, u *User) {
	var in examReq
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	if e := s.makeExam(w, u, in); e != nil {
		writeJSON(w, 200, map[string]any{"id": e.ID})
	}
}

// makeExam creates an exam, or writes the error and returns nil.
func (s *Server) makeExam(w http.ResponseWriter, u *User, in examReq) *Exam {
	p := s.cfg.Papers[in.PaperID]
	sp := s.cfg.SeatPlans[in.SeatPlanID]
	if len(in.Seats) > 0 {
		sp = &model.SeatPlan{ID: in.SeatPlanID, Name: in.SeatPlanID, Seats: in.Seats}
		if sp.ID == "" {
			sp.ID, sp.Name = "school", "School dashboard"
		}
		if err := sp.Validate(); err != nil {
			jsonErr(w, 400, "invalid", "message", err.Error())
			return nil
		}
	}
	if p == nil || sp == nil {
		jsonErr(w, 400, "invalid", "message", "choose a paper and a seat plan")
		return nil
	}
	if in.ProfileID == "" {
		in.ProfileID = p.ProfileID
	}
	prof := s.cfg.Profiles[in.ProfileID]
	if prof == nil {
		jsonErr(w, 400, "invalid", "message", "choose an exam profile")
		return nil
	}
	if in.ID == "" {
		in.ID = fmt.Sprintf("%s-%s", p.ID, s.opt.Now().Format("20060102-1504"))
	}
	if !model.ValidID(in.ID) || s.exams[in.ID] != nil {
		jsonErr(w, 409, "exists")
		return nil
	}
	if in.Title.Empty() {
		in.Title = p.Title
	}
	switch in.Grading {
	case "cbse", "kerala", "none":
	default:
		in.Grading = "cbse"
	}
	e := &Exam{ID: in.ID, Title: in.Title, Paper: *p, Profile: *prof, SeatPlan: *sp, State: ExamReady, CreatedAt: s.opt.Now().UTC(),
		CreatedBy: u.Name, Grading: in.Grading, StartsAt: in.StartsAt, attempts: map[string]*Attempt{}}
	for _, id := range p.QuestionIDs {
		q := s.cfg.Bank[id]
		if q == nil {
			jsonErr(w, 400, "invalid", "message", "question "+id+" is no longer in the bank")
			return nil
		}
		e.Questions = append(e.Questions, *q)
	}
	if len(e.Questions) == 0 {
		jsonErr(w, 400, "invalid", "message", "the paper has no questions")
		return nil
	}
	e.SeatPlan.Seats = append([]model.Seat(nil), sp.Seats...)
	if err := s.saveExam(e); err != nil {
		jsonErr(w, 500, "save_failed")
		return nil
	}
	s.exams[e.ID] = e
	s.auditBy(u, "exam.create", e.ID, map[string]any{"paper": p.ID, "profile": prof.ID, "seat_plan": sp.ID})
	_ = s.saveConfig()
	return e
}

// SeatView is one seat on the invigilator's floor plan.
type SeatView struct {
	Seat         string            `json:"seat"`
	Row          int               `json:"row"`
	Col          int               `json:"col"`
	Device       string            `json:"device,omitempty"`
	DeviceOnline bool              `json:"device_online"`
	Roll         string            `json:"roll,omitempty"`
	Name         string            `json:"name,omitempty"`
	Status       string            `json:"status"`
	RemainingMs  int64             `json:"remaining_ms"`
	LimitMs      int64             `json:"limit_ms"`
	Answered     int               `json:"answered"`
	Total        int               `json:"total"`
	LastSeen     *time.Time        `json:"last_seen,omitempty"`
	FocusLost    int               `json:"focus_lost"`
	Events       int               `json:"events"`
	Pending      *Pending          `json:"pending,omitempty"`
	PendingRoll  string            `json:"pending_roll,omitempty"`
	Lockdown     map[string]string `json:"lockdown,omitempty"`
	ExtraMinutes int               `json:"extra_minutes"`
	Submitted    *time.Time        `json:"submitted_at,omitempty"`
	Reason       string            `json:"reason,omitempty"`
	Accommodate  []string          `json:"accommodations,omitempty"`
}

func (s *Server) seatViews(e *Exam) []SeatView {
	now := s.opt.Now()
	out := []SeatView{}
	for _, st := range e.SeatPlan.Seats {
		v := SeatView{Seat: st.ID, Row: st.Row, Col: st.Col, Device: st.Device, Name: st.Name, Roll: st.Roll, Total: len(e.Questions),
			ExtraMinutes: st.ExtraMinutes, LimitMs: int64(e.Profile.Timing.DurationMinutes+e.ExtraMinutes+st.ExtraMinutes) * 60000}
		if st.ExtraMinutes > 0 {
			v.Accommodate = append(v.Accommodate, fmt.Sprintf("+%d min", st.ExtraMinutes))
		}
		if st.ReadAloud {
			v.Accommodate = append(v.Accommodate, "read_aloud")
		}
		if st.LargeText {
			v.Accommodate = append(v.Accommodate, "large_text")
		}
		if d := s.findDevice(st.Device); d != nil {
			v.DeviceOnline = now.Sub(d.LastSeen) < s.disconnectAfter(e)
			v.Device = d.Host
		}
		a := e.attemptOnSeat(st.ID)
		switch {
		case a == nil && e.State == ExamEnded:
			v.Status = "absent"
		case a == nil:
			v.Status = "not_started"
			v.RemainingMs = v.LimitMs
		default:
			v.Roll = a.Roll
			v.LimitMs = e.limitMs(a)
			v.RemainingMs = max(0, v.LimitMs-a.used(now))
			v.ExtraMinutes = st.ExtraMinutes + a.ExtraMinutes
			v.LastSeen = ptr(a.LastSeen)
			v.Lockdown = a.Lockdown
			v.Events = len(a.Events)
			v.Submitted, v.Reason = a.SubmittedAt, a.SubmitReason
			for _, ev := range a.Events {
				if ev.Kind == "focus_lost" {
					v.FocusLost++
				}
			}
			for _, ans := range a.Answers {
				if ans.Answered() {
					v.Answered++
				}
			}
			switch {
			case a.Pending != nil:
				v.Status, v.Pending = "pending", a.Pending
				if a.Pending.Seat == st.ID && a.Seat != st.ID {
					v.PendingRoll = a.Roll
					v.Roll = ""
				}
			case a.State == "submitted":
				v.Status = "submitted"
			case a.State == "absent":
				v.Status = "absent"
			case !a.Connected:
				v.Status = "disconnected"
			case a.BreakUntil != nil:
				v.Status = "break"
			case a.Paused || e.State == ExamPaused:
				v.Status = "paused"
			default:
				v.Status = "answering"
			}
		}
		out = append(out, v)
	}
	return out
}

func (s *Server) findDevice(name string) *Device {
	if name == "" {
		return nil
	}
	if d := s.cfg.Devices[name]; d != nil {
		return d
	}
	for _, d := range s.cfg.Devices {
		if strings.EqualFold(d.Host, name) {
			return d
		}
	}
	return nil
}

func (s *Server) getExam(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	marks := 0.0
	for _, q := range e.Questions {
		marks += q.Marks
	}
	writeJSON(w, 200, map[string]any{"id": e.ID, "title": e.Title, "state": e.State, "profile": e.Profile, "paper": e.Paper,
		"seat_plan": map[string]any{"id": e.SeatPlan.ID, "name": e.SeatPlan.Name}, "questions": len(e.Questions), "marks": marks,
		"started_at": e.StartedAt, "ended_at": e.EndedAt, "extra_minutes": e.ExtraMinutes, "released": e.Released,
		"grading": e.Grading, "run_ms": e.runMs(s.opt.Now()), "seats": s.seatViews(e), "server_time": s.opt.Now().UTC()})
}

func (s *Server) examAction(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	var in struct {
		Minutes int `json:"minutes"`
	}
	_ = readJSON(r, &in)
	now := s.opt.Now()
	act := r.PathValue("action")
	detail := map[string]any{}
	switch act {
	case "start", "resume":
		if e.State == ExamEnded {
			jsonErr(w, 409, "ended")
			return
		}
		s.startExam(e, now)
	case "pause":
		s.pauseExam(e, now)
	case "stop":
		s.stopExam(e, now)
	case "extend":
		if in.Minutes < 1 || in.Minutes > 120 || e.State == ExamEnded {
			jsonErr(w, 400, "bad_minutes")
			return
		}
		e.ExtraMinutes += in.Minutes
		detail["minutes"] = in.Minutes
	case "release":
		if e.State != ExamEnded {
			jsonErr(w, 409, "not_ended")
			return
		}
		e.Released = true
	default:
		jsonErr(w, 404, "not_found")
		return
	}
	if err := s.saveExam(e); err != nil {
		jsonErr(w, 500, "save_failed")
		return
	}
	s.auditBy(u, "exam."+act, e.ID, detail)
	_ = s.saveConfig()
	writeJSON(w, 200, map[string]any{"state": e.State})
}

func (s *Server) seatAction(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	seat := r.PathValue("seat")
	act := r.PathValue("action")
	var in struct {
		Minutes int    `json:"minutes"`
		Device  string `json:"device"`
		Note    string `json:"note"`
	}
	_ = readJSON(r, &in)
	now := s.opt.Now()
	detail := map[string]any{}
	if act == "assign" {
		st := e.seat(seat)
		if st == nil || (in.Device != "" && !model.ValidID(in.Device)) {
			jsonErr(w, 400, "bad_request")
			return
		}
		for i := range e.SeatPlan.Seats {
			if in.Device != "" && strings.EqualFold(e.SeatPlan.Seats[i].Device, in.Device) {
				e.SeatPlan.Seats[i].Device = ""
			}
		}
		st.Device = in.Device
		detail["device"] = in.Device
		_ = s.saveExam(e)
		s.auditBy(u, "seat.assign", e.ID+"/"+seat, detail)
		_ = s.saveConfig()
		writeJSON(w, 200, map[string]any{"ok": true})
		return
	}
	a := e.attemptOnSeat(seat)
	if a == nil {
		jsonErr(w, 404, "no_student")
		return
	}
	detail["roll"] = a.Roll
	switch act {
	case "pause":
		a.Paused = true
		s.event(a, "paused", in.Note, u.Name, nil)
	case "resume":
		a.Paused = false
		s.event(a, "resumed", in.Note, u.Name, nil)
	case "extend":
		if in.Minutes < 1 || in.Minutes > 120 {
			jsonErr(w, 400, "bad_minutes")
			return
		}
		a.ExtraMinutes += in.Minutes
		detail["minutes"] = in.Minutes
		s.event(a, "extended", fmt.Sprintf("+%d min", in.Minutes), u.Name, nil)
	case "approve":
		if a.Pending == nil {
			jsonErr(w, 409, "nothing_pending")
			return
		}
		p := a.Pending
		detail["reason"], detail["seat"] = p.Reason, p.Seat
		s.stopClock(e, a, now)
		a.Device, a.Key, a.Seat = p.Device, p.Key, p.Seat
		a.Pending = nil
		a.State = "answering"
		a.Connected, a.LastSeen = true, now
		s.event(a, "admitted", p.Reason+" seat "+p.Seat, u.Name, nil)
	case "deny":
		if a.Pending == nil {
			jsonErr(w, 409, "nothing_pending")
			return
		}
		detail["reason"] = a.Pending.Reason
		if a.State == "pending" {
			// A sign-in that was never let in: forget it, so the roll number can still sign in at its own seat.
			delete(e.attempts, a.Roll)
			_ = os.Remove(filepath.Join(s.examDir(e.ID), "attempts", a.Roll+".json"))
			detail["seat"] = a.Pending.Seat
			s.auditBy(u, "seat.deny", e.ID+"/"+seat, detail)
			_ = s.saveConfig()
			writeJSON(w, 200, map[string]any{"ok": true})
			return
		}
		s.event(a, "refused", a.Pending.Reason, u.Name, nil)
		a.Pending = nil
	case "submit":
		if a.State != "answering" {
			jsonErr(w, 409, "not_answering")
			return
		}
		s.submit(e, a, nil, "invigilator", now)
	default:
		jsonErr(w, 404, "not_found")
		return
	}
	s.tickAttempt(e, a, now)
	s.saveAttempt(e, a)
	s.auditBy(u, "seat."+act, e.ID+"/"+seat, detail)
	_ = s.saveConfig()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) getEvents(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	roll := r.URL.Query().Get("roll")
	type out struct {
		Roll    string  `json:"roll"`
		Seat    string  `json:"seat"`
		ChainOK bool    `json:"chain_ok"`
		Events  []Event `json:"events"`
	}
	res := []out{}
	for _, a := range e.attempts {
		if roll != "" && a.Roll != roll {
			continue
		}
		res = append(res, out{a.Roll, a.Seat, chainOK(a), a.Events})
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Seat < res[j].Seat })
	writeJSON(w, 200, res)
}

func chainOK(a *Attempt) bool {
	prev := ""
	for _, ev := range a.Events {
		h := ev.Hash
		ev.Hash = ""
		b, _ := json.Marshal(ev)
		if sign.Chain(prev, b) != h {
			return false
		}
		prev = h
	}
	return prev == a.EventHead || len(a.Events) >= 5000
}

// ---------- Marking and reports ----------

func (s *Server) getMarking(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	type item struct {
		Roll   string             `json:"roll"`
		Seat   string             `json:"seat"`
		QID    string             `json:"qid"`
		Type   string             `json:"type"`
		Text   model.Text         `json:"text"`
		Marks  float64            `json:"marks"`
		Rubric []model.RubricItem `json:"rubric"`
		Answer string             `json:"answer"`
		Mark   *report.Mark       `json:"mark"`
	}
	items := []item{}
	for _, q := range e.Questions {
		if q.AutoMarked() {
			continue
		}
		for _, a := range e.attempts {
			if a.State != "submitted" {
				continue
			}
			ans := a.Answers[q.ID]
			if !ans.Answered() {
				continue
			}
			items = append(items, item{a.Roll, a.Seat, q.ID, q.Type, q.Text, q.Marks, q.Rubric, ans.Text, a.Marks[q.ID]})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if (items[i].Mark == nil) != (items[j].Mark == nil) {
			return items[i].Mark == nil
		}
		if items[i].QID != items[j].QID {
			return items[i].QID < items[j].QID
		}
		return items[i].Roll < items[j].Roll
	})
	writeJSON(w, 200, items)
}

func (s *Server) putMark(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	var in struct {
		Roll    string   `json:"roll"`
		QID     string   `json:"qid"`
		Score   *float64 `json:"score"`
		Rubric  []bool   `json:"rubric"`
		Comment string   `json:"comment"`
	}
	if readJSON(r, &in) != nil {
		jsonErr(w, 400, "bad_request")
		return
	}
	a := e.attempts[in.Roll]
	var q *model.Question
	for i := range e.Questions {
		if e.Questions[i].ID == in.QID {
			q = &e.Questions[i]
		}
	}
	if a == nil || q == nil || q.AutoMarked() || a.State != "submitted" {
		jsonErr(w, 404, "not_found")
		return
	}
	score := 0.0
	switch {
	case in.Score != nil:
		score = *in.Score
	case len(in.Rubric) == len(q.Rubric) && len(q.Rubric) > 0:
		for i, ok := range in.Rubric {
			if ok {
				score += q.Rubric[i].Marks
			}
		}
	default:
		jsonErr(w, 400, "bad_request", "message", "give a score or tick the rubric")
		return
	}
	if score < 0 || score > q.Marks || len(in.Comment) > 500 {
		jsonErr(w, 400, "bad_score")
		return
	}
	if a.Marks == nil {
		a.Marks = map[string]*report.Mark{}
	}
	old := a.Marks[q.ID]
	a.Marks[q.ID] = &report.Mark{Score: score, Rubric: in.Rubric, Comment: strings.TrimSpace(in.Comment), By: u.Name, At: s.opt.Now().UTC().Format(time.RFC3339)}
	s.saveAttempt(e, a)
	detail := map[string]any{"roll": a.Roll, "qid": q.ID, "score": score}
	if old != nil {
		detail["was"] = old.Score
	}
	s.auditBy(u, "mark.set", e.ID, detail)
	_ = s.saveConfig()
	writeJSON(w, 200, a.Marks[q.ID])
}

func (s *Server) reportInput(e *Exam, a *Attempt) report.Input {
	in := report.Input{Roll: a.Roll, Seat: a.Seat, State: a.State, Reason: a.SubmitReason, Answers: a.Answers, Marks: a.Marks, Events: len(a.Events)}
	if st := e.seat(a.Seat); st != nil && strings.EqualFold(st.Roll, a.Roll) {
		in.Name = st.Name
	}
	if a.SubmittedAt != nil {
		in.Submitted = a.SubmittedAt.Format(time.RFC3339)
	}
	for _, ev := range a.Events {
		if ev.Kind == "focus_lost" {
			in.FocusLost++
		}
	}
	switch {
	case a.Submission == nil:
		in.Signature = "missing"
	case s.knownKey(a, a.Submission.Key) && sign.Verify(a.Submission.Key, a.Submission.Payload, a.Submission.Sig):
		in.Signature = "ok"
		// Mark what was signed.
		var m SyncMsg
		if b, err := decodeB64(a.Submission.Payload); err == nil && json.Unmarshal(b, &m) == nil {
			if ans, ok := s.cleanAnswers(e, m.Answers); ok {
				in.Answers = ans
			}
		}
	default:
		in.Signature = "bad"
	}
	if a.State == "absent" || a.State == "pending" {
		in.State = "waiting"
	}
	return in
}

func (s *Server) buildReport(e *Exam, grading string) report.Report {
	in := []report.Input{}
	seen := map[string]bool{}
	for _, a := range e.attempts {
		in = append(in, s.reportInput(e, a))
		seen[a.Seat] = true
	}
	// Seats with a roll number in the plan and no attempt are absent.
	for _, st := range e.SeatPlan.Seats {
		if st.Roll != "" && e.attempts[st.Roll] == nil {
			in = append(in, report.Input{Roll: st.Roll, Name: st.Name, Seat: st.ID, State: "waiting", Signature: "missing"})
		}
	}
	if grading == "" {
		grading = e.Grading
	}
	return report.Build(e.Questions, in, e.Profile.Marking.Negative, grading)
}

func (s *Server) getReport(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	rep := s.buildReport(e, r.URL.Query().Get("grading"))
	writeJSON(w, 200, map[string]any{"report": rep, "questions": e.Questions, "meta": s.meta(e)})
}

func (s *Server) meta(e *Exam) report.Meta {
	m := report.Meta{School: s.cfg.School, Title: e.Title.Any(), Subject: e.Paper.Tags.Subject, Exam: e.ID}
	if e.Paper.Tags.Class > 0 {
		m.Class = strconv.Itoa(e.Paper.Tags.Class)
	}
	if e.StartedAt != nil {
		m.Date = e.StartedAt.In(istOr()).Format("02-01-2006")
	}
	if e.Title.En == "" {
		m.Title = "Exam " + e.ID // the PDF fonts have no Devanagari
	}
	return m
}

func istOr() *time.Location {
	if l, err := time.LoadLocation("Asia/Kolkata"); err == nil {
		return l
	}
	return time.FixedZone("IST", 5*3600+1800)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, u *User) {
	e := s.exams[r.PathValue("id")]
	if e == nil {
		jsonErr(w, 404, "not_found")
		return
	}
	file := r.PathValue("file")
	rep := s.buildReport(e, r.URL.Query().Get("grading"))
	m := s.meta(e)
	var body []byte
	ctype := "text/csv; charset=utf-8"
	switch file {
	case "results.csv":
		body = report.ResultsCSV(rep, e.Questions)
	case "items.csv":
		body = report.ItemsCSV(rep)
	case "marksheet.csv":
		body = report.MarksheetCSV(rep, e.Questions, m)
	case "events.csv":
		body = s.eventsCSV(e)
	case "results.pdf":
		body, ctype = report.ResultsPDF(rep, m), "application/pdf"
	case "marksheet.pdf":
		body, ctype = report.MarksheetPDF(rep, e.Questions, m), "application/pdf"
	case "submissions.json":
		body, ctype = s.submissionsJSON(e), "application/json"
	default:
		jsonErr(w, 404, "not_found")
		return
	}
	s.auditBy(u, "export", e.ID+"/"+file, nil)
	_ = s.saveConfig()
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", e.ID+"-"+file))
	_, _ = w.Write(body)
}

func (s *Server) eventsCSV(e *Exam) []byte {
	var b strings.Builder
	b.WriteString("\ufeff")
	cw := csv.NewWriter(&b)
	_ = cw.Write([]string{"roll", "seat", "n", "server_time", "pc_time", "kind", "detail", "by", "hash"})
	rolls := make([]string, 0, len(e.attempts))
	for k := range e.attempts {
		rolls = append(rolls, k)
	}
	sort.Strings(rolls)
	for _, k := range rolls {
		a := e.attempts[k]
		for _, ev := range a.Events {
			pc := ""
			if ev.ClientAt != nil {
				pc = ev.ClientAt.Format(time.RFC3339)
			}
			_ = cw.Write([]string{a.Roll, a.Seat, strconv.FormatInt(ev.N, 10), ev.At.Format(time.RFC3339), pc, ev.Kind, ev.Detail, ev.By, ev.Hash})
		}
	}
	cw.Flush()
	return []byte(b.String())
}

// submissionsJSON is every signed submission with its device key, so anyone
// can check the signatures later with a standard Ed25519 tool.
func (s *Server) submissionsJSON(e *Exam) []byte {
	type sub struct {
		Roll        string     `json:"roll"`
		Seat        string     `json:"seat"`
		Device      string     `json:"device"`
		Key         string     `json:"key"`
		Fingerprint string     `json:"fingerprint"`
		Reason      string     `json:"reason"`
		SubmittedAt *time.Time `json:"submitted_at"`
		Valid       bool       `json:"signature_valid"`
		EventHead   string     `json:"event_head"`
		Signed      *Signed    `json:"signed"`
	}
	out := []sub{}
	for _, a := range e.attempts {
		x := sub{Roll: a.Roll, Seat: a.Seat, Device: a.Device, Key: a.Key, Fingerprint: sign.Fingerprint(a.Key), Reason: a.SubmitReason,
			SubmittedAt: a.SubmittedAt, EventHead: a.EventHead, Signed: a.Submission}
		if a.Submission != nil {
			x.Valid = sign.Verify(a.Submission.Key, a.Submission.Payload, a.Submission.Sig)
		}
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Roll < out[j].Roll })
	b, _ := json.MarshalIndent(map[string]any{"exam": e.ID, "school": s.cfg.School, "submissions": out}, "", " ")
	return b
}

func decodeB64(s string) ([]byte, error) { return base64.StdEncoding.DecodeString(s) }

func (s *Server) knownKey(a *Attempt, key string) bool {
	if key == a.Key {
		return true
	}
	for _, d := range s.cfg.Devices {
		if d.ID != a.Device {
			continue
		}
		if d.Key == key || slices.Contains(d.OldKeys, key) {
			return true
		}
	}
	return false
}
