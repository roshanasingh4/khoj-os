package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/profiles/internal/policyd"
	"github.com/roshanasingh4/khoj-os/profiles/internal/sched"
	"github.com/roshanasingh4/khoj-os/profiles/internal/store"
	"github.com/roshanasingh4/khoj-os/profiles/internal/system"
)

const guardianPIN = "2468"

type fakePolicyd struct {
	mu    sync.Mutex
	state policyd.State
	fails int
}

func (f *fakePolicyd) State(context.Context) (*policyd.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := f.state
	return &s, nil
}

func (f *fakePolicyd) CheckPIN(_ context.Context, pin string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pin == guardianPIN {
		return nil
	}
	f.fails++
	left := max(5-f.fails, 0)
	return &policyd.Error{Status: 403, Code: "pin_wrong", AttemptsLeft: &left}
}

type env struct {
	t   *testing.T
	d   *Daemon
	sys *system.Dry
	pd  *fakePolicyd
	now time.Time
	h   http.Handler
}

var ist = time.FixedZone("IST", 5*3600+1800)

func newEnv(t *testing.T) *env {
	e := &env{t: t, now: time.Date(2026, 12, 21, 17, 0, 0, 0, ist)} // a Monday
	e.pd = &fakePolicyd{state: policyd.State{Onboarded: true, NowAllowed: true, Language: "en",
		Policy: policyd.Policy{AllowedApps: []string{"khoj-browser", "khoj-books", "khoj-tutor", "khoj-coding", "khoj-wiki"}}}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.sys = system.NewDry(log)
	dir := t.TempDir()
	e.d = New(Config{StatePath: filepath.Join(dir, "state.json"), RunDir: dir, Policyd: e.pd, System: e.sys,
		Location: ist, Now: func() time.Time { return e.now }, Log: log, TickEvery: 15 * time.Second})
	e.d.Start(context.Background())
	e.h = e.d.Handler(false)
	return e
}

func (e *env) call(method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.h.ServeHTTP(w, req)
	out := map[string]any{}
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

// advance moves the clock in 15-second ticks.
func (e *env) advance(d time.Duration) {
	for end := e.now.Add(d); e.now.Before(end); {
		e.now = e.now.Add(15 * time.Second)
		e.d.Tick(context.Background())
	}
}

func (e *env) waitSession(profile string) {
	e.t.Helper()
	for i := 0; i < 100; i++ {
		if e.sys.Session().Profile == profile {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	e.t.Fatalf("session is %+v, want profile %q", e.sys.Session(), profile)
}

func (e *env) add(p map[string]any) string {
	e.t.Helper()
	code, out := e.call("POST", "/v1/profiles", map[string]any{"guardian_pin": guardianPIN, "profile": p})
	if code != 201 {
		e.t.Fatalf("add %v: %d %v", p, code, out)
	}
	return out["id"].(string)
}

func TestPickerAtBootSeedsStudent(t *testing.T) {
	e := newEnv(t)
	if s := e.sys.Session(); s.User != "khoj-greeter" || s.Profile != "" {
		t.Fatalf("boot session %+v", s)
	}
	_, out := e.call("GET", "/v1/profiles", nil)
	ps := out["profiles"].([]any)
	if len(ps) != 2 || ps[0].(map[string]any)["id"] != store.LegacyID || ps[1].(map[string]any)["kind"] != "parent" {
		t.Fatalf("seeded profiles %v", ps)
	}
}

func TestNotOnboardedLeavesSession(t *testing.T) {
	e := &env{t: t}
	e.pd = &fakePolicyd{state: policyd.State{Onboarded: false, NowAllowed: true}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	e.sys = system.NewDry(log)
	d := New(Config{StatePath: filepath.Join(t.TempDir(), "s.json"), Policyd: e.pd, System: e.sys, Log: log})
	d.Start(context.Background())
	if len(e.sys.Starts) != 0 {
		t.Fatalf("session changed before onboarding: %+v", e.sys.Starts)
	}
}

func TestCreateSwitchAndLimit(t *testing.T) {
	e := newEnv(t)
	asha := e.add(map[string]any{"name": "Asha", "avatar": "lotus", "pin": "4821", "daily_limit_minutes": 30})
	ravi := e.add(map[string]any{"name": "Ravi", "daily_limit_minutes": 60})
	if _, ok := e.sys.UserUID("kp-" + asha); !ok {
		t.Fatal("Linux user not created")
	}

	// Wrong PIN, then the right one.
	code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": asha, "pin": "1111"})
	if code != 403 || out["error"] != "pin_wrong" || out["attempts_left"] != float64(4) {
		t.Fatalf("wrong pin: %d %v", code, out)
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": asha}); code != 401 {
		t.Fatalf("no pin: %d", code)
	}
	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": asha, "pin": "4821"}); code != 202 {
		t.Fatalf("start: %d %v", code, out)
	}
	e.waitSession(asha)
	if s := e.sys.Session(); s.User != "kp-"+asha || s.URL != "http://127.0.0.1:8730/" {
		t.Fatalf("session %+v", s)
	}

	// 30 minutes later Asha's time is over and the picker is back.
	e.advance(29 * time.Minute)
	if e.d.active != asha {
		t.Fatal("ended too early")
	}
	e.advance(2 * time.Minute)
	if e.d.active != "" || e.sys.Session().Profile != "" {
		t.Fatalf("not ended: active %q session %+v", e.d.active, e.sys.Session())
	}
	_, out = e.call("GET", "/v1/profiles", nil)
	if n := out["notice"].(map[string]any); n["reason"] != "daily_limit" || n["profile"] != asha {
		t.Fatalf("notice %v", n)
	}
	code, out = e.call("POST", "/v1/session/start", map[string]any{"profile": asha, "pin": "4821"})
	if code != 403 || out["reason"] != "daily_limit" {
		t.Fatalf("restart after limit: %d %v", code, out)
	}

	// Ravi's time is his own: Asha's minutes do not count.
	code, out = e.call("POST", "/v1/session/start", map[string]any{"profile": ravi})
	if code != 202 {
		t.Fatalf("ravi: %d %v", code, out)
	}
	e.waitSession(ravi)
	e.advance(10 * time.Minute)
	v := e.view(ravi)
	if v["time_left_minutes"] != float64(50) {
		t.Fatalf("ravi left %v", v["time_left_minutes"])
	}

	// The guardian adds 15 minutes for Asha.
	code, out = e.call("POST", "/v1/profiles/"+asha+"/extend", map[string]any{"guardian_pin": guardianPIN, "minutes": 15})
	if code != 200 || out["time_left_minutes"] != float64(15) {
		t.Fatalf("extend: %d %v", code, out)
	}
	// Quick switch: Ravi ends his session, Asha starts hers.
	if code, _ := e.call("POST", "/v1/session/end", map[string]any{}); code != 202 {
		t.Fatal("end")
	}
	e.waitSession("")
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": asha, "pin": "4821"}); code != 202 {
		t.Fatal("asha again")
	}
	e.waitSession(asha)

	_, usage := e.call("GET", "/v1/usage", nil)
	if len(usage["profiles"].([]any)) != 4 { // student, parent, Asha, Ravi
		t.Fatalf("usage %v", usage)
	}
}

// khoj-policyd counts the active child's own time with the profile's rules (effective_policy): its daily_limit ends
// the session as our own count would, even a tick before ours. Its other blocks (a guardian's lock) stay its own
// screen, in the child's session.
func TestPolicydProfileBlock(t *testing.T) {
	e := newEnv(t)
	asha := e.add(map[string]any{"name": "Asha", "daily_limit_minutes": 30})
	ravi := e.add(map[string]any{"name": "Ravi"})
	setBlock := func(reason string) {
		e.pd.mu.Lock()
		defer e.pd.mu.Unlock()
		e.pd.state.NowAllowed = reason == ""
		e.pd.state.BlockedReason = nil
		if reason != "" {
			e.pd.state.BlockedReason = &reason
		}
	}

	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": ravi}); code != 202 {
		t.Fatalf("ravi: %d %v", code, out)
	}
	e.waitSession(ravi)
	setBlock("locked")
	e.advance(time.Minute)
	if e.d.active != ravi {
		t.Fatalf("a guardian's lock ended the session: active %q", e.d.active)
	}
	setBlock("")
	e.advance(15 * time.Second) // the next tick reads policyd's state again
	if code, _ := e.call("POST", "/v1/session/end", map[string]any{}); code != 202 {
		t.Fatal("end")
	}
	e.waitSession("")

	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": asha}); code != 202 {
		t.Fatalf("asha: %d %v", code, out)
	}
	e.waitSession(asha)
	e.advance(time.Minute)
	setBlock("daily_limit")
	e.advance(15 * time.Second)
	if e.d.active != "" {
		t.Fatalf("policyd's daily_limit did not end the session: active %q", e.d.active)
	}
	e.waitSession("")
	_, out := e.call("GET", "/v1/profiles", nil)
	if n := out["notice"].(map[string]any); n["reason"] != "daily_limit" || n["profile"] != asha {
		t.Fatalf("notice %v", n)
	}
	// Policyd's count reached the limit first: the day's time is used up here too.
	if v := e.view(asha); v["used_minutes_today"] != float64(30) || v["time_left_minutes"] != float64(0) {
		t.Fatalf("after policyd's limit: used %v, left %v", v["used_minutes_today"], v["time_left_minutes"])
	}
	// The picker started under policyd's block (its time-over page may show): once policyd lifts it, the picker
	// starts again, once.
	starts := e.starts()
	e.advance(15 * time.Second)
	if e.starts() != starts {
		t.Fatal("picker restarted while policyd still blocks")
	}
	setBlock("")
	e.advance(30 * time.Second)
	if got := e.starts(); got != starts+1 {
		t.Fatalf("picker starts after the block was lifted: %d, want %d", got-starts, 1)
	}
	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": asha}); code != 403 || out["reason"] != "daily_limit" {
		t.Fatalf("restart after policyd's limit: %d %v", code, out)
	}
}

// starts is how many times a session was started.
func (e *env) starts() int {
	time.Sleep(20 * time.Millisecond) // the session end API starts the picker a moment later
	return len(e.sys.StartsCopy())
}

func (e *env) view(id string) map[string]any {
	_, out := e.call("GET", "/v1/profiles", nil)
	for _, p := range out["profiles"].([]any) {
		if m := p.(map[string]any); m["id"] == id {
			return m
		}
	}
	e.t.Fatalf("no profile %s", id)
	return nil
}

func TestPinBackoff(t *testing.T) {
	e := newEnv(t)
	id := e.add(map[string]any{"name": "Asha", "pin": "4821"})
	for i := 0; i < 4; i++ {
		e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": "0000"})
	}
	code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": "0000"})
	if code != 429 {
		t.Fatalf("fifth wrong: %d %v", code, out)
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": "4821"}); code != 429 {
		t.Fatal("right PIN must wait too")
	}
	e.now = e.now.Add(31 * time.Second)
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": "4821"}); code != 202 {
		t.Fatal("after the wait")
	}
}

func TestRunHoursPerProfile(t *testing.T) {
	e := newEnv(t)
	id := e.add(map[string]any{"name": "Asha", "run_hours": []sched.Range{{Days: sched.DayKeys, Start: "16:00", End: "17:30"}}})
	other := e.add(map[string]any{"name": "Ravi"})
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": id}); code != 202 {
		t.Fatal("start")
	}
	e.waitSession(id)
	e.advance(31 * time.Minute)
	if e.d.active != "" {
		t.Fatal("run hours not enforced")
	}
	if v := e.view(id); v["blocked_reason"] != "run_hours" {
		t.Fatalf("reason %v", v["blocked_reason"])
	}
	if v := e.view(other); v["now_allowed"] != true {
		t.Fatal("other profile must still be allowed")
	}
}

func TestParentCorner(t *testing.T) {
	e := newEnv(t)
	e.pd.state.Policy.DailyLimitMinutes = ptr(30)
	e.d.Tick(context.Background())
	id := e.add(map[string]any{"name": "Maa", "kind": "parent", "daily_limit_minutes": 10})
	if v := e.view(store.ParentID); v["kind"] != "parent" {
		t.Fatal("seeded Parent corner")
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": id}); code != 401 {
		t.Fatal("parent needs a PIN")
	}
	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": "9999"}); code != 403 || out["error"] != "pin_wrong" {
		t.Fatalf("wrong guardian pin: %d %v", code, out)
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": id, "pin": guardianPIN}); code != 202 {
		t.Fatal("parent start")
	}
	e.waitSession(id)
	if s := e.sys.Session(); s.URL != "http://127.0.0.1:8740/parent/" {
		t.Fatalf("parent url %v", s.URL)
	}
	e.advance(45 * time.Minute)
	if e.d.active != id {
		t.Fatal("parent time must not be limited")
	}
	// Parent time is not counted against the children.
	if v := e.view(store.LegacyID); v["used_minutes_today"] != float64(0) || v["time_left_minutes"] != float64(30) {
		t.Fatalf("student view %v", v)
	}
	_, act := e.call("GET", "/v1/active", nil)
	pol := act["effective_policy"].(map[string]any)
	if pol["daily_limit_minutes"] != nil || pol["safe_search"] != true || pol["exam_mode"] != false {
		t.Fatalf("parent policy %v", pol)
	}
}

func TestGuardianPinRequired(t *testing.T) {
	e := newEnv(t)
	if code, _ := e.call("POST", "/v1/profiles", map[string]any{"profile": map[string]any{"name": "X"}}); code != 401 {
		t.Fatal("no pin")
	}
	if code, _ := e.call("POST", "/v1/profiles", map[string]any{"guardian_pin": "1357", "profile": map[string]any{"name": "X"}}); code != 403 {
		t.Fatal("wrong pin")
	}
	if code, out := e.call("POST", "/v1/profiles", map[string]any{"guardian_pin": guardianPIN, "profile": map[string]any{"name": "<b>"}}); code != 400 || out["field"] != "name" {
		t.Fatalf("bad name: %d %v", code, out)
	}
	admin := e.d.Handler(true)
	req := httptest.NewRequest("POST", "/v1/profiles", bytes.NewReader([]byte(`{"profile":{"name":"Admin made"}}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	admin.ServeHTTP(w, req)
	if w.Code != 201 {
		t.Fatalf("admin socket: %d %s", w.Code, w.Body)
	}
}

func TestDeleteProfile(t *testing.T) {
	e := newEnv(t)
	id := e.add(map[string]any{"name": "Asha"})
	e.call("POST", "/v1/session/start", map[string]any{"profile": id})
	e.waitSession(id)
	if code, _ := e.call("DELETE", "/v1/profiles/"+id, map[string]any{"guardian_pin": guardianPIN}); code != 204 {
		t.Fatal("delete")
	}
	if _, ok := e.sys.UserUID("kp-" + id); ok {
		t.Fatal("user not removed")
	}
	if e.d.active != "" {
		t.Fatal("deleted profile still active")
	}
}

func TestFairSplitAndStrictTurn(t *testing.T) {
	e := newEnv(t)
	a := e.add(map[string]any{"name": "Asha"})
	b := e.add(map[string]any{"name": "Ravi"})
	code, out := e.call("POST", "/v1/rota/fair", map[string]any{"guardian_pin": guardianPIN, "start": "17:00", "end": "19:00",
		"profiles": []string{a, b}, "strict": true})
	if code != 200 || out["minutes_each"] != float64(60) {
		t.Fatalf("fair: %d %v", code, out)
	}
	// Monday (index 1): the order is turned by one, so Ravi goes first.
	_, rota := e.call("GET", "/v1/rota", nil)
	today := rota["today"].([]any)
	if len(today) != 2 || today[0].(map[string]any)["profile"] != b {
		t.Fatalf("today %v", today)
	}
	if code, out := e.call("POST", "/v1/session/start", map[string]any{"profile": a}); code != 403 || out["reason"] != "turn" {
		t.Fatalf("not Asha's turn: %d %v", code, out)
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": b}); code != 202 {
		t.Fatal("Ravi's turn")
	}
	e.waitSession(b)
	e.advance(61 * time.Minute)
	if e.d.active != "" {
		t.Fatal("Ravi's session must end when Asha's turn starts")
	}
	if code, _ := e.call("POST", "/v1/session/start", map[string]any{"profile": a}); code != 202 {
		t.Fatal("Asha's turn now")
	}

	slots, err := FairSplit([]string{"x", "y", "z"}, sched.DayKeys, "17:00", "21:00")
	if err != nil || len(slots) != 21 {
		t.Fatalf("%v %d", err, len(slots))
	}
	count := map[string]int{}
	for _, s := range slots {
		count[s.Profile] += minutesOf(s)
		if s.Start == "17:00" && s.Days[0] == "sun" && s.Profile != "x" {
			t.Fatal("sunday order")
		}
	}
	if count["x"] != count["y"] || count["y"] != count["z"] {
		t.Fatalf("unequal %v", count)
	}
}

func TestDashboardProfiles(t *testing.T) {
	e := newEnv(t)
	e.pd.state.Linked = true
	e.pd.state.Policy.Profiles = json.RawMessage(`[{"id":"meena","name":"Meena","kind":"student","avatar":"sun","daily_limit_minutes":45}]`)
	e.d.Tick(context.Background())
	v := e.view("meena")
	if v["source"] != "dashboard" || v["daily_limit_minutes"] != float64(45) {
		t.Fatalf("dashboard profile %v", v)
	}
	code, _ := e.call("PUT", "/v1/profiles/meena", map[string]any{"guardian_pin": guardianPIN, "profile": map[string]any{"daily_limit_minutes": 90}})
	if code != 409 {
		t.Fatal("rules of a dashboard profile are set on the dashboard")
	}
	e.pd.state.Policy.Profiles = json.RawMessage(`[]`)
	e.d.Tick(context.Background())
	_, out := e.call("GET", "/v1/profiles", nil)
	for _, p := range out["profiles"].([]any) {
		if p.(map[string]any)["id"] == "meena" {
			t.Fatal("removed on the dashboard, still here")
		}
	}
}

func TestAppRules(t *testing.T) {
	e := newEnv(t)
	id := e.add(map[string]any{"name": "Asha", "allowed_apps": []string{"khoj-books"}})
	uid, _ := e.sys.UserUID("kp-" + id)
	e.d.Tick(context.Background())
	if got := e.sys.Rules[uid]; len(got) != 4 {
		t.Fatalf("rules for %d: %v", uid, e.sys.Rules)
	}
	e.call("POST", "/v1/session/start", map[string]any{"profile": id})
	_, out := e.call("GET", "/v1/apps/allowed?app=khoj-tutor", nil)
	if out["allowed"] != false || out["reason"] != "not_listed" {
		t.Fatalf("allowed %v", out)
	}
	_, out = e.call("GET", "/v1/apps/allowed?app=khoj-books", nil)
	if out["allowed"] != true {
		t.Fatalf("books %v", out)
	}
}

func TestNftScript(t *testing.T) {
	s := system.NftScript(map[int][]int{1001: {8734, 8733}})
	want := "meta skuid 1001 ip daddr 127.0.0.0/8 tcp dport { 8733, 8734 } reject with tcp reset"
	if !bytes.Contains([]byte(s), []byte(want)) {
		t.Fatal(s)
	}
}

func TestDropIn(t *testing.T) {
	s := system.DropIn(system.Session{Unit: system.KioskUnit, User: "kp-asha", UID: 1001, URL: "http://127.0.0.1:8730/", Profile: "asha"}, false)
	for _, w := range []string{"User=kp-asha\n", "Environment=KHOJ_START_URL=http://127.0.0.1:8730/\n", "Environment=KHOJ_PROFILE=asha\n",
		"Environment=DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1001/bus\n"} {
		if !bytes.Contains([]byte(s), []byte(w)) {
			t.Fatalf("missing %q in %s", w, s)
		}
	}
	if bytes.Contains([]byte(s), []byte("[Unit]")) {
		t.Fatalf("kiosk-only image: no [Unit] section wanted: %s", s)
	}
	s = system.DropIn(system.Session{Unit: system.DesktopUnit, User: "kp-asha", URL: "http://127.0.0.1:8730/", Profile: "asha"}, true)
	for _, w := range []string{"ConditionKernelCommandLine=\n", "ConditionPathExists=/run/khoj/session/khoj-desktop.service\n",
		"Conflicts=khoj-kiosk.service\n", "After=khoj-kiosk.service\n", "User=kp-asha\n"} {
		if !bytes.Contains([]byte(s), []byte(w)) {
			t.Fatalf("missing %q in %s", w, s)
		}
	}
}

func TestSessionKind(t *testing.T) {
	e := newEnv(t)
	asha := e.add(map[string]any{"name": "Asha"})
	p := e.d.st.Find(asha)
	if got := e.d.sessionFor(p); got.Unit != system.KioskUnit {
		t.Fatalf("no desktop in the image: want the kiosk, got %+v", got)
	}
	e.sys.Desktop = true
	if got := e.d.sessionFor(p); got.Unit != system.DesktopUnit || got.UID == 0 {
		t.Fatalf("children default to the desktop: got %+v", got)
	}
	if got := e.d.sessionFor(e.d.st.Find("parent")); got.Unit != system.KioskUnit {
		t.Fatalf("the Parent corner defaults to the kiosk: got %+v", got)
	}
	if code, out := e.call("PUT", "/v1/profiles/"+asha, map[string]any{"guardian_pin": guardianPIN, "profile": map[string]any{"session": "kiosk"}}); code != 200 {
		t.Fatalf("set session: %d %v", code, out)
	}
	if code, _ := e.call("PUT", "/v1/profiles/"+asha, map[string]any{"guardian_pin": guardianPIN, "profile": map[string]any{"session": "tv"}}); code != 400 {
		t.Fatalf("bad session: %d", code)
	}
	if got := e.d.sessionFor(e.d.st.Find(asha)); got.Unit != system.KioskUnit {
		t.Fatalf("session: kiosk: got %+v", got)
	}
	if e.d.pickerSession().Unit != system.KioskUnit {
		t.Fatal("the picker runs in the kiosk")
	}
}
