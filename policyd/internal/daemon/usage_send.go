// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// usageRuntime is what the usage report learnt about the dashboard.
type usageRuntime struct {
	// noPractice, noTimeOver: the dashboard refused that field.
	noPractice bool
	noTimeOver bool
	// noProfiles: the dashboard refused the per-profile days.
	noProfiles bool
	// profile is who was at the computer at the last tick (profile.go).
	profile activeProfile
}

// optionalUsage are the usage report's optional fields, newest first. A
// dashboard from before a field answers 400. sendUsage then finds the field
// it refuses (see there), and a field that had to go is not sent again
// until khoj-policyd restarts.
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
// not take (see optionalUsage). profiles, the newest field, is tried first:
// a dashboard that refuses it gets the days without it.
func (d *Daemon) sendUsage(ctx context.Context, base, token string, days []dashboard.UsageDay, profiles []dashboard.ProfileUsage) error {
	if len(profiles) == 0 {
		return d.sendUsageDays(ctx, base, token, days, nil)
	}
	err := d.sendUsageDays(ctx, base, token, slices.Clone(days), profiles)
	if !isBadRequest(err) {
		return err
	}
	d.refuseUsageField("profiles", func(d *Daemon) { d.usage.noProfiles = true })
	return d.sendUsageDays(ctx, base, token, days, nil)
}

func (d *Daemon) sendUsageDays(ctx context.Context, base, token string, days []dashboard.UsageDay, profiles []dashboard.ProfileUsage) error {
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
	err := d.cfg.Dashboard.ReportUsage(ctx, base, token, days, profiles)
	if !isBadRequest(err) {
		return err
	}
	var present []int
	for k, f := range optionalUsage {
		for i := range days {
			if f.has(days[i]) {
				present = append(present, k)
				break
			}
		}
	}
	// First, each field on its own: the one whose absence is taken is the
	// one refused, and the others still go.
	if len(present) > 1 {
		for _, k := range present {
			f := optionalUsage[k]
			try := slices.Clone(days)
			for i := range try {
				f.strip(&try[i])
			}
			if err = d.cfg.Dashboard.ReportUsage(ctx, base, token, try, profiles); !isBadRequest(err) {
				d.refuseUsageField(f.name, f.off)
				return err
			}
		}
	}
	// Then newest first, one more at a time, until it is taken.
	for _, k := range present {
		f := optionalUsage[k]
		for i := range days {
			f.strip(&days[i])
		}
		d.refuseUsageField(f.name, f.off)
		if err = d.cfg.Dashboard.ReportUsage(ctx, base, token, days, profiles); !isBadRequest(err) {
			return err
		}
	}
	return err
}

func isBadRequest(err error) bool {
	var he *dashboard.HTTPError
	return errors.As(err, &he) && he.Status == http.StatusBadRequest
}

func (d *Daemon) refuseUsageField(name string, off func(*Daemon)) {
	d.cfg.Log.Warn("dashboard refused a usage field; sending without it", "field", name)
	d.mu.Lock()
	off(d)
	d.mu.Unlock()
}
