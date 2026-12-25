// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"slices"
	"time"
)

// Reasons the computer may not be used now.
const (
	ReasonRunHours   = "run_hours"
	ReasonDailyLimit = "daily_limit"
)

// Status says whether the computer may be used at a moment.
type Status struct {
	Allowed bool
	// Reason is ReasonRunHours or ReasonDailyLimit when not allowed.
	Reason string
	// NextChange is the next moment the answer may change, or zero if it
	// never changes on its own.
	NextChange time.Time
	// MinutesLeft is what is left of the daily limit today, or -1 when
	// there is no limit.
	MinutesLeft int
}

// Usage is what Evaluate needs to know about today.
type Usage struct {
	// Used is the time used today (local date) so far.
	Used time.Duration
	// ExtraUntil is the end of extra time a guardian gave with the PIN.
	// Until then the computer may be used whatever the policy says.
	ExtraUntil time.Time
}

type span struct{ start, end time.Time }

// Evaluate decides whether the computer may be used at now, reading run
// hours as wall-clock times in loc.
func (p *Policy) Evaluate(now time.Time, loc *time.Location, u Usage) Status {
	minutesLeft := -1
	if p.DailyLimitMinutes != nil {
		left := time.Duration(*p.DailyLimitMinutes)*time.Minute - u.Used
		minutesLeft = max(0, int(left/time.Minute))
	}
	if now.Before(u.ExtraUntil) {
		return Status{Allowed: true, NextChange: u.ExtraUntil, MinutesLeft: minutesLeft}
	}
	inHours, hoursNext := p.hoursAt(now, loc)
	if p.DailyLimitMinutes == nil {
		if inHours {
			return Status{Allowed: true, NextChange: hoursNext, MinutesLeft: -1}
		}
		return Status{Reason: ReasonRunHours, NextChange: hoursNext, MinutesLeft: -1}
	}
	limit := time.Duration(*p.DailyLimitMinutes) * time.Minute
	midnight := NextMidnight(now, loc)
	if u.Used >= limit {
		// Used up: nothing until midnight, then whatever the hours say.
		next := midnight
		if ok, n := p.hoursAt(midnight, loc); !ok {
			next = n
		}
		reason := ReasonDailyLimit
		if !inHours {
			reason = ReasonRunHours
		}
		return Status{Reason: reason, NextChange: next, MinutesLeft: 0}
	}
	if !inHours {
		return Status{Reason: ReasonRunHours, NextChange: hoursNext, MinutesLeft: minutesLeft}
	}
	// Allowed. Time only counts while the computer is in use, so the limit
	// ends no earlier than now plus what is left.
	next := hoursNext
	if end := now.Add(limit - u.Used); end.Before(midnight) && (next.IsZero() || end.Before(next)) {
		next = end
	}
	return Status{Allowed: true, NextChange: next, MinutesLeft: minutesLeft}
}

// hoursAt reports whether t is inside the run hours, and when that next
// changes (zero if never). A policy without run hours allows any time.
func (p *Policy) hoursAt(t time.Time, loc *time.Location) (bool, time.Time) {
	if len(p.RunHours) == 0 {
		return true, time.Time{}
	}
	for _, s := range p.spans(t, loc) {
		if !t.Before(s.start) && t.Before(s.end) {
			return true, s.end
		}
		if s.start.After(t) {
			return false, s.start
		}
	}
	return false, time.Time{}
}

// spans lists the run-hour stretches from the day before t to eight days
// after it, sorted and merged where they touch or overlap.
func (p *Policy) spans(t time.Time, loc *time.Location) []span {
	y, m, d := t.In(loc).Date()
	var out []span
	for i := -1; i <= 8; i++ {
		wd := time.Date(y, m, d+i, 12, 0, 0, 0, loc).Weekday()
		for _, r := range p.RunHours {
			if !slices.Contains(r.Days, dayNames[wd]) {
				continue
			}
			s, err1 := ParseClock(r.Start)
			e, err2 := ParseClock(r.End)
			if err1 != nil || err2 != nil {
				continue
			}
			start := time.Date(y, m, d+i, s/60, s%60, 0, 0, loc)
			endDay := d + i
			if e <= s {
				endDay++
			}
			end := time.Date(y, m, endDay, e/60, e%60, 0, 0, loc)
			out = append(out, span{start, end})
		}
	}
	slices.SortFunc(out, func(a, b span) int { return a.start.Compare(b.start) })
	merged := out[:0]
	for _, s := range out {
		if n := len(merged); n > 0 && !s.start.After(merged[n-1].end) {
			if s.end.After(merged[n-1].end) {
				merged[n-1].end = s.end
			}
			continue
		}
		merged = append(merged, s)
	}
	return merged
}

// NextMidnight is the start of the day after t in loc.
func NextMidnight(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, loc)
}

// DateKey is t's local date as YYYY-MM-DD.
func DateKey(t time.Time, loc *time.Location) string {
	return t.In(loc).Format(time.DateOnly)
}
