// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package period is the fixed reporting calendar: the Indian academic year
// (April to March) in three terms, the same for every school, so a computer
// can tell which term a checkpoint belongs to without asking anyone.
//
//	T1: 1 April to 31 July
//	T2: 1 August to 30 November
//	T3: 1 December to 31 March
package period

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// Period is one term.
type Period struct {
	ID    string `json:"id"`
	Year  string `json:"year"`
	Term  int    `json:"term"`
	Start string `json:"start"`
	End   string `json:"end"`
}

const layout = "2006-01-02"

var reID = regexp.MustCompile(`^(\d{4})-(\d{2})-T([123])$`)

func make1(y, term int) Period {
	var start, end time.Time
	switch term {
	case 1:
		start, end = date(y, 4, 1), date(y, 7, 31)
	case 2:
		start, end = date(y, 8, 1), date(y, 11, 30)
	default:
		start, end = date(y, 12, 1), date(y+1, 3, 31)
	}
	year := fmt.Sprintf("%d-%02d", y, (y+1)%100)
	return Period{ID: fmt.Sprintf("%s-T%d", year, term), Year: year, Term: term, Start: start.Format(layout), End: end.Format(layout)}
}

func date(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }

// Of is the term a date ("YYYY-MM-DD") falls in.
func Of(day string) (Period, error) {
	t, err := time.Parse(layout, day)
	if err != nil {
		return Period{}, err
	}
	y, m := t.Year(), int(t.Month())
	switch {
	case m >= 4 && m <= 7:
		return make1(y, 1), nil
	case m >= 8 && m <= 11:
		return make1(y, 2), nil
	case m == 12:
		return make1(y, 3), nil
	default:
		return make1(y-1, 3), nil
	}
}

// Parse reads a period id such as "2026-27-T1".
func Parse(id string) (Period, error) {
	m := reID.FindStringSubmatch(id)
	if m == nil {
		return Period{}, fmt.Errorf("not a period id: %q", id)
	}
	y, _ := strconv.Atoi(m[1])
	next, _ := strconv.Atoi(m[2])
	if (y+1)%100 != next {
		return Period{}, fmt.Errorf("not a period id: %q", id)
	}
	term, _ := strconv.Atoi(m[3])
	return make1(y, term), nil
}

// Contains is true when day is in the period.
func (p Period) Contains(day string) bool { return day >= p.Start && day <= p.End }

// Days is the number of days in the period.
func (p Period) Days() int {
	s, _ := time.Parse(layout, p.Start)
	e, _ := time.Parse(layout, p.End)
	return int(e.Sub(s).Hours()/24) + 1
}

// Weeks is the number of weeks a profile's capped minutes can add up over:
// the days rounded up to whole weeks, plus one for a partial week at each end.
func (p Period) Weeks() int { return (p.Days()+6)/7 + 1 }

// ClosedBy is true when the period ended at least grace days before now, so
// its records have had time to reach the hub.
func (p Period) ClosedBy(now time.Time, grace int) bool {
	e, _ := time.Parse(layout, p.End)
	return !now.UTC().Before(e.AddDate(0, 0, grace+1))
}
