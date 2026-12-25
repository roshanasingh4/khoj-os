// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"net/http"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// usageRuntime is what the usage report learnt about the dashboard.
type usageRuntime struct {
	// noPractice, noTimeOver: the dashboard refused that field.
	noPractice bool
	noTimeOver bool
	// profile is who was at the computer at the last tick (profile.go).
	profile activeProfile
}

// optionalUsage are the usage report's optional fields, newest first. A
// dashboard from before a field answers 400; the report is sent again
// without the newest field still present, and so on, and each field that
// had to go is not sent again until khoj-policyd restarts. Dashboards gain
// fields in this order, so the newest is the likeliest cause.
var optionalUsage = []struct {
	name  string
	has   func(dashboard.UsageDay) bool
	strip func(*dashboard.UsageDay)
	off   func(*Daemon)
}{
	{"time_over", func(u dashboard.UsageDay) bool { return u.TimeOver },
		func(u *dashboard.UsageDay) { u.TimeOver = false }, func(d *Daemon) { d.usage.noTimeOver = true }},
	{"practice", func(u dashboard.UsageDay) bool { return u.Practice != nil },
		func(u *dashboard.UsageDay) { u.Practice = nil }, func(d *Daemon) { d.usage.noPractice = true }},
	{"clock_changes", func(u dashboard.UsageDay) bool { return u.ClockChanges != 0 },
		func(u *dashboard.UsageDay) { u.ClockChanges = 0 }, func(d *Daemon) { d.rc.noClockChanges = true }},
	{"safety_alerts", func(u dashboard.UsageDay) bool { return u.SafetyAlerts != 0 },
		func(u *dashboard.UsageDay) { u.SafetyAlerts = 0 }, func(d *Daemon) { d.safety.noFields = true }},
	{"apps", func(u dashboard.UsageDay) bool { return len(u.Apps) > 0 },
		func(u *dashboard.UsageDay) { u.Apps = nil }, func(d *Daemon) { d.rc.noAppUsage = true }},
}

// sendUsage sends the report, dropping optional fields the dashboard does
// not take (see optionalUsage).
func (d *Daemon) sendUsage(ctx context.Context, base, token string, days []dashboard.UsageDay) error {
	d.mu.Lock()
	for i := range days {
		if d.rc.noAppUsage {
			days[i].Apps = nil
		}
		if d.rc.noClockChanges {
			days[i].ClockChanges = 0
		}
	}
	d.mu.Unlock()
	err := d.cfg.Dashboard.ReportUsage(ctx, base, token, days)
	for _, f := range optionalUsage {
		var he *dashboard.HTTPError
		if !errors.As(err, &he) || he.Status != http.StatusBadRequest {
			return err
		}
		had := false
		for i := range days {
			had = had || f.has(days[i])
			f.strip(&days[i])
		}
		if !had {
			continue
		}
		d.cfg.Log.Warn("dashboard refused a usage field; sending without it", "field", f.name)
		d.mu.Lock()
		f.off(d)
		d.mu.Unlock()
		err = d.cfg.Dashboard.ReportUsage(ctx, base, token, days)
	}
	return err
}
