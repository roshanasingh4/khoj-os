// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// fakeDashboard is a self-hosted dashboard with the claim, enrol, policy,
// usage and unenrol endpoints.
type fakeDashboard struct {
	t   *testing.T
	srv *httptest.Server

	mu          sync.Mutex
	claimState  string
	claimDevice map[string]string
	badSecrets  int
	policy      string
	etag        string
	revoked     bool
	notModified int
	usage       []string
	unenrolled  chan string
}

const deviceToken = "dev-token-0123456789abcdefghijklmnopqrstuvw"

func newFakeDashboard(t *testing.T) *fakeDashboard {
	f := &fakeDashboard{t: t, claimState: "waiting", unenrolled: make(chan string, 1),
		policy: `{"version":1,"exam_mode":true,"exam_sites":["*.forms.example.com"]}`, etag: `"p1"`}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeDashboard) set(fn func(f *fakeDashboard)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *fakeDashboard) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	reply := func(status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	authed := r.Header.Get("Authorization") == "Bearer "+deviceToken && !f.revoked
	switch r.Method + " " + r.URL.Path {
	case "POST /api/devices/claim/start":
		_ = json.NewDecoder(r.Body).Decode(&f.claimDevice)
		reply(201, map[string]any{"claim_token": "claim-1", "qr_url": f.srv.URL + "/link?c=claim-1",
			"expires_at": time.Now().Add(10 * time.Minute).UTC().Format(time.RFC3339)})
	case "GET /api/devices/claim/status":
		if r.URL.Query().Get("c") != "claim-1" {
			reply(404, map[string]string{"error": "not_found"})
			return
		}
		sum := sha256.Sum256([]byte(r.Header.Get(dashboard.ClaimSecretHeader)))
		if hex.EncodeToString(sum[:]) != f.claimDevice["claim_secret_sha256"] {
			f.badSecrets++
			reply(403, map[string]string{"error": "forbidden"})
			return
		}
		out := map[string]any{"state": f.claimState}
		if f.claimState == "linked" {
			out["device_token"] = deviceToken
		}
		reply(200, out)
	case "POST /api/v1/enroll":
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["pairing_code"] != "ABCDEFGH" || req["platform"] != "linux" {
			reply(404, map[string]string{"error": "code_invalid"})
			return
		}
		reply(201, map[string]any{"device_id": "srv-1", "device_token": deviceToken, "server_name": "Sunrise School"})
	case "GET /api/devices/policy":
		if !authed {
			reply(401, map[string]string{"error": "unauthorized"})
			return
		}
		if r.Header.Get("If-None-Match") == f.etag {
			f.notModified++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", f.etag)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, f.policy)
	case "POST /api/devices/usage":
		if !authed {
			reply(401, map[string]string{"error": "unauthorized"})
			return
		}
		b, _ := io.ReadAll(r.Body)
		f.usage = append(f.usage, string(b))
		w.WriteHeader(http.StatusNoContent)
	case "POST /api/v1/unenroll":
		f.unenrolled <- r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	default:
		reply(404, map[string]string{"error": "not_found"})
	}
}

func TestLinkWithPairingCode(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	ctx := context.Background()
	e.onboard()
	link := func(code string) result {
		return e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": code})
	}
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": "http://dash.example.com", "pairing_code": "ABCD-EFGH"}), 400, "bad_dashboard_url")
	e.want(link("nope"), 400, "bad_pairing_code")
	e.want(link("ZZZZ-ZZZZ"), 404, "code_invalid")
	e.want(e.do("POST", "/v1/link/code", map[string]string{"dashboard_url": f.srv.URL, "pairing_code": "ABCD-EFGH"}), 401, "pin_required")
	r := link("abcd-efgh")
	e.want(r, 200, "")
	if r.body["state"] != "linked" || r.body["server_name"] != "Sunrise School" {
		t.Errorf("link reply %s", r.raw)
	}
	e.want(link("abcd-efgh"), 409, "linked")

	r = e.do("GET", "/v1/state", nil)
	if r.body["linked"] != true || r.body["dashboard_url"] != f.srv.URL || r.body["server_name"] != "Sunrise School" {
		t.Errorf("state %s", r.raw)
	}
	fi, err := os.Stat(filepath.Join(e.dir, state.TokenFile))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("token file: %v %v", fi, err)
	}
	if e.do("GET", "/v1/link/status", nil).body["state"] != "linked" {
		t.Error("link status not linked")
	}

	// Policy polling with ETag; the dashboard's policy replaces the local one.
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	r = e.do("GET", "/v1/state", nil)
	if pol := r.body["policy"].(map[string]any); pol["exam_mode"] != true {
		t.Errorf("policy not applied: %s", r.raw)
	}
	e.clock.Advance(5 * time.Minute)
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeDashboard) {
		if f.notModified != 1 {
			t.Errorf("If-None-Match not sent: %d 304s", f.notModified)
		}
		if len(f.usage) != 1 {
			t.Errorf("usage reports %d, want 1 (hourly)", len(f.usage))
		} else if want := `{"days":[{"date":"2026-12-25","minutes":0}],"schema":1}`; f.usage[0] != want+"\n" && f.usage[0] != want {
			t.Errorf("usage %s", f.usage[0])
		}
	})
	// Local policy changes are refused while linked.
	e.want(e.putPolicy(map[string]any{"exam_mode": false}), 409, "linked")

	// Offline: the last policy stays.
	f.srv.Close()
	if err := e.d.Poll(ctx); err == nil {
		t.Error("poll of a closed dashboard succeeded")
	}
	if pol := e.do("GET", "/v1/state", nil).body["policy"].(map[string]any); pol["exam_mode"] != true {
		t.Error("policy lost while offline")
	}
}

func TestUsageReportSendsDaysSinceLastReport(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	ctx := context.Background()
	e.onboard()
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.d.mu.Lock()
	e.d.st.UsageSeconds["2026-12-23"] = 600
	e.d.st.UsageSeconds["2026-12-25"] = 125
	e.d.mu.Unlock()
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	e.clock.Advance(24 * time.Hour)
	e.d.mu.Lock()
	e.d.st.UsageSeconds["2026-12-26"] = 3000
	e.d.mu.Unlock()
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeDashboard) {
		if len(f.usage) != 2 {
			t.Fatalf("reports %q", f.usage)
		}
		if !strings.Contains(f.usage[0], `{"date":"2026-12-23","minutes":10},{"date":"2026-12-25","minutes":2}`) {
			t.Errorf("first report %s", f.usage[0])
		}
		if !strings.Contains(f.usage[1], `"days":[{"date":"2026-12-25","minutes":2},{"date":"2026-12-26","minutes":50}]`) {
			t.Errorf("second report %s", f.usage[1])
		}
	})
}

func TestRevokedTokenUnlinks(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	if err := e.d.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeDashboard) { f.revoked = true })
	_ = e.d.Poll(context.Background())
	r := e.do("GET", "/v1/state", nil)
	if r.body["linked"] != false {
		t.Errorf("still linked: %s", r.raw)
	}
	if pol := r.body["policy"].(map[string]any); pol["exam_mode"] != true {
		t.Error("last policy dropped on unlink")
	}
	if _, err := os.Stat(filepath.Join(e.dir, state.TokenFile)); !os.IsNotExist(err) {
		t.Error("token file left")
	}
}

func TestUnlink(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	e.want(e.do("POST", "/v1/unlink", map[string]string{"guardian_pin": testPIN}), 409, "not_linked")
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.want(e.do("POST", "/v1/unlink", map[string]string{"guardian_pin": "0000"}), 403, "pin_wrong")
	r := e.do("POST", "/v1/unlink", map[string]string{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if r.body["linked"] != false || r.body["dashboard_url"] != nil {
		t.Errorf("after unlink %s", r.raw)
	}
	select {
	case auth := <-f.unenrolled:
		if auth != "Bearer "+deviceToken {
			t.Errorf("unenroll auth %q", auth)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("dashboard not told")
	}
	if e.do("GET", "/v1/link/status", nil).body["state"] != "idle" {
		t.Error("link status not idle")
	}
	// Local policy works again.
	e.want(e.putPolicy(map[string]any{}), 200, "")
}

func waitLinkState(t *testing.T, e *env, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if s := e.do("GET", "/v1/link/status", nil).body["state"]; s == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("link state never became %s (now %v)", want, e.do("GET", "/v1/link/status", nil).body["state"])
}

func TestLinkWithQR(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	if e.do("GET", "/v1/link/status", nil).body["state"] != "idle" {
		t.Error("not idle before linking")
	}
	r := e.do("POST", "/v1/link/start", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL + "/"})
	e.want(r, 200, "")
	if r.body["qr_payload"] != f.srv.URL+"/link?c=claim-1" || !strings.HasPrefix(r.body["pairing_hint"].(string), "127.0.0.1:") {
		t.Errorf("link start %s", r.raw)
	}
	if _, err := time.Parse(time.RFC3339, r.body["expires_at"].(string)); err != nil {
		t.Errorf("expires_at: %v", err)
	}
	f.set(func(f *fakeDashboard) {
		if f.claimDevice["device_id"] != e.d.deviceID || f.claimDevice["device_name"] != "Ravi's PC" {
			t.Errorf("claim body %v", f.claimDevice)
		}
	})
	waitLinkState(t, e, "waiting")
	f.set(func(f *fakeDashboard) { f.claimState = "linked" })
	waitLinkState(t, e, "linked")
	r = e.do("GET", "/v1/state", nil)
	if r.body["linked"] != true || r.body["dashboard_url"] != f.srv.URL {
		t.Errorf("state %s", r.raw)
	}
	if tok, _ := (state.Store{Dir: e.dir}).Token(); tok != deviceToken {
		t.Errorf("token %q", tok)
	}
	if err := e.d.Poll(context.Background()); err != nil {
		t.Errorf("poll with QR token: %v", err)
	}
	f.set(func(f *fakeDashboard) {
		if f.badSecrets != 0 {
			t.Errorf("%d claim status calls without the right secret", f.badSecrets)
		}
	})
}

func TestLinkWithQRExpires(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	f.set(func(f *fakeDashboard) { f.claimState = "expired" })
	e.want(e.do("POST", "/v1/link/start", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL}), 200, "")
	waitLinkState(t, e, "expired")
	if e.do("GET", "/v1/state", nil).body["linked"] != false {
		t.Error("linked after expiry")
	}
}

func TestLinkWithQRTimesOut(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	e.want(e.do("POST", "/v1/link/start", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL}), 200, "")
	waitLinkState(t, e, "waiting")
	e.clock.Advance(MaxClaimTime + time.Minute)
	waitLinkState(t, e, "expired")
}

func TestLinkStartDashboardDown(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	e.onboard()
	f.srv.Close()
	e.want(e.do("POST", "/v1/link/start", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL}), 502, "dashboard_unreachable")
}
