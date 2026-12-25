// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// focusFor reports app from source every 15 seconds and ticks, for d.
func (e *env) focusFor(src *fakeSource, source string, app any, d time.Duration) result {
	e.t.Helper()
	var last result
	for range int(d / (15 * time.Second)) {
		last = e.do("POST", "/v1/focus", map[string]any{"source": source, "app": app})
		e.want(last, 200, "")
		src.pass(15 * time.Second)
		e.d.Tick(context.Background())
	}
	return e.do("POST", "/v1/focus", map[string]any{"source": source, "app": app})
}

func wikiRule(e *env, limit int) {
	e.t.Helper()
	e.want(e.putPolicy(map[string]any{"app_rules": map[string]any{"khoj-wiki": map[string]any{"daily_limit_minutes": limit}}}), 200, "")
}

func TestAppLimitWarnsThenCloses(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	wikiRule(e, 10)
	e.d.Tick(context.Background())

	r := e.focusFor(src, FocusShell, "khoj-wiki", 5*time.Minute)
	if r.body["allowed"] != true || r.body["minutes_left"] != 5.0 || r.body["warning"] != true {
		t.Fatalf("after 5 of 10 minutes: %s", r.raw)
	}
	st := e.state()
	wiki := st.body["apps"].(map[string]any)["khoj-wiki"].(map[string]any)
	if wiki["used_minutes_today"] != 5.0 || wiki["allowed"] != true || st.body["focus"].(map[string]any)["app"] != "khoj-wiki" {
		t.Errorf("state: %s", st.raw)
	}
	if len(e.fake.Closed()) != 0 {
		t.Error("closed before the limit")
	}

	r = e.focusFor(src, FocusShell, "khoj-wiki", 5*time.Minute)
	if r.body["allowed"] != false || r.body["reason"] != "app_limit" || r.body["warning"] != false {
		t.Fatalf("at the limit: %s", r.raw)
	}
	e.d.Tick(context.Background())
	// Asked to close once, then again only every 30 seconds.
	if c := e.fake.Closed(); !slices.Equal(c, []string{"khoj-wiki"}) {
		t.Errorf("closed %v", c)
	}
	a := e.do("GET", "/v1/apps/allowed?app=khoj-wiki", nil)
	if a.body["allowed"] != false || a.body["reason"] != "app_limit" {
		t.Errorf("apps/allowed: %s", a.raw)
	}
	if a := e.do("GET", "/v1/apps/allowed?app=khoj-books", nil); a.body["allowed"] != true {
		t.Errorf("another app: %s", a.raw)
	}
	d, _ := e.fake.Last()
	if block := d.Browser["URLBlocklist"].([]string); !slices.Contains(block, "http://127.0.0.1:8734") {
		t.Errorf("wiki not blocked in the browser: %v", block)
	}
	// The computer itself is still allowed.
	if st := e.state(); st.body["now_allowed"] != true {
		t.Errorf("computer blocked: %s", st.raw)
	}
	e.focusFor(src, FocusShell, "khoj-wiki", time.Minute)
	if c := e.fake.Closed(); len(c) < 2 || len(c) > 3 {
		t.Errorf("closed %d times in a minute: %v", len(c), c)
	}

	// The next day the app is allowed again.
	src.pass(14 * time.Hour)
	e.d.Tick(context.Background())
	if a := e.do("GET", "/v1/apps/allowed?app=khoj-wiki", nil); a.body["allowed"] != true {
		t.Errorf("next day: %s", a.raw)
	}
}

func TestAppHoursAndFlatpakFromSession(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	e.want(e.putPolicy(map[string]any{
		"allowed_apps": []string{"khoj-browser", "org.gnome.Calculator"},
		"app_rules": map[string]any{"org.gnome.Calculator": map[string]any{
			"run_hours": []map[string]any{{"days": []string{"fri"}, "start": "16:00", "end": "17:00"}}}},
	}), 200, "")
	r := e.focusFor(src, FocusSession, "org.gnome.Calculator", 30*time.Second)
	if r.body["allowed"] != false || r.body["reason"] != "app_hours" {
		t.Fatalf("outside its hours: %s", r.raw)
	}
	if c := e.fake.Closed(); !slices.Equal(c, []string{"org.gnome.Calculator"}) {
		t.Errorf("closed %v", c)
	}
	// The session's app wins over the shell's view.
	e.want(e.do("POST", "/v1/focus", map[string]any{"source": FocusShell, "app": "khoj-books"}), 200, "")
	if f := e.state().body["focus"].(map[string]any); f["app"] != "org.gnome.Calculator" {
		t.Errorf("focus %v", f)
	}
}

func TestFocusRequests(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	e.want(e.do("POST", "/v1/focus", map[string]any{"source": "screen", "app": "khoj-wiki"}), 400, "bad_source")
	e.want(e.do("POST", "/v1/focus", map[string]any{"source": FocusShell, "app": "bad app"}), 400, "bad_app")
	r := e.do("POST", "/v1/focus", map[string]any{"source": FocusShell, "app": nil})
	e.want(r, 200, "")
	if r.body["app"] != nil || r.body["allowed"] != true {
		t.Errorf("nothing in front: %s", r.raw)
	}
	r = e.do("POST", "/v1/focus", map[string]any{"source": FocusShell, "app": "steam"})
	if r.body["allowed"] != false || r.body["reason"] != "not_listed" {
		t.Errorf("unlisted app: %s", r.raw)
	}
	// A page on the internet cannot report (khoj-web's origin only).
	res := e.call(e.api, "POST", "/v1/focus", map[string]any{"source": FocusShell, "app": "khoj-wiki"}, "Origin", "https://evil.example")
	e.want(res, 403, "forbidden_origin")

	// Without fresh reports, time counts for the browser.
	e.d.Tick(context.Background())
	e.want(e.do("POST", "/v1/focus", map[string]any{"source": FocusShell, "app": "khoj-wiki"}), 200, "")
	e.tickFor(src, 3*time.Minute) // no reports after the first: it ends after 45 s
	e.d.mu.Lock()
	day := e.d.st.AppUsageSeconds["2026-12-25"]
	wiki, browser := day["khoj-wiki"], day["khoj-browser"]
	e.d.mu.Unlock()
	if wiki < 30 || wiki > 60 || browser < 120 {
		t.Errorf("wiki %d s, browser %d s", wiki, browser)
	}
}

func TestAppNotCountedWhenIdleOrBlocked(t *testing.T) {
	e, src := newClockEnv(t, "2026-12-25 10:00")
	e.onboard()
	wikiRule(e, 30)
	e.d.Tick(context.Background())
	e.fake.SetActive(false)
	e.focusFor(src, FocusShell, "khoj-wiki", 2*time.Minute)
	e.fake.SetActive(true)
	e.d.mu.Lock()
	e.d.st.Locked = true
	e.d.mu.Unlock()
	e.focusFor(src, FocusShell, "khoj-wiki", 2*time.Minute)
	e.d.mu.Lock()
	n := e.d.st.AppUsageSeconds["2026-12-25"]["khoj-wiki"]
	e.d.mu.Unlock()
	if n != 0 {
		t.Errorf("counted %d s while idle or locked", n)
	}
}

// usageDashboard takes usage reports, and refuses per-app minutes (400)
// when old is set, like a dashboard from before them.
type usageDashboard struct {
	mu      sync.Mutex
	old     bool
	reports []string
}

func (u *usageDashboard) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch r.URL.Path {
	case "/api/devices/policy":
		w.Header().Set("ETag", `"p"`)
		_, _ = io.WriteString(w, `{"version":1,"app_rules":{"khoj-wiki":{"daily_limit_minutes":30}}}`)
	case "/api/devices/usage":
		b, _ := io.ReadAll(r.Body)
		u.reports = append(u.reports, string(b))
		if u.old && strings.Contains(string(b), `"apps"`) {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		_, _ = io.WriteString(w, `{"accepted_days":1}`)
	default:
		w.WriteHeader(404)
	}
}

func TestUsageReportsMinutesPerApp(t *testing.T) {
	for _, old := range []bool{false, true} {
		e, src := newClockEnv(t, "2026-12-25 10:00")
		e.onboard()
		u := &usageDashboard{old: old}
		srv := httptest.NewServer(http.HandlerFunc(u.serve))
		e.linkTo(srv.URL)
		if err := e.d.Poll(context.Background()); err != nil {
			t.Fatal(err)
		}
		e.d.Tick(context.Background())
		e.focusFor(src, FocusShell, "khoj-wiki", 4*time.Minute)
		e.focusFor(src, FocusShell, nil, 2*time.Minute)
		src.pass(2 * time.Hour) // the next report is due
		if err := e.d.Poll(context.Background()); err != nil {
			t.Fatalf("old=%v: %v", old, err)
		}
		u.mu.Lock()
		reports := slices.Clone(u.reports)
		u.mu.Unlock()
		srv.Close()
		last := reports[len(reports)-1]
		var body struct {
			Days []struct {
				Date    string         `json:"date"`
				Minutes int            `json:"minutes"`
				Apps    map[string]int `json:"apps"`
			} `json:"days"`
		}
		if err := json.Unmarshal([]byte(last), &body); err != nil {
			t.Fatal(err)
		}
		day := body.Days[len(body.Days)-1]
		if old {
			if day.Apps != nil || !strings.Contains(reports[len(reports)-2], `"apps"`) {
				t.Errorf("old dashboard: reports %q", reports)
			}
			continue
		}
		// Only whole minutes per app id: nothing else about what was used.
		if day.Apps["khoj-wiki"] != 4 || day.Apps["khoj-browser"] != 2 || len(day.Apps) != 2 {
			t.Errorf("per-app minutes %v in %s", day.Apps, last)
		}
	}
}

// The report carries each family profile's minutes per day from
// khoj-profiles, only for the report's dates and only id, name, kind and
// minutes; a dashboard that refuses them still gets the days.
func TestUsageReportsProfiles(t *testing.T) {
	for _, old := range []bool{false, true} {
		e, src := newClockEnv(t, "2026-12-25 10:00")
		kp := serveProfiles(t)
		kp.mu.Lock()
		kp.usage = `{"schema":1,"profiles":[` +
			`{"id":"asha","name":"Asha","kind":"student","avatar":"owl","days":[{"date":"2026-12-25","minutes":7},{"date":"2026-01-01","minutes":9}]},` +
			`{"id":"../x","name":"bad","kind":"student","days":[]},` +
			`{"id":"amma","name":"Amma","kind":"parent","days":[]}]}`
		kp.mu.Unlock()
		e.onboard()
		u := &profilesDashboard{old: old}
		srv := httptest.NewServer(http.HandlerFunc(u.serve))
		e.linkTo(srv.URL)
		e.d.Tick(context.Background())
		e.focusFor(src, FocusShell, "khoj-books", 3*time.Minute)
		src.pass(2 * time.Hour)
		if err := e.d.Poll(context.Background()); err != nil {
			t.Fatalf("old=%v: %v", old, err)
		}
		u.mu.Lock()
		reports := slices.Clone(u.reports)
		u.mu.Unlock()
		srv.Close()
		if len(reports) == 0 {
			t.Fatal("no report")
		}
		last := reports[len(reports)-1]
		var body struct {
			Days     []map[string]any `json:"days"`
			Profiles []map[string]any `json:"profiles"`
		}
		if err := json.Unmarshal([]byte(last), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Days) == 0 {
			t.Fatalf("old=%v: no days in %s", old, last)
		}
		if old {
			if body.Profiles != nil || !strings.Contains(reports[len(reports)-2], `"profiles"`) {
				t.Errorf("old dashboard: %q", reports)
			}
			continue
		}
		want := `[{"days":[{"date":"2026-12-25","minutes":7}],"id":"asha","kind":"student","name":"Asha"},{"days":[],"id":"amma","kind":"parent","name":"Amma"}]`
		if b, _ := json.Marshal(body.Profiles); string(b) != want {
			t.Errorf("profiles %s", b)
		}
		kp.mu.Lock()
		since := kp.since
		kp.mu.Unlock()
		if since == "" || since > "2026-12-25" {
			t.Errorf("since %q", since)
		}
	}
}

// profilesDashboard takes usage reports and, when old, refuses profiles.
type profilesDashboard struct {
	mu      sync.Mutex
	old     bool
	reports []string
}

func (u *profilesDashboard) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch r.URL.Path {
	case "/api/devices/policy":
		w.Header().Set("ETag", `"p"`)
		_, _ = io.WriteString(w, `{"version":1}`)
	case "/api/devices/usage":
		b, _ := io.ReadAll(r.Body)
		u.reports = append(u.reports, string(b))
		if u.old && strings.Contains(string(b), `"profiles"`) {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		_, _ = io.WriteString(w, `{"accepted_days":1}`)
	default:
		w.WriteHeader(404)
	}
}

func useReading(t *testing.T, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/usage" || r.URL.Query().Get("since") == "" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	old := ReadingURL
	ReadingURL = srv.URL
	t.Cleanup(func() { srv.Close(); ReadingURL = old })
}

// readingDashboard takes usage reports; old refuses "reading" anywhere,
// as a dashboard from before it does.
type readingDashboard struct {
	mu      sync.Mutex
	old     bool
	reports []string
}

func (u *readingDashboard) serve(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch r.URL.Path {
	case "/api/devices/policy":
		w.Header().Set("ETag", `"p"`)
		_, _ = io.WriteString(w, `{"version":1}`)
	case "/api/devices/usage":
		b, _ := io.ReadAll(r.Body)
		u.reports = append(u.reports, string(b))
		if u.old && strings.Contains(string(b), `"reading"`) {
			w.WriteHeader(400)
			_, _ = io.WriteString(w, `{"error":"bad_request"}`)
			return
		}
		_, _ = io.WriteString(w, `{"accepted_days":1}`)
	default:
		w.WriteHeader(404)
	}
}

// The reading coach's totals go in the report as sessions, minutes and
// words only: per day for everyone, and per family profile. A dashboard
// that refuses them still gets the rest, profiles and apps included.
func TestUsageReportsReading(t *testing.T) {
	for _, old := range []bool{false, true} {
		e, src := newClockEnv(t, "2026-12-25 10:00")
		kp := serveProfiles(t)
		kp.mu.Lock()
		kp.usage = `{"schema":1,"profiles":[{"id":"asha","name":"Asha","kind":"student","days":[{"date":"2026-12-25","minutes":7}]},` +
			`{"id":"ravi","name":"Ravi","kind":"student","days":[]}]}`
		kp.mu.Unlock()
		useReading(t, `{"schema":1,"app":"khoj-reading","profiles":[`+
			`{"id":"asha","days":[{"date":"2026-12-25","sessions":2,"minutes":9,"words":340,"wcpm":61,"accuracy":0.93},{"date":"2025-01-01","sessions":1,"minutes":1,"words":1}]},`+
			`{"id":"ravi","days":[{"date":"2026-12-25","sessions":1,"minutes":4,"words":120,"wcpm":40,"accuracy":0.8}]},`+
			`{"id":"student","days":[{"date":"2026-12-25","sessions":1,"minutes":3,"words":90}]},`+
			`{"id":"x","days":[{"date":"2026-12-25","sessions":99999,"minutes":3,"words":90}]}]}`)
		e.onboard()
		u := &readingDashboard{old: old}
		srv := httptest.NewServer(http.HandlerFunc(u.serve))
		e.linkTo(srv.URL)
		e.d.Tick(context.Background())
		e.focusFor(src, FocusShell, "khoj-reading", 3*time.Minute)
		src.pass(2 * time.Hour)
		if err := e.d.Poll(context.Background()); err != nil {
			t.Fatalf("old=%v: %v", old, err)
		}
		u.mu.Lock()
		reports := slices.Clone(u.reports)
		u.mu.Unlock()
		srv.Close()
		last := reports[len(reports)-1]
		if strings.Contains(last, "wcpm") || strings.Contains(last, "accuracy") {
			t.Fatalf("speed or accuracy left the computer: %s", last)
		}
		var body struct {
			Days []struct {
				Date    string             `json:"date"`
				Apps    map[string]int     `json:"apps"`
				Reading *dashboard.Reading `json:"reading"`
			} `json:"days"`
			Profiles []struct {
				ID   string `json:"id"`
				Days []struct {
					Date    string             `json:"date"`
					Minutes int                `json:"minutes"`
					Reading *dashboard.Reading `json:"reading"`
				} `json:"days"`
			} `json:"profiles"`
		}
		if err := json.Unmarshal([]byte(last), &body); err != nil {
			t.Fatal(err)
		}
		day := body.Days[len(body.Days)-1]
		if len(body.Profiles) != 2 || day.Apps["khoj-reading"] != 3 {
			t.Fatalf("old=%v: profiles or apps lost: %s", old, last)
		}
		if old {
			if strings.Contains(last, `"reading"`) {
				t.Errorf("old dashboard got reading: %s", last)
			}
			continue
		}
		if day.Date != "2026-12-25" || day.Reading == nil || *day.Reading != (dashboard.Reading{Sessions: 4, Minutes: 16, Words: 550}) {
			t.Errorf("day reading %+v in %s", day.Reading, last)
		}
		asha, ravi := body.Profiles[0], body.Profiles[1]
		if len(asha.Days) != 1 || asha.Days[0].Minutes != 7 || asha.Days[0].Reading == nil ||
			*asha.Days[0].Reading != (dashboard.Reading{Sessions: 2, Minutes: 9, Words: 340}) {
			t.Errorf("asha %+v", asha)
		}
		if len(ravi.Days) != 1 || ravi.Days[0].Date != "2026-12-25" || ravi.Days[0].Reading == nil || ravi.Days[0].Reading.Words != 120 {
			t.Errorf("ravi %+v", ravi)
		}
	}
}
