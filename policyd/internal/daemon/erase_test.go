// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// waitNoPendingErase waits until no dashboard is still to be asked to
// erase this computer, so the test does not end while the state file is
// being written.
func waitNoPendingErase(t *testing.T, e *env) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if e.d.eraseMu.TryLock() {
			e.d.mu.Lock()
			n := len(e.d.st.PendingErase)
			e.d.mu.Unlock()
			e.d.eraseMu.Unlock()
			if n == 0 {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("erase request still pending")
}

func onboardWithConsent(e *env) {
	e.t.Helper()
	e.want(e.do("POST", "/v1/onboarding", map[string]any{
		"mode": "home", "language": "hi", "device_name": "Ravi's PC", "guardian_pin": testPIN,
		"consent": map[string]string{"notice": "2026-12-v1", "language": "hi"},
	}), 200, "")
}

func TestOnboardingConsent(t *testing.T) {
	e := newEnv(t)
	for _, bad := range []map[string]string{{"notice": "", "language": "en"}, {"notice": "2026-12-v1", "language": "fr"},
		{"notice": "<b>", "language": "en"}} {
		e.want(e.do("POST", "/v1/onboarding", map[string]any{
			"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": testPIN, "consent": bad,
		}), 400, "bad_consent")
	}
	if c := e.do("GET", "/v1/state", nil).body["consent"]; c != nil {
		t.Fatalf("consent before onboarding: %v", c)
	}
	onboardWithConsent(e)
	c, _ := e.do("GET", "/v1/state", nil).body["consent"].(map[string]any)
	if c == nil || c["notice"] != "2026-12-v1" || c["language"] != "hi" || c["at"] != "2026-12-25T10:00:00+05:30" {
		t.Fatalf("consent %v", c)
	}
	st, err := state.Store{Dir: e.dir}.Load()
	if err != nil || st.Consent == nil || st.Consent.Notice != "2026-12-v1" {
		t.Fatalf("consent not saved: %+v %v", st.Consent, err)
	}
}

func TestOnboardingWithoutConsentStillWorks(t *testing.T) {
	e := newEnv(t)
	e.onboard() // an older setup screen sends no consent
	if c := e.do("GET", "/v1/state", nil).body["consent"]; c != nil {
		t.Fatalf("consent %v", c)
	}
}

func TestEraseLinked(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	f.set(func(f *fakeDashboard) { f.eraseOn = true })
	onboardWithConsent(e)
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.d.mu.Lock()
	e.d.st.UsageSeconds["2026-12-24"] = 3600
	e.d.st.UsageSeconds["2026-12-25"] = 1200
	e.d.mu.Unlock()

	e.want(e.do("POST", "/v1/erase", map[string]string{}), 401, "pin_required")
	e.want(e.do("POST", "/v1/erase", map[string]string{"guardian_pin": "0000"}), 403, "pin_wrong")
	r := e.do("POST", "/v1/erase", map[string]string{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if r.body["linked"] != false || r.body["consent"] != nil || r.body["device_name"] != state.ErasedDeviceName ||
		r.body["used_minutes_today"] != float64(0) || r.body["onboarded"] != true {
		t.Fatalf("after erase %s", r.raw)
	}
	select {
	case auth := <-f.erased:
		if auth != "Bearer "+deviceToken {
			t.Errorf("erase auth %q", auth)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("dashboard not asked to erase")
	}
	waitNoPendingErase(t, e)
	select {
	case <-f.unenrolled:
		t.Error("unenroll called although erase worked")
	default:
	}

	st, err := state.Store{Dir: e.dir}.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(st.UsageSeconds) != 0 || st.Consent != nil || st.Linked || st.DeviceName != state.ErasedDeviceName ||
		len(st.PendingErase) != 0 || st.PINHash == "" || !st.Onboarded {
		t.Fatalf("state after erase %+v", st)
	}
	// The PIN still works and the rules can be set locally.
	e.want(e.putPolicy(map[string]any{}), 200, "")
}

func TestEraseNotLinked(t *testing.T) {
	e := newEnv(t)
	onboardWithConsent(e)
	r := e.do("POST", "/v1/erase", map[string]string{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if r.body["consent"] != nil || r.body["device_name"] != state.ErasedDeviceName {
		t.Fatalf("after erase %s", r.raw)
	}
}

func TestEraseRetriesUntilDashboardAnswers(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	f.set(func(f *fakeDashboard) { f.eraseOn, f.eraseDown = true, true })
	onboardWithConsent(e)
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.want(e.do("POST", "/v1/erase", map[string]string{"guardian_pin": testPIN}), 200, "")

	// Wait for the first try to fail.
	deadline := time.Now().Add(5 * time.Second)
	for {
		var tries int
		f.set(func(f *fakeDashboard) { tries = f.eraseAttempts })
		if tries > 0 && e.d.eraseMu.TryLock() {
			e.d.eraseMu.Unlock()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no erase attempt")
		}
		time.Sleep(5 * time.Millisecond)
	}
	st, err := state.Store{Dir: e.dir}.Load()
	if err != nil || len(st.PendingErase) != 1 || st.PendingErase[0].DashboardURL != f.srv.URL {
		t.Fatalf("pending erase not kept: %+v %v", st.PendingErase, err)
	}

	// The next poll (the computer is no longer linked) asks again.
	f.set(func(f *fakeDashboard) { f.eraseDown = false })
	if err := e.d.Poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-f.erased:
	case <-time.After(5 * time.Second):
		t.Fatal("dashboard not asked again")
	}
	waitNoPendingErase(t, e)
	st, err = state.Store{Dir: e.dir}.Load()
	if err != nil || len(st.PendingErase) != 0 {
		t.Fatalf("pending erase left: %+v %v", st.PendingErase, err)
	}
}

func TestUnlinkAsksDashboardToErase(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	f.set(func(f *fakeDashboard) { f.eraseOn = true })
	e.onboard()
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	e.want(e.do("POST", "/v1/unlink", map[string]string{"guardian_pin": testPIN}), 200, "")
	select {
	case <-f.erased:
	case <-time.After(5 * time.Second):
		t.Fatal("dashboard not asked to erase on unlink")
	}
	waitNoPendingErase(t, e)
	// Unlinking keeps the computer's data on the computer.
	if e.do("GET", "/v1/state", nil).body["device_name"] != "Ravi's PC" {
		t.Error("unlink changed the name")
	}
}
