package ctl

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type fakePolicyd struct {
	mu    sync.Mutex
	state map[string]any
	pin   string
}

func (f *fakePolicyd) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/v1/state":
		_ = json.NewEncoder(w).Encode(f.state)
	case "/v1/pin/check":
		var in struct {
			PIN string `json:"guardian_pin"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.PIN != f.pin {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":"pin_wrong","attempts_left":4}`)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (f *fakePolicyd) set(policy map[string]any) {
	f.mu.Lock()
	f.state["policy"] = policy
	f.mu.Unlock()
}

func setup(t *testing.T) (*Server, *fakePolicyd, string) {
	t.Helper()
	dir := t.TempDir()
	// A stand-in for systemctl that keeps the unit's state in a file.
	unitFile := filepath.Join(dir, "unit")
	_ = os.WriteFile(unitFile, []byte("inactive"), 0o644)
	script := "#!/bin/sh\nf=" + unitFile + "\n" + `for a; do case $a in
  is-active) cat "$f"; exit 0 ;;
  start) echo active > "$f"; exit 0 ;;
  stop) echo inactive > "$f"; exit 0 ;;
esac; done
`
	sc := filepath.Join(dir, "systemctl")
	if err := os.WriteFile(sc, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	run := filepath.Join(dir, "run")
	_ = os.MkdirAll(run, 0o755)
	_ = os.WriteFile(filepath.Join(run, "hub.env"), []byte("IFACE=wlx1\nKIND=usb-wifi\nADDR=10.42.0.1\nMAX_CLIENTS=60\n"), 0o644)
	arp := filepath.Join(dir, "arp")
	_ = os.WriteFile(arp, []byte(`IP address       HW type     Flags       HW address            Mask     Device
10.42.0.23       0x1         0x2         aa:bb:cc:00:00:01     *        wlx1
10.42.0.24       0x1         0x2         aa:bb:cc:00:00:02     *        wlx1
10.42.0.25       0x1         0x0         00:00:00:00:00:00     *        wlx1
192.168.1.1      0x1         0x2         aa:bb:cc:00:00:03     *        eth0
`), 0o644)
	pd := &fakePolicyd{pin: "4826", state: map[string]any{"onboarded": true, "device_name": "Lab PC", "policy": map[string]any{}}}
	ps := httptest.NewServer(pd)
	t.Cleanup(ps.Close)
	s, err := New(Config{Listen: "127.0.0.1:8736", Policyd: ps.URL, Web: "http://127.0.0.1:1", WWW: dir, Shared: dir,
		StateDir: filepath.Join(dir, "state"), RunDir: run, Systemctl: sc, ARP: arp})
	if err != nil {
		t.Fatal(err)
	}
	return s, pd, unitFile
}

func call(s *Server, method, target, body string, hdr map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Host = "127.0.0.1:8736"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://127.0.0.1:8736")
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return w, m
}

func unit(t *testing.T, f string) string {
	b, _ := os.ReadFile(f)
	return strings.TrimSpace(string(b))
}

func TestStartStopWithPIN(t *testing.T) {
	s, _, uf := setup(t)
	_, st := call(s, "GET", "/v1/status", "", nil)
	if st["state"] != "off" || st["allowed"] != true || !strings.HasPrefix(st["ssid"].(string), "Khoj-") || len(st["password"].(string)) != 10 {
		t.Fatalf("status = %v", st)
	}
	if w, m := call(s, "POST", "/v1/start", `{"guardian_pin":"0000"}`, nil); w.Code != 403 || m["error"] != "pin_wrong" {
		t.Fatalf("wrong PIN = %d %v", w.Code, m)
	}
	if unit(t, uf) != "inactive" {
		t.Fatal("started with a wrong PIN")
	}
	w, m := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, nil)
	if w.Code != 200 || m["state"] != "on" || m["clients"] != float64(2) || m["max_clients"] != float64(60) {
		t.Fatalf("start = %d %v", w.Code, m)
	}
	// It stays on across reconciles, and stops with the PIN.
	s.Reconcile(context.Background())
	if unit(t, uf) != "active" {
		t.Fatal("reconcile stopped a hub the teacher started")
	}
	if w, m := call(s, "POST", "/v1/stop", `{"guardian_pin":"4826"}`, nil); w.Code != 200 || m["state"] != "off" {
		t.Fatalf("stop = %d %v", w.Code, m)
	}
}

func TestPolicyWins(t *testing.T) {
	s, pd, uf := setup(t)
	call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, nil)
	pd.set(map[string]any{"exam_mode": true})
	s.Reconcile(context.Background())
	if unit(t, uf) != "inactive" {
		t.Fatal("exam mode did not stop the hub")
	}
	if w, m := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, nil); w.Code != 409 || m["reason"] != "exam_mode" {
		t.Fatalf("start in exam mode = %d %v", w.Code, m)
	}
	pd.set(map[string]any{"hub": "off"})
	if w, m := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, nil); w.Code != 409 || m["reason"] != "policy_off" {
		t.Fatalf("start with hub off = %d %v", w.Code, m)
	}
	pd.set(map[string]any{"hub": "on"})
	s.Reconcile(context.Background())
	if unit(t, uf) != "active" {
		t.Fatal(`policy "on" did not start the hub`)
	}
	if w, _ := call(s, "POST", "/v1/stop", `{"guardian_pin":"4826"}`, nil); w.Code != 409 {
		t.Fatalf(`stop under policy "on" = %d`, w.Code)
	}
}

func TestRequestChecks(t *testing.T) {
	s, _, uf := setup(t)
	r := httptest.NewRequest("GET", "/v1/status", nil)
	r.Host = "10.42.0.1"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != http.StatusMisdirectedRequest {
		t.Fatalf("LAN host = %d", w.Code)
	}
	if w, _ := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, map[string]string{"Origin": "http://evil.example"}); w.Code != 403 {
		t.Fatalf("cross-origin start = %d", w.Code)
	}
	if w, _ := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, map[string]string{"Content-Type": "text/plain"}); w.Code != 415 {
		t.Fatalf("text/plain start = %d", w.Code)
	}
	if unit(t, uf) != "inactive" {
		t.Fatal("a refused request started the hub")
	}
	if CheckListen("0.0.0.0:8736") == nil || CheckListen("127.0.0.1:8736") != nil {
		t.Fatal("CheckListen")
	}
}

func TestSharedFiles(t *testing.T) {
	s, _, _ := setup(t)
	dir := s.cfg.Shared
	_ = os.MkdirAll(filepath.Join(dir, "i18n"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "hi.json"), []byte(`{"ok":"ठीक"}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "i18n.js"), []byte(`export const LANGUAGES = [];`), 0o644)
	// The shared runtime's catalogs, its catalog loader, and the classroom hook it imports on every screen.
	for target, want := range map[string]string{"/shared/i18n/hi.json": "ठीक", "/shared/i18n/i18n.js": "LANGUAGES",
		"/classroom/hook.js": "export {}"} {
		w, _ := call(s, "GET", target, "", nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET %s = %d %q", target, w.Code, w.Body.String())
		}
	}
	if w, _ := call(s, "GET", "/shared/../state/x.json", "", nil); w.Code != 404 {
		t.Errorf("path outside shared = %d", w.Code)
	}
}

// The teacher view loads its own catalogs: Marathi comes from i18n/mr.json, and nothing else is served as JSON.
func TestTeacherCatalogs(t *testing.T) {
	s, _, _ := setup(t)
	dir := s.cfg.WWW
	_ = os.MkdirAll(filepath.Join(dir, "i18n", "old"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "mr.json"), []byte(`{"th.title":"वर्गातील फोन"}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "old", "mr.json"), []byte(`{}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "notes.json"), []byte(`{}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "i18n", "mr.txt"), []byte(`x`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "secret.json"), []byte(`{}`), 0o644)
	w, _ := call(s, "GET", "/i18n/mr.json", "", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "वर्गातील फोन") {
		t.Fatalf("GET /i18n/mr.json = %d %q", w.Code, w.Body.String())
	}
	for _, p := range []string{"/i18n/old/mr.json", "/i18n/notes.json", "/i18n/mr.txt", "/i18n/../secret.json",
		"/secret.json", "/shared/secret.json", "/shared/i18n/old/mr.json"} {
		if w, _ := call(s, "GET", p, "", nil); w.Code != 404 {
			t.Errorf("GET %s = %d, want 404", p, w.Code)
		}
	}
}

// The teacher view's shared screens import /reader-mode/theme.js: an empty module without the reading layer,
// its own file from beside the design system with it.
func TestReaderModeTheme(t *testing.T) {
	s, _, _ := setup(t)
	if w, _ := call(s, "GET", "/reader-mode/theme.js", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "export {}") ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("without the reading layer = %d %q", w.Code, w.Body.String())
	}
	rm := filepath.Join(filepath.Dir(filepath.Clean(s.cfg.Shared)), "reader-mode")
	_ = os.MkdirAll(rm, 0o755)
	_ = os.WriteFile(filepath.Join(rm, "theme.js"), []byte("export const on = 1;\n"), 0o644)
	if w, _ := call(s, "GET", "/reader-mode/theme.js", "", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "on = 1") {
		t.Fatalf("with the reading layer = %d %q", w.Code, w.Body.String())
	}
	if w, _ := call(s, "GET", "/reader-mode/../state/x.json", "", nil); w.Code == 200 {
		t.Fatal("left the reading layer's folder")
	}
}

// The service may exit when idle (socket activation) only while nothing needs it: not while the hub runs, the
// teacher's switch is on, the policy has the hub "on" (even paused by exam mode) or policyd did not answer.
func TestMayExit(t *testing.T) {
	ctx := context.Background()
	s, pd, uf := setup(t)
	if s.MayExit(ctx) {
		t.Fatal("may exit before the first policy check")
	}
	s.Reconcile(ctx)
	if !s.MayExit(ctx) {
		t.Fatal("hub off, switch off, policy teacher: should be able to exit")
	}
	sw := filepath.Join(s.cfg.StateDir, "switch")
	if w, _ := call(s, "POST", "/v1/start", `{"guardian_pin":"4826"}`, nil); w.Code != 200 {
		t.Fatalf("start = %d", w.Code)
	}
	if s.MayExit(ctx) {
		t.Fatal("may exit with the switch on and the hub running")
	}
	if _, err := os.Stat(sw); err != nil {
		t.Fatalf("switch file while on: %v", err)
	}
	// The switch on with the hub stopped (it failed, or exam mode stopped it): still needed.
	_ = os.WriteFile(uf, []byte("failed"), 0o644)
	if s.MayExit(ctx) {
		t.Fatal("may exit with the switch on")
	}
	if w, _ := call(s, "POST", "/v1/stop", `{"guardian_pin":"4826"}`, nil); w.Code != 200 {
		t.Fatalf("stop = %d", w.Code)
	}
	if _, err := os.Stat(sw); !os.IsNotExist(err) {
		t.Fatalf("switch file kept while off: %v", err)
	}
	if !s.MayExit(ctx) {
		t.Fatal("may not exit after the teacher stopped the hub")
	}
	// The hub still stopping: not yet.
	_ = os.WriteFile(uf, []byte("deactivating"), 0o644)
	if s.MayExit(ctx) {
		t.Fatal("may exit while the hub is stopping")
	}
	_ = os.WriteFile(uf, []byte("inactive"), 0o644)

	pd.set(map[string]any{"hub": "on", "exam_mode": true})
	s.Reconcile(ctx)
	if unit(t, uf) != "inactive" || s.MayExit(ctx) {
		t.Fatalf("policy on in exam mode: unit %s, may exit %v", unit(t, uf), s.MayExit(ctx))
	}
	pd.set(map[string]any{"hub": "off"})
	s.Reconcile(ctx)
	if !s.MayExit(ctx) {
		t.Fatal("policy off: should be able to exit")
	}
}

// An "off" switch file from an older version is removed, so khoj-hub-ctl.path does not start the service for it.
func TestOldSwitchFileOff(t *testing.T) {
	s, _, _ := setup(t)
	sw := filepath.Join(s.cfg.StateDir, "switch")
	_ = os.WriteFile(sw, []byte("off\n"), 0o600)
	if _, err := New(s.cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sw); !os.IsNotExist(err) {
		t.Fatalf("old off file kept: %v", err)
	}
}
