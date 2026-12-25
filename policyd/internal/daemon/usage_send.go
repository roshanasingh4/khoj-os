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
	// noReading, noProfileReading: it refused the reading coach totals
	// in days, in profiles.
	noReading        bool
	noProfileReading bool
	// profile is who was at the computer at the last tick (profile.go).
	profile activeProfile
}

// usageReport is one report: the days and the per-profile days.
type usageReport struct {
	days     []dashboard.UsageDay
	profiles []dashboard.ProfileUsage
}

func (r usageReport) clone() usageReport {
	out := usageReport{days: slices.Clone(r.days), profiles: make([]dashboard.ProfileUsage, len(r.profiles))}
	for i, p := range r.profiles {
		p.Days = slices.Clone(p.Days)
		out.profiles[i] = p
	}
	if r.profiles == nil {
		out.profiles = nil
	}
	return out
}

// dayField is an optional field of each day.
func dayField(has func(dashboard.UsageDay) bool, strip func(*dashboard.UsageDay)) (func(usageReport) bool, func(*usageReport)) {
	return func(r usageReport) bool { return slices.ContainsFunc(r.days, has) },
		func(r *usageReport) {
			for i := range r.days {
				strip(&r.days[i])
			}
		}
}

type usageField struct {
	name  string
	has   func(usageReport) bool
	strip func(*usageReport)
	off   func(*Daemon)
}

// optionalUsage are the usage report's optional fields, newest first. A
// dashboard from before a field answers 400. sendUsage then finds the field
// it refuses (see there), and a field that had to go is not sent again
// until khoj-policyd restarts.
var optionalUsage = func() []usageField {
	f := func(name string, has func(dashboard.UsageDay) bool, strip func(*dashboard.UsageDay), off func(*Daemon)) usageField {
		h, s := dayField(has, strip)
		return usageField{name, h, s, off}
	}
	return []usageField{
		f("reading", func(u dashboard.UsageDay) bool { return u.Reading != nil },
			func(u *dashboard.UsageDay) { u.Reading = nil }, func(d *Daemon) { d.usage.noReading = true }),
		{"profiles.reading", func(r usageReport) bool { return hasProfileReading(r.profiles) },
			func(r *usageReport) {
				for i := range r.profiles {
					for j := range r.profiles[i].Days {
						r.profiles[i].Days[j].Reading = nil
					}
				}
			}, func(d *Daemon) { d.usage.noProfileReading = true }},
		{"profiles", func(r usageReport) bool { return len(r.profiles) > 0 },
			func(r *usageReport) { r.profiles = nil }, func(d *Daemon) { d.usage.noProfiles = true }},
		f("time_over", func(u dashboard.UsageDay) bool { return u.TimeOver },
			func(u *dashboard.UsageDay) { u.TimeOver = false }, func(d *Daemon) { d.usage.noTimeOver = true }),
		f("practice", func(u dashboard.UsageDay) bool { return u.Practice != nil },
			func(u *dashboard.UsageDay) { u.Practice = nil }, func(d *Daemon) { d.usage.noPractice = true }),
		f("clock_changes", func(u dashboard.UsageDay) bool { return u.ClockChanges != 0 },
			func(u *dashboard.UsageDay) { u.ClockChanges = 0 }, func(d *Daemon) { d.rc.noClockChanges = true }),
		f("safety_alerts", func(u dashboard.UsageDay) bool { return u.SafetyAlerts != 0 },
			func(u *dashboard.UsageDay) { u.SafetyAlerts = 0 }, func(d *Daemon) { d.safety.noFields = true }),
		f("apps", func(u dashboard.UsageDay) bool { return len(u.Apps) > 0 },
			func(u *dashboard.UsageDay) { u.Apps = nil }, func(d *Daemon) { d.rc.noAppUsage = true }),
	}
}()

// sendUsage sends the report, dropping optional fields the dashboard does
// not take (see optionalUsage).
func (d *Daemon) sendUsage(ctx context.Context, base, token string, days []dashboard.UsageDay, profiles []dashboard.ProfileUsage) error {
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
	rep := usageReport{days: days, profiles: profiles}
	send := func(r usageReport) error {
		return d.cfg.Dashboard.ReportUsage(ctx, base, token, r.days, r.profiles)
	}
	err := send(rep)
	if !isBadRequest(err) {
		return err
	}
	var present []int
	for k, f := range optionalUsage {
		if f.has(rep) {
			present = append(present, k)
		}
	}
	// First, each field on its own: the one whose absence is taken is the
	// one refused, and the others still go.
	if len(present) > 1 {
		for _, k := range present {
			f := optionalUsage[k]
			try := rep.clone()
			f.strip(&try)
			if err = send(try); !isBadRequest(err) {
				d.refuseUsageField(f.name, f.off)
				return err
			}
		}
	}
	// Then newest first, one more at a time, until it is taken.
	for _, k := range present {
		f := optionalUsage[k]
		f.strip(&rep)
		d.refuseUsageField(f.name, f.off)
		if err = send(rep); !isBadRequest(err) {
			return err
		}
	}
	return err
}

func hasProfileReading(profiles []dashboard.ProfileUsage) bool {
	for _, p := range profiles {
		for _, d := range p.Days {
			if d.Reading != nil {
				return true
			}
		}
	}
	return false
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
