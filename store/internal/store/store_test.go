// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeHelper stands in for khoj-store-flatpak: it keeps installed app ids in a file.
const fakeHelper = `#!/bin/sh
db="$FAKE_DB"
touch "$db"
case "$1" in
list)
  printf '{"apps":['
  sep=""
  while read -r id; do [ -n "$id" ] && printf '%s{"id":"%s","version":"1.0"}' "$sep" "$id" && sep=","; done < "$db"
  printf '],"runtimes":[]}\n' ;;
install)
  if grep -qx "$2" "$db"; then echo '{"type":"error","code":"already_installed"}'; exit 1; fi
  echo '{"type":"progress","phase":"downloading","percent":50,"bytes_done":5,"bytes_total":10}'
  echo "$2" >> "$db"
  echo "$@" > "$db.args"
  echo '{"type":"done"}' ;;
uninstall)
  grep -vx "$2" "$db" > "$db.tmp" || true; mv "$db.tmp" "$db"
  echo '{"type":"done"}' ;;
esac
`

type fakePolicy struct {
	mu      sync.Mutex
	state   map[string]any
	hubs    []map[string]any
	pinOK   string
	down    bool
	checked int
}

func (f *fakePolicy) set(installAllowed bool, apps ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = map[string]any{"onboarded": true, "now_allowed": true,
		"policy": map[string]any{"install_allowed": installAllowed, "allowed_apps": apps, "exam_mode": false}}
}

func (f *fakePolicy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		http.Error(w, "down", http.StatusServiceUnavailable)
		return
	}
	switch r.URL.Path {
	case "/v1/state":
		_ = json.NewEncoder(w).Encode(f.state)
	case "/v1/school/discover":
		_ = json.NewEncoder(w).Encode(map[string]any{"hubs": f.hubs})
	case "/v1/pin/check":
		f.checked++
		var in struct {
			PIN string `json:"guardian_pin"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.PIN == f.pinOK {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":"pin_wrong","attempts_left":4}`)
	default:
		http.NotFound(w, r)
	}
}

type fakeRequests struct {
	mu      sync.Mutex
	made    []map[string]string
	state   map[string]string
	applied []string
}

func (f *fakeRequests) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/requests":
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.made = append(f.made, in)
		id := "r" + string(rune('0'+len(f.made)))
		f.state[id] = "pending"
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "state": "pending"})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/requests/"):
		id := strings.TrimPrefix(r.URL.Path, "/v1/requests/")
		st, ok := f.state[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "state": st})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/applied"):
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/requests/"), "/applied")
		f.applied = append(f.applied, id+"="+in["result"])
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/cancel"):
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/requests/"), "/cancel")
		f.state[id] = "cancelled"
		_ = json.NewEncoder(w).Encode(map[string]string{"id": id, "state": "cancelled"})
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeRequests) get(id string) (string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state[id], len(f.made)
}

type env struct {
	srv  *Server
	pol  *fakePolicy
	req  *fakeRequests
	db   string
	dir  string
	stop context.CancelFunc
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	helper := filepath.Join(dir, "helper")
	if err := os.WriteFile(helper, []byte(fakeHelper), 0o755); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(dir, "db")
	t.Setenv("FAKE_DB", db)
	pol := &fakePolicy{pinOK: "2580"}
	pol.set(false)
	ps := httptest.NewServer(pol)
	t.Cleanup(ps.Close)
	rq := &fakeRequests{state: map[string]string{}}
	rs := httptest.NewServer(rq)
	t.Cleanup(rs.Close)
	media := filepath.Join(dir, "media")
	cfg := Config{Listen: "127.0.0.1:8747", Catalog: "../../catalog.json", Policyd: ps.URL, Requests: rs.URL,
		Web: "http://127.0.0.1:1", StateDir: filepath.Join(dir, "state"), CacheDir: filepath.Join(dir, "cache"),
		Helper: helper, MediaGlobs: []string{filepath.Join(media, "*")}, Every: time.Hour}
	s, err := New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go s.worker(ctx)
	s.refreshInstalled(ctx)
	return &env{srv: s, pol: pol, req: rq, db: db, dir: dir, stop: cancel}
}

func (e *env) do(t *testing.T, method, path, body string) (int, map[string]any) {
	t.Helper()
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, "http://127.0.0.1:8747"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, "http://127.0.0.1:8747"+path, nil)
	}
	w := httptest.NewRecorder()
	e.srv.ServeHTTP(w, r)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func (e *env) waitJobs(t *testing.T) []Job {
	t.Helper()
	for i := 0; i < 200; i++ {
		busy := false
		for _, j := range e.srv.jobsCopy() {
			busy = busy || !finished(j.State)
		}
		if !busy {
			return e.srv.jobsCopy()
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("jobs did not finish")
	return nil
}

func installed(_ *testing.T, db string) string {
	b, _ := os.ReadFile(db)
	return string(b)
}

func TestCatalogAndFilter(t *testing.T) {
	c, err := LoadCatalog("../../catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	f := c.Filter(Flathub)
	for _, want := range []string{"deny *\n", "allow app/org.kde.kbruch\n", "allow runtime/org.kde.kbruch.*\n", "allow runtime/org.kde.Platform\n"} {
		if !strings.Contains(f, want) {
			t.Errorf("filter lacks %q", want)
		}
	}
	if strings.Contains(f, "LibreOffice") {
		t.Error("LibreOffice is in the image already; it must not be in the store")
	}
	if strings.Contains(c.Filter("made-by-khoj"), "org.kde") {
		t.Error("the Made by Khoj filter lets Flathub apps through")
	}
	for _, a := range c.Apps {
		if a.Remote != Flathub && a.Remote != "made-by-khoj" {
			t.Errorf("%s: remote %q", a.ID, a.Remote)
		}
	}
	bad := []string{`{"remotes":[{"name":"x","url":"http://a","collection_id":"c"}],"apps":[]}`,
		`{"remotes":[{"name":"khoj-apps","url":"https://a","collection_id":"c"}],"apps":[{"id":"bad","categories":["maths"],"offline":"yes","summary":{"en":"a","hi":"b"}}]}`,
		`{"remotes":[{"name":"khoj-apps","url":"https://a","collection_id":"c"}],"apps":[{"id":"a.b.c","categories":["games"],"offline":"yes","summary":{"en":"a","hi":"b"}}]}`}
	for _, b := range bad {
		if _, err := ParseCatalog([]byte(b)); err == nil {
			t.Errorf("accepted %s", b)
		}
	}
}

func TestInstallNeedsPolicyOrPIN(t *testing.T) {
	e := newEnv(t)
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kpat"}`); code != 403 || out["error"] != "not_allowlisted" {
		t.Fatalf("non-allowlisted app: %d %v", code, out)
	}
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch"}`); code != 403 || out["error"] != "install_locked" {
		t.Fatalf("locked: %d %v", code, out)
	}
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch","guardian_pin":"1111"}`); code != 403 || out["error"] != "pin_wrong" || out["attempts_left"] != 4.0 {
		t.Fatalf("wrong PIN: %d %v", code, out)
	}
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch","guardian_pin":"2580"}`); code != 202 {
		t.Fatalf("right PIN: %d %v", code, out)
	}
	jobs := e.waitJobs(t)
	if jobs[0].State != "done" || !strings.Contains(installed(t, e.db), "org.kde.kbruch") {
		t.Fatalf("install did not run: %+v", jobs)
	}
	args, _ := os.ReadFile(e.db + ".args")
	if !strings.Contains(string(args), "--remote khoj-apps") {
		t.Errorf("helper args %q", args)
	}
	// Removing needs the PIN too while installs are locked.
	if code, out := e.do(t, "POST", "/v1/remove", `{"app":"org.kde.kbruch"}`); code != 403 || out["error"] != "install_locked" {
		t.Fatalf("remove locked: %d %v", code, out)
	}
	e.pol.set(true)
	if code, _ := e.do(t, "POST", "/v1/remove", `{"app":"org.kde.kbruch"}`); code != 202 {
		t.Fatal("remove allowed")
	}
	e.waitJobs(t)
	if strings.Contains(installed(t, e.db), "kbruch") {
		t.Fatal("not removed")
	}
	// A guardian's allowed_apps entry approves that one app.
	e.pol.set(false, "org.kde.kturtle")
	if code, _ := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kturtle"}`); code != 202 {
		t.Fatal("app in allowed_apps")
	}
	e.waitJobs(t)
	// Fail closed when khoj-policyd is down.
	e.pol.mu.Lock()
	e.pol.down = true
	e.pol.mu.Unlock()
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kig","guardian_pin":"2580"}`); code != 503 || out["error"] != "policy_unavailable" {
		t.Fatalf("policyd down: %d %v", code, out)
	}
	_, apps := e.do(t, "GET", "/v1/apps", "")
	if apps["install"] != "unavailable" {
		t.Fatalf("apps while policyd is down: %v", apps["install"])
	}
}

func TestExamAndTime(t *testing.T) {
	e := newEnv(t)
	e.pol.set(true)
	e.pol.mu.Lock()
	e.pol.state["policy"].(map[string]any)["exam_mode"] = true
	e.pol.mu.Unlock()
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch","guardian_pin":"2580"}`); code != 403 || out["error"] != "exam_mode" {
		t.Fatalf("exam: %d %v", code, out)
	}
	e.pol.set(true)
	e.pol.mu.Lock()
	e.pol.state["now_allowed"] = false
	e.pol.mu.Unlock()
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch"}`); code != 403 || out["error"] != "time_over" {
		t.Fatalf("time over: %d %v", code, out)
	}
}

func TestAskGuardian(t *testing.T) {
	e := newEnv(t)
	code, out := e.do(t, "POST", "/v1/requests", `{"app":"org.tuxpaint.Tuxpaint"}`)
	if code != 201 {
		t.Fatalf("ask: %d %v", code, out)
	}
	e.req.mu.Lock()
	made := e.req.made
	e.req.mu.Unlock()
	if len(made) != 1 || made[0]["kind"] != "app_install" || made[0]["app"] != "org.tuxpaint.Tuxpaint" {
		t.Fatalf("requests service got %v", made)
	}
	// Asking twice gives the same request.
	e.do(t, "POST", "/v1/requests", `{"app":"org.tuxpaint.Tuxpaint"}`)
	if _, n := e.req.get("r1"); n != 1 {
		t.Fatal("a second request was made")
	}
	// Nothing installs while it waits.
	e.srv.syncRequests(context.Background())
	if len(e.srv.jobsCopy()) != 0 {
		t.Fatal("installed before approval")
	}
	e.req.mu.Lock()
	e.req.state["r1"] = "approved"
	e.req.mu.Unlock()
	e.srv.syncRequests(context.Background())
	e.waitJobs(t)
	if !strings.Contains(installed(t, e.db), "org.tuxpaint.Tuxpaint") {
		t.Fatal("approved app not installed")
	}
	// The job is marked done before the request and the report to the requests service.
	applied := ""
	for i := 0; i < 200 && applied == ""; i++ {
		time.Sleep(10 * time.Millisecond)
		e.req.mu.Lock()
		applied = strings.Join(e.req.applied, " ")
		e.req.mu.Unlock()
	}
	if rs := e.srv.requestsCopy(); rs[0].State != "installed" {
		t.Fatalf("request state %+v", rs)
	}
	if applied != "r1=done" {
		t.Fatalf("the requests service was told %q", applied)
	}
	// A denied request installs nothing; a request can be taken back.
	e.do(t, "POST", "/v1/requests", `{"app":"org.kde.kig"}`)
	if code, out := e.do(t, "POST", "/v1/requests/r2/cancel", `{}`); code != 200 || func() string { st, _ := e.req.get("r2"); return st }() != "cancelled" {
		t.Fatalf("cancel: %d %v", code, out)
	}
	if code, _ := e.do(t, "POST", "/v1/requests/r2/approve", `{"guardian_pin":"2580"}`); code != 404 {
		t.Fatal("the store must not approve requests itself")
	}
	if code, _ := e.do(t, "POST", "/v1/requests", `{"app":"org.kde.kpat"}`); code != 403 {
		t.Fatal("asked for a non-allowlisted app")
	}
}

func TestHTTPGuards(t *testing.T) {
	e := newEnv(t)
	r := httptest.NewRequest("GET", "http://example.com:8747/v1/apps", nil)
	w := httptest.NewRecorder()
	e.srv.ServeHTTP(w, r)
	if w.Code != http.StatusMisdirectedRequest {
		t.Fatalf("foreign host: %d", w.Code)
	}
	r = httptest.NewRequest("POST", "http://127.0.0.1:8747/v1/install", strings.NewReader(`{"app":"org.kde.kbruch"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "http://127.0.0.1:8730")
	w = httptest.NewRecorder()
	e.srv.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin write: %d", w.Code)
	}
	for _, p := range []string{"/meta/../catalog.json", "/meta/.hidden.png", "/shared/x.exe"} {
		if code, _ := e.do(t, "GET", p, ""); code != 404 {
			t.Errorf("%s: %d", p, code)
		}
	}
	_, out := e.do(t, "GET", "/v1/apps", "")
	if out["install"] != "ask" || len(out["apps"].([]any)) < 20 || out["builtin"] == nil {
		t.Fatalf("apps: %v", out["install"])
	}
	if strings.Contains(func() string { b, _ := json.Marshal(out); return string(b) }(), "licence_exception") {
		t.Error("the review note on licence exceptions reaches the pages")
	}
}

func TestUSBSource(t *testing.T) {
	e := newEnv(t)
	stick := filepath.Join(e.dir, "media", "KHOJ")
	for _, d := range []string{".ostree/repo/refs/mirrors/org.flathub.Stable/app/org.kde.kbruch", ".ostree/repo/refs/mirrors/org.flathub.Stable/app/org.kde.kpat"} {
		if err := os.MkdirAll(filepath.Join(stick, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(stick, ".ostree/repo/config"), []byte("[core]\n"), 0o644)
	src := e.srv.usbSources()
	if len(src) != 1 || len(src[0].Apps) != 1 || src[0].Apps[0] != "org.kde.kbruch" {
		t.Fatalf("sources %+v", src)
	}
	e.pol.set(true)
	if code, out := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kbruch","source":{"kind":"usb","path":"`+stick+`"}}`); code != 202 {
		t.Fatalf("usb install: %d %v", code, out)
	}
	e.waitJobs(t)
	args, _ := os.ReadFile(e.db + ".args")
	if !strings.Contains(string(args), "--sideload "+filepath.Join(stick, ".ostree", "repo")) {
		t.Fatalf("helper args %q", args)
	}
	if code, _ := e.do(t, "POST", "/v1/install", `{"app":"org.kde.kig","source":{"kind":"usb","path":"/etc"}}`); code != 404 {
		t.Fatal("installed from a folder that is not a found stick")
	}
	if _, err := hubURL("file:///etc/"); err == nil {
		t.Fatal("hub url file://")
	}
	for in, want := range map[string]string{
		"http://10.0.0.5:8765/apps": "http://10.0.0.5:8765/apps/",
		"192.168.1.10":              "http://192.168.1.10:8765/apps/",
		"hub.school.example:8753":   "http://hub.school.example:8765/apps/",
		"fd00::5":                   "http://[fd00::5]:8765/apps/",
	} {
		if u, err := hubURL(in); err != nil || u != want {
			t.Fatalf("hub url %q: %q %v", in, u, err)
		}
	}
}

func TestHubDefault(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if h := e.srv.hubDefault(ctx, true); h != "" {
		t.Fatalf("no school, no hub on the network: %q", h)
	}
	e.pol.mu.Lock()
	e.pol.hubs = []map[string]any{{"url": "http://192.168.1.20:8753/", "pinned": false},
		{"url": "http://192.168.1.10:8753/", "pinned": true}}
	e.pol.mu.Unlock()
	if h := e.srv.hubDefault(ctx, false); h != "" {
		t.Fatalf("searched by mDNS without being asked to: %q", h)
	}
	e.srv.mu.Lock()
	e.srv.hubFoundAt = time.Time{}
	e.srv.mu.Unlock()
	if h := e.srv.hubDefault(ctx, true); h != "http://192.168.1.10:8765/apps/" {
		t.Fatalf("mDNS hub (pinned first): %q", h)
	}
	e.pol.mu.Lock()
	e.pol.state["school"] = map[string]any{"host": "10.1.2.3:8753", "enrolled": true}
	e.pol.mu.Unlock()
	if h := e.srv.hubDefault(ctx, false); h != "http://10.1.2.3:8765/apps/" {
		t.Fatalf("enrolled hub: %q", h)
	}
	if _, out := e.do(t, "GET", "/v1/apps", ""); out["hub"] != "http://10.1.2.3:8765/apps/" {
		t.Fatalf("/v1/apps hub %v", out["hub"])
	}
	e.srv.cfg.Hub = "http://127.0.0.1:8099/apps/"
	if h := e.srv.hubDefault(ctx, true); h != e.srv.cfg.Hub {
		t.Fatalf("-hub setting: %q", h)
	}
}

func TestSetup(t *testing.T) {
	c, err := LoadCatalog("../../catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, r := range c.Remotes {
		_ = os.WriteFile(filepath.Join(dir, r.Name+".filter"), []byte(c.Filter(r.Name)), 0o644)
	}
	key := filepath.Join(dir, "k.gpg")
	_ = os.WriteFile(key, []byte("key"), 0o644)
	for i := range c.Remotes {
		if c.Remotes[i].Name == Flathub {
			c.Remotes[i].Keys = []string{key}
		} else {
			c.Remotes[i].Keys = []string{filepath.Join(dir, "missing", "*.asc")}
		}
	}
	var calls []string
	err = Setup(c, dir, func(a ...string) error { calls = append(calls, strings.Join(a, " ")); return nil })
	if err == nil || !strings.Contains(err.Error(), "made-by-khoj: no signing key") {
		t.Fatalf("a remote without its key must be reported, got %v", err)
	}
	all := strings.Join(calls, "\n")
	if !strings.Contains(all, "remote-add --if-not-exists --system") || !strings.Contains(all, "--collection-id=org.flathub.Stable") ||
		!strings.Contains(all, "--gpg-import="+key) || strings.Contains(all, " made-by-khoj ") {
		t.Fatalf("setup calls:\n%s", all)
	}
}

func TestOptionalModules(t *testing.T) {
	e := newEnv(t)
	shared := filepath.Join(e.dir, "www", "shared")
	if err := os.MkdirAll(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	e.srv.cfg.Shared = shared
	get := func(p string) (int, string, string) {
		w := httptest.NewRecorder()
		e.srv.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1:8747"+p, nil))
		return w.Code, w.Header().Get("Content-Type"), w.Body.String()
	}
	for _, p := range []string{"/classroom/hook.js", "/reader-mode/theme.js"} {
		if code, ct, body := get(p); code != 200 || !strings.HasPrefix(ct, "text/javascript") || !strings.Contains(body, "export {}") {
			t.Fatalf("%s: %d %q %q", p, code, ct, body)
		}
	}
	rm := filepath.Join(e.dir, "www", "reader-mode")
	if err := os.MkdirAll(rm, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rm, "theme.js"), []byte("export const on = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, body := get("/reader-mode/theme.js"); code != 200 || !strings.Contains(body, "on = 1") {
		t.Fatalf("installed reading layer: %d %q", code, body)
	}
	if code, _, _ := get("/reader-mode/../shared/x.js"); code == 200 {
		t.Fatal("left the reading layer's folder")
	}
}
