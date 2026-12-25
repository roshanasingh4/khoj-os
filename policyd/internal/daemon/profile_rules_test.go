// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeProfiles serves GET /v1/active on ProfilesSocket.
type fakeProfiles struct {
	mu     sync.Mutex
	answer string
	// usage answers GET /v1/usage; since is the last since= asked.
	usage, since string
}

func (f *fakeProfiles) set(s string) { f.mu.Lock(); f.answer = s; f.mu.Unlock() }

func serveProfiles(t *testing.T) *fakeProfiles {
	t.Helper()
	dir, err := os.MkdirTemp("", "kp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "p.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeProfiles{}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch r.URL.Path {
		case "/v1/active":
			w.Write([]byte(f.answer))
		case "/v1/usage":
			f.since = r.URL.Query().Get("since")
			w.Write([]byte(f.usage))
		default:
			http.NotFound(w, r)
		}
	})}
	go srv.Serve(l)
	old := ProfilesSocket
	ProfilesSocket = sock
	t.Cleanup(func() { srv.Close(); ProfilesSocket = old })
	return f
}

func active(id, kind string, pol map[string]any) string {
	pol["version"] = 1
	b, _ := json.Marshal(map[string]any{
		"profile": map[string]any{"id": id, "kind": kind}, "picker": false, "effective_policy": pol,
	})
	return string(b)
}

func browserJSON(e *env) string {
	d, _ := e.fake.Last()
	b, _ := json.Marshal(d.Browser)
	return string(b)
}

// While a profile is active, its own limit, hours, apps and sites are
// enforced; the device policy stays what /v1/state shows.
func TestProfileRulesEnforced(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	kp := serveProfiles(t)
	useProfile(t, `{"schema":1,"profile":"asha","user":"kp-asha","kind":"student"}`)
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 120, "blocked_sites": []string{"device.example"}}), 200, "")
	kp.set(active("asha", "student", map[string]any{
		"daily_limit_minutes": 1, "allowed_apps": []string{"khoj-browser", "khoj-books"},
		"blocked_sites": []string{"games.example"}, "family_filter": false,
	}))
	e.fake.SetActive(true)
	e.tickFor(src, 0)

	if b := browserJSON(e); !strings.Contains(b, "games.example") || !strings.Contains(b, "device.example") {
		t.Errorf("browser policy misses a blocked site: %s", b)
	}
	if r := e.do("GET", "/v1/apps/allowed?app=khoj-tutor", nil); r.body["allowed"] != false || r.body["reason"] != "not_listed" {
		t.Errorf("tutor for asha: %s", r.raw)
	}
	r := e.state()
	pol := r.body["policy"].(map[string]any)
	if pol["daily_limit_minutes"] != 120.0 || pol["family_filter"] != true {
		t.Errorf("/v1/state shows the profile's rules: %s", r.raw)
	}
	// A child's rules never turn the device's filter off.
	if d, _ := e.fake.Last(); !d.FamilyDNS {
		t.Error("the child's rules turned the family filter off")
	}

	e.focusFor(src, FocusShell, "khoj-books", time.Minute+15*time.Second)
	r = e.state()
	if r.body["now_allowed"] != false || r.body["blocked_reason"] != "daily_limit" {
		t.Fatalf("the child's 1-minute limit: %s", r.raw)
	}

	// The Parent corner: no limit, no student site rules.
	useProfile(t, `{"schema":1,"profile":"amma","user":"kp-amma","kind":"parent"}`)
	kp.set(active("amma", "parent", map[string]any{
		"daily_limit_minutes": 0, "blocked_sites": []string{}, "allowed_apps": []string{"khoj-browser", "khoj-tutor"},
	}))
	e.tickFor(src, 15*time.Second)
	if r := e.state(); r.body["now_allowed"] != true {
		t.Errorf("parent: %s", r.raw)
	}
	if b := browserJSON(e); strings.Contains(b, "device.example") {
		t.Errorf("parent gets the student's blocked sites: %s", b)
	}

	// An answer for someone else is not used: the device policy applies.
	useProfile(t, `{"schema":1,"profile":"ravi","user":"kp-ravi","kind":"student"}`)
	e.tickFor(src, 15*time.Second)
	if b := browserJSON(e); strings.Contains(b, "games.example") || !strings.Contains(b, "device.example") {
		t.Errorf("ravi got another profile's rules: %s", b)
	}
}

// When khoj-profiles stops answering, the last rules stay for a while, then
// the device policy applies.
func TestProfileRulesKeptBriefly(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	kp := serveProfiles(t)
	useProfile(t, `{"schema":1,"profile":"asha","user":"kp-asha","kind":"student"}`)
	e.onboard()
	kp.set(active("asha", "student", map[string]any{"blocked_sites": []string{"games.example"}}))
	e.fake.SetActive(true)
	e.tickFor(src, 0)
	kp.set("{")
	e.tickFor(src, 15*time.Second)
	if b := browserJSON(e); !strings.Contains(b, "games.example") {
		t.Errorf("rules dropped at once: %s", b)
	}
	e.d.prules.mu.Lock()
	e.d.prules.at = e.d.prules.at.Add(-profileRulesKeep)
	e.d.prules.mu.Unlock()
	e.tickFor(src, 15*time.Second)
	if b := browserJSON(e); strings.Contains(b, "games.example") {
		t.Errorf("rules kept too long: %s", b)
	}
}
