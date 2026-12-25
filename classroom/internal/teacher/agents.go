package teacher

import (
	"crypto/ed25519"
	"crypto/hmac"
	"encoding/base64"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
)

func lanAddr() string { return httpx.LANAddr() }

func parseIP(s string) net.IP { return net.ParseIP(s) }

func joinHostPort(h string, p int) string { return net.JoinHostPort(h, strconv.Itoa(p)) }

func (s *Server) openPairingLocked() {
	s.pairOpen = true
	s.pairCode = proto.RandomDigits(6)
	s.pairUntil = s.now().Add(pairWindow)
	s.pairSalt = proto.RandomHex(16)
	s.pairFails = 0
	s.pending = map[string]pendingHello{}
}

func (s *Server) pairingOpenLocked() bool {
	if s.pairOpen && s.now().After(s.pairUntil) {
		s.pairOpen = false
	}
	return s.pairOpen
}

func (s *Server) closePairingLocked() {
	s.pairOpen = false
	s.pairCode = ""
	s.pending = map[string]pendingHello{}
}

func validID(id string) bool {
	if len(id) < 4 || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func cleanName(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	for utf8.RuneCountInString(s) > max {
		r := []rune(s)
		s = string(r[:max])
	}
	return s
}

// POST /classroom/api/pair/hello
func (s *Server) handlePairHello(w http.ResponseWriter, r *http.Request) {
	var h proto.PairHello
	if httpx.Decode(r, 8<<10, &h) != nil || !validID(h.DeviceID) || h.AgentNonce == "" || len(h.AgentNonce) > 64 {
		httpx.Error(w, 400, "bad_request")
		return
	}
	if pub, err := base64.StdEncoding.DecodeString(h.AgentPub); err != nil || len(pub) != ed25519.PublicKeySize {
		httpx.Error(w, 400, "bad_request")
		return
	}
	h.DeviceName = cleanName(h.DeviceName, 48)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.pairingOpenLocked() {
		httpx.Error(w, 409, "pairing_closed")
		return
	}
	if len(s.pending) > 200 {
		httpx.Error(w, 429, "rate_limited")
		return
	}
	c := proto.PairChallenge{ClassID: s.classID, ClassName: s.st.ClassName, ClassPub: base64.StdEncoding.EncodeToString(s.pub),
		TeacherNonce: proto.RandomHex(16), Salt: s.pairSalt}
	s.pending[h.DeviceID+"|"+h.AgentNonce] = pendingHello{hello: h, chal: c, until: s.now().Add(time.Minute)}
	httpx.JSON(w, 200, c)
}

// POST /classroom/api/pair/confirm
func (s *Server) handlePairConfirm(w http.ResponseWriter, r *http.Request) {
	var c proto.PairConfirm
	if httpx.Decode(r, 8<<10, &c) != nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	s.mu.Lock()
	if !s.pairingOpenLocked() {
		s.mu.Unlock()
		httpx.Error(w, 409, "pairing_closed")
		return
	}
	key := c.DeviceID + "|" + c.AgentNonce
	p, ok := s.pending[key]
	delete(s.pending, key)
	code := s.pairCode
	s.mu.Unlock()
	if !ok || s.now().After(p.until) || p.chal.TeacherNonce != c.TeacherNonce || p.hello.AgentPub != c.AgentPub {
		httpx.Error(w, 400, "pairing_expired")
		return
	}
	// The slow key derivation runs without the lock.
	k := proto.PairKey(code, p.chal.Salt, p.chal.ClassID)
	tr := proto.PairTranscript(p.hello, p.chal)
	proof, _ := base64.StdEncoding.DecodeString(c.Proof)
	s.mu.Lock()
	defer s.mu.Unlock()
	if !hmac.Equal(proof, proto.PairProof(k, "agent", tr)) {
		s.pairFails++
		if s.pairFails >= 10 {
			// Too many wrong codes: close pairing. The teacher opens it again, with a new code.
			s.closePairingLocked()
		}
		httpx.Error(w, 403, "code_wrong")
		return
	}
	pub, _ := base64.StdEncoding.DecodeString(c.AgentPub)
	name := p.hello.DeviceName
	if name == "" {
		name = c.DeviceID
	}
	s.st.Agents[c.DeviceID] = &Agent{ID: c.DeviceID, Name: name, Pub: pub, Paired: s.now()}
	s.st.Desired[c.DeviceID] = &proto.DeviceState{}
	if err := saveNow(s); err != nil {
		httpx.Error(w, 500, "failed")
		return
	}
	httpx.JSON(w, 200, proto.PairDone{Proof: base64.StdEncoding.EncodeToString(proto.PairProof(k, "teacher", tr)),
		RosterVersion: s.st.RosterVersion, Roster: nonNilRoster(s.st.Roster)})
}

func nonNilRoster(r []proto.Student) []proto.Student {
	if r == nil {
		return []proto.Student{}
	}
	return r
}

// openReportLocked checks an agent's signed message: a paired device, its own key, this class, a new sequence.
func (s *Server) openReport(r *http.Request) (proto.Report, *Agent, int, string) {
	var env proto.Envelope
	if httpx.Decode(r, 64<<10, &env) != nil {
		return proto.Report{}, nil, 400, "bad_request"
	}
	peek, err := proto.PeekReport(env)
	if err != nil {
		return proto.Report{}, nil, 400, "bad_envelope"
	}
	a := s.st.Agents[peek.Device]
	if a == nil {
		return proto.Report{}, nil, 404, "not_paired"
	}
	rep, err := proto.OpenReport(a.Pub, env)
	if err != nil {
		return proto.Report{}, nil, 401, "bad_signature"
	}
	if rep.Class != s.classID || rep.Device != a.ID {
		return proto.Report{}, nil, 403, "wrong_class"
	}
	if rep.Seq <= a.LastSeq {
		return proto.Report{}, nil, 409, "replayed"
	}
	a.LastSeq = rep.Seq
	return rep, a, 0, ""
}

// POST /classroom/api/agent/report: a heartbeat. The answer is the PC's whole desired state, signed.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, a, code, msg := s.openReport(r)
	if code != 0 {
		httpx.Error(w, code, msg)
		return
	}
	if rep.Type != "report" {
		httpx.Error(w, 400, "bad_request")
		return
	}
	if n := cleanName(rep.Name, 48); n != "" && n != a.Name {
		a.Name = n
	}
	o := s.online[a.ID]
	if o == nil {
		o = &online{}
		s.online[a.ID] = o
	}
	o.LastSeen = s.now()
	o.Addr = httpx.RemoteIP(r)
	o.Port = rep.Port
	o.Students = s.knownStudentsLocked(rep.Students)
	o.Locked = rep.Locked
	o.ShowApplied = rep.ShowApplied
	o.Exam = rep.Exam
	o.RosterVersion = rep.RosterVersion
	day := s.today()
	s.dayLocked(day).Active = true
	for _, id := range o.Students {
		s.markSeenLocked(day, id)
	}
	s.dirty()
	env, err := s.syncForLocked(a.ID)
	if err != nil {
		httpx.Error(w, 500, "failed")
		return
	}
	httpx.JSON(w, 200, env)
}

func (s *Server) knownStudentsLocked(ids []string) []string {
	var out []string
	for _, id := range ids {
		if s.rosterName(id) != "" && len(out) < 8 {
			out = append(out, id)
		}
	}
	return out
}

func (s *Server) markSeenLocked(day, id string) {
	if s.st.Seen[day] == nil {
		s.st.Seen[day] = map[string]bool{}
	}
	s.st.Seen[day][id] = true
}

// POST /classroom/api/agent/answer: a seat's answer to one quiz question.
func (s *Server) handleAgentAnswer(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rep, a, code, msg := s.openReport(r)
	if code != 0 {
		httpx.Error(w, code, msg)
		return
	}
	if rep.Type != "answer" || rep.Answer == nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	students := s.knownStudentsLocked(rep.Answer.Students)
	for _, id := range students {
		s.markSeenLocked(s.today(), id)
	}
	if err := s.recordAnswerLocked("seat:"+a.ID, "seat", a.Name, students, rep.Answer.Quiz, rep.Answer.Question, rep.Answer.Choice); err != "" {
		httpx.Error(w, 409, err)
		return
	}
	s.dirty()
	httpx.JSON(w, 200, map[string]any{"ok": true})
}

func saveNow(s *Server) error { return storeSave(s) }
