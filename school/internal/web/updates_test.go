// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A lab's update channel: stable by default, beta allowed, canary only
// behind the advanced setting (and turning that off moves labs to beta).
func TestLabChannel(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	lab, _ := e.st.Lab(f.org, f.lab)
	if lab.Channel != "stable" {
		t.Fatalf("a new lab's channel is %q, want stable", lab.Channel)
	}
	b := e.browser()
	b.login(f.emails["lab"])
	_, page := b.get("/updates")
	if strings.Contains(page, `<option value="canary"`) {
		t.Fatal("canary offered without the advanced setting")
	}
	if !strings.Contains(page, `<option value="beta"`) || !strings.Contains(page, `action="/updates/canary"`) {
		t.Fatal("beta or the advanced setting missing")
	}
	save := func(ch string) int {
		code, _ := b.post("/updates/labs/"+itoa(f.lab), url.Values{"channel": {ch}, "ring": {"1"}})
		return code
	}
	if code := save("canary"); code != 400 {
		t.Fatalf("canary without the setting: %d", code)
	}
	if code := save("beta"); code != 303 {
		t.Fatalf("beta: %d", code)
	}
	if lab, _ = e.st.Lab(f.org, f.lab); lab.Channel != "beta" {
		t.Fatalf("channel %q", lab.Channel)
	}
	// The setting is for whoever manages updates, not teachers.
	teacher := e.browser()
	teacher.login(f.emails["teacher"])
	if code, _ := teacher.post("/updates/canary", url.Values{"canary": {"1"}}); code != 404 {
		t.Fatalf("a teacher changed the advanced setting: %d", code)
	}
	if code, _ := b.post("/updates/canary", url.Values{"canary": {"1"}}); code != 303 {
		t.Fatalf("canary on: %d", code)
	}
	if _, page = b.get("/updates"); !strings.Contains(page, `<option value="canary"`) {
		t.Fatal("canary not offered after the setting")
	}
	if code := save("canary"); code != 303 {
		t.Fatalf("canary with the setting: %d", code)
	}
	if s, out, _ := e.api("GET", "config", f.token, nil); s != 200 || out["policy"].(map[string]any)["update_channel"] != "canary" {
		t.Fatalf("config channel: %d %v", s, out["policy"])
	}
	// Off again: the lab goes to beta, and the computers are told.
	if code, _ := b.post("/updates/canary", url.Values{}); code != 303 {
		t.Fatalf("canary off: %d", code)
	}
	if lab, _ = e.st.Lab(f.org, f.lab); lab.Channel != "beta" {
		t.Fatalf("after turning canary off the lab is on %q", lab.Channel)
	}
	if _, out, _ := e.api("GET", "config", f.token, nil); out["policy"].(map[string]any)["update_channel"] != "beta" {
		t.Fatalf("config channel after: %v", out["policy"])
	}
}

// Each computer's update status from its last report: version and
// channel, status, last check; in English and Hindi.
func TestUpdateStatusColumn(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	b := e.browser()
	b.login(f.emails["admin"])
	if _, page := b.get("/devices"); !strings.Contains(page, "No report yet") {
		t.Fatal("a computer that never reported does not say so")
	}
	body := map[string]any{"schema": 1, "channel": "stable", "version": "2026.12.2", "commit": "c0ffee", "state": "staged",
		"staged_version": "2026.12.3", "updated_at": "2026-12-23T03:50:00Z", "checked_at": "2026-12-23T03:45:00Z"}
	if s, _, _ := e.api("POST", "update-status", f.token, body); s != 204 {
		t.Fatalf("update-status: %d", s)
	}
	dv, _ := e.st.Device(f.org, f.device)
	if dv.Staged != "2026.12.3" || dv.Checked.UTC().Format("15:04") != "03:45" {
		t.Fatalf("stored: staged %q checked %v", dv.Staged, dv.Checked)
	}
	for _, p := range []string{"/devices", "/updates", "/labs/" + itoa(f.lab), "/devices/" + itoa(f.device)} {
		_, page := b.get(p)
		for _, want := range []string{"2026.12.2", "Stable", "Update ready, restarts when idle", "2026.12.3", "Checked "} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: %q missing", p, want)
			}
		}
	}
	// A report from a clock in the future is shown as now; a rollback is red.
	body["state"], body["checked_at"], body["staged_version"] = "rolled_back", "2030-01-01T00:00:00Z", nil
	e.api("POST", "update-status", f.token, body)
	if dv, _ = e.st.Device(f.org, f.device); dv.Checked.After(e.clock.Now()) {
		t.Fatalf("last check in the future: %v", dv.Checked)
	}
	hi := e.browser()
	u, _ := url.Parse(e.ts.URL)
	hi.c.Jar.SetCookies(u, []*http.Cookie{{Name: cookieLang, Value: "hi"}})
	hi.login(f.emails["admin"])
	_, page := hi.get("/devices")
	for _, want := range []string{"अपडेट", "पिछले संस्करण पर लौटा", "स्थिर", "जाँचा", `class="tag bad"`} {
		if !strings.Contains(page, want) {
			t.Errorf("hi /devices: %q missing", want)
		}
	}
}
