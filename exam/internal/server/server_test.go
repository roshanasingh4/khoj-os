package server

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
	"github.com/roshanasingh4/khoj-os/exam/internal/sign"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

type rig struct {
	t      *testing.T
	s      *Server
	h      http.Handler
	clk    *clock
	cookie string
}

func newRig(t *testing.T) *rig {
	clk := &clock{t: time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)}
	s, err := New(Options{State: t.TempDir(), WWW: t.TempDir(), Shared: t.TempDir(), Now: clk.now,
		AdminFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}})
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, s: s, h: s.Handler(), clk: clk}
	res := r.do("POST", "/api/v1/setup", map[string]any{"name": "admin", "password": "correct horse", "school": "GHSS Test"}, 200)
	for _, c := range res.Result().Cookies() {
		if c.Name == cookieName {
			r.cookie = c.Value
		}
	}
	return r
}

func (r *rig) do(method, path string, body any, want int) *httptest.ResponseRecorder {
	r.t.Helper()
	var rd io.Reader
	ct := "application/json"
	switch b := body.(type) {
	case nil:
	case string:
		rd, ct = strings.NewReader(b), "text/plain"
	default:
		j, _ := json.Marshal(b)
		rd = bytes.NewReader(j)
	}
	req := httptest.NewRequest(method, path, rd)
	req.RemoteAddr = "127.0.0.1:5555"
	req.Header.Set("Content-Type", ct)
	if r.cookie != "" {
		req.AddCookie(&http.Cookie{Name: cookieName, Value: r.cookie})
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if want != 0 && w.Code != want {
		r.t.Fatalf("%s %s: %d %s (want %d)", method, path, w.Code, w.Body.String(), want)
	}
	return w
}

type pc struct {
	id   string
	key  ed25519.PrivateKey
	seq  int64
	ans  map[string]model.Answer
	evs  []ClientEvent
	roll string
	hash string
}

func newPC(id string) *pc {
	_, k, _ := ed25519.GenerateKey(rand.Reader)
	return &pc{id: id, key: k, ans: map[string]model.Answer{}}
}

func (r *rig) sync(p *pc, mod func(*SyncMsg)) SyncReply {
	r.t.Helper()
	msg := SyncMsg{Device: p.id, Host: p.id, Roll: p.roll, Seq: p.seq, At: r.clk.now(), Answers: p.ans, Events: p.evs, PaperHash: p.hash}
	if mod != nil {
		mod(&msg)
	}
	env, err := sign.Seal(p.key, msg)
	if err != nil {
		r.t.Fatal(err)
	}
	b, _ := json.Marshal(env)
	req := httptest.NewRequest("POST", "/agent/v1/sync", bytes.NewReader(b))
	req.RemoteAddr = "10.0.0.21:4000"
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	var rep SyncReply
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		r.t.Fatalf("sync: %d %s", w.Code, w.Body.String())
	}
	if rep.Paper != nil {
		p.hash = rep.Paper.Hash
	}
	if rep.Roll != "" && (rep.Phase == "answering" || rep.Phase == "submitted") {
		p.roll = rep.Roll
	}
	return rep
}

const bankMD = `## q1
type: mcq
marks: 1
en: 2 + 2 = ?
hi: 2 + 2 = ?
- [ ] 3 | 3
- [x] 4 | 4
- [ ] 5 | 5

## q2
type: numeric
marks: 2
en: Square of 7?
answer: 49

## q3
type: practical
marks: 5
en: Write a Python program that prints 1 to 10.
rubric: Uses a loop | 2
rubric: Correct output | 3
`

func setupExam(r *rig, prof model.Profile) string {
	r.do("PUT", "/api/v1/profiles/"+prof.ID, prof, 200)
	w := r.do("POST", "/api/v1/bank/import?format=md", bankMD, 200)
	if !strings.Contains(w.Body.String(), `"added":3`) {
		r.t.Fatalf("import: %s", w.Body.String())
	}
	r.do("POST", "/api/v1/seatplans/lab/import?name=Lab", "seat,row,col,device,roll,name,extra_minutes\nA1,1,1,lab-01,1001,Student One,0\nA2,1,2,lab-02,1002,Student Two,10\n", 200)
	r.do("PUT", "/api/v1/papers/p1", map[string]any{"title": map[string]string{"en": "Unit test"}, "profile_id": prof.ID, "question_ids": []string{"q1", "q2", "q3"}}, 200)
	w = r.do("POST", "/api/v1/exams", map[string]any{"id": "e1", "paper_id": "p1", "seat_plan_id": "lab"}, 200)
	return "e1"
}

func TestExamFlow(t *testing.T) {
	r := newRig(t)
	prof := model.DefaultProfile()
	prof.ID, prof.Name = "strict", model.Text{En: "Strict"}
	prof.Timing.DurationMinutes = 30
	prof.AutosaveSeconds = 2
	if err := prof.Validate(); err != nil {
		t.Fatal(err)
	}
	id := setupExam(r, prof)

	a, b := newPC("lab-01"), newPC("lab-02")
	if rep := r.sync(a, nil); rep.Phase != "idle" {
		t.Fatalf("before start: %q", rep.Phase)
	}
	r.do("POST", "/api/v1/exams/"+id+"/start", map[string]any{}, 200)
	if rep := r.sync(a, nil); rep.Phase != "login" || rep.Seat != "A1" || rep.Lockdown == nil {
		t.Fatalf("after start: %+v", rep)
	}
	// Wrong roll for the seat: the invigilator decides.
	if rep := r.sync(a, func(m *SyncMsg) { m.Roll, m.Login = "1002", true }); rep.Phase != "pending" || rep.Reason != "roll_mismatch" {
		t.Fatalf("mismatch: %+v", rep)
	}
	r.do("POST", "/api/v1/exams/"+id+"/seats/A1/deny", map[string]any{}, 200)
	if rep := r.sync(a, func(m *SyncMsg) { m.Roll, m.Login = "1001", true }); rep.Phase != "answering" || rep.Paper == nil {
		t.Fatalf("login: %+v", rep)
	}
	if rep := r.sync(b, func(m *SyncMsg) { m.Roll, m.Login = "1002", true }); rep.Phase != "answering" || rep.LimitMs != 40*60000 {
		t.Fatalf("login b (extra time): %+v", rep)
	}
	// The paper carries no answers.
	rep := r.sync(a, func(m *SyncMsg) { m.PaperHash = "" })
	pj, _ := json.Marshal(rep.Paper)
	if strings.Contains(string(pj), "correct") || strings.Contains(string(pj), `"value"`) {
		t.Fatalf("paper leaks answers: %s", pj)
	}

	one, four := 0, 1
	a.ans["q1"] = model.Answer{Choice: &four}
	a.ans["q2"] = model.Answer{Text: "49"}
	a.ans["q3"] = model.Answer{Text: "for i in range(1, 11):\n    print(i)"}
	a.seq = 1
	a.evs = []ClientEvent{{Seq: 1, At: r.clk.now(), Kind: "focus_lost"}}
	rep = r.sync(a, nil)
	if rep.AckSeq != 1 || rep.AckEvent != 1 {
		t.Fatalf("ack: %+v", rep)
	}
	b.ans["q1"] = model.Answer{Choice: &one}
	b.seq = 1
	r.sync(b, nil)

	// b goes quiet (power cut): its clock stops when it was last heard.
	r.clk.add(time.Minute)
	r.sync(a, nil)
	r.s.Tick()
	before := r.s.exams[id].attempts["1002"].used(r.clk.now())
	r.clk.add(5 * time.Minute)
	r.sync(a, nil)
	r.s.Tick()
	after := r.s.exams[id].attempts["1002"].used(r.clk.now())
	if after != before {
		t.Fatalf("paused clock moved: %d -> %d", before, after)
	}
	if r.s.exams[id].attempts["1002"].Connected {
		t.Fatal("b still connected")
	}
	// b comes back with its saved answers.
	rep = r.sync(b, nil)
	if rep.Phase != "answering" || rep.RemainingMs < 38*60000 {
		t.Fatalf("resume b: %+v", rep)
	}

	// a submits.
	a.seq = 2
	rep = r.sync(a, func(m *SyncMsg) { m.Submit = true })
	if rep.Phase != "submitted" {
		t.Fatalf("submit: %+v", rep)
	}
	// After submitting, answers are frozen.
	a.seq = 3
	a.ans["q2"] = model.Answer{Text: "1"}
	r.sync(a, nil)
	if r.s.exams[id].attempts["1001"].Answers["q2"].Text != "49" {
		t.Fatal("answer changed after submit")
	}

	r.do("POST", "/api/v1/exams/"+id+"/stop", map[string]any{}, 200)
	if at := r.s.exams[id].attempts["1002"]; at.State != "submitted" || at.SubmitReason != "stopped" || at.Submission == nil {
		t.Fatalf("stop: %+v", at)
	}
	// Marking the practical answer, then the report.
	w := r.do("GET", "/api/v1/exams/"+id+"/marking", nil, 200)
	if !strings.Contains(w.Body.String(), `"qid":"q3"`) {
		t.Fatalf("marking queue: %s", w.Body.String())
	}
	r.do("PUT", "/api/v1/exams/"+id+"/marks", map[string]any{"roll": "1001", "qid": "q3", "rubric": []bool{true, true}}, 200)
	w = r.do("GET", "/api/v1/exams/"+id+"/report", nil, 200)
	var got struct {
		Report struct {
			Students []struct {
				Roll      string
				Total     float64
				Signature string
				Unmarked  int
				FocusLost int `json:"focus_lost"`
			}
			Items []struct{ ID string }
		}
	}
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if len(got.Report.Students) != 2 || got.Report.Students[0].Roll != "1001" || got.Report.Students[0].Total != 8 ||
		got.Report.Students[0].Signature != "ok" || got.Report.Students[0].FocusLost != 1 {
		t.Fatalf("report: %s", w.Body.String())
	}
	for _, f := range []string{"results.csv", "items.csv", "marksheet.csv", "events.csv", "submissions.json"} {
		w := r.do("GET", "/api/v1/exams/"+id+"/export/"+f, nil, 200)
		if w.Body.Len() < 20 {
			t.Fatalf("%s: %q", f, w.Body.String())
		}
	}
	for _, f := range []string{"results.pdf", "marksheet.pdf"} {
		w := r.do("GET", "/api/v1/exams/"+id+"/export/"+f, nil, 200)
		if !bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-1.4")) || !bytes.Contains(w.Body.Bytes(), []byte("%%EOF")) {
			t.Fatalf("%s is not a PDF", f)
		}
	}
	// The audit log chains.
	w = r.do("GET", "/api/v1/audit", nil, 200)
	if !strings.Contains(w.Body.String(), `"chain_ok":true`) || !strings.Contains(w.Body.String(), "exam.stop") {
		t.Fatalf("audit: %s", w.Body.String())
	}
	// After the exam, the PC is told it ended (and unlocks).
	if rep := r.sync(b, nil); rep.Phase != "submitted" || rep.ExamState != ExamEnded {
		t.Fatalf("after end: %+v", rep)
	}
}

func TestRunClockAndKeyChange(t *testing.T) {
	r := newRig(t)
	prof := model.DefaultProfile()
	prof.ID, prof.Name = "open", model.Text{En: "Open"}
	prof.Timing = model.Timing{DurationMinutes: 20, Start: "flexible"}
	prof.OnDisconnect = "run"
	prof.Results = "immediate"
	prof.AutosaveSeconds = 2
	_ = prof.Validate()
	id := setupExam(r, prof)
	r.do("POST", "/api/v1/exams/"+id+"/start", map[string]any{}, 200)
	a := newPC("lab-01")
	r.sync(a, func(m *SyncMsg) { m.Roll, m.Login = "1001", true })
	r.clk.add(10 * time.Minute)
	r.s.Tick()
	rep := r.sync(a, nil)
	if rep.RemainingMs > 10*60000+1000 {
		t.Fatalf("run clock paused while away: %d", rep.RemainingMs)
	}
	// Time runs out: the server submits.
	r.clk.add(11 * time.Minute)
	r.s.Tick()
	if at := r.s.exams[id].attempts["1001"]; at.State != "submitted" || at.SubmitReason != "time" {
		t.Fatalf("time up: %+v", at)
	}
	if rep := r.sync(a, nil); rep.Results == nil {
		t.Fatal("immediate results missing")
	}
	// A new key for a known PC is refused until the admin accepts it.
	impostor := newPC("lab-01")
	if rep := r.sync(impostor, nil); rep.Phase != "refused" || rep.Reason != "key_changed" {
		t.Fatalf("impostor: %+v", rep)
	}
	r.do("POST", "/api/v1/devices/lab-01/accept-key", map[string]any{}, 200)
	if rep := r.sync(impostor, nil); rep.Phase == "refused" && rep.Reason == "key_changed" {
		t.Fatal("still refused after accepting")
	}
}

func TestLANOnlyAndRoles(t *testing.T) {
	r := newRig(t)
	req := httptest.NewRequest("GET", "/api/v1/session", nil)
	req.RemoteAddr = "8.8.8.8:1000"
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("public address: %d", w.Code)
	}
	req = httptest.NewRequest("GET", "/api/v1/session", nil)
	req.RemoteAddr = "10.0.0.5:1000" // a lab PC: not in -admin-from
	w = httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("console from a lab PC: %d", w.Code)
	}
	r.do("PUT", "/api/v1/users/teacher", map[string]any{"role": "invigilator", "password": "invigilate1"}, 200)
	r.cookie = ""
	w = r.do("POST", "/api/v1/login", map[string]any{"name": "teacher", "password": "invigilate1"}, 200)
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			r.cookie = c.Value
		}
	}
	p := model.DefaultProfile()
	p.ID, p.Name = "x", model.Text{En: "X"}
	r.do("PUT", "/api/v1/profiles/x", p, 403)
	r.do("GET", "/api/v1/profiles", nil, 200)
	r.do("GET", "/api/v1/audit", nil, 403)
	// Cross-origin writes are refused.
	req = httptest.NewRequest("POST", "/api/v1/logout", strings.NewReader("{}"))
	req.RemoteAddr = "127.0.0.1:1"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	w = httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("cross-origin: %d", w.Code)
	}
}

func TestPresetsValid(t *testing.T) {
	for _, p := range Presets() {
		if err := p.Validate(); err != nil {
			t.Errorf("%s: %v", p.ID, err)
		}
	}
}
