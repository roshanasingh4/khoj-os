// Package agent is khoj-classroom-agent, the small service on each lab PC.
//
// It pairs the PC with a class (found by mDNS, joined with the teacher's 6-digit code), then follows only
// commands signed with that class's key. The kiosk screens learn what to show from its loopback API
// (/api/classroom/*, proxied by khoj-web): a page the teacher pushed, the lock screen, or a quiz.
package agent

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/httpx"
	"github.com/roshanasingh4/khoj-os/classroom/internal/mdns"
	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
	"github.com/roshanasingh4/khoj-os/classroom/internal/store"
)

type Config struct {
	StateDir       string
	LocalAddr      string // "127.0.0.1:8742", the kiosk's API (khoj-web proxies /api/classroom/ here)
	LANAddr        string // ":8743", signed commands from the teacher
	Policyd        string // "http://127.0.0.1:8731", or "none" (CI)
	TeacherDisplay string // "http://127.0.0.1:8745": when this PC is also the teacher PC
	Teacher        string // a fixed teacher host:port instead of mDNS (labs without multicast)
	DeviceName     string
	WWW, Shared    string
	DevRoot        string // CI only: stand-in kiosk pages served at /
	Dev            bool   // CI only: the local API may be reached from the LAN
	NoMDNS         bool
	Heartbeat      time.Duration

	// Local is the kiosk API's listener (the socket systemd passed in); nil: listen on LocalAddr.
	Local net.Listener

	// ServeLocal serves the kiosk API on ln; nil: srv.Serve. It may shut srv down and return nil (idle with no
	// class, see cmd/khoj-classroom-agent), and then the agent stops. paired reports whether this PC is in a class.
	ServeLocal func(srv *http.Server, ln net.Listener, paired func() bool) error

	// PairedMarker is a file that exists while this PC is in a class (khoj-classroom-agent.path starts the agent
	// at boot when it is there); "": none.
	PairedMarker string
}

type Pairing struct {
	ClassID   string `json:"class_id"`
	ClassName string `json:"class_name"`
	ClassPub  []byte `json:"class_pub"`
	Teacher   string `json:"teacher"`
	LastSeq   uint64 `json:"last_seq"`
}

type State struct {
	Seed          []byte                       `json:"seed"`
	DeviceID      string                       `json:"device_id"`
	SeqFloor      uint64                       `json:"seq_floor"`
	Pair          *Pairing                     `json:"pair"`
	Desired       proto.DeviceState            `json:"desired"`
	ShowApplied   string                       `json:"show_applied"`
	Roster        []proto.Student              `json:"roster"`
	RosterVersion int                          `json:"roster_version"`
	Answers       map[string]map[string]string `json:"answers"`
}

type policyInfo struct {
	ok       bool
	school   bool
	exam     bool
	name, id string
}

type Agent struct {
	cfg  Config
	path string

	mu       sync.Mutex
	st       State
	priv     ed25519.PrivateKey
	seq      uint64
	students []string // who is signed in at this PC now; not kept across a restart
	pol      policyInfo
	lastOK   time.Time
	fails    int
	version  uint64
	subs     map[chan struct{}]bool
	kick     chan struct{}
	lastSave time.Time

	client *http.Client
}

func New(cfg Config) (*Agent, error) {
	if cfg.Heartbeat == 0 {
		cfg.Heartbeat = 4 * time.Second
	}
	a := &Agent{cfg: cfg, path: filepath.Join(cfg.StateDir, "agent.json"), subs: map[chan struct{}]bool{},
		kick: make(chan struct{}, 1), client: &http.Client{Timeout: 4 * time.Second}}
	if err := store.Load(a.path, &a.st); err != nil {
		log.Printf("state unreadable (%v); starting unpaired", err)
		os.Rename(a.path, a.path+".bad")
		a.st = State{}
	}
	if len(a.st.Seed) != ed25519.SeedSize {
		_, priv, err := ed25519.GenerateKey(nil)
		if err != nil {
			return nil, err
		}
		a.st.Seed = priv.Seed()
	}
	a.priv = ed25519.NewKeyFromSeed(a.st.Seed)
	if a.st.Answers == nil {
		a.st.Answers = map[string]map[string]string{}
	}
	a.pollPolicyd()
	if a.st.DeviceID == "" {
		a.st.DeviceID = a.pol.id
		if a.st.DeviceID == "" {
			a.st.DeviceID = "pc-" + proto.RandomHex(6)
		}
	}
	a.seq = a.st.SeqFloor
	if err := store.Save(a.path, a.st); err != nil {
		return nil, err
	}
	a.markLocked()
	return a, nil
}

// Paired reports whether this PC is in a class.
func (a *Agent) Paired() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.st.Pair != nil
}

// markLocked keeps cfg.PairedMarker in step with the pairing: the file is there exactly while this PC is in a
// class.
func (a *Agent) markLocked() {
	m := a.cfg.PairedMarker
	if m == "" {
		return
	}
	if a.st.Pair == nil {
		if err := os.Remove(m); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("paired marker: %v", err)
		}
		return
	}
	if _, err := os.Stat(m); err == nil {
		return
	}
	if err := os.WriteFile(m, nil, 0o600); err != nil {
		log.Printf("paired marker: %v", err)
	}
}

func (a *Agent) deviceName() string {
	if a.cfg.DeviceName != "" {
		return a.cfg.DeviceName
	}
	if a.pol.name != "" {
		return a.pol.name
	}
	h, _ := os.Hostname()
	return h
}

func (a *Agent) nextSeqLocked() uint64 {
	a.seq++
	if a.seq >= a.st.SeqFloor {
		a.st.SeqFloor = a.seq + 1000
		a.saveLocked()
	}
	return a.seq
}

func (a *Agent) saveLocked() {
	if err := store.Save(a.path, a.st); err != nil {
		log.Printf("save: %v", err)
	}
	a.lastSave = time.Now()
	a.markLocked()
}

func (a *Agent) notifyLocked() {
	a.version++
	for c := range a.subs {
		select {
		case c <- struct{}{}:
		default:
		}
	}
}

func (a *Agent) kickReport() {
	select {
	case a.kick <- struct{}{}:
	default:
	}
}

// ---- policyd ----

func (a *Agent) pollPolicyd() {
	if a.cfg.Policyd == "none" || a.cfg.Policyd == "" {
		a.mu.Lock()
		a.pol = policyInfo{ok: true, school: true}
		a.mu.Unlock()
		return
	}
	req, _ := http.NewRequest("GET", strings.TrimSuffix(a.cfg.Policyd, "/")+"/v1/state", nil)
	resp, err := a.client.Do(req)
	var p policyInfo
	if err == nil {
		var st struct {
			Mode       string `json:"mode"`
			DeviceID   string `json:"device_id"`
			DeviceName string `json:"device_name"`
			Policy     struct {
				ExamMode bool `json:"exam_mode"`
			} `json:"policy"`
		}
		if resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&st) == nil {
			p = policyInfo{ok: true, school: st.Mode == "school", exam: st.Policy.ExamMode, name: st.DeviceName, id: st.DeviceID}
		}
		resp.Body.Close()
	}
	a.mu.Lock()
	changed := p.exam != a.pol.exam
	a.pol = p
	if changed {
		a.notifyLocked()
	}
	a.mu.Unlock()
}

// checkPIN asks policyd whether the guardian PIN is right (it counts wrong tries for its own limit).
func (a *Agent) checkPIN(pin string) (int, string) {
	if a.cfg.Policyd == "none" {
		if a.cfg.Dev {
			return 204, ""
		}
		return 503, "policyd_unavailable"
	}
	b, _ := json.Marshal(map[string]string{"guardian_pin": pin})
	resp, err := a.client.Post(strings.TrimSuffix(a.cfg.Policyd, "/")+"/v1/pin/check", "application/json", bytes.NewReader(b))
	if err != nil {
		return 503, "policyd_unavailable"
	}
	defer resp.Body.Close()
	var e struct{ Error string }
	json.NewDecoder(resp.Body).Decode(&e)
	return resp.StatusCode, e.Error
}

// ---- running ----

// Run serves the kiosk API and the LAN commands until ctx ends, a server fails, or ServeLocal returns (idle).
func (a *Agent) Run(ctx context.Context) error {
	ln := a.cfg.Local
	if ln == nil {
		var err error
		if ln, err = net.Listen("tcp", a.cfg.LocalAddr); err != nil {
			return err
		}
	}
	serveLocal := a.cfg.ServeLocal
	if serveLocal == nil {
		serveLocal = func(srv *http.Server, ln net.Listener, _ func() bool) error { return srv.Serve(ln) }
	}
	local := &http.Server{Handler: a.LocalHandler(), ReadHeaderTimeout: 10 * time.Second}
	lan := &http.Server{Addr: a.cfg.LANAddr, Handler: a.LANHandler(), ReadHeaderTimeout: 10 * time.Second}
	a.mu.Lock()
	log.Printf("khoj-classroom-agent: device %s (%s), kiosk API %s, commands on %s", a.st.DeviceID, a.deviceName(), ln.Addr(), a.cfg.LANAddr)
	a.mu.Unlock()
	errc := make(chan error, 2)
	go func() { errc <- serveLocal(local, ln, a.Paired) }()
	go func() { errc <- lan.ListenAndServe() }()
	go a.loop(ctx)
	var err error
	select {
	case <-ctx.Done():
	case err = <-errc:
	}
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	local.Shutdown(sctx)
	lan.Shutdown(sctx)
	a.mu.Lock()
	a.saveLocked()
	a.mu.Unlock()
	return err
}

func (a *Agent) loop(ctx context.Context) {
	t := time.NewTicker(a.cfg.Heartbeat)
	defer t.Stop()
	pol := time.NewTicker(30 * time.Second)
	defer pol.Stop()
	for {
		a.report(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-a.kick:
		case <-pol.C:
			a.pollPolicyd()
		}
	}
}

func (a *Agent) lanPort() int {
	_, p, _ := net.SplitHostPort(a.cfg.LANAddr)
	n, _ := strconv.Atoi(p)
	if n == 0 {
		n = 8743
	}
	return n
}

// findTeacher looks the class up by mDNS.
func (a *Agent) findTeacher(ctx context.Context, classID string) string {
	if a.cfg.Teacher != "" {
		return a.cfg.Teacher
	}
	if a.cfg.NoMDNS {
		return ""
	}
	found, err := mdns.Browse(ctx, 1500*time.Millisecond)
	if err != nil {
		return ""
	}
	for _, in := range found {
		if in.TXT["id"] == classID {
			return net.JoinHostPort(in.IP.String(), strconv.Itoa(in.Port))
		}
	}
	return ""
}

func (a *Agent) post(ctx context.Context, url string, v any, out any) (int, error) {
	b, _ := json.Marshal(v)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if out != nil {
		json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(out)
	}
	return resp.StatusCode, nil
}

func (a *Agent) reportLocked(typ string, ans *proto.Answer) (proto.Envelope, string, bool) {
	p := a.st.Pair
	if p == nil {
		return proto.Envelope{}, "", false
	}
	r := proto.Report{Type: typ, Class: p.ClassID, Device: a.st.DeviceID, Seq: a.nextSeqLocked(), Name: a.deviceName(),
		Port: a.lanPort(), Students: append([]string{}, a.students...), Locked: a.st.Desired.Lock != nil,
		ShowApplied: a.st.ShowApplied, Exam: a.pol.exam, RosterVersion: a.st.RosterVersion, Answer: ans}
	env, err := proto.SignReport(a.priv, r)
	return env, p.Teacher, err == nil
}

// report sends a heartbeat and applies the signed state the teacher sends back.
func (a *Agent) report(ctx context.Context) {
	a.mu.Lock()
	if a.st.Pair == nil {
		a.mu.Unlock()
		return
	}
	classID := a.st.Pair.ClassID
	teacher := a.st.Pair.Teacher
	if a.fails >= 2 || teacher == "" {
		a.mu.Unlock()
		if t := a.findTeacher(ctx, classID); t != "" {
			teacher = t
		}
		a.mu.Lock()
		if a.st.Pair == nil {
			a.mu.Unlock()
			return
		}
		a.st.Pair.Teacher = teacher
	}
	env, _, ok := a.reportLocked("report", nil)
	a.mu.Unlock()
	if !ok || teacher == "" {
		return
	}
	var back proto.Envelope
	code, err := a.post(ctx, "http://"+teacher+"/classroom/api/agent/report", env, &back)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil || code != 200 {
		a.fails++
		if code == 404 && a.st.Pair != nil {
			// The teacher no longer knows this PC (it was removed from the class).
			log.Printf("teacher says this PC is not paired; leaving the class")
			a.st.Pair = nil
			a.st.Desired = proto.DeviceState{}
			a.saveLocked()
			a.notifyLocked()
		}
		return
	}
	was := a.fails
	a.fails = 0
	a.lastOK = time.Now()
	if _, msg := a.acceptLocked(back); msg != "" {
		log.Printf("teacher reply refused: %s", msg)
	}
	if was > 0 {
		a.notifyLocked()
	}
}

// acceptLocked checks a signed sync and applies it. It returns an HTTP status and error code when refused.
func (a *Agent) acceptLocked(env proto.Envelope) (int, string) {
	p := a.st.Pair
	if p == nil {
		return 409, "not_paired"
	}
	sy, err := proto.OpenSync(p.ClassPub, env)
	if err != nil {
		if errors.Is(err, proto.ErrBadEnvelope) {
			return 400, "bad_envelope"
		}
		return 401, "bad_signature"
	}
	if sy.Class != p.ClassID {
		return 403, "wrong_class"
	}
	if sy.To != a.st.DeviceID {
		return 403, "wrong_device"
	}
	if sy.Seq <= p.LastSeq {
		return 409, "replayed"
	}
	p.LastSeq = sy.Seq
	switch sy.Type {
	case "unpair":
		a.st.Pair = nil
		a.st.Desired = proto.DeviceState{}
		a.students = nil
		a.saveLocked()
		a.notifyLocked()
		return 200, ""
	case "sync":
	default:
		return 400, "bad_type"
	}
	before, _ := json.Marshal([]any{a.st.Desired, p.ClassName, a.st.RosterVersion})
	p.ClassName = sy.ClassName
	a.st.Desired = sy.State
	if sy.Roster != nil {
		a.st.Roster = sy.Roster
		a.st.RosterVersion = sy.RosterVersion
		keep := a.students[:0]
		for _, id := range a.students {
			if a.rosterName(id) != "" {
				keep = append(keep, id)
			}
		}
		a.students = keep
	}
	if q := a.st.Desired.Quiz; q != nil {
		for id := range a.st.Answers {
			if id != q.ID {
				delete(a.st.Answers, id)
			}
		}
	}
	after, _ := json.Marshal([]any{a.st.Desired, p.ClassName, a.st.RosterVersion})
	if !bytes.Equal(before, after) {
		a.saveLocked()
		a.notifyLocked()
	} else if time.Since(a.lastSave) > time.Minute {
		a.saveLocked() // keeps last_seq fresh on disk without a write every heartbeat
	}
	return 200, ""
}

func (a *Agent) rosterName(id string) string {
	for _, s := range a.st.Roster {
		if s.ID == id {
			return s.Name
		}
	}
	return ""
}

// ---- pairing ----

var errCodes = map[string]bool{"pairing_closed": true, "code_wrong": true, "pairing_expired": true}

func (a *Agent) pair(ctx context.Context, teacher, wantClass, code string) (int, string) {
	a.mu.Lock()
	hello := proto.PairHello{DeviceID: a.st.DeviceID, DeviceName: a.deviceName(),
		AgentPub: base64.StdEncoding.EncodeToString(a.priv.Public().(ed25519.PublicKey)), AgentNonce: proto.RandomHex(16)}
	a.mu.Unlock()
	base := "http://" + teacher
	var chal proto.PairChallenge
	var e struct{ Error string }
	code0, err := a.post(ctx, base+"/classroom/api/pair/hello", hello, &chal)
	if err != nil {
		return 502, "teacher_unreachable"
	}
	if code0 != 200 {
		if code0 == 409 {
			return 409, "pairing_closed"
		}
		return 502, "teacher_refused"
	}
	pub, err := base64.StdEncoding.DecodeString(chal.ClassPub)
	if err != nil || len(pub) != ed25519.PublicKeySize || proto.ClassID(pub) != chal.ClassID || (wantClass != "" && wantClass != chal.ClassID) {
		return 502, "teacher_refused"
	}
	k := proto.PairKey(code, chal.Salt, chal.ClassID)
	tr := proto.PairTranscript(hello, chal)
	conf := proto.PairConfirm{DeviceID: hello.DeviceID, AgentPub: hello.AgentPub, AgentNonce: hello.AgentNonce,
		TeacherNonce: chal.TeacherNonce, Proof: base64.StdEncoding.EncodeToString(proto.PairProof(k, "agent", tr))}
	b, _ := json.Marshal(conf)
	req, _ := http.NewRequestWithContext(ctx, "POST", base+"/classroom/api/pair/confirm", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.client.Do(req)
	if err != nil {
		return 502, "teacher_unreachable"
	}
	defer resp.Body.Close()
	var done proto.PairDone
	raw, _ := httpxRead(resp)
	if resp.StatusCode != 200 {
		json.Unmarshal(raw, &e)
		if errCodes[e.Error] {
			return 403, e.Error
		}
		return 502, "teacher_refused"
	}
	if json.Unmarshal(raw, &done) != nil {
		return 502, "teacher_refused"
	}
	proof, _ := base64.StdEncoding.DecodeString(done.Proof)
	if !hmac.Equal(proof, proto.PairProof(k, "teacher", tr)) {
		// Whoever answered does not know the code: do not trust it.
		return 502, "teacher_proof"
	}
	a.mu.Lock()
	a.st.Pair = &Pairing{ClassID: chal.ClassID, ClassName: chal.ClassName, ClassPub: pub, Teacher: teacher}
	a.st.Desired = proto.DeviceState{}
	a.st.Roster = done.Roster
	a.st.RosterVersion = done.RosterVersion
	a.students = nil
	a.fails = 0
	a.saveLocked()
	a.notifyLocked()
	a.mu.Unlock()
	a.kickReport()
	return 200, ""
}

func httpxRead(resp *http.Response) ([]byte, error) {
	var b bytes.Buffer
	_, err := b.ReadFrom(http.MaxBytesReader(nil, resp.Body, 1<<20))
	return b.Bytes(), err
}

// ---- the kiosk's API (loopback) ----

func (a *Agent) allowedLocal(r *http.Request) (int, string) {
	if a.cfg.Dev {
		return 0, ""
	}
	if !httpx.IsLoopbackHost(r.Host) {
		return 421, "forbidden_host"
	}
	if o := r.Header.Get("Origin"); o != "" && o != "http://127.0.0.1:8730" && o != "http://localhost:8730" {
		return 403, "forbidden_origin"
	}
	return 0, ""
}

func (a *Agent) LocalHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/classroom/state", a.hState)
	m.HandleFunc("GET /api/classroom/events", a.hEvents)
	m.HandleFunc("GET /api/classroom/discover", a.hDiscover)
	m.HandleFunc("POST /api/classroom/pair", a.hPair)
	m.HandleFunc("POST /api/classroom/unpair", a.hUnpair)
	m.HandleFunc("POST /api/classroom/signin", a.hSignin)
	m.HandleFunc("POST /api/classroom/show/applied", a.hShowApplied)
	m.HandleFunc("POST /api/classroom/answer", a.hAnswer)
	if u, err := url.Parse(a.cfg.TeacherDisplay); err == nil && a.cfg.TeacherDisplay != "" {
		rp := httputil.NewSingleHostReverseProxy(u)
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) { httpx.Error(w, 404, "no_teacher_here") }
		m.Handle("/api/classroom/teacher/", rp)
	}
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { httpx.Error(w, 404, "not_found") })
	if a.cfg.WWW != "" {
		m.Handle("GET /classroom/", httpx.Static("/classroom/", a.cfg.WWW))
	}
	if a.cfg.Shared != "" {
		m.Handle("GET /shared/", httpx.Static("/shared/", a.cfg.Shared))
	}
	if a.cfg.DevRoot != "" {
		m.Handle("/", httpx.Static("/", a.cfg.DevRoot))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code, msg := a.allowedLocal(r); code != 0 {
			httpx.Error(w, code, msg)
			return
		}
		if r.Method == http.MethodPost && !httpx.IsJSON(r) {
			httpx.Error(w, 415, "unsupported_media_type")
			return
		}
		m.ServeHTTP(w, r)
	})
}

type kioskState struct {
	Installed   bool              `json:"installed"`
	Version     uint64            `json:"version"`
	Paired      bool              `json:"paired"`
	ClassName   string            `json:"class_name"`
	ClassID     string            `json:"class_id"`
	DeviceID    string            `json:"device_id"`
	DeviceName  string            `json:"device_name"`
	Connected   bool              `json:"connected"`
	School      bool              `json:"school"`
	Exam        bool              `json:"exam"`
	Lock        *proto.Lock       `json:"lock"`
	Show        *proto.Show       `json:"show"`
	ShowApplied string            `json:"show_applied"`
	Quiz        *proto.QuizRun    `json:"quiz"`
	MyAnswers   map[string]string `json:"my_answers"`
	Students    []proto.Student   `json:"students"`
	Roster      []proto.Student   `json:"roster"`
}

func (a *Agent) viewLocked() kioskState {
	v := kioskState{Installed: true, Version: a.version, DeviceID: a.st.DeviceID, DeviceName: a.deviceName(),
		School: a.pol.school, Exam: a.pol.exam, Students: []proto.Student{}, Roster: []proto.Student{}, MyAnswers: map[string]string{}}
	if p := a.st.Pair; p != nil {
		v.Paired = true
		v.ClassName, v.ClassID = p.ClassName, p.ClassID
		v.Connected = time.Since(a.lastOK) < 15*time.Second
		v.Lock = a.st.Desired.Lock
		if !a.pol.exam {
			// Exam mode keeps the exam on screen: no pushed pages or quizzes, only the lock.
			v.Show = a.st.Desired.Show
			v.Quiz = a.st.Desired.Quiz
		}
		v.ShowApplied = a.st.ShowApplied
		if v.Quiz != nil && a.st.Answers[v.Quiz.ID] != nil {
			v.MyAnswers = a.st.Answers[v.Quiz.ID]
		}
		for _, id := range a.students {
			v.Students = append(v.Students, proto.Student{ID: id, Name: a.rosterName(id)})
		}
		if a.st.Roster != nil {
			v.Roster = a.st.Roster
		}
	}
	return v
}

func (a *Agent) hState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	v := a.viewLocked()
	a.mu.Unlock()
	httpx.JSON(w, 200, v)
}

// GET /api/classroom/events: server-sent events, one "state" event on connect and on every change.
func (a *Agent) hEvents(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		httpx.Error(w, 500, "failed")
		return
	}
	c := make(chan struct{}, 1)
	a.mu.Lock()
	a.subs[c] = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.subs, c)
		a.mu.Unlock()
	}()
	httpx.Secure(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func() bool {
		a.mu.Lock()
		b, _ := json.Marshal(a.viewLocked())
		a.mu.Unlock()
		_, err := fmt.Fprintf(w, "event: state\ndata: %s\n\n", b)
		fl.Flush()
		return err == nil
	}
	if !send() {
		return
	}
	ka := time.NewTicker(20 * time.Second)
	defer ka.Stop()
	conn := time.NewTicker(10 * time.Second) // also refreshes "connected"
	defer conn.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-c:
			if !send() {
				return
			}
		case <-conn.C:
			if !send() {
				return
			}
		case <-ka.C:
			if _, err := fmt.Fprint(w, ": keep-alive\n\n"); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

type found struct {
	ClassID   string `json:"class_id"`
	ClassName string `json:"class_name"`
	Host      string `json:"host"`
	Address   string `json:"address"`
}

func (a *Agent) hDiscover(w http.ResponseWriter, r *http.Request) {
	out := []found{}
	if a.cfg.Teacher != "" {
		out = append(out, found{Address: a.cfg.Teacher, ClassName: "", Host: a.cfg.Teacher})
	} else if !a.cfg.NoMDNS {
		ins, _ := mdns.Browse(r.Context(), 1500*time.Millisecond)
		seen := map[string]bool{}
		for _, in := range ins {
			if seen[in.TXT["id"]] || in.TXT["id"] == "" {
				continue
			}
			seen[in.TXT["id"]] = true
			out = append(out, found{ClassID: in.TXT["id"], ClassName: in.TXT["name"], Host: in.Host,
				Address: net.JoinHostPort(in.IP.String(), strconv.Itoa(in.Port))})
		}
	}
	httpx.JSON(w, 200, map[string]any{"classes": out})
}

func validCode(c string) bool {
	if len(c) != 6 {
		return false
	}
	for _, r := range c {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// POST /api/classroom/pair {code, class_id?}
func (a *Agent) hPair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code    string `json:"code"`
		ClassID string `json:"class_id"`
	}
	if httpx.Decode(r, 4<<10, &req) != nil || !validCode(strings.TrimSpace(req.Code)) {
		httpx.Error(w, 400, "bad_code")
		return
	}
	a.mu.Lock()
	school, polOK := a.pol.school, a.pol.ok
	a.mu.Unlock()
	if !polOK {
		httpx.Error(w, 503, "policyd_unavailable")
		return
	}
	if !school {
		httpx.Error(w, 409, "not_school")
		return
	}
	teacher := a.cfg.Teacher
	if teacher == "" {
		if a.cfg.NoMDNS {
			httpx.Error(w, 404, "no_class_found")
			return
		}
		ins, _ := mdns.Browse(r.Context(), 1500*time.Millisecond)
		var cands []mdns.Instance
		seen := map[string]bool{}
		for _, in := range ins {
			id := in.TXT["id"]
			if id == "" || seen[id] || (req.ClassID != "" && id != req.ClassID) {
				continue
			}
			seen[id] = true
			cands = append(cands, in)
		}
		if len(cands) == 0 {
			httpx.Error(w, 404, "no_class_found")
			return
		}
		if len(cands) > 1 {
			httpx.Error(w, 409, "several_classes")
			return
		}
		teacher = net.JoinHostPort(cands[0].IP.String(), strconv.Itoa(cands[0].Port))
	}
	if code, msg := a.pair(r.Context(), teacher, req.ClassID, strings.TrimSpace(req.Code)); code != 200 {
		httpx.Error(w, code, msg)
		return
	}
	a.mu.Lock()
	v := a.viewLocked()
	a.mu.Unlock()
	httpx.JSON(w, 200, v)
}

// POST /api/classroom/unpair {guardian_pin}: leaving a class needs the guardian PIN, so a student can't
// leave the class to get out of a locked screen.
func (a *Agent) hUnpair(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN string `json:"guardian_pin"`
	}
	if httpx.Decode(r, 1<<10, &req) != nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	if code, msg := a.checkPIN(req.PIN); code != 204 {
		if msg == "" {
			msg = "pin_wrong"
		}
		httpx.Error(w, code, msg)
		return
	}
	a.mu.Lock()
	a.st.Pair = nil
	a.st.Desired = proto.DeviceState{}
	a.students = nil
	a.saveLocked()
	a.notifyLocked()
	v := a.viewLocked()
	a.mu.Unlock()
	httpx.JSON(w, 200, v)
}

// POST /api/classroom/signin {students: [ids]}: who is sitting at this PC (one to six names from the register).
func (a *Agent) hSignin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Students []string `json:"students"`
	}
	if httpx.Decode(r, 4<<10, &req) != nil || len(req.Students) > 6 {
		httpx.Error(w, 400, "bad_request")
		return
	}
	a.mu.Lock()
	if a.st.Pair == nil {
		a.mu.Unlock()
		httpx.Error(w, 409, "not_paired")
		return
	}
	var ids []string
	for _, id := range req.Students {
		if a.rosterName(id) != "" && !containsStr(ids, id) {
			ids = append(ids, id)
		}
	}
	a.students = ids
	a.notifyLocked()
	v := a.viewLocked()
	a.mu.Unlock()
	a.kickReport()
	httpx.JSON(w, 200, v)
}

func containsStr(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func (a *Agent) hShowApplied(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if httpx.Decode(r, 1<<10, &req) != nil {
		httpx.Error(w, 400, "bad_request")
		return
	}
	a.mu.Lock()
	if a.st.Desired.Show != nil && a.st.Desired.Show.ID == req.ID && a.st.ShowApplied != req.ID {
		a.st.ShowApplied = req.ID
		a.saveLocked()
		a.notifyLocked()
	}
	a.mu.Unlock()
	a.kickReport()
	httpx.JSON(w, 200, map[string]any{"ok": true})
}

// POST /api/classroom/answer {quiz, question, choice}: sent to the teacher at once, signed by this PC.
func (a *Agent) hAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Quiz     string `json:"quiz"`
		Question string `json:"question"`
		Choice   string `json:"choice"`
	}
	if httpx.Decode(r, 4<<10, &req) != nil || len(req.Choice) > 40 || req.Choice == "" {
		httpx.Error(w, 400, "bad_request")
		return
	}
	a.mu.Lock()
	q := a.st.Desired.Quiz
	if a.st.Pair == nil || q == nil || !q.Open || q.ID != req.Quiz || a.pol.exam {
		a.mu.Unlock()
		httpx.Error(w, 409, "quiz_closed")
		return
	}
	env, teacher, ok := a.reportLocked("answer", &proto.Answer{Quiz: req.Quiz, Question: req.Question, Choice: req.Choice,
		Students: append([]string{}, a.students...)})
	a.mu.Unlock()
	if !ok || teacher == "" {
		httpx.Error(w, 502, "teacher_unreachable")
		return
	}
	var e struct{ Error string }
	code, err := a.post(r.Context(), "http://"+teacher+"/classroom/api/agent/answer", env, &e)
	if err != nil {
		httpx.Error(w, 502, "teacher_unreachable")
		return
	}
	if code != 200 {
		if e.Error == "" {
			e.Error = "teacher_refused"
		}
		httpx.Error(w, 409, e.Error)
		return
	}
	a.mu.Lock()
	if a.st.Answers[req.Quiz] == nil {
		a.st.Answers[req.Quiz] = map[string]string{}
	}
	a.st.Answers[req.Quiz][req.Question] = req.Choice
	a.saveLocked()
	a.notifyLocked()
	v := a.viewLocked()
	a.mu.Unlock()
	httpx.JSON(w, 200, v)
}

// ---- the LAN side: signed commands only ----

func (a *Agent) LANHandler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /v1/command", func(w http.ResponseWriter, r *http.Request) {
		var env proto.Envelope
		if httpx.Decode(r, 256<<10, &env) != nil {
			httpx.Error(w, 400, "bad_request")
			return
		}
		a.mu.Lock()
		code, msg := a.acceptLocked(env)
		a.mu.Unlock()
		if code != 200 {
			log.Printf("command refused from %s: %s", httpx.RemoteIP(r), msg)
			httpx.Error(w, code, msg)
			return
		}
		a.kickReport()
		httpx.JSON(w, 200, map[string]any{"ok": true})
	})
	m.HandleFunc("GET /v1/hello", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		defer a.mu.Unlock()
		cls := ""
		if a.st.Pair != nil {
			cls = a.st.Pair.ClassID
		}
		httpx.JSON(w, 200, map[string]any{"device_id": a.st.DeviceID, "name": a.deviceName(), "class_id": cls})
	})
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { httpx.Error(w, 404, "not_found") })
	return m
}
