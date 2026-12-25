// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// fakePolicyd is khoj-policyd's HTTP API and admin socket, as far as
// khoj-requests uses them.
type fakePolicyd struct {
	mu       sync.Mutex
	state    map[string]any
	policy   map[string]any
	extended []int
	pin      string
	role     string // "" answers 204
}

func (f *fakePolicyd) snapshot() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := map[string]any{}
	for k, v := range f.state {
		s[k] = v
	}
	s["policy"] = f.policy
	return s
}

func (f *fakePolicyd) set(k string, v any) { f.mu.Lock(); f.state[k] = v; f.mu.Unlock() }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (f *fakePolicyd) web() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/state", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, f.snapshot()) })
	mux.HandleFunc("POST /v1/pin/check", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			PIN string `json:"guardian_pin"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b.PIN != f.pin {
			writeJSON(w, 403, map[string]any{"error": "pin_wrong", "attempts_left": 4})
			return
		}
		if f.role == "" {
			w.WriteHeader(204)
			return
		}
		writeJSON(w, 200, map[string]string{"role": f.role})
	})
	return mux
}

func (f *fakePolicyd) admin() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/extend", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Minutes int `json:"minutes"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.mu.Lock()
		f.extended = append(f.extended, b.Minutes)
		f.state["now_allowed"] = true
		f.state["blocked_reason"] = nil
		f.mu.Unlock()
		writeJSON(w, 200, f.snapshot())
	})
	mux.HandleFunc("PUT /v1/policy", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Policy map[string]any `json:"policy"`
		}
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.mu.Lock()
		f.policy = b.Policy
		f.mu.Unlock()
		writeJSON(w, 200, f.snapshot())
	})
	return mux
}

func (f *fakePolicyd) extends() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.extended)
}

type rig struct {
	pd     *fakePolicyd
	svc    *Service
	srv    *requests.Service // the dashboard
	api    *httptest.Server  // khoj-requests' local API
	parent requests.Actor
	cancel context.CancelFunc
}

const catalogJSON = `{"apps":[{"id":"org.kde.kbruch","name":{"en":"KBruch","hi":"केब्रुख"},"categories":["maths"]},
{"id":"org.example.Game","name":"A game","categories":["games"]}]}`

// newRig starts a fake policyd, a dashboard on the shared package (if
// linked) and khoj-requests between them.
func newRig(t *testing.T, linked bool) *rig {
	t.Helper()
	dir := t.TempDir()
	pd := &fakePolicyd{pin: "4719", state: map[string]any{
		"onboarded": true, "mode": "home", "language": "en", "linked": linked, "now_allowed": false,
		"blocked_reason": "daily_limit",
	}, policy: map[string]any{"exam_mode": false, "blocked_sites": []any{"games.example.com"}, "allowed_apps": []any{}}}
	web := httptest.NewServer(pd.web())
	t.Cleanup(web.Close)
	sock := filepath.Join(dir, "policyd.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	as := &http.Server{Handler: pd.admin()}
	go func() { _ = as.Serve(ln) }()
	t.Cleanup(func() { _ = as.Close() })

	r := &rig{pd: pd, parent: requests.Actor{ID: "mum", Email: "mum@example.com", Roles: []requests.Role{requests.RoleParent}}}
	cfg := Config{StateDir: filepath.Join(dir, "state"), Catalog: filepath.Join(dir, "catalog.json"),
		NotifyDir: filepath.Join(dir, "notify"), Policyd: NewPolicyd(web.URL, sock, ""), PollWait: 5,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if err := os.WriteFile(cfg.Catalog, []byte(catalogJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(cfg.NotifyDir, 0o755)
	if linked {
		r.srv = requests.New(requests.Options{
			Store:     requests.NewMemStore(),
			Ownership: func(context.Context, string) string { return requests.Family },
			CanSee:    func(_ context.Context, a requests.Actor, id string) bool { return a.ID == "mum" && id == "home-pc" },
		})
		mux := http.NewServeMux()
		(&requests.API{S: r.srv, DeviceAuth: func(q *http.Request) (requests.Device, bool) {
			return requests.Device{ID: "home-pc"}, q.Header.Get("Authorization") == "Bearer tok-home"
		}}).Register(mux)
		dash := httptest.NewServer(mux)
		t.Cleanup(dash.Close)
		tf := filepath.Join(dir, "token")
		_ = os.WriteFile(tf, []byte("tok-home\n"), 0o600)
		cfg.Server, cfg.TokenFile = dash.URL, tf
	}
	svc, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	r.svc = svc
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	done := make(chan struct{})
	go func() { svc.Run(ctx); close(done) }()
	r.api = httptest.NewServer(svc.Handler(nil))
	// Stop the service and wait for it before the temporary folders go.
	t.Cleanup(func() {
		cancel()
		r.api.Close()
		<-done
	})
	return r
}

func (r *rig) call(t *testing.T, method, path, body string, hdr ...string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(method, r.api.URL+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	out := map[string]any{}
	_ = json.Unmarshal(b, &out)
	return res.StatusCode, out
}

func waitFor(t *testing.T, what string, d time.Duration, ok func() bool) {
	t.Helper()
	end := time.Now().Add(d)
	for time.Now().Before(end) {
		if ok() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestMoreTimeApprovedOnDashboard(t *testing.T) {
	r := newRig(t, true)
	code, out := r.call(t, "POST", "/api/requests/v1/requests", `{"kind":"more_time","minutes":30}`)
	if code != http.StatusCreated || out["state"] != "pending" || out["approver"] != "parent" {
		t.Fatalf("ask: %d %v", code, out)
	}
	id := out["id"].(string)
	// It reaches the dashboard.
	var key string
	waitFor(t, "the dashboard to have it", 5*time.Second, func() bool {
		l, _ := r.srv.Inbox(context.Background(), r.parent, nil, 10)
		if len(l) == 1 {
			key = l[0].Key
		}
		return key != ""
	})
	waitFor(t, "relay sent", 3*time.Second, func() bool { x, _ := r.svc.Get(id); return x.Relay == RelaySent })
	_ = r.srv.SetApproverName(context.Background(), r.parent, "Mummy")
	start := time.Now()
	if _, err := r.srv.Decide(context.Background(), r.parent, key, true, ""); err != nil {
		t.Fatal(err)
	}
	// Time is extended within seconds, through the admin socket.
	waitFor(t, "the extension", 5*time.Second, func() bool { return slices.Equal(r.pd.extends(), []int{30}) })
	if took := time.Since(start); took > 4*time.Second {
		t.Errorf("took %v", took)
	}
	_, got := r.call(t, "GET", "/v1/requests/"+id, "")
	by, _ := got["decided_by"].(map[string]any)
	if got["state"] != "approved" || by["name"] != "Mummy" {
		t.Fatalf("after approval: %v", got)
	}
	waitFor(t, "applied", 3*time.Second, func() bool { x, _ := r.svc.Get(id); return x.Applied == requests.AppliedDone })
	// The dashboard hears it was done.
	waitFor(t, "applied reported", 5*time.Second, func() bool {
		q, err := r.srv.Get(context.Background(), r.parent, key)
		return err == nil && q.Applied == requests.AppliedDone
	})
	// The shell gets a notice, in English and Hindi.
	waitFor(t, "a notice", 3*time.Second, func() bool {
		b, err := os.ReadFile(filepath.Join(r.svc.cfg.NotifyDir, "request-"+id+".json"))
		return err == nil && strings.Contains(string(b), "Approved by Mummy")
	})
	// Never twice.
	time.Sleep(2500 * time.Millisecond)
	if got := r.pd.extends(); len(got) != 1 {
		t.Fatalf("extended %v", got)
	}
}

func TestOfflineDecideHere(t *testing.T) {
	r := newRig(t, false)
	code, out := r.call(t, "POST", "/v1/requests", `{"kind":"more_time","minutes":15}`)
	if code != http.StatusCreated {
		t.Fatalf("ask: %d %v", code, out)
	}
	id := out["id"].(string)
	waitFor(t, "relay local", 3*time.Second, func() bool { x, _ := r.svc.Get(id); return x.Relay == RelayLocal })
	code, out = r.call(t, "POST", "/v1/requests/"+id+"/decide", `{"decision":"approve","pin":"0000"}`)
	if code != http.StatusForbidden || out["error"] != "pin_wrong" {
		t.Fatalf("wrong pin: %d %v", code, out)
	}
	code, out = r.call(t, "POST", "/v1/requests/"+id+"/decide", `{"decision":"approve","pin":"4719"}`)
	if code != http.StatusOK || out["state"] != "approved" {
		t.Fatalf("right pin: %d %v", code, out)
	}
	waitFor(t, "the extension", 5*time.Second, func() bool { return slices.Equal(r.pd.extends(), []int{15}) })

	// A site on a computer that isn't linked: the local policy unblocks it.
	code, out = r.call(t, "POST", "/v1/requests", `{"kind":"site","domain":"www.games.example.com"}`)
	if code != http.StatusCreated || out["domain"] != "games.example.com" {
		t.Fatalf("site: %d %v", code, out)
	}
	sid := out["id"].(string)
	r.call(t, "POST", "/v1/requests/"+sid+"/decide", `{"decision":"approve","pin":"4719"}`)
	waitFor(t, "the site unblocked", 5*time.Second, func() bool {
		r.pd.mu.Lock()
		defer r.pd.mu.Unlock()
		l, _ := r.pd.policy["blocked_sites"].([]any)
		return l != nil && len(l) == 0
	})
}

func TestLabPINCannotApproveInstall(t *testing.T) {
	r := newRig(t, false)
	r.pd.set("mode", "school")
	r.pd.role = "" // 204: the guardian PIN, which is the lab in-charge's on a lab computer
	code, out := r.call(t, "POST", "/v1/requests", `{"kind":"app_install","app":"org.kde.kbruch","name":"Fake name","from":"khoj-store"}`)
	if code != http.StatusCreated || out["approver"] != "school_admin" || out["app_name"] != "KBruch" {
		t.Fatalf("install: %d %v", code, out)
	}
	id := out["id"].(string)
	code, out = r.call(t, "POST", "/v1/requests/"+id+"/decide", `{"decision":"approve","pin":"4719"}`)
	if code != http.StatusForbidden || out["error"] != "not_your_decision" {
		t.Fatalf("lab PIN on an install: %d %v", code, out)
	}
	r.pd.role = "school_admin"
	code, out = r.call(t, "POST", "/v1/requests/"+id+"/decide", `{"decision":"approve","pin":"4719"}`)
	if code != http.StatusOK || out["state"] != "approved" {
		t.Fatalf("admin credentials: %d %v", code, out)
	}
	// The store reads the answer (flat, as its contract says).
	_, got := r.call(t, "GET", "/v1/requests/"+id, "")
	if got["state"] != "approved" || got["id"] != id {
		t.Fatalf("store view %v", got)
	}
	// Apps not in the catalog can't be asked for.
	if code, _ := r.call(t, "POST", "/v1/requests", `{"kind":"app_install","app":"com.example.notinthecatalog"}`); code != http.StatusBadRequest {
		t.Fatalf("unknown app: %d", code)
	}
}

func TestExamAndLimitsOnComputer(t *testing.T) {
	r := newRig(t, false)
	for i := 0; i < 3; i++ {
		code, out := r.call(t, "POST", "/v1/requests", `{"kind":"more_time","minutes":15}`)
		if code != http.StatusCreated {
			t.Fatalf("ask %d: %d %v", i, code, out)
		}
		r.call(t, "POST", "/v1/requests/"+out["id"].(string)+"/cancel", `{}`)
	}
	code, out := r.call(t, "POST", "/v1/requests", `{"kind":"more_time","minutes":15}`)
	if code != http.StatusTooManyRequests || out["error"] != "rate_limited" {
		t.Fatalf("4th: %d %v", code, out)
	}
	r.pd.mu.Lock()
	r.pd.policy["exam_mode"] = true
	r.pd.mu.Unlock()
	code, out = r.call(t, "POST", "/v1/requests", `{"kind":"site","domain":"example.org"}`)
	if code != http.StatusConflict || out["error"] != "exam_mode" {
		t.Fatalf("exam: %d %v", code, out)
	}
	_, list := r.call(t, "GET", "/v1/requests", "")
	can, _ := list["can_ask"].(map[string]any)
	site, _ := can["site"].(map[string]any)
	if site["allowed"] != false || site["reason"] != "exam_mode" {
		t.Fatalf("can_ask %v", can)
	}
}

func TestLocalAPIGuard(t *testing.T) {
	r := newRig(t, false)
	if code, _ := r.call(t, "GET", "/v1/requests", "", "Origin", "http://evil.example"); code != http.StatusForbidden {
		t.Fatalf("foreign origin: %d", code)
	}
	if code, _ := r.call(t, "GET", "/v1/requests", "", "Origin", "http://127.0.0.1:8730"); code != http.StatusOK {
		t.Fatalf("khoj-web origin: %d", code)
	}
	req, _ := http.NewRequest("GET", r.api.URL+"/v1/requests", nil)
	req.Host = "attacker.example"
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("foreign host: %d", res.StatusCode)
	}
	req, _ = http.NewRequest("POST", r.api.URL+"/v1/requests", strings.NewReader("kind=more_time"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("form post: %d", res.StatusCode)
	}
	if code, _ := r.call(t, "POST", "/v1/requests", `{"kind":"more_time","minutes":15,"secret":"x"}`); code != http.StatusBadRequest {
		t.Fatalf("unknown field: %d", code)
	}
}

func TestCatalogLearningTag(t *testing.T) {
	c := LoadCatalog("")
	if _, ok := c.App("x"); ok {
		t.Fatal("empty catalog has apps")
	}
	p := filepath.Join(t.TempDir(), "c.json")
	_ = os.WriteFile(p, []byte(catalogJSON), 0o644)
	c = LoadCatalog(p)
	a, ok := c.App("org.kde.kbruch")
	if !ok || a.Name != "KBruch" || !slices.Contains(a.Tags, "learning") {
		t.Fatalf("kbruch %+v", a)
	}
	g, _ := c.App("org.example.Game")
	if g.Name != "A game" || slices.Contains(g.Tags, "learning") {
		t.Fatalf("game %+v", g)
	}
}

func TestUnblock(t *testing.T) {
	p := map[string]any{"blocked_sites": []any{"*.games.example.com", "news.example.org"}, "allowed_sites_only": true, "allowed_sites": []any{"ncert.nic.in"}}
	if !unblock(p, "games.example.com") {
		t.Fatal("no change")
	}
	if b := p["blocked_sites"].([]string); !slices.Equal(b, []string{"news.example.org"}) {
		t.Fatalf("blocked %v", b)
	}
	if a := p["allowed_sites"].([]string); !slices.Equal(a, []string{"ncert.nic.in", "games.example.com", "www.games.example.com"}) {
		t.Fatalf("allowed %v", a)
	}
}
