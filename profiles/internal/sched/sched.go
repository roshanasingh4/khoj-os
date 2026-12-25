// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sched is the time-range logic shared by per-profile run hours and
// the fair-share rota. A Range has the same meaning as a policy run_hours
// entry (docs/contracts.md): days of the week, "HH:MM" start and end in local
// time, an end of "24:00" allowed, and an end at or before the start running
// past midnight into the next day.
package sched

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"
)

// Range is one stretch of time on some days of the week.
type Range struct {
	Days  []string `json:"days"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

// DayKeys are the day names in time.Weekday order.
var DayKeys = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// ParseHM reads "HH:MM" as minutes after midnight. "24:00" is allowed only
// when end is true.
func ParseHM(s string, end bool) (int, error) {
	if len(s) != 5 || s[2] != ':' {
		return 0, fmt.Errorf("time %q is not HH:MM", s)
	}
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("time %q is not HH:MM", s)
		}
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	if m > 59 || h > 24 || (h == 24 && (m != 0 || !end)) {
		return 0, fmt.Errorf("time %q is out of range", s)
	}
	return h*60 + m, nil
}

// FormatHM writes minutes after midnight as "HH:MM".
func FormatHM(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// Validate checks one range.
func (r Range) Validate() error {
	if len(r.Days) == 0 || len(r.Days) > 7 {
		return errors.New("days must list 1 to 7 days")
	}
	seen := map[string]bool{}
	for _, d := range r.Days {
		if !slices.Contains(DayKeys, d) {
			return fmt.Errorf("unknown day %q", d)
		}
		if seen[d] {
			return fmt.Errorf("day %q listed twice", d)
		}
		seen[d] = true
	}
	if _, err := ParseHM(r.Start, false); err != nil {
		return err
	}
	if _, err := ParseHM(r.End, true); err != nil {
		return err
	}
	return nil
}

// span is the [start, end) of r on the given day, or false if r does not
// start on that day.
func (r Range) span(day time.Time) (time.Time, time.Time, bool) {
	if !slices.Contains(r.Days, DayKeys[day.Weekday()]) {
		return time.Time{}, time.Time{}, false
	}
	s, err1 := ParseHM(r.Start, false)
	e, err2 := ParseHM(r.End, true)
	if err1 != nil || err2 != nil {
		return time.Time{}, time.Time{}, false
	}
	y, mo, d := day.Date()
	loc := day.Location()
	start := time.Date(y, mo, d, s/60, s%60, 0, 0, loc)
	if e <= s {
		e += 24 * 60
	}
	end := time.Date(y, mo, d, 0, 0, 0, 0, loc).Add(time.Duration(e) * time.Minute)
	return start, end, true
}

// In reports whether t falls inside r.
func (r Range) In(t time.Time) bool {
	y, mo, d := t.Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	for _, off := range []int{0, -1} {
		if s, e, ok := r.span(today.AddDate(0, 0, off)); ok && !t.Before(s) && t.Before(e) {
			return true
		}
	}
	return false
}

// Within reports whether t falls in any of rs. An empty list allows any time.
func Within(rs []Range, t time.Time) bool {
	if len(rs) == 0 {
		return true
	}
	for _, r := range rs {
		if r.In(t) {
			return true
		}
	}
	return false
}

// Current returns the index of the first range of rs that holds t, and the end
// of that stretch, or -1.
func Current(rs []Range, t time.Time) (int, time.Time) {
	y, mo, d := t.Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	for i, r := range rs {
		for _, off := range []int{0, -1} {
			if s, e, ok := r.span(today.AddDate(0, 0, off)); ok && !t.Before(s) && t.Before(e) {
				return i, e
			}
		}
	}
	return -1, time.Time{}
}

// Next returns the index and start of the next range of rs that begins after
// t (within 8 days), or -1.
func Next(rs []Range, t time.Time) (int, time.Time) {
	y, mo, d := t.Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	best, bestAt := -1, time.Time{}
	for i, r := range rs {
		for off := 0; off <= 8; off++ {
			if s, _, ok := r.span(today.AddDate(0, 0, off)); ok && s.After(t) {
				if best < 0 || s.Before(bestAt) {
					best, bestAt = i, s
				}
				break
			}
		}
	}
	return best, bestAt
}

// NextChange is the next moment after t when Within(rs, ·) changes, or false
// if it never does in the next 8 days.
func NextChange(rs []Range, t time.Time) (time.Time, bool) {
	if len(rs) == 0 {
		return time.Time{}, false
	}
	y, mo, d := t.Date()
	today := time.Date(y, mo, d, 0, 0, 0, 0, t.Location())
	var cands []time.Time
	for _, r := range rs {
		for off := -1; off <= 8; off++ {
			if s, e, ok := r.span(today.AddDate(0, 0, off)); ok {
				cands = append(cands, s, e)
			}
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Before(cands[j]) })
	now := Within(rs, t)
	for _, c := range cands {
		if c.After(t) && Within(rs, c) != now {
			return c, true
		}
	}
	return time.Time{}, false
}

// DateKey is the local date of t as YYYY-MM-DD.
func DateKey(t time.Time) string { return t.Format("2006-01-02") }

// NextMidnight is the start of the day after t.
func NextMidnight(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d+1, 0, 0, 0, 0, t.Location())
}
