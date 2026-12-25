// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/safety"
	"github.com/roshanasingh4/khoj-os/policyd/internal/safety/safetytest"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

func (e *env) useLists(version string) {
	e.t.Helper()
	dir := e.t.TempDir()
	safetytest.Write(e.t, dir, version)
	e.d.UseSafety(safety.Open(dir, nil), "127.0.0.153:53")
}

func TestSafetyLookup(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.useLists("2026.12.20")
	look := func(host string) map[string]any {
		t.Helper()
		r := e.do("GET", "/v1/safety/lookup?host="+host, nil)
		e.want(r, 200, "")
		return r.body
	}
	if b := look("www.casino.example"); b["blocked"] != true || b["category"] != "gambling" || b["lists_version"] != "2026.12.20" {
		t.Errorf("casino: %v", b)
	}
	if b := look("ok.adult.example"); b["blocked"] != false || b["category"] != nil {
		t.Errorf("allow-listed: %v", b)
	}
	if b := look("ncert.nic.in"); b["blocked"] != false || b["category"] != nil || b["lists_version"] != "2026.12.20" {
		t.Errorf("NCERT (listed, but always allowed): %v", b)
	}
	if e.d.SafetyBlocked("www.ncert.nic.in") || !e.d.SafetyBlocked("phish.example") {
		t.Error("DNS filter: NCERT blocked or phishing let through")
	}
	e.want(e.do("GET", "/v1/safety/lookup", nil), 400, "bad_request")
	e.want(e.do("GET", "/v1/safety/lookup?host="+strings.Repeat("a", 300), nil), 400, "bad_request")
	// Only loopback pages may ask.
	e.want(e.call(e.api, "GET", "/v1/safety/lookup?host=casino.example", nil, "Origin", "https://evil.example"), 403, "forbidden_origin")

	// With the family filter off nothing is blocked, but the list is named.
	e.want(e.putPolicy(map[string]any{"family_filter": false}), 200, "")
	if b := look("casino.example"); b["blocked"] != false || b["category"] != "gambling" {
		t.Errorf("filter off: %v", b)
	}
	if e.d.SafetyBlocked("casino.example") {
		t.Error("DNS filter blocks with the family filter off")
	}
	e.want(e.putPolicy(map[string]any{"family_filter": true}), 200, "")
	if !e.d.SafetyBlocked("casino.example") || e.d.SafetyBlocked("ncert.nic.in") {
		t.Error("SafetyBlocked")
	}
}

func TestSafetyLookupWithoutLists(t *testing.T) {
	e := newEnv(t)
	e.d.UseSafety(safety.Open(filepath.Join(t.TempDir(), "none"), nil), "")
	r := e.do("GET", "/v1/safety/lookup?host=casino.example", nil)
	e.want(r, 200, "")
	if r.body["blocked"] != false || r.body["category"] != nil || r.body["lists_version"] != nil {
		t.Errorf("no lists: %s", r.raw)
	}
	// Without UseSafety at all.
	e2 := newEnv(t)
	e2.want(e2.do("GET", "/v1/safety/lookup?host=casino.example", nil), 200, "")
}

func TestSafetyEvents(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	post := func(body any) result { return e.do("POST", "/v1/safety/event", body) }
	for _, k := range []string{"warning", "blocked", "blocked", "alert"} {
		r := post(map[string]string{"kind": k})
		e.want(r, 200, "")
		if r.body["counted"] != true || r.body["notified"] != false {
			t.Errorf("%s: %s", k, r.raw)
		}
	}
	e.want(post(map[string]string{"kind": "other"}), 400, "bad_request")
	e.want(post(map[string]string{}), 400, "bad_request")
	e.want(post(map[string]string{"kind": "blocked", "host": "casino.example"}), 400, "bad_request")
	e.want(e.call(e.api, "POST", "/v1/safety/event", map[string]string{"kind": "alert"}, "Content-Type", "text/plain"), 415, "")
	e.want(e.call(e.api, "POST", "/v1/safety/event", map[string]string{"kind": "alert"}, "Origin", "https://evil.example"), 403, "forbidden_origin")
	e.want(e.do("GET", "/v1/safety/event", nil), 405, "method_not_allowed")

	today := "2026-12-25"
	e.d.mu.Lock()
	ev, al := e.d.st.SafetyEvents[today], e.d.st.SafetyAlerts[today]
	e.d.mu.Unlock()
	if ev != 3 || al != 1 {
		t.Fatalf("events %d, alerts %d", ev, al)
	}
	// The counts survive a restart.
	e.start()
	e.d.mu.Lock()
	ev = e.d.st.SafetyEvents[today]
	e.d.st.SafetyEvents[today] = MaxSafetyEventsPerDay - 1
	e.d.st.SafetyAlerts[today] = MaxSafetyAlertsPerDay
	e.d.mu.Unlock()
	if ev != 3 {
		t.Fatalf("after restart: %d events", ev)
	}
	// Daily caps.
	if r := post(map[string]string{"kind": "warning"}); r.body["counted"] != true {
		t.Errorf("last event under the cap: %s", r.raw)
	}
	if r := post(map[string]string{"kind": "warning"}); r.body["counted"] != false {
		t.Errorf("over the event cap: %s", r.raw)
	}
	if r := post(map[string]string{"kind": "alert"}); r.body["counted"] != false || r.body["notified"] != false {
		t.Errorf("over the alert cap: %s", r.raw)
	}
	// A new day starts again.
	e.clock.Advance(24 * time.Hour)
	if r := post(map[string]string{"kind": "alert"}); r.body["counted"] != true {
		t.Errorf("next day: %s", r.raw)
	}
}

func TestSafetyAlertReportedSoon(t *testing.T) {
	e := newEnv(t)
	f := newFakeDashboard(t)
	ctx := context.Background()
	e.onboard()
	e.want(e.do("POST", "/v1/link/code", map[string]string{"guardian_pin": testPIN, "dashboard_url": f.srv.URL, "pairing_code": "ABCDEFGH"}), 200, "")
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	r := e.do("POST", "/v1/safety/event", map[string]string{"kind": "alert"})
	if r.body["counted"] != true || r.body["notified"] != true {
		t.Fatalf("alert: %s", r.raw)
	}
	e.want(e.do("POST", "/v1/safety/event", map[string]string{"kind": "blocked"}), 200, "")
	// Within a minute of the last report: not yet (60 reports an hour).
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeDashboard) {
		if len(f.usage) != 1 {
			t.Fatalf("reports %q", f.usage)
		}
	})
	e.clock.Advance(MinAlertReportGap + time.Second)
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	// Sent once, then back to the hourly report.
	if err := e.d.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	f.set(func(f *fakeDashboard) {
		if len(f.usage) != 2 {
			t.Fatalf("reports %q", f.usage)
		}
		if !strings.Contains(f.usage[1], `{"date":"2026-12-25","minutes":0,"safety_alerts":1}`) {
			t.Errorf("report %s", f.usage[1])
		}
		if strings.Contains(f.usage[0], "safety_") {
			t.Errorf("zero counts sent: %s", f.usage[0])
		}
		for _, u := range f.usage {
			if strings.Contains(u, "safety_events") {
				t.Errorf("safety_events left the computer: %s", u)
			}
		}
	})
}

// safety_events never go in the usage report (finding C13), even on a day
// with nothing else; the guardian screen reads them from /v1/safety/counts.
func TestSafetyEventsStayOnTheComputer(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, string(b))
		mu.Unlock()
		w.WriteHeader(204)
	}))
	defer srv.Close()
	e := newEnv(t)
	e.onboard()
	for _, k := range []string{"warning", "blocked", "blocked"} {
		e.want(e.do("POST", "/v1/safety/event", map[string]string{"kind": k}), 200, "")
	}
	e.d.mu.Lock()
	e.d.st.SafetyEvents["2026-12-24"] = 2
	e.d.st.SafetyAlerts = map[string]int{"2026-12-24": 1}
	e.d.mu.Unlock()
	if err := e.d.reportUsage(context.Background(), srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if len(got) != 1 || strings.Contains(got[0], "safety_events") || !strings.Contains(got[0], `{"date":"2026-12-24","minutes":0,"safety_alerts":1}`) {
		t.Errorf("reports %q", got)
	}
	mu.Unlock()

	r := e.do("GET", "/v1/safety/counts", nil)
	e.want(r, 200, "")
	if !strings.Contains(r.raw, `{"days":[{"date":"2026-12-25","events":3,"alerts":0},{"date":"2026-12-24","events":2,"alerts":1}]}`) {
		t.Errorf("counts %s", r.raw)
	}
	e.want(e.do("POST", "/v1/safety/counts", nil), 405, "method_not_allowed")
	// Old days drop off after state.KeepDays.
	e.clock.Advance(time.Duration(state.KeepDays+2) * 24 * time.Hour)
	r = e.do("GET", "/v1/safety/counts", nil)
	if !strings.Contains(r.raw, `{"days":[]}`) {
		t.Errorf("after %d days: %s", state.KeepDays+2, r.raw)
	}
}

// A dashboard from before the alert counts answers 400: the report goes
// again without them, and they are not sent again.
func TestOldDashboardRefusesSafetyCounts(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		got = append(got, string(b))
		if strings.Contains(string(b), "safety_") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		w.WriteHeader(204)
	}))
	defer srv.Close()
	e := newEnv(t)
	e.onboard()
	e.d.mu.Lock()
	e.d.st.UsageSeconds["2026-12-25"] = 600
	e.d.st.SafetyEvents = map[string]int{"2026-12-25": 4}
	e.d.st.SafetyAlerts = map[string]int{"2026-12-25": 2}
	e.d.mu.Unlock()
	ctx := context.Background()
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	e.clock.Advance(2 * time.Hour)
	if err := e.d.reportUsage(ctx, srv.URL, "tok"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 3 || !strings.Contains(got[0], `"safety_alerts":2`) || strings.Contains(got[0], "safety_events") || strings.Contains(got[1], "safety_") ||
		!strings.Contains(got[1], `"minutes":10`) || strings.Contains(got[2], "safety_") {
		t.Errorf("reports %q", got)
	}
}

func TestDNSFilterFollowsFamilyFilter(t *testing.T) {
	e := newEnv(t)
	e.onboard()
	e.useLists("2026.12.20")
	tick := func() string {
		e.d.Tick(context.Background())
		d, _ := e.fake.Last()
		return d.DNSFilter
	}
	if got := tick(); got != "127.0.0.153:53" {
		t.Errorf("filter %q", got)
	}
	e.want(e.putPolicy(map[string]any{"family_filter": false}), 200, "")
	if got := tick(); got != "" {
		t.Errorf("filter with the family filter off: %q", got)
	}
}
