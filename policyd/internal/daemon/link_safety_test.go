// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"strings"
	"testing"
)

// Security review D1, the device's side.
func TestDeviceIDOnlyOnTheAdminSocket(t *testing.T) {
	e := newEnv(t)
	if r := e.do("GET", "/v1/state", nil); strings.Contains(r.raw, "device_id") {
		t.Errorf("TCP state has the device id: %s", r.raw)
	}
	r := e.do("POST", "/v1/onboarding", map[string]string{
		"mode": "home", "language": "en", "device_name": "PC", "guardian_pin": testPIN})
	e.want(r, 200, "")
	if strings.Contains(r.raw, "device_id") {
		t.Errorf("onboarding answer has the device id: %s", r.raw)
	}
	if r := e.call(e.admin, "GET", "/v1/state", nil); r.body["device_id"] != e.d.deviceID {
		t.Errorf("admin state: %s", r.raw)
	}
}

func TestRevokedLinkIsShownToTheGuardian(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	ctx := context.Background()
	e.onboard()
	link := func() {
		t.Helper()
		e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	}
	link()
	_ = e.d.Poll(ctx)
	f.set(func(f *fakeDashboard) { f.revoked = true })
	_ = e.d.Poll(ctx)
	r := e.do("GET", "/v1/state", nil)
	if r.body["linked"] != false {
		t.Fatalf("still linked: %s", r.raw)
	}
	events, _ := r.body["events"].([]any)
	found := false
	for _, ev := range events {
		if m, _ := ev.(map[string]any); m["kind"] == "link_lost" {
			found = true
		}
	}
	if !found {
		t.Errorf("no link_lost event: %s", r.raw)
	}
	// Linked again: the event stays on the computer.
	f.set(func(f *fakeDashboard) { f.revoked = false })
	link()
	_ = e.d.Poll(ctx)
	f.set(func(f *fakeDashboard) {
		for _, ev := range f.events {
			if strings.Contains(ev, "link_lost") {
				t.Errorf("link_lost sent to the dashboard: %s", ev)
			}
		}
	})
	// The guardian clears it like any event.
	r = e.do("POST", "/v1/events/clear", map[string]string{"guardian_pin": testPIN})
	e.want(r, 200, "")
	if strings.Contains(r.raw, "link_lost") {
		t.Errorf("not cleared: %s", r.raw)
	}
}
