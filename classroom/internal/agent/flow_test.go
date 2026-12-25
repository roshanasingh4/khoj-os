package agent

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
	"github.com/roshanasingh4/khoj-os/classroom/internal/teacher"
)

type phone struct {
	t    *testing.T
	base string
	sid  string
	key  []byte
	ctr  uint64
}

func (p *phone) do(method, path string, body any) (int, map[string]any) {
	p.t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	p.ctr++
	req, _ := http.NewRequest(method, p.base+path, bytes.NewReader(b))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c := strconv.FormatUint(p.ctr, 10)
	req.Header.Set("X-Khoj-Sid", p.sid)
	req.Header.Set("X-Khoj-Ctr", c)
	req.Header.Set("X-Khoj-Mac", hex.EncodeToString(proto.RemoteMAC(p.key, method, path, p.sid, c, b)))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{"raw": string(raw)}
	}
	return resp.StatusCode, out
}

func getJSON(t *testing.T, u string) map[string]any {
	t.Helper()
	resp, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func postJSON(t *testing.T, u string, v any) (int, map[string]any) {
	t.Helper()
	b, _ := json.Marshal(v)
	resp, err := http.Post(u, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

type rig struct {
	t       *testing.T
	ts      *teacher.Server
	lan     *httptest.Server
	disp    *httptest.Server
	agents  []*Agent
	locals  []*httptest.Server
	cmdURLs []string
}

func newRig(t *testing.T, n int) *rig {
	r := &rig{t: t}
	lanL, _ := net.Listen("tcp", "127.0.0.1:0")
	port := lanL.Addr().(*net.TCPAddr).Port
	ts, err := teacher.New(teacher.Config{StateDir: t.TempDir(), LANAddr: "127.0.0.1:" + strconv.Itoa(port),
		AdvertiseIP: "127.0.0.1", NoMDNS: true, ClassName: "Class 7 A", Dev: true})
	if err != nil {
		t.Fatal(err)
	}
	r.ts = ts
	r.lan = httptest.NewUnstartedServer(ts.LANHandler())
	r.lan.Listener.Close()
	r.lan.Listener = lanL
	r.lan.Start()
	r.disp = httptest.NewServer(ts.DisplayHandler())
	t.Cleanup(func() { r.lan.Close(); r.disp.Close() })
	for i := 0; i < n; i++ {
		l, _ := net.Listen("tcp", "127.0.0.1:0")
		dir := t.TempDir()
		a, err := New(Config{StateDir: dir, LANAddr: l.Addr().String(), Policyd: "none", Dev: true, NoMDNS: true,
			Teacher: "127.0.0.1:" + strconv.Itoa(port), DeviceName: "Lab PC " + strconv.Itoa(i+1),
			PairedMarker: filepath.Join(dir, "paired")})
		if err != nil {
			t.Fatal(err)
		}
		cmd := &http.Server{Handler: a.LANHandler()}
		go cmd.Serve(l)
		loc := httptest.NewServer(a.LocalHandler())
		t.Cleanup(func() { cmd.Close(); loc.Close() })
		r.agents = append(r.agents, a)
		r.locals = append(r.locals, loc)
		r.cmdURLs = append(r.cmdURLs, "http://"+l.Addr().String()+"/v1/command")
	}
	return r
}

func (r *rig) display() map[string]any {
	return getJSON(r.t, r.disp.URL+"/api/classroom/teacher/display")
}

func (r *rig) phone() *phone {
	d := r.display()
	rem, _ := d["remote"].(map[string]any)
	if rem == nil {
		b, _ := json.Marshal(d)
		r.t.Fatalf("no remote QR: %s", b)
	}
	u, _ := url.Parse(rem["url"].(string))
	sid, secret, _ := strings.Cut(strings.TrimPrefix(u.Fragment, "c="), ".")
	key := make([]byte, 16)
	rand.Read(key)
	pad := proto.ClaimWrap([]byte(secret), sid)
	wr := make([]byte, 16)
	for i := range wr {
		wr[i] = key[i] ^ pad[i]
	}
	wh := hex.EncodeToString(wr)
	code, out := postJSON(r.t, r.lan.URL+"/classroom/api/remote/claim", map[string]string{"sid": sid, "wrapped": wh,
		"mac": hex.EncodeToString(proto.ClaimMAC([]byte(secret), sid, wh))})
	if code != 200 {
		r.t.Fatalf("claim: %d %v", code, out)
	}
	// The same QR code can't be used twice.
	if code, _ := postJSON(r.t, r.lan.URL+"/classroom/api/remote/claim", map[string]string{"sid": sid, "wrapped": wh,
		"mac": hex.EncodeToString(proto.ClaimMAC([]byte(secret), sid, wh))}); code != 410 {
		r.t.Fatalf("second claim: %d", code)
	}
	return &phone{t: r.t, base: r.lan.URL, sid: sid, key: key, ctr: uint64(time.Now().UnixMilli())}
}

func (r *rig) pairAll(code string) {
	for i, loc := range r.locals {
		c, out := postJSON(r.t, loc.URL+"/api/classroom/pair", map[string]string{"code": code})
		if c != 200 {
			r.t.Fatalf("pair %d: %d %v", i, c, out)
		}
	}
	r.beat()
}

func (r *rig) beat() {
	for _, a := range r.agents {
		a.report(context.Background())
	}
}

func (r *rig) state(i int) map[string]any {
	return getJSON(r.t, r.locals[i].URL+"/api/classroom/state")
}

func TestClassroomFlow(t *testing.T) {
	r := newRig(t, 3)
	d := r.display()
	pairing := d["pairing"].(map[string]any)
	if pairing["open"] != true {
		t.Fatal("a new class should be open for pairing")
	}
	code := pairing["code"].(string)

	// A wrong code is refused, and the PC is not paired.
	wrong := "000000"
	if wrong == code {
		wrong = "111111"
	}
	if c, out := postJSON(t, r.locals[0].URL+"/api/classroom/pair", map[string]string{"code": wrong}); c != 403 || out["error"] != "code_wrong" {
		t.Fatalf("wrong code: %d %v", c, out)
	}
	if r.state(0)["paired"] == true {
		t.Fatal("paired with a wrong code")
	}
	if r.marked(0) {
		t.Fatal("the paired marker is there before pairing")
	}

	r.pairAll(code)
	for i := range r.agents {
		if !r.marked(i) || !r.agents[i].Paired() {
			t.Fatalf("PC %d: paired, but no paired marker", i+1)
		}
	}
	p := r.phone()
	c, ov := p.do("GET", "/classroom/api/remote/overview", nil)
	if c != 200 {
		t.Fatalf("overview: %d %v", c, ov)
	}
	seats := ov["seats"].([]any)
	if len(seats) != 3 {
		t.Fatalf("seats: %v", seats)
	}
	for _, s := range seats {
		if s.(map[string]any)["online"] != true {
			t.Fatalf("seat offline: %v", s)
		}
	}
	ids := []string{}
	for _, s := range seats {
		ids = append(ids, s.(map[string]any)["id"].(string))
	}

	// A request without a valid MAC is refused.
	if c, _ := postJSON(t, r.lan.URL+"/classroom/api/remote/lock", map[string]any{"message": "x"}); c != 401 {
		t.Fatalf("unauthenticated lock: %d", c)
	}
	// A replayed counter is refused.
	p.ctr--
	if c, _ := p.do("GET", "/classroom/api/remote/overview", nil); c != 401 {
		t.Fatalf("replayed counter: %d", c)
	}

	// Lock all, with a message: pushed at once.
	if c, out := p.do("POST", "/classroom/api/remote/lock", map[string]any{"message": "Eyes on the board"}); c != 200 {
		t.Fatalf("lock: %d %v", c, out)
	}
	for i := range r.agents {
		lk, _ := r.state(i)["lock"].(map[string]any)
		if lk == nil || lk["message"] != "Eyes on the board" {
			t.Fatalf("pc %d not locked: %v", i, r.state(i))
		}
	}
	p.do("POST", "/classroom/api/remote/unlock", map[string]any{})
	for i := range r.agents {
		if r.state(i)["lock"] != nil {
			t.Fatalf("pc %d still locked", i)
		}
	}

	// Show a page on one PC only.
	if c, out := p.do("POST", "/classroom/api/remote/show", map[string]any{"kind": "url", "url": "/coding/", "title": "Coding", "targets": []string{ids[1]}}); c != 200 {
		t.Fatalf("show: %d %v", c, out)
	}
	shown := 0
	for i := range r.agents {
		if sh, _ := r.state(i)["show"].(map[string]any); sh != nil && sh["url"] == "/coding/" {
			shown++
		}
	}
	if shown != 1 {
		t.Fatalf("shown on %d PCs, want 1", shown)
	}
	if c, _ := p.do("POST", "/classroom/api/remote/show", map[string]any{"kind": "url", "url": "javascript:alert(1)"}); c != 400 {
		t.Fatal("javascript: URL accepted")
	}

	// Commands that are not signed by the class key are refused.
	_, other, _ := ed25519.GenerateKey(nil)
	a0 := r.agents[0]
	a0.mu.Lock()
	cls := a0.st.Pair.ClassID
	dev := a0.st.DeviceID
	a0.mu.Unlock()
	evil := proto.Sync{Type: "sync", Class: cls, Seq: 1 << 40, To: dev, State: proto.DeviceState{Lock: &proto.Lock{Message: "pwned"}}}
	payload, _ := json.Marshal(evil)
	for name, env := range map[string]proto.Envelope{
		"unsigned":  {Payload: base64.StdEncoding.EncodeToString(payload)},
		"other key": must(proto.SignSync(other, evil)),
	} {
		c, out := postJSON(t, r.cmdURLs[0], env)
		if c != 401 {
			t.Fatalf("%s command: %d %v", name, c, out)
		}
	}
	if r.state(0)["lock"] != nil {
		t.Fatal("an unsigned command took effect")
	}

	// Roster, sign-in and the register.
	c, out := p.do("POST", "/classroom/api/remote/roster", map[string]any{"students": []map[string]string{
		{"roll": "1", "name": "Asha"}, {"roll": "2", "name": "Bilal"}, {"roll": "3", "name": "Chitra"}, {"roll": "4", "name": "Dev"}}})
	if c != 200 {
		t.Fatalf("roster: %d %v", c, out)
	}
	roster := out["students"].([]any)
	sid := func(i int) string { return roster[i].(map[string]any)["id"].(string) }
	r.beat()
	if n := len(r.state(0)["roster"].([]any)); n != 4 {
		t.Fatalf("agent roster: %d", n)
	}
	postJSON(t, r.locals[0].URL+"/api/classroom/signin", map[string]any{"students": []string{sid(0), sid(1)}})
	postJSON(t, r.locals[1].URL+"/api/classroom/signin", map[string]any{"students": []string{sid(2)}})
	r.beat()
	c, reg := p.do("GET", "/classroom/api/remote/register", nil)
	if c != 200 || reg["present"].(float64) != 3 {
		t.Fatalf("register: %d %v", c, reg)
	}
	today := reg["date"].(string)
	p.do("POST", "/classroom/api/remote/register", map[string]any{"date": today, "id": sid(3), "mark": "P"})
	p.do("POST", "/classroom/api/remote/register", map[string]any{"date": today, "id": sid(2), "mark": "A"})
	_, reg = p.do("GET", "/classroom/api/remote/register", nil)
	if reg["present"].(float64) != 3 {
		t.Fatalf("register after marks: %v", reg)
	}
	_, csvOut := p.do("GET", "/classroom/api/remote/register.csv", nil)
	csv := csvOut["raw"].(string)
	if !strings.Contains(csv, "Asha") || !strings.Contains(csv, today) || !strings.Contains(csv, "Chitra,A") {
		t.Fatalf("csv: %q", csv)
	}

	// A quiz round trip: PCs and a phone answer, the teacher sees it live, then ends it.
	c, out = p.do("POST", "/classroom/api/remote/quiz/save", map[string]any{"title": "Quick check", "questions": []map[string]any{
		{"kind": "mcq", "text": "2 + 2 = ?", "options": []map[string]string{{"text": "3"}, {"text": "4"}}, "answer": "1"},
		{"kind": "tf", "text": "The sun is a star.", "answer": "0"},
		{"kind": "num", "text": "10 x 3 = ?", "answer": "30"},
	}})
	if c != 200 {
		t.Fatalf("save quiz: %d %v", c, out)
	}
	qid := out["id"].(string)
	c, live := p.do("POST", "/classroom/api/remote/quiz/start", map[string]any{"id": qid})
	if c != 200 {
		t.Fatalf("start: %d %v", c, live)
	}
	run := live["run_id"].(string)
	join := live["join_code"].(string)
	st := r.state(0)
	q, _ := st["quiz"].(map[string]any)
	if q == nil || q["open"] != true {
		t.Fatalf("quiz not on pc: %v", st)
	}
	if strings.Contains(mustJSON(q), `"answer"`) {
		t.Fatal("the answers were sent to the PC")
	}
	answer := func(i int, qq, ch string) {
		c, out := postJSON(t, r.locals[i].URL+"/api/classroom/answer", map[string]string{"quiz": run, "question": qq, "choice": ch})
		if c != 200 {
			t.Fatalf("answer: %d %v", c, out)
		}
	}
	answer(0, "q1", "1")
	answer(0, "q2", "0")
	answer(0, "q3", "30")
	answer(1, "q1", "0")
	// A phone, through the join code.
	if c, _ := postJSON(t, r.lan.URL+"/classroom/api/join/9999x/answer", map[string]any{"name": "x", "answers": map[string]string{"q1": "1"}}); c != 404 {
		t.Fatalf("bad join code: %d", c)
	}
	jq := getJSON(t, r.lan.URL+"/classroom/api/join/"+join)
	if jq["title"] != "Quick check" || strings.Contains(mustJSON(jq["questions"]), `"answer"`) {
		t.Fatalf("join: %v", jq)
	}
	if c, out := postJSON(t, r.lan.URL+"/classroom/api/join/"+join+"/answer", map[string]any{"student": sid(3), "answers": map[string]string{"q1": "1", "q3": "29"}}); c != 200 {
		t.Fatalf("phone answer: %d %v", c, out)
	}
	_, live = p.do("GET", "/classroom/api/remote/quiz/live", nil)
	qs := live["questions"].([]any)
	q1 := qs[0].(map[string]any)
	if q1["answered"].(float64) != 3 || q1["correct"].(float64) != 2 {
		t.Fatalf("live q1: %v", q1)
	}
	c, ended := p.do("POST", "/classroom/api/remote/quiz/end", map[string]any{})
	if c != 200 || ended["respondents"].(float64) != 3 {
		t.Fatalf("end: %d %v", c, ended)
	}
	// The PC learns its score, and answers are now refused.
	q, _ = r.state(0)["quiz"].(map[string]any)
	if q == nil || q["open"] != false || q["score"].(float64) != 3 {
		t.Fatalf("pc result: %v", q)
	}
	if c, _ := postJSON(t, r.locals[0].URL+"/api/classroom/answer", map[string]string{"quiz": run, "question": "q1", "choice": "0"}); c != 409 {
		t.Fatalf("answer after end: %d", c)
	}

	// Weekly summary: totals only.
	c, sum := p.do("GET", "/classroom/api/remote/summary", nil)
	if c != 200 || sum["quizzes"].(float64) != 1 || sum["shows"].(float64) != 1 || sum["days_met"].(float64) != 1 {
		t.Fatalf("summary: %d %v", c, sum)
	}
	for _, n := range []string{"Asha", "Bilal", "Chitra", "Dev"} {
		if strings.Contains(mustJSON(sum), n) {
			t.Fatalf("summary names a student: %s", mustJSON(sum))
		}
	}

	// Removing a PC unpairs it.
	p.do("POST", "/classroom/api/remote/seats/forget", map[string]any{"id": ids[2]})
	if r.state(2)["paired"] == true {
		// It may have been offline for the push; its next report finds out.
		r.beat()
		if r.state(2)["paired"] == true {
			t.Fatal("removed PC still paired")
		}
	}
	if r.marked(2) || r.agents[2].Paired() {
		t.Fatal("removed PC still has the paired marker")
	}
	if !r.marked(0) {
		t.Fatal("PC 1 lost the paired marker")
	}
}

// marked reports whether agent i's paired marker (khoj-classroom-agent.path watches it) is there.
func (r *rig) marked(i int) bool {
	_, err := os.Stat(r.agents[i].cfg.PairedMarker)
	return err == nil
}

func TestReplayedSyncRefused(t *testing.T) {
	r := newRig(t, 1)
	code := r.display()["pairing"].(map[string]any)["code"].(string)
	r.pairAll(code)
	a := r.agents[0]
	// Take the signed reply to one report and send it to the PC again.
	a.mu.Lock()
	env, teacherAddr, _ := a.reportLocked("report", nil)
	a.mu.Unlock()
	c, back := postJSON(t, "http://"+teacherAddr+"/classroom/api/agent/report", env)
	if c != 200 {
		t.Fatalf("report: %d", c)
	}
	b, _ := json.Marshal(back)
	var sync proto.Envelope
	json.Unmarshal(b, &sync)
	if c, _ := postJSON(t, r.cmdURLs[0], sync); c != 200 {
		t.Fatalf("fresh sync: %d", c)
	}
	if c, out := postJSON(t, r.cmdURLs[0], sync); c != 409 || out["error"] != "replayed" {
		t.Fatalf("replayed sync: %d %v", c, out)
	}
	// The report itself can't be replayed either.
	if c, _ := postJSON(t, "http://"+teacherAddr+"/classroom/api/agent/report", env); c != 409 {
		t.Fatalf("replayed report: %d", c)
	}
}

func must(e proto.Envelope, err error) proto.Envelope {
	if err != nil {
		panic(err)
	}
	return e
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
