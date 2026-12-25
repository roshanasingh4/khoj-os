// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"testing"
	"time"
)

func kolkata(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// at parses "2006-01-02 15:04" in loc.
func at(t *testing.T, loc *time.Location, s string) time.Time {
	t.Helper()
	tm, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func withHours(rules ...RunHours) Policy {
	p := Default()
	p.RunHours = rules
	if err := p.Normalize(); err != nil {
		panic(err)
	}
	return p
}

func limit(p Policy, m int) Policy {
	p.DailyLimitMinutes = &m
	return p
}

var weekdays = []string{"mon", "tue", "wed", "thu", "fri"}

func TestCalendarAssumption(t *testing.T) {
	loc := kolkata(t)
	if wd := at(t, loc, "2026-12-25 12:00").Weekday(); wd != time.Friday {
		t.Fatalf("2026-12-25 is a %v; the tests below assume Friday", wd)
	}
}

type scheduleCase struct {
	name    string
	p       Policy
	now     string
	used    time.Duration
	allowed bool
	reason  string
	next    string
	left    int
}

func runCases(t *testing.T, cases []scheduleCase) {
	t.Helper()
	loc := kolkata(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := c.p.Evaluate(at(t, loc, c.now), loc, Usage{Used: c.used})
			if s.Allowed != c.allowed || s.Reason != c.reason {
				t.Errorf("allowed=%v reason=%q, want %v %q", s.Allowed, s.Reason, c.allowed, c.reason)
			}
			var want time.Time
			if c.next != "" {
				want = at(t, loc, c.next)
			}
			if !s.NextChange.Equal(want) {
				t.Errorf("next change %v, want %v", s.NextChange.In(loc), want)
			}
			if s.MinutesLeft != c.left {
				t.Errorf("minutes left %d, want %d", s.MinutesLeft, c.left)
			}
		})
	}
}

func TestWeekdayHours(t *testing.T) {
	school := withHours(RunHours{Days: weekdays, Start: "06:00", End: "21:00"})
	runCases(t, []scheduleCase{
		{"friday morning", school, "2026-12-25 10:00", 0, true, "", "2026-12-25 21:00", -1},
		{"start is inside", school, "2026-12-25 06:00", 0, true, "", "2026-12-25 21:00", -1},
		{"end is outside", school, "2026-12-25 21:00", 0, false, ReasonRunHours, "2026-12-28 06:00", -1},
		{"saturday", school, "2026-12-26 12:00", 0, false, ReasonRunHours, "2026-12-28 06:00", -1},
		{"sunday night", school, "2026-12-27 23:59", 0, false, ReasonRunHours, "2026-12-28 06:00", -1},
		{"before start", school, "2026-12-24 05:59", 0, false, ReasonRunHours, "2026-12-24 06:00", -1},
	})
}

func TestRangesCrossingMidnight(t *testing.T) {
	late := withHours(RunHours{Days: []string{"fri"}, Start: "22:00", End: "02:00"})
	sunday := withHours(RunHours{Days: []string{"sun"}, Start: "22:00", End: "01:00"})
	runCases(t, []scheduleCase{
		{"friday late", late, "2026-12-25 23:00", 0, true, "", "2026-12-26 02:00", -1},
		{"saturday small hours", late, "2026-12-26 01:59", 0, true, "", "2026-12-26 02:00", -1},
		{"saturday 02:00", late, "2026-12-26 02:00", 0, false, ReasonRunHours, "2027-01-01 22:00", -1},
		{"friday small hours (thursday night)", late, "2026-12-25 01:00", 0, false, ReasonRunHours, "2026-12-25 22:00", -1},
		{"sunday into monday", sunday, "2026-12-28 00:30", 0, true, "", "2026-12-28 01:00", -1},
		{"monday after", sunday, "2026-12-28 01:00", 0, false, ReasonRunHours, "2027-01-03 22:00", -1},
	})
}

func TestTouchingAndOverlappingRanges(t *testing.T) {
	touching := withHours(
		RunHours{Days: []string{"mon"}, Start: "20:00", End: "24:00"},
		RunHours{Days: []string{"tue"}, Start: "00:00", End: "08:00"},
	)
	overlap := withHours(
		RunHours{Days: weekdays, Start: "06:00", End: "12:00"},
		RunHours{Days: weekdays, Start: "11:00", End: "15:00"},
	)
	allDay := withHours(RunHours{Days: []string{"sat", "sun"}, Start: "00:00", End: "24:00"})
	runCases(t, []scheduleCase{
		{"24:00 joins next day's 00:00", touching, "2026-12-28 23:00", 0, true, "", "2026-12-29 08:00", -1},
		{"overlap merged", overlap, "2026-12-25 10:00", 0, true, "", "2026-12-25 15:00", -1},
		{"weekend all day", allDay, "2026-12-26 03:00", 0, true, "", "2026-12-28 00:00", -1},
	})
}

func TestNoRunHours(t *testing.T) {
	free := Default()
	runCases(t, []scheduleCase{
		{"any time", free, "2026-12-26 03:00", 0, true, "", "", -1},
	})
}

func TestDailyLimit(t *testing.T) {
	school := limit(withHours(RunHours{Days: weekdays, Start: "06:00", End: "21:00"}), 60)
	free := limit(Default(), 60)
	runCases(t, []scheduleCase{
		{"half used", school, "2026-12-25 10:00", 30 * time.Minute, true, "", "2026-12-25 10:30", 30},
		{"limit ends after hours", school, "2026-12-25 20:50", 0, true, "", "2026-12-25 21:00", 60},
		{"used up", school, "2026-12-25 10:00", 60 * time.Minute, false, ReasonDailyLimit, "2026-12-28 06:00", 0},
		{"over", school, "2026-12-25 10:00", 90 * time.Minute, false, ReasonDailyLimit, "2026-12-28 06:00", 0},
		{"outside hours and used up", school, "2026-12-25 22:00", 60 * time.Minute, false, ReasonRunHours, "2026-12-28 06:00", 0},
		{"outside hours, time left", school, "2026-12-25 22:00", 10 * time.Minute, false, ReasonRunHours, "2026-12-28 06:00", 50},
		{"no hours, used up: midnight", free, "2026-12-25 10:00", 60 * time.Minute, false, ReasonDailyLimit, "2026-12-26 00:00", 0},
		{"no hours, limit past midnight", free, "2026-12-25 23:50", 0, true, "", "", 60},
		{"no hours, limit before midnight", free, "2026-12-25 23:00", 45 * time.Minute, true, "", "2026-12-25 23:15", 15},
	})
}

func TestTimeZone(t *testing.T) {
	loc := kolkata(t)
	p := withHours(RunHours{Days: weekdays, Start: "06:00", End: "21:00"})
	// 00:45 UTC on Friday is 06:15 in India.
	now := time.Date(2026, 12, 25, 0, 45, 0, 0, time.UTC)
	s := p.Evaluate(now, loc, Usage{})
	if !s.Allowed {
		t.Fatal("06:15 IST should be allowed")
	}
	if want := time.Date(2026, 12, 25, 15, 30, 0, 0, time.UTC); !s.NextChange.Equal(want) {
		t.Errorf("next change %v, want %v", s.NextChange.UTC(), want)
	}
	if s := p.Evaluate(now, time.UTC, Usage{}); s.Allowed {
		t.Error("00:45 UTC read in UTC should be outside the hours")
	}
	// The local date, used for the daily limit, follows the zone too.
	if got := DateKey(time.Date(2026, 12, 24, 19, 0, 0, 0, time.UTC), loc); got != "2026-12-25" {
		t.Errorf("DateKey = %s", got)
	}
	if got := NextMidnight(now, loc); !got.Equal(at(t, loc, "2026-12-26 00:00")) {
		t.Errorf("NextMidnight = %v", got)
	}
}

func TestExtraTime(t *testing.T) {
	loc := kolkata(t)
	p := limit(withHours(RunHours{Days: weekdays, Start: "06:00", End: "21:00"}), 30)
	now := at(t, loc, "2026-12-25 21:30")
	until := now.Add(15 * time.Minute)
	s := p.Evaluate(now, loc, Usage{Used: time.Hour, ExtraUntil: until})
	if !s.Allowed || !s.NextChange.Equal(until) {
		t.Errorf("with extra time: %+v", s)
	}
	s = p.Evaluate(until, loc, Usage{Used: time.Hour, ExtraUntil: until})
	if s.Allowed {
		t.Error("allowed after the extra time ended")
	}
}
