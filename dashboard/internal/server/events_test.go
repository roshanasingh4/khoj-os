// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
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

func TestDeviceEvents(t *testing.T) {
	e := newEnv(t)
	c, _, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	post := func(body string, hdr ...string) resp {
		return e.do(nil, http.MethodPost, "/api/devices/events", body, hdr...)
	}
	at := e.clock().Add(-2 * time.Hour).Truncate(time.Minute).UTC().Format(time.RFC3339)
	body := `{"schema":1,"events":[{"kind":"clock_changed","at":"` + at + `"}]}`
	r := post(body, bearer(tok)...)
	e.want(r, 200, "events")
	if !strings.Contains(r.body, `"accepted":1`) {
		t.Fatalf("reply %s", r.body)
	}
	e.want(post(body, bearer(tok)...), 200, "the same event again")
	got, err := e.st.OSEvents(context.Background(), id, e.clock().AddDate(0, 0, -1))
	if err != nil || len(got) != 1 || got[0].Kind != "clock_changed" {
		t.Fatalf("stored %+v %v", got, err)
	}
	page := html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id, "").body)
	if !strings.Contains(page, "The computer's clock was changed (") {
		t.Fatal("the event is not shown")
	}

	many := make([]string, 21)
	for i := range many {
		many[i] = fmt.Sprintf(`{"kind":"clock_changed","at":"%s"}`, e.clock().Add(-time.Duration(i+1)*time.Minute).Truncate(time.Minute).UTC().Format(time.RFC3339))
	}
	for name, b := range map[string]string{
		"no events":    `{"events":[]}`,
		"21 events":    `{"events":[` + strings.Join(many, ",") + `]}`,
		"link_lost":    `{"events":[{"kind":"link_lost","at":"` + at + `"}]}`,
		"seconds":      `{"events":[{"kind":"clock_changed","at":"` + strings.Replace(at, ":00Z", ":30Z", 1) + `"}]}`,
		"not UTC":      `{"events":[{"kind":"clock_changed","at":"2026-12-18T15:30:00+05:30"}]}`,
		"next week":    `{"events":[{"kind":"clock_changed","at":"` + e.clock().AddDate(0, 0, 7).Truncate(time.Minute).UTC().Format(time.RFC3339) + `"}]}`,
		"extra field":  `{"events":[{"kind":"clock_changed","at":"` + at + `","detail":"x"}]}`,
		"bad schema":   `{"schema":2,"events":[{"kind":"clock_changed","at":"` + at + `"}]}`,
		"not a number": `{"events":[{"kind":"clock_changed","at":12}]}`,
	} {
		if r := post(b, bearer(tok)...); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	e.want(post(body), http.StatusUnauthorized, "no token")
	e.want(e.do(nil, http.MethodGet, "/api/devices/events", "", bearer(tok)...), http.StatusMethodNotAllowed, "GET")
}

func TestPolicyHubAndApps(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")

	// A new computer gets every app the image installs, with the list version.
	pr := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	for _, s := range []string{`"khoj-lifeskills"`, `"khoj-skills"`, `"khoj-practice"`, `"khoj-welcome-tour"`, `"allowed_apps_version":2`} {
		if !strings.Contains(pr.body, s) {
			t.Errorf("default policy lacks %s: %s", s, pr.body)
		}
	}

	// Set through the API: hub, an old apps version and a blocked app.
	old := `{"version":1,"install_allowed":false,"run_hours":[],"daily_limit_minutes":null,` +
		`"allowed_apps":["khoj-browser","khoj-books"],"blocked_sites":[],"allowed_sites_only":false,"safe_search":true,` +
		`"exam_mode":false,"hub":"off","allowed_apps_version":1,"blocked_apps":["khoj-skills","org.example.Game"]}`
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", old, "X-CSRF-Token", csrf), 200, "put")
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy", strings.Replace(old, `"off"`, `"school"`, 1), "X-CSRF-Token", csrf),
		http.StatusBadRequest, "bad hub")
	e.want(e.do(c, http.MethodPut, "/api/devices/"+id+"/policy",
		strings.Replace(old, `"run_hours":[]`, `"run_hours":[{"days":["mon"],"start":"09:00","end":"09:00"}]`, 1), "X-CSRF-Token", csrf),
		http.StatusBadRequest, "start equals end")

	// The editor shows a newer app the old list did not have as on (the
	// computer allows it), a blocked one as off, and keeps hub and
	// blocked_apps when the form is saved.
	page := e.do(c, http.MethodGet, "/computers/"+id, "")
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
	v := url.Values{"csrf": {csrfOf(t, page.body)}, "revision": {"2"}, "limit": {"none"}, "safe_search": {"on"},
		"hub": {"off"}, "blocked_apps": {"khoj-skills org.example.Game"}}
	for _, d := range policy.Days {
		v.Set("day_"+d, "all")
	}
	v.Set("app_khoj-books", "on")
	v.Set("app_khoj-skills", "on") // ticked again: no longer blocked
	e.want(e.form(c, "/computers/"+id+"/policy", v), http.StatusSeeOther, "save")
	got := e.policyOf(id)
	if got.Hub != "off" || got.AllowedAppsVersion == nil || *got.AllowedAppsVersion != 2 ||
		strings.Join(got.BlockedApps, ",") != "org.example.Game" || !got.AppAllowed("khoj-skills") || got.AppAllowed("khoj-practice") {
		t.Fatalf("saved %s", got.JSON())
	}
}
