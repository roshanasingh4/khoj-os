// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"fmt"
	"slices"
	"time"
)

// Merge is the policy of a school-issued computer at home: the school's and
// the parent's policy together, the stricter of the two winning field by
// field. The school's install and exam rules always apply, whatever the
// parent's policy says (docs/contracts.md, "Device ownership modes").
//
// Time is the exception: the merged run_hours are the hours both policies
// allow, but the daily limits count different time (the parent's counts
// only time at home), so the computer's status is EvaluateMerged, not
// Evaluate on the merged policy.
func Merge(school, parent Policy) Policy {
	m := school
	m.InstallAllowed = school.InstallAllowed
	m.ExamMode = school.ExamMode
	m.ExamSites = slices.Clone(school.ExamSites)

	m.RunHours = IntersectRunHours(school.RunHours, parent.RunHours)
	m.DailyLimitMinutes = minLimit(school.DailyLimitMinutes, parent.DailyLimitMinutes)

	m.AllowedApps = []string{}
	for _, a := range school.AllowedApps {
		if slices.Contains(parent.AllowedApps, a) {
			m.AllowedApps = append(m.AllowedApps, a)
		}
	}
	m.BlockedSites = union(school.BlockedSites, parent.BlockedSites)
	m.AllowedSitesOnly = school.AllowedSitesOnly || parent.AllowedSitesOnly
	switch {
	case school.AllowedSitesOnly && parent.AllowedSitesOnly:
		m.AllowedSites = []string{}
		for _, s := range school.AllowedSites {
			if slices.Contains(parent.AllowedSites, s) {
				m.AllowedSites = append(m.AllowedSites, s)
			}
		}
	case parent.AllowedSitesOnly:
		m.AllowedSites = slices.Clone(parent.AllowedSites)
	default:
		m.AllowedSites = slices.Clone(school.AllowedSites)
	}
	m.SafeSearch = school.SafeSearch || parent.SafeSearch
	m.FamilyFilter = school.FamilyFilter || parent.FamilyFilter
	m.Hub = stricterHub(school.Hub, parent.Hub)
	// The computer's lab settings are the school's.
	m.LabMode, m.LabMyWork = school.LabMode, school.LabMyWork
	return m
}

func minLimit(a, b *int) *int {
	switch {
	case a == nil && b == nil:
		return nil
	case a == nil:
		v := *b
		return &v
	case b == nil:
		v := *a
		return &v
	}
	v := min(*a, *b)
	return &v
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	if out == nil {
		out = []string{}
	}
	for _, s := range b {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

var hubRank = map[string]int{HubOff: 0, HubTeacher: 1, HubOn: 2}

func stricterHub(a, b string) string {
	ra, oka := hubRank[a]
	rb, okb := hubRank[b]
	if !oka {
		a, ra = HubTeacher, 1
	}
	if !okb {
		rb = 1
	}
	if rb < ra {
		return b
	}
	return a
}

const weekMinutes = 7 * 24 * 60

// weekMask marks the minutes of a week (Sunday 00:00 first) that rh allows.
// No run hours allows every minute.
func weekMask(rh []RunHours) []bool {
	m := make([]bool, weekMinutes)
	if len(rh) == 0 {
		for i := range m {
			m[i] = true
		}
		return m
	}
	for _, r := range rh {
		s, err1 := ParseClock(r.Start)
		e, err2 := ParseClock(r.End)
		if err1 != nil || err2 != nil {
			continue
		}
		for _, d := range r.Days {
			wd := slices.Index(dayNames[:], d)
			if wd < 0 {
				continue
			}
			start := wd*1440 + s
			end := wd*1440 + e
			if e <= s {
				end += 1440
			}
			for i := start; i < end; i++ {
				m[i%weekMinutes] = true
			}
		}
	}
	return m
}

func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// IntersectRunHours returns run hours that allow exactly the minutes that
// both a and b allow, split at midnight and grouped by days with the same
// times. When the two never overlap it returns b: the merged status (see
// EvaluateMerged) still blocks the computer, and an empty list would read
// as "any time".
func IntersectRunHours(a, b []RunHours) []RunHours {
	if len(a) == 0 {
		return slices.Clone(b)
	}
	if len(b) == 0 {
		return slices.Clone(a)
	}
	ma, mb := weekMask(a), weekMask(b)
	all, some := true, false
	for i := range ma {
		ma[i] = ma[i] && mb[i]
		all = all && ma[i]
		some = some || ma[i]
	}
	if all {
		return []RunHours{}
	}
	if !some {
		return slices.Clone(b)
	}
	type rng struct{ s, e int }
	var order []rng
	days := map[rng][]string{}
	for wd := 0; wd < 7; wd++ {
		// Monday first in the output, as people read a week in India.
		day := (wd + 1) % 7
		base := day * 1440
		for i := 0; i < 1440; {
			if !ma[base+i] {
				i++
				continue
			}
			j := i
			for j < 1440 && ma[base+j] {
				j++
			}
			r := rng{i, j}
			if _, ok := days[r]; !ok {
				order = append(order, r)
			}
			days[r] = append(days[r], dayNames[day])
			i = j
		}
	}
	out := make([]RunHours, 0, len(order))
	for _, r := range order {
		out = append(out, RunHours{Days: days[r], Start: clock(r.s), End: clock(r.e)})
	}
	return out
}

// InWindows reports whether t is inside rh (school hours, say) and when
// that next changes. Unlike run hours, an empty list is never inside.
func InWindows(rh []RunHours, t time.Time, loc *time.Location) (bool, time.Time) {
	if len(rh) == 0 {
		return false, time.Time{}
	}
	p := Policy{RunHours: rh}
	return p.hoursAt(t, loc)
}

// Combine is the status when both a and b must allow the computer: it is
// allowed only when both allow it, and the stricter reason and time left
// win.
func Combine(a, b Status) Status {
	out := Status{Allowed: a.Allowed && b.Allowed}
	switch {
	case !a.Allowed:
		out.Reason = a.Reason
	case !b.Allowed:
		out.Reason = b.Reason
	}
	out.NextChange = earliest(a.NextChange, b.NextChange)
	switch {
	case a.MinutesLeft < 0:
		out.MinutesLeft = b.MinutesLeft
	case b.MinutesLeft < 0:
		out.MinutesLeft = a.MinutesLeft
	default:
		out.MinutesLeft = min(a.MinutesLeft, b.MinutesLeft)
	}
	return out
}

func earliest(a, b time.Time) time.Time {
	switch {
	case a.IsZero():
		return b
	case b.IsZero():
		return a
	case b.Before(a):
		return b
	}
	return a
}

// EvaluateMerged is the status of a school-issued computer at home: the
// school's policy with all of today's time, and the parent's policy with
// the time used at home.
func EvaluateMerged(school, parent Policy, now time.Time, loc *time.Location, su, pu Usage) Status {
	return Combine(school.Evaluate(now, loc, su), parent.Evaluate(now, loc, pu))
}
