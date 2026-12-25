// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

func TestMain(m *testing.M) {
	pin.Iterations = pin.MinIterations
	os.Exit(m.Run())
}

type wallClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *wallClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *wallClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type env struct {
	t     *testing.T
	d     *Daemon
	fake  *enforce.Fake
	clock *wallClock
	// src, if set, is the daemon's clock source instead of one made from clock.
	src   clockSource
	td    timedateIface
	dir   string
	loc   *time.Location
	api   http.Handler
	admin http.Handler
}

// Friday 25 December 2026, 10:00 in India.
func newEnv(t *testing.T) *env {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, fake: enforce.NewFake(), dir: t.TempDir(), loc: loc,
		clock: &wallClock{t: time.Date(2026, 12, 25, 10, 0, 0, 0, loc)}}
	e.start()
	return e
}

func (e *env) start() {
	e.t.Helper()
	d, err := New(Config{
		StateDir:  e.dir,
		Location:  e.loc,
		Enforcer:  e.fake,
		Dashboard: dashboard.New("test"),
		Log:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		Now:       e.clock.Now,
		Clock:     e.src,
		Timedate:  e.td,
		ClaimPoll: 5 * time.Millisecond,
	})
	if err != nil {
		e.t.Fatal(err)
	}
	e.d, e.api, e.admin = d, d.Handler(), d.AdminHandler()
}

type result struct {
	code int
	hdr  http.Header
	body map[string]any
	raw  string
}

func (e *env) call(h http.Handler, method, path string, body any, hdr ...string) result {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = strings.NewReader(string(data))
	}
	req := httptest.NewRequest(method, path, r)
	req.Host = "127.0.0.1:8731"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	res := result{code: w.Code, hdr: w.Header(), raw: w.Body.String()}
	_ = json.Unmarshal(w.Body.Bytes(), &res.body)
	return res
}

func (e *env) do(method, path string, body any) result {
	e.t.Helper()
	return e.call(e.api, method, path, body)
}

func (e *env) want(r result, code int, errCode string) {
	e.t.Helper()
	if r.code != code || (errCode != "" && r.body["error"] != errCode) {
		e.t.Fatalf("got %d %s, want %d %s", r.code, r.raw, code, errCode)
	}
}

const testPIN = "2468"

func (e *env) onboard() {
	e.t.Helper()
	r := e.do("POST", "/v1/onboarding", map[string]string{
		"mode": "home", "language": "hi", "device_name": "Ravi's PC", "guardian_pin": testPIN,
	})
	e.want(r, 200, "")
}

func (e *env) putPolicy(p map[string]any) result {
	e.t.Helper()
	p["version"] = 1
	return e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": p})
}

func TestStateBeforeOnboarding(t *testing.T) {
	e := newEnv(t)
	r := e.call(e.admin, "GET", "/v1/state", nil)
	e.want(r, 200, "")
	b := r.body
	if b["onboarded"] != false || b["linked"] != false || b["now_allowed"] != true || b["dashboard_url"] != nil ||
		b["mode"] != "home" || b["language"] != "en" || b["next_change"] != nil {
		t.Errorf("state %s", r.raw)
	}
	if id, _ := b["device_id"].(string); len(id) != 36 {
		t.Errorf("device id %v", b["device_id"])
	}
	pol, _ := b["policy"].(map[string]any)
	if pol["version"] != 1.0 || pol["safe_search"] != true {
		t.Errorf("policy %v", pol)
	}
	if r.hdr.Get("Cache-Control") != "no-store" {
		t.Error("no Cache-Control")
	}
}

func TestOnboarding(t *testing.T) {
	e := newEnv(t)
	bad := []map[string]string{
		{"mode": "office", "language": "en", "device_name": "PC", "guardian_pin": testPIN},
		{"mode": "home", "language": "fr", "device_name": "PC", "guardian_pin": testPIN},
		{"mode": "home", "language": "en", "device_name": "", "guardian_pin": testPIN},
		{"mode": "home", "language": "en", "device_name": strings.Repeat("x", 65), "guardian_pin": testPIN},
		{"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": "12"},
	}
	e.want(e.do("POST", "/v1/onboarding", map[string]string{
		"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": "1234"}), 400, "weak_pin")
	for _, b := range bad {
		e.want(e.do("POST", "/v1/onboarding", b), 400, "")
	}
	e.onboard()
	r := e.do("GET", "/v1/state", nil)
	if r.body["onboarded"] != true || r.body["language"] != "hi" || r.body["device_name"] != "Ravi's PC" {
		t.Errorf("state %s", r.raw)
	}
	if strings.Contains(r.raw, "pbkdf2") || strings.Contains(r.raw, "pin_hash") || strings.Contains(r.raw, testPIN) {
		t.Errorf("state leaks the PIN hash: %s", r.raw)
	}
	data, _ := os.ReadFile(filepath.Join(e.dir, state.StateFile))
	if strings.Contains(string(data), `"`+testPIN+`"`) || !strings.Contains(string(data), "pbkdf2-sha256$") {
		t.Error("state file does not hold a PIN hash only")
	}
	e.want(e.do("POST", "/v1/onboarding", map[string]string{
		"mode": "school", "language": "en", "device_name": "X", "guardian_pin": "8642"}), 409, "already_onboarded")

	// Survives a restart, with the same device id.
	id := e.call(e.admin, "GET", "/v1/state", nil).body["device_id"]
	e.start()
	r = e.call(e.admin, "GET", "/v1/state", nil)
	if r.body["onboarded"] != true || r.body["device_id"] != id {
		t.Errorf("after restart %s", r.raw)
	}
}

func TestUnreadableStateFailsClosed(t *testing.T) {
	for name, data := range map[string]string{"garbage": "{not json", "bad policy": `{"schema":1,"policy":{"version":9}}`} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			path := filepath.Join(e.dir, state.StateFile)
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
			e.start()
			e.want(e.do("POST", "/v1/onboarding", map[string]string{
				"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": "8642"}), 409, "already_onboarded")
			r := e.do("GET", "/v1/state", nil)
			if r.body["now_allowed"] != false || r.body["blocked_reason"] != "state_error" {
				t.Errorf("state %s", r.raw)
			}
			e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": "8642", "minutes": 30}), 503, "state_error")
			ctx := context.Background()
			e.d.Tick(ctx)
			e.clock.Advance(10 * time.Minute)
			e.d.Tick(ctx)
			if d, _ := e.fake.Last(); !d.Blocked || e.fake.PowerOffs() != 0 {
				t.Errorf("blocked %v, power offs %d", d.Blocked, e.fake.PowerOffs())
			}
			if got, _ := os.ReadFile(path); string(got) != data {
				t.Error("unreadable state file overwritten")
			}
		})
	}
}

func TestNewerStateUsedReadOnly(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	path := filepath.Join(e.dir, state.StateFile)
	data, _ := os.ReadFile(path)
	newer := strings.Replace(string(data), `"schema": 1`, `"schema": 2`, 1)
	if err := os.WriteFile(path, []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	e.start()
	r := e.do("GET", "/v1/state", nil)
	if r.body["onboarded"] != true || r.body["now_allowed"] != true {
		t.Errorf("state %s", r.raw)
	}
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 30}), 200, "")
	if got, _ := os.ReadFile(path); string(got) != newer {
		t.Error("newer state file overwritten")
	}
}

func TestRequestChecks(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("GET", "/v1/state", nil)
	req.Host = "evil.example.com"
	w := httptest.NewRecorder()
	e.api.ServeHTTP(w, req)
	if w.Code != 403 || !strings.Contains(w.Body.String(), "forbidden_host") {
		t.Errorf("rebinding host: %d %s", w.Code, w.Body)
	}
	e.want(e.call(e.api, "GET", "/v1/state", nil, "Origin", "https://evil.example.com"), 403, "forbidden_origin")
	e.want(e.call(e.api, "GET", "/v1/state", nil, "Origin", "http://127.0.0.1:8730"), 200, "")

	req = httptest.NewRequest("POST", "/v1/onboarding", strings.NewReader(`{}`))
	req.Host = "127.0.0.1:8731"
	req.Header.Set("Content-Type", "text/plain")
	w = httptest.NewRecorder()
	e.api.ServeHTTP(w, req)
	if w.Code != 415 {
		t.Errorf("text/plain write: %d", w.Code)
	}
	e.want(e.do("DELETE", "/v1/state", nil), 405, "method_not_allowed")
	e.want(e.do("GET", "/v1/nope", nil), 404, "not_found")
	e.want(e.do("POST", "/v1/onboarding", map[string]any{"mode": 5}), 400, "bad_request")
	big := map[string]string{"device_name": strings.Repeat("x", MaxBodyBytes)}
	e.want(e.do("POST", "/v1/onboarding", big), 413, "too_large")
}

func TestPINChecksAndLockout(t *testing.T) {
	e := newEnv(t)
	pol := map[string]any{"version": 1, "exam_mode": true}
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": pol}), 409, "not_onboarded")
	e.onboard()
	e.want(e.do("PUT", "/v1/policy", map[string]any{"policy": pol}), 401, "pin_required")
	for i := 0; i < pin.FreeTries; i++ {
		r := e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": "0000", "policy": pol})
		e.want(r, 403, "pin_wrong")
		if r.body["attempts_left"] != float64(pin.FreeTries-1-i) {
			t.Errorf("attempt %d: %s", i, r.raw)
		}
	}
	r := e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": pol})
	e.want(r, 429, "rate_limited")
	if r.hdr.Get("Retry-After") == "" || r.body["retry_after"] == nil {
		t.Errorf("no retry_after: %s", r.raw)
	}
	// The lockout survives a restart.
	e.start()
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": pol}), 429, "rate_limited")
	// The admin socket needs no PIN.
	e.want(e.call(e.admin, "PUT", "/v1/policy", map[string]any{"policy": pol}), 200, "")
	e.clock.Advance(31 * time.Second)
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": pol}), 200, "")
	// A right PIN resets the count.
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": "0000", "policy": pol}), 403, "pin_wrong")
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN, "policy": pol}), 200, "")
}

func TestPINCheck(t *testing.T) {
	e := newEnv(t)
	e.want(e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN}), 409, "not_onboarded")
	e.onboard()
	r := e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": testPIN})
	if r.code != 204 || r.raw != "" {
		t.Errorf("right PIN: %d %q", r.code, r.raw)
	}
	e.want(e.do("POST", "/v1/pin/check", map[string]string{"guardian_pin": "1111"}), 403, "pin_wrong")
	e.want(e.do("POST", "/v1/pin/check", map[string]string{}), 401, "pin_required")
}

func TestChangePIN(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.do("POST", "/v1/pin", map[string]string{"guardian_pin": testPIN, "new_pin": "1"}), 400, "bad_pin")
	e.want(e.do("POST", "/v1/pin", map[string]string{"guardian_pin": testPIN, "new_pin": "97531"}), 200, "")
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 15}), 403, "pin_wrong")
	// Forgotten PIN: root resets it on the admin socket.
	e.want(e.call(e.admin, "POST", "/v1/pin", map[string]string{"new_pin": "1357"}), 200, "")
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": "1357", "minutes": 15}), 200, "")
}

func TestPolicyValidation(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 0}), 400, "bad_policy")
	e.want(e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": []string{"funday"}, "start": "06:00", "end": "07:00"}}}), 400, "bad_policy")
	e.want(e.do("PUT", "/v1/policy", map[string]any{"guardian_pin": testPIN}), 400, "bad_policy")
}

func TestRunHoursBlockAndPowerOff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.onboard()
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); d.Blocked || !d.InstallLocked || !d.FamilyDNS {
		t.Fatalf("default enforcement %+v", d)
	}
	// Friday 10:00 is outside these hours.
	r := e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": []string{"fri"}, "start": "16:00", "end": "18:00"}}})
	e.want(r, 200, "")
	if r.body["now_allowed"] != false || r.body["blocked_reason"] != "run_hours" || r.body["next_change"] != "2026-12-25T16:00:00+05:30" {
		t.Errorf("state %s", r.raw)
	}
	e.d.Tick(ctx)
	d, _ := e.fake.Last()
	if !d.Blocked {
		t.Fatal("not blocked")
	}
	if bl, _ := d.Browser["URLBlocklist"].([]string); !slices.Contains(bl, "*") {
		t.Errorf("browser policy while blocked %v", d.Browser)
	}
	r = e.do("GET", "/v1/state", nil)
	if r.body["shutdown_at"] != "2026-12-25T10:05:00+05:30" {
		t.Errorf("shutdown_at %v", r.body["shutdown_at"])
	}
	e.clock.Advance(4 * time.Minute)
	e.d.Tick(ctx)
	if e.fake.PowerOffs() != 0 {
		t.Fatal("powered off during the grace period")
	}
	e.clock.Advance(time.Minute)
	e.d.Tick(ctx)
	e.d.Tick(ctx)
	if e.fake.PowerOffs() != 1 {
		t.Fatalf("power offs %d, want 1", e.fake.PowerOffs())
	}

	// A guardian adds time on the blocked page.
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 0}), 400, "bad_minutes")
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 241}), 400, "bad_minutes")
	r = e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 30})
	e.want(r, 200, "")
	if r.body["now_allowed"] != true || r.body["next_change"] != "2026-12-25T10:35:00+05:30" {
		t.Errorf("after extend %s", r.raw)
	}
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); d.Blocked {
		t.Error("still blocked after extra time")
	}
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 120}), 200, "")
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 91}), 409, "extend_limit")
	e.want(e.do("POST", "/v1/extend", map[string]any{"guardian_pin": testPIN, "minutes": 90}), 200, "")
}

func TestNotEnforcedBeforeOnboarding(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.want(e.call(e.admin, "PUT", "/v1/policy", map[string]any{"policy": map[string]any{"version": 1,
		"run_hours": []map[string]any{{"days": []string{"sat"}, "start": "16:00", "end": "18:00"}}}}), 200, "")
	e.d.Tick(ctx)
	e.clock.Advance(10 * time.Minute)
	e.d.Tick(ctx)
	if d, _ := e.fake.Last(); d.Blocked || e.fake.PowerOffs() != 0 {
		t.Error("setup was blocked")
	}
}

func TestDailyLimitCountsActiveTime(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 1}), 200, "")
	e.d.Tick(ctx)
	e.fake.SetActive(false)
	for range 4 {
		e.clock.Advance(15 * time.Second)
		e.d.Tick(ctx)
	}
	if r := e.do("GET", "/v1/state", nil); r.body["used_minutes_today"] != 0.0 || r.body["now_allowed"] != true {
		t.Fatalf("idle time counted: %s", r.raw)
	}
	e.fake.SetActive(true)
	for range 4 {
		e.clock.Advance(15 * time.Second)
		e.d.Tick(ctx)
	}
	r := e.do("GET", "/v1/state", nil)
	if r.body["used_minutes_today"] != 1.0 || r.body["now_allowed"] != false || r.body["blocked_reason"] != "daily_limit" ||
		r.body["time_left_minutes"] != 0.0 || r.body["next_change"] != "2026-12-26T00:00:00+05:30" {
		t.Errorf("after a minute: %s", r.raw)
	}
	// A long gap (suspend) is not counted.
	e.clock.Advance(14 * time.Hour)
	e.d.Tick(ctx)
	r = e.do("GET", "/v1/state", nil)
	if r.body["used_minutes_today"] != 0.0 || r.body["now_allowed"] != true {
		t.Errorf("next day: %s", r.raw)
	}
	data, _ := os.ReadFile(filepath.Join(e.dir, state.StateFile))
	if !strings.Contains(string(data), `"2026-12-25": 60`) {
		t.Errorf("usage not saved: %s", data)
	}
}

func TestAppsAllowed(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	check := func(app string, allowed bool, reason any) {
		t.Helper()
		r := e.do("GET", "/v1/apps/allowed?app="+app, nil)
		e.want(r, 200, "")
		if r.body["app"] != app || r.body["allowed"] != allowed || r.body["reason"] != reason {
			t.Errorf("%s: %s", app, r.raw)
		}
	}
	check("khoj-tutor", true, nil)
	check("steam", false, "not_listed")
	e.want(e.do("GET", "/v1/apps/allowed?app=Bad%20App", nil), 400, "bad_app")
	e.want(e.do("GET", "/v1/apps/allowed", nil), 400, "bad_app")
	e.want(e.putPolicy(map[string]any{"exam_mode": true}), 200, "")
	check("khoj-tutor", false, "exam_mode")
	check("khoj-browser", true, nil)
	e.want(e.putPolicy(map[string]any{"run_hours": []map[string]any{{"days": []string{"sun"}, "start": "16:00", "end": "18:00"}}}), 200, "")
	check("khoj-browser", false, "time_over")
}
