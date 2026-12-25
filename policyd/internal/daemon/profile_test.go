// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func useProfile(t *testing.T, body string) {
	t.Helper()
	if ProfilePath == "/run/khoj/profile.json" {
		ProfilePath = filepath.Join(t.TempDir(), "profile.json")
		t.Cleanup(func() { ProfilePath = "/run/khoj/profile.json" })
	}
	if body == "" {
		_ = os.Remove(ProfilePath)
		return
	}
	if err := os.WriteFile(ProfilePath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A child's desktop session (khoj-desktop.service, reported with source
// "session") uses up that child's minutes and brings the time-over screen;
// another child still has their own day, and the picker and the Parent
// corner use nobody's time.
func TestDesktopSessionUsesTheDay(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	useProfile(t, `{"schema":1,"profile":"asha","user":"kp-asha","kind":"student","name":"Asha"}`)
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 2}), 200, "")
	e.fake.SetActive(true)
	e.tickFor(src, 0)

	e.focusFor(src, FocusSession, "khoj-books", time.Minute)
	r := e.do("GET", "/v1/state", nil)
	if r.body["used_minutes_today"] != 1.0 || r.body["now_allowed"] != true {
		t.Fatalf("after a minute in the desktop: %s", r.raw)
	}
	e.focusFor(src, FocusSession, "khoj-books", time.Minute+15*time.Second)
	r = e.do("GET", "/v1/state", nil)
	if r.body["used_minutes_today"] != 2.0 || r.body["now_allowed"] != false || r.body["blocked_reason"] != "daily_limit" {
		t.Fatalf("after two minutes: %s", r.raw)
	}
	if d, _ := e.fake.Last(); !d.Blocked {
		t.Error("time over, but the session is not blocked")
	}

	// Another child has their own day.
	useProfile(t, `{"schema":1,"profile":"ravi","user":"kp-ravi","kind":"student"}`)
	e.tickFor(src, 30*time.Second)
	if r := e.do("GET", "/v1/state", nil); r.body["now_allowed"] != true || r.body["used_minutes_today"] != 0.0 {
		t.Errorf("second child: %s", r.raw)
	}

	// The picker and the Parent corner count for nobody.
	e.d.mu.Lock()
	before := e.d.st.UsageSeconds["2026-12-25"]
	e.d.mu.Unlock()
	for _, body := range []string{
		`{"schema":1,"profile":null,"user":"khoj-greeter"}`,
		`{"schema":1,"profile":"parent","user":"kp-parent","kind":"parent"}`,
	} {
		useProfile(t, body)
		e.tickFor(src, time.Minute)
		if r := e.do("GET", "/v1/state", nil); r.body["now_allowed"] != true {
			t.Errorf("%s: %s", body, r.raw)
		}
	}
	e.d.mu.Lock()
	after := e.d.st.UsageSeconds["2026-12-25"]
	per := e.d.st.ProfileUsageSeconds["2026-12-25"]
	e.d.mu.Unlock()
	if after != before {
		t.Errorf("picker or parent time counted: %d then %d", before, after)
	}
	if per["asha"] < 120 || per["asha"] > 135 || per["ravi"] < 30 || per["ravi"] > 45 || len(per) != 2 {
		t.Errorf("per profile %v", per)
	}
}

// Without khoj-profiles' file the computer's day counts, as before.
func TestNoProfilesCountsTheComputer(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	useProfile(t, "")
	e.onboard()
	e.want(e.putPolicy(map[string]any{"daily_limit_minutes": 1}), 200, "")
	e.fake.SetActive(true)
	e.tickFor(src, 0)
	e.tickFor(src, time.Minute+15*time.Second)
	if r := e.do("GET", "/v1/state", nil); r.body["now_allowed"] != false || r.body["blocked_reason"] != "daily_limit" {
		t.Errorf("no profiles: %s", r.raw)
	}
}
