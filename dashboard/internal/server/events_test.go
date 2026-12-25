// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"database/sql"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

func TestSafetyAlerts(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	today := e.clock().Format(time.DateOnly)
	yesterday := e.clock().AddDate(0, 0, -1).Format(time.DateOnly)

	page := e.do(c, http.MethodGet, "/computers/"+id, "")
	if strings.Contains(page.body, `id="sec-notices"`) {
		t.Fatal("notices shown before any alert")
	}
	e.want(post(`{"days":[{"date":"`+today+`","minutes":30,"safety_alerts":2},{"date":"`+yesterday+`","minutes":10,"safety_alerts":0}]}`), 200, "alerts")
	u, err := e.st.Usage(context.Background(), id, yesterday, today)
	if err != nil || len(u) != 2 || u[1].SafetyAlerts != 2 || u[0].SafetyAlerts != 0 {
		t.Fatalf("stored %+v %v", u, err)
	}
	page = e.do(c, http.MethodGet, "/computers/"+id, "")
	body := html.UnescapeString(page.body)
	if !strings.Contains(body, `id="sec-notices"`) || !strings.Contains(body, "Your child asked for help on the computer today.") {
		t.Fatalf("no help notice: %.300s", page.body)
	}
	hi := html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id, "", "Cookie", "khoj_lang=hi").body)
	if !strings.Contains(hi, "आज आपके बच्चे ने कंप्यूटर पर मदद माँगी।") {
		t.Error("no Hindi help notice")
	}
	// A report without the field means none that day.
	e.want(post(`{"days":[{"date":"`+today+`","minutes":31}]}`), 200, "no alerts")
	if strings.Contains(e.do(c, http.MethodGet, "/computers/"+id, "").body, `id="sec-notices"`) {
		t.Error("the notice stayed after a report with no alerts")
	}
	for name, body := range map[string]string{
		"101 alerts":    `{"days":[{"date":"` + today + `","minutes":1,"safety_alerts":101}]}`,
		"negative":      `{"days":[{"date":"` + today + `","minutes":1,"safety_alerts":-1}]}`,
		"safety events": `{"days":[{"date":"` + today + `","minutes":1,"safety_events":3}]}`,
	} {
		if r := post(body); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
}

func TestClockChanges(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	today := e.clock().Format(time.DateOnly)
	e.want(post(`{"days":[{"date":"`+today+`","minutes":30,"clock_changes":2}]}`), 200, "clock changes")
	u, err := e.st.Usage(context.Background(), id, today, today)
	if err != nil || len(u) != 1 || u[0].ClockChanges != 2 {
		t.Fatalf("stored %+v %v", u, err)
	}
	page := html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id, "").body)
	if !strings.Contains(page, "The computer's clock was changed on ") || !strings.Contains(page, "(2 times)") {
		t.Fatalf("no clock notice: %.300s", page)
	}
	for name, body := range map[string]string{
		"21 changes": `{"days":[{"date":"` + today + `","minutes":1,"clock_changes":21}]}`,
		"negative":   `{"days":[{"date":"` + today + `","minutes":1,"clock_changes":-1}]}`,
	} {
		if r := post(body); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	// The old events endpoint, with a time for each change, is gone; a
	// computer that gets 404 stops sending them.
	at := e.clock().Truncate(time.Minute).UTC().Format(time.RFC3339)
	e.want(e.do(nil, http.MethodPost, "/api/devices/events", `{"schema":1,"events":[{"kind":"clock_changed","at":"`+at+`"}]}`,
		bearer(tok)...), http.StatusNotFound, "events endpoint")
}

// TestTimeOverField: a usage day may carry time_over (a flag, never a
// time of day); anything but a boolean is refused.
func TestTimeOverField(t *testing.T) {
	e := newEnv(t)
	_, _, _, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }
	today := e.clock().Format(time.DateOnly)
	e.want(post(`{"days":[{"date":"`+today+`","minutes":60,"time_over":true}]}`), 200, "time over")
	e.want(post(`{"days":[{"date":"`+today+`","minutes":60,"time_over":false}]}`), 200, "time over false")
	for name, body := range map[string]string{
		"string": `{"days":[{"date":"` + today + `","minutes":60,"time_over":"yes"}]}`,
		"time":   `{"days":[{"date":"` + today + `","minutes":60,"time_over":"18:30"}]}`,
	} {
		if r := post(body); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
}

// TestLastSeenHourOnly: the database keeps the hour of the last check-in,
// one value with no history; "online" uses the exact time held in memory.
func TestLastSeenHourOnly(t *testing.T) {
	e := newEnv(t)
	_, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	e.advance(37*time.Minute + 12*time.Second)
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), 200, "policy")
	d, err := e.st.OSDevice(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	now := e.clock()
	if !d.LastSeenAt.Equal(now.UTC().Truncate(time.Hour)) || !d.LiveAt.Equal(now) {
		t.Fatalf("last seen %v, live %v, now %v", d.LastSeenAt, d.LiveAt, now)
	}
	db, err := sql.Open("sqlite", e.dbp)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var seen int64
	if err := db.QueryRow(`SELECT last_seen_at FROM os_devices WHERE device_id = ?`, id).Scan(&seen); err != nil {
		t.Fatal(err)
	}
	if seen%3600 != 0 {
		t.Fatalf("last_seen_at %d is not a whole hour", seen)
	}
}

// TestAuditRetention: audit entries go after one year, whatever the data
// retention setting.
func TestAuditRetention(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	now := e.clock()
	for _, x := range []struct {
		age    time.Duration
		detail string
	}{{400 * 24 * time.Hour, "old entry"}, {300 * 24 * time.Hour, "recent entry"}} {
		if err := e.st.AddAudit(ctx, store.AuditEntry{At: now.Add(-x.age), Actor: "g@example.com", Action: "device.approve",
			Detail: x.detail}); err != nil {
			t.Fatal(err)
		}
	}
	if err := Retention(ctx, e.st, slog.New(slog.NewTextHandler(io.Discard, nil)), now); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", e.dbp)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var old, recent int
	if err := db.QueryRow(`SELECT COUNT(*) FILTER (WHERE detail = 'old entry'), COUNT(*) FILTER (WHERE detail = 'recent entry')
		FROM audit_log`).Scan(&old, &recent); err != nil {
		t.Fatal(err)
	}
	if old != 0 || recent != 1 {
		t.Fatalf("after retention: %d old, %d recent entries", old, recent)
	}
}

func TestPolicyHubAndApps(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	// A new computer gets every app the image installs, with the list version.
	pr := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	for _, s := range []string{`"khoj-lifeskills"`, `"khoj-skills"`, `"khoj-practice"`, `"khoj-welcome-tour"`, `"khoj-reading"`, `"allowed_apps_version":3`} {
		if !strings.Contains(pr.body, s) {
			t.Errorf("default policy lacks %s: %s", s, pr.body)
		}
	}

	// Set through the API: hub, an old apps version and a blocked app.
	old := `{"version":1,"install_allowed":false,"run_hours":[],"daily_limit_minutes":null,` +
		`"allowed_apps":["khoj-browser","khoj-books"],"blocked_sites":[],"allowed_sites_only":false,"safe_search":true,` +
		`"exam_mode":false,"hub":"off","allowed_apps_version":1,"blocked_apps":["khoj-skills","org.example.Game"],` +
		`"update_channel":"beta","update_night_only":true,"health_reports":true}`
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", old, "X-CSRF-Token", csrf), 200, "put")
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", strings.Replace(old, `"off"`, `"school"`, 1), "X-CSRF-Token", csrf),
		http.StatusBadRequest, "bad hub")
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy",
		strings.Replace(old, `"run_hours":[]`, `"run_hours":[{"days":["mon"],"start":"09:00","end":"09:00"}]`, 1), "X-CSRF-Token", csrf),
		http.StatusBadRequest, "start equals end")

	// The editor shows a newer app the old list did not have as on (the
	// computer allows it), a blocked one as off, and keeps hub and
	// blocked_apps when the form is saved.
	page := e.do(c, http.MethodGet, "/computers/"+id+"/rules", "")
	for _, s := range []string{`name="hub" value="off"`, `name="blocked_apps" value="khoj-skills org.example.Game"`} {
		if !strings.Contains(page.body, s) {
			t.Errorf("editor lacks %s", s)
		}
	}
	if !strings.Contains(page.body, `name="app_khoj-practice" checked`) {
		t.Error("an app newer than the policy's list is not shown as on")
	}
	if !strings.Contains(page.body, `name="app_khoj-skills">`) {
		t.Error("a blocked app is not shown as off")
	}
	for _, h := range []string{`name="update_channel" value="beta"`, `name="update_night_only" value="on"`, `name="health_reports" value="on"`} {
		if !strings.Contains(page.body, h) {
			t.Errorf("editor lacks %s", h)
		}
	}
	v := url.Values{"csrf": {csrfOf(t, page.body)}, "revision": {"2"}, "limit": {"none"}, "safe_search": {"on"},
		"hub": {"off"}, "blocked_apps": {"khoj-skills org.example.Game"},
		"update_channel": {"beta"}, "update_night_only": {"on"}, "health_reports": {"on"}}
	for _, d := range policy.Days {
		v.Set("day_"+d, "all")
	}
	v.Set("app_khoj-books", "on")
	v.Set("app_khoj-skills", "on") // ticked again: no longer blocked
	e.want(e.form(c, "/computers/"+id+"/policy", v), http.StatusSeeOther, "save")
	got := e.policyOf(id)
	if got.UpdateChannel != "beta" || !got.UpdateNightOnly || !got.HealthReports || got.UpdatesPaused {
		t.Errorf("update fields not kept by the form: %s", got.JSON())
	}
	if got.Hub != "off" || got.AllowedAppsVersion == nil || *got.AllowedAppsVersion != 3 ||
		strings.Join(got.BlockedApps, ",") != "org.example.Game" || !got.AppAllowed("khoj-skills") || got.AppAllowed("khoj-practice") {
		t.Fatalf("saved %s", got.JSON())
	}
}

// TestReadingAppVersion2: a policy saved with the version-2 app list (before
// the reading coach had a checkbox) keeps it allowed and shows it as on;
// saving the form then lists it, or leaves it off when unticked.
func TestReadingAppVersion2(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, _ := e.guardianComputer("g@example.com", "machine-0001")
	v2 := `{"version":1,"install_allowed":false,"run_hours":[],"daily_limit_minutes":null,` +
		`"allowed_apps":["khoj-browser","khoj-books","khoj-tutor","khoj-coding","khoj-wiki","khoj-lifeskills","khoj-skills","khoj-practice","khoj-welcome-tour"],` +
		`"blocked_sites":[],"allowed_sites_only":false,"safe_search":true,"exam_mode":false,"allowed_apps_version":2}`
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", v2, "X-CSRF-Token", csrf), 200, "put version 2")
	if got := e.policyOf(id); !got.AppAllowed("khoj-reading") {
		t.Fatalf("version-2 policy blocks the reading coach: %s", got.JSON())
	}
	page := e.do(c, http.MethodGet, "/computers/"+id+"/rules", "")
	if !strings.Contains(page.body, `name="app_khoj-reading" checked`) || !strings.Contains(page.body, "Reading coach") {
		t.Fatal("the reading coach is not on the Rules page as on")
	}
	save := func(reading bool) policy.Policy {
		page := e.do(c, http.MethodGet, "/computers/"+id+"/rules", "")
		rev := regexp.MustCompile(`name="revision" value="(\d+)"`).FindStringSubmatch(page.body)
		if rev == nil {
			t.Fatal("no revision on the rules page")
		}
		v := url.Values{"csrf": {csrfOf(t, page.body)}, "revision": {rev[1]}, "limit": {"none"}, "safe_search": {"on"}}
		for _, d := range policy.Days {
			v.Set("day_"+d, "all")
		}
		v.Set("app_khoj-books", "on")
		if reading {
			v.Set("app_khoj-reading", "on")
		}
		e.want(e.form(c, "/computers/"+id+"/policy", v), http.StatusSeeOther, "save")
		return e.policyOf(id)
	}
	if got := save(true); !got.AppAllowed("khoj-reading") || *got.AllowedAppsVersion != 3 || !slices.Contains(got.AllowedApps, "khoj-reading") {
		t.Errorf("ticked: %s", got.JSON())
	}
	if got := save(false); got.AppAllowed("khoj-reading") || *got.AllowedAppsVersion != 3 {
		t.Errorf("unticked: %s", got.JSON())
	}
}
