// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
)

// TestUpdateStatus: the computer reports its OS version and update state
// (docs/contracts.md, "Update status on the dashboard"); the child's page
// says it in plain words, and Rules has Pause updates and Download only at
// night, never the channel.
func TestUpdateStatus(t *testing.T) {
	e := newEnv(t)
	c, csrf, id, tok := e.guardianComputer("g@example.com", "machine-0001")
	page := func() string { return html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id, "").body) }
	if p := page(); !strings.Contains(p, "No update report yet") {
		t.Fatalf("no report: %.400s", p)
	}
	post := func(body string) resp {
		return e.do(nil, http.MethodPost, "/api/devices/update-status", body, bearer(tok)...)
	}
	const staged = `{"schema":1,"channel":"stable","version":"2026.12.20.41","commit":"0a1b2c","state":"staged",` +
		`"staged_version":"2026.12.24.57","updated_at":"2026-12-18T09:00:00Z"}`
	e.want(post(staged), http.StatusNoContent, "staged")
	p := page()
	for _, s := range []string{"Update ready, restarts when idle", "Khoj OS 2026.12.20.41.", "Version 2026.12.24.57 starts at the next restart."} {
		if !strings.Contains(p, s) {
			t.Errorf("page lacks %q", s)
		}
	}
	e.want(post(`{"schema":1,"channel":"beta","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:10:00Z"}`),
		http.StatusNoContent, "idle")
	if p := page(); !strings.Contains(p, "Up to date") || !strings.Contains(p, "Gets test versions (beta).") {
		t.Errorf("idle on beta: %.400s", p)
	}
	if p := page(); strings.Contains(p, "Last checked") || !strings.Contains(p, "Last report") {
		t.Errorf("without checked_at: %.400s", p)
	}
	// checked_at (optional, may be null): the card says when the computer
	// last checked, instead of when it last reported.
	e.want(post(`{"schema":1,"channel":"stable","version":"2026.12.20.41","commit":"","state":"idle","staged_version":null,`+
		`"updated_at":"2026-12-18T09:10:00Z","checked_at":null}`), http.StatusNoContent, "checked_at null")
	e.want(post(`{"schema":1,"channel":"stable","version":"2026.12.20.41","commit":"","state":"idle","staged_version":null,`+
		`"updated_at":"2026-12-18T09:10:00Z","checked_at":"2026-12-18T07:00:00Z"}`), http.StatusNoContent, "checked_at")
	if us, err := e.st.UpdateStatus(context.Background(), id); err != nil || !us.CheckedAt.Equal(time.Date(2026, 12, 18, 7, 0, 0, 0, time.UTC)) {
		t.Errorf("stored checked_at %v %v", us.CheckedAt, err)
	}
	if p := page(); !strings.Contains(p, "Last checked: ") || strings.Contains(p, "Last report") {
		t.Errorf("with checked_at: %.400s", p)
	}
	// A clock ahead of the dashboard's is taken as now.
	e.want(post(`{"schema":1,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,`+
		`"updated_at":"2026-12-18T09:10:00Z","checked_at":"2027-01-05T07:00:00Z"}`), http.StatusNoContent, "checked_at ahead")
	if us, _ := e.st.UpdateStatus(context.Background(), id); us.CheckedAt.After(e.now) {
		t.Errorf("checked_at in the future: %v", us.CheckedAt)
	}
	for name, body := range map[string]string{
		"schema":  `{"schema":2,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:00:00Z"}`,
		"channel": `{"schema":1,"channel":"dev","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:00:00Z"}`,
		"state":   `{"schema":1,"channel":"stable","version":null,"commit":"","state":"sleeping","staged_version":null,"updated_at":"2026-12-18T09:00:00Z"}`,
		"extra":   `{"schema":1,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:00:00Z","message":"x"}`,
		"time":    `{"schema":1,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"yesterday"}`,
		"checked": `{"schema":1,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:00:00Z","checked_at":"today"}`,
		"checks":  `{"schema":1,"channel":"stable","version":null,"commit":"","state":"idle","staged_version":null,"updated_at":"2026-12-18T09:00:00Z","checked_at":5}`,
	} {
		e.want(post(body), http.StatusBadRequest, name)
	}
	e.want(e.do(nil, http.MethodPost, "/api/devices/update-status", staged, bearer("not-a-token")...), http.StatusUnauthorized, "no token")

	// Rules: the two switches, saved into the policy; the channel stays
	// (the default, stable).
	rules := html.UnescapeString(e.do(c, http.MethodGet, "/computers/"+id+"/rules", "").body)
	for _, s := range []string{`id="updates_paused" name="updates_paused" value="on"`, `id="update_night_only" name="update_night_only" value="on"`,
		`name="update_channel" value=""`} {
		if !strings.Contains(rules, s) {
			t.Errorf("rules lack %s", s)
		}
	}
	if strings.Contains(rules, `<select id="update_channel"`) || strings.Contains(rules, `name="update_channel" value="beta"`) {
		t.Error("the channel is offered to the parent")
	}
	// The form's own hidden fields (revision, hub, blocked apps, channel), then the switches.
	v := url.Values{"limit": {"none"}, "updates_paused": {"on"}, "update_night_only": {"on"}, "app_khoj-books": {"on"}}
	for _, m := range regexp.MustCompile(`<input type="hidden" name="([a-z_]+)" value="([^"]*)">`).FindAllStringSubmatch(rules, -1) {
		v.Add(m[1], m[2])
	}
	v.Set("csrf", csrf)
	for _, d := range policy.Days {
		v.Set("day_"+d, "all")
	}
	e.want(e.form(c, "/computers/"+id+"/policy", v), http.StatusSeeOther, "save rules")
	if got := e.policyOf(id); !got.UpdatesPaused || !got.UpdateNightOnly || got.UpdateChannel != "" {
		t.Fatalf("policy: %s", got.JSON())
	}
	if p := page(); !strings.Contains(p, "Updates paused") {
		t.Errorf("paused: %.400s", p)
	}
}
