// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/safety"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Child online safety (docs/contracts.md, "Child online safety").
const (
	MaxSafetyEventsPerDay = 1000
	MaxSafetyAlertsPerDay = 100
	// MinAlertReportGap keeps reports sent after alerts within the
	// dashboard's 60 an hour.
	MinAlertReportGap = time.Minute
)

// safetyRuntime is the safety part of the Daemon. Fields other than
// lists and dnsFilter are guarded by Daemon.mu.
type safetyRuntime struct {
	lists     *safety.Lists
	dnsFilter string
	// alertPending: an alert waits to be reported.
	alertPending bool
	// noFields: the dashboard refused the safety counts (it predates
	// them), so they are left out until khoj-policyd restarts.
	noFields bool
}

// UseSafety gives the daemon the blocklists and the address of its DNS
// filter ("" when the filter is not running). Call it before Run.
func (d *Daemon) UseSafety(lists *safety.Lists, dnsFilter string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.safety.lists, d.safety.dnsFilter = lists, dnsFilter
}

// SafetyBlocked reports whether name is on a blocklist while the family
// filter is on. The DNS filter asks it for every query.
func (d *Daemon) SafetyBlocked(name string) bool {
	d.mu.Lock()
	on, lists := d.st.Policy.FamilyFilter, d.safety.lists
	d.mu.Unlock()
	return on && lists.Lookup(name) != ""
}

func (d *Daemon) safetyRoutes(route func(path, method string, h handler)) {
	route("/v1/safety/lookup", http.MethodGet, d.getSafetyLookup)
	route("/v1/safety/event", http.MethodPost, d.postSafetyEvent)
	route("/v1/safety/counts", http.MethodGet, d.getSafetyCounts)
}

// SafetyDay is one day of GET /v1/safety/counts.
type SafetyDay struct {
	Date   string `json:"date"`
	Events int    `json:"events"`
	Alerts int    `json:"alerts"`
}

// SafetyCounts is GET /v1/safety/counts.
type SafetyCounts struct {
	Days []SafetyDay `json:"days"`
}

// getSafetyCounts is the guardian screen's view of the safety counts, newest
// day first. Events are only ever shown here; they are never reported.
func (d *Daemon) getSafetyCounts(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pruneSafetyLocked(d.nowLocked())
	byDate := map[string]*SafetyDay{}
	day := func(date string) *SafetyDay {
		if byDate[date] == nil {
			byDate[date] = &SafetyDay{Date: date}
		}
		return byDate[date]
	}
	for date, n := range d.st.SafetyEvents {
		day(date).Events = min(n, MaxSafetyEventsPerDay)
	}
	for date, n := range d.st.SafetyAlerts {
		day(date).Alerts = min(n, MaxSafetyAlertsPerDay)
	}
	out := SafetyCounts{Days: make([]SafetyDay, 0, len(byDate))}
	for _, u := range byDate {
		out.Days = append(out.Days, *u)
	}
	slices.SortFunc(out.Days, func(a, b SafetyDay) int { return strings.Compare(b.Date, a.Date) })
	return out, nil
}

// SafetyLookup is GET /v1/safety/lookup.
type SafetyLookup struct {
	Blocked      bool    `json:"blocked"`
	Category     *string `json:"category"`
	ListsVersion *string `json:"lists_version"`
}

// getSafetyLookup answers whether a host is on a list. category is the
// list it is on; blocked is true when the DNS filter blocks it now (the
// family filter is on).
func (d *Daemon) getSafetyLookup(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	host := strings.TrimSpace(r.URL.Query().Get("host"))
	if host == "" || len(host) > 255 {
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	d.mu.Lock()
	on, lists := d.st.Policy.FamilyFilter, d.safety.lists
	d.mu.Unlock()
	cat := lists.Lookup(host)
	return SafetyLookup{Blocked: on && cat != "", Category: strPtr(cat), ListsVersion: strPtr(lists.Version())}, nil
}

// SafetyEventResponse is POST /v1/safety/event.
type SafetyEventResponse struct {
	Counted  bool `json:"counted"`
	Notified bool `json:"notified"`
}

// postSafetyEvent counts a warning screen, a blocked site or a help alert.
// Nothing but the kind is taken. No PIN: the safety screens post it.
func (d *Daemon) postSafetyEvent(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		Kind string `json:"kind"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.More() {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, fail(http.StatusRequestEntityTooLarge, "too_large")
		}
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	alert := false
	switch req.Kind {
	case "warning", "blocked":
	case "alert":
		alert = true
	default:
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.nowLocked()
	today := policy.DateKey(now, d.loc.Load())
	d.pruneSafetyLocked(now)
	counts, limit := &d.st.SafetyEvents, MaxSafetyEventsPerDay
	if alert {
		counts, limit = &d.st.SafetyAlerts, MaxSafetyAlertsPerDay
	}
	if *counts == nil {
		*counts = map[string]int{}
	}
	out := SafetyEventResponse{}
	if (*counts)[today] < limit {
		(*counts)[today]++
		out.Counted = true
		d.saveLocked()
	}
	if alert && out.Counted && d.st.Linked {
		out.Notified = true
		d.safety.alertPending = true
		signal(d.pollNow)
	}
	return out, nil
}

func (d *Daemon) pruneSafetyLocked(now time.Time) {
	cut := policy.DateKey(now.AddDate(0, 0, -state.KeepDays), d.loc.Load())
	for _, m := range []map[string]int{d.st.SafetyEvents, d.st.SafetyAlerts} {
		for k := range m {
			if k < cut {
				delete(m, k)
			}
		}
	}
}

// alertDueLocked: an alert waits and the last report is at least
// MinAlertReportGap old, so the report goes now.
func (d *Daemon) alertDueLocked(now time.Time) bool {
	return d.safety.alertPending && now.Sub(d.st.LastReportAt) >= MinAlertReportGap
}

// usageDaysLocked is the usage report's days: today and every day since the
// last report that has minutes or help alerts.
func (d *Daemon) usageDaysLocked(today string) []dashboard.UsageDay {
	byDate := map[string]*dashboard.UsageDay{}
	day := func(date string) *dashboard.UsageDay {
		if date > today || (d.st.LastReportDate != "" && date < d.st.LastReportDate) {
			return nil
		}
		u := byDate[date]
		if u == nil {
			u = &dashboard.UsageDay{Date: date}
			byDate[date] = u
		}
		return u
	}
	for date, secs := range d.st.UsageSeconds {
		if u := day(date); u != nil {
			u.Minutes = min(int(secs/60), 1440)
			u.Apps = d.appMinutesLocked(date)
		}
	}
	for date, n := range d.st.ClockChanges {
		if u := day(date); u != nil {
			u.ClockChanges = n
		}
	}
	// Only the alerts, which the child chose to send, go to the dashboard;
	// safety_events stay on this computer for the guardian screen (C13).
	if !d.safety.noFields {
		for date, n := range d.st.SafetyAlerts {
			if u := day(date); u != nil {
				u.SafetyAlerts = min(n, MaxSafetyAlertsPerDay)
			}
		}
	}
	days := make([]dashboard.UsageDay, 0, len(byDate))
	for _, u := range byDate {
		days = append(days, *u)
	}
	return days
}

// sendUsage sends the report. A dashboard that answers 400 to the alert
// counts predates them: the same report goes again without them, and they
// are not sent again until khoj-policyd restarts.
func (d *Daemon) sendUsage(ctx context.Context, base, token string, days []dashboard.UsageDay) error {
	err := d.cfg.Dashboard.ReportUsage(ctx, base, token, days)
	var he *dashboard.HTTPError
	if !errors.As(err, &he) || he.Status != http.StatusBadRequest {
		return err
	}
	stripped, had := make([]dashboard.UsageDay, len(days)), false
	for i, u := range days {
		had = had || u.SafetyAlerts != 0
		u.SafetyAlerts = 0
		stripped[i] = u
	}
	if !had {
		return err
	}
	d.cfg.Log.Warn("dashboard refused the safety alert counts; sending usage without them")
	d.mu.Lock()
	d.safety.noFields = true
	d.mu.Unlock()
	return d.cfg.Dashboard.ReportUsage(ctx, base, token, stripped)
}
