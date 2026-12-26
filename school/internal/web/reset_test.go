// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// A computer about to be reset to factory settings tells the school
// (policyd's notice: the ownership mode and the time, nothing about
// students). The school records it, shows it on the computer, its row
// and its lab's history, and marks it as needing to join again.
func TestFactoryReset(t *testing.T) {
	e := newEnv(t)
	f := e.fixture("North School")
	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"schema": 1, "ownership": "school_lab", "reset_at": e.clock.Now().Add(-time.Minute).UTC().Format(time.RFC3339)}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	// Device auth, like the other calls; and only the agreed fields.
	if s, _, _ := e.api("POST", "factory-reset", "not-a-device-token-at-all-000", body(nil)); s != 401 {
		t.Fatalf("without a device token: %d", s)
	}
	for _, bad := range []map[string]any{{"schema": 2}, {"ownership": "family"}, {"reset_at": "soon"}, {"student": "Asha Kumari"}} {
		if s, _, _ := e.api("POST", "factory-reset", f.token, body(bad)); s != 400 {
			t.Fatalf("%v: %d, want 400", bad, s)
		}
	}
	if dv, _ := e.st.Device(f.org, f.device); dv.NeedsEnrol || !dv.ResetAt.IsZero() {
		t.Fatal("a refused notice was recorded")
	}
	if s, _, _ := e.api("POST", "factory-reset", f.token, body(nil)); s != 204 {
		t.Fatalf("notice: %d", s)
	}
	dv, _ := e.st.Device(f.org, f.device)
	if !dv.NeedsEnrol || dv.ResetAt.IsZero() {
		t.Fatalf("not recorded: %+v", dv)
	}
	date := dv.ResetAt.In(ist).Format("2 Jan 2006")
	want := "Reset to factory settings on " + date
	admin := e.browser()
	admin.login(f.emails["admin"])
	for _, p := range []string{"/devices", "/labs/" + itoa(f.lab), "/devices/" + itoa(f.device)} {
		_, page := admin.get(p)
		if !strings.Contains(page, want) {
			t.Errorf("%s: %q missing", p, want)
		}
		if p != "/labs/"+itoa(f.lab) && !strings.Contains(page, "join") {
			t.Errorf("%s: does not say it needs to join again", p)
		}
	}
	_, labPage := admin.get("/labs/" + itoa(f.lab))
	if !strings.Contains(labPage, "Needs to join again") || !strings.Contains(labPage, `href="/devices/`+itoa(f.device)+`">`) {
		t.Error("lab page: the row or the history entry is missing")
	}
	// In Hindi too.
	hi := e.browser()
	u, _ := url.Parse(e.ts.URL)
	hi.c.Jar.SetCookies(u, []*http.Cookie{{Name: cookieLang, Value: "hi"}})
	hi.login(f.emails["admin"])
	if _, page := hi.get("/labs/" + itoa(f.lab)); !strings.Contains(page, date+" को फ़ैक्टरी सेटिंग पर रीसेट किया गया") || !strings.Contains(page, "फिर से जोड़ना होगा") {
		t.Error("hi lab page: the reset is not shown")
	}
	// The token keeps working (in case the reset does not happen).
	if s, _, _ := e.api("GET", "config", f.token, nil); s != 200 {
		t.Fatalf("config after the notice: %d", s)
	}
	// Joining again clears "needs to join again"; the history stays.
	name := dv.Name
	e.enrol(e.code(f.org, f.lab, 5, time.Hour), dv.HWID)
	if dv, _ = e.st.Device(f.org, f.device); dv.NeedsEnrol {
		t.Fatal("still needs to join after joining again")
	}
	if ev, _ := e.st.LabEvents(f.org, f.lab, 10); len(ev) != 1 || ev[0].Kind != store.EventFactoryReset || ev[0].DeviceName != name {
		t.Fatalf("history: %+v", ev)
	}
	// A clock far off is taken as the school's now.
	tok := auth.Token(24)
	id, _ := e.st.EnrolDevice(f.org, f.lab, "hw-clock-off", "Lab 1 PC 09", store.OwnLab, auth.HashToken(tok))
	e.api("POST", "factory-reset", tok, body(map[string]any{"reset_at": "2031-01-01T00:00:00Z"}))
	if d2, _ := e.st.Device(f.org, id); !d2.ResetAt.Equal(e.clock.Now().Truncate(time.Second)) {
		t.Fatalf("reset_at from a wrong clock: %v", d2.ResetAt)
	}
}
