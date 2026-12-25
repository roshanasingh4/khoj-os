// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
)

// Cell is one square of the lab register.
type Cell struct {
	Date    string
	Minutes int
	State   string // "use" (a verified record), "none" (no record), "bad" (did not verify)
	Shade   int    // 0 to 4
}

// PCView is one computer of a school.
type PCView struct {
	Device   Device
	In       status.PCInput
	Status   status.PC
	Register []Cell
	Days     []Held // in the period, newest first
	DaysOn   int
	AvgUse   int // active minutes a day on days it was on
	Last     *record.Body
	NewKey   bool
	Update   string // "current", "staged" (installs on restart) or "behind" the newest version in the school
	Problems []ProblemRow
}

// AppShare is minutes for one category.
type AppShare struct {
	Cat     string
	Minutes int
	Pct     int // of the period's active minutes
	Width   int // of the largest category, for the bar
}

// DayPoint is one bar of the trend.
type DayPoint struct {
	Date    string
	Minutes int
	PCs     int
}

// SchoolView is everything a school page shows.
type SchoolView struct {
	Row      SchoolRow
	Status   status.School
	PCs      []PCView
	Dates    []string // school days in the period, oldest first
	Register []Cell   // the school's own row: average use per reporting computer
	Trend    []DayPoint
	Apps     []AppShare
	Minutes  int // active minutes in the period
	Verified int64
	Missing  int64
	Invalid  int
	LastSeen string
	Period   int
}

func shade(min int) int {
	switch {
	case min <= 0:
		return 0
	case min <= 30:
		return 1
	case min <= 90:
		return 2
	case min <= 180:
		return 3
	}
	return 4
}

// SchoolDays lists the Monday to Saturday dates of the n calendar days
// before today.
func SchoolDays(today string, n int) []string {
	t, err := time.Parse("2006-01-02", today)
	if err != nil {
		return nil
	}
	var out []string
	for d := t.AddDate(0, 0, -n); d.Before(t); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Sunday {
			out = append(out, d.Format("2006-01-02"))
		}
	}
	return out
}

func addDays(date string, n int) string {
	t, _ := time.Parse("2006-01-02", date)
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

var badKinds = map[string]bool{record.BadSignature: true, record.BadRecord: true, record.BrokenLink: true,
	record.Fork: true, record.DateOrder: true}

// School builds the view of one school over the last period days.
func (s *Server) School(ctx context.Context, row SchoolRow, period int, today string) (*SchoolView, error) {
	v := &SchoolView{Row: row, Period: period, Dates: SchoolDays(today, period)}
	devs, err := s.Store.Devices(ctx, row.Code)
	if err != nil {
		return nil, err
	}
	since := addDays(today, -max(period, 21))
	held, readBad, err := s.Store.Records(ctx, row.Code, since)
	if err != nil {
		return nil, err
	}
	statuses, err := s.Store.Statuses(ctx, row.Code)
	if err != nil {
		return nil, err
	}
	probs, err := s.Store.Problems(ctx, row.Code)
	if err != nil {
		return nil, err
	}
	badDay := map[string]map[string]bool{}
	for _, p := range append(probsAsProblems(probs), readBad...) {
		if badKinds[p.Kind] && p.Date != "" {
			if badDay[p.DeviceID] == nil {
				badDay[p.DeviceID] = map[string]bool{}
			}
			badDay[p.DeviceID][p.Date] = true
		}
	}
	readBadBy := map[string]int{}
	for _, p := range readBad {
		readBadBy[p.DeviceID]++
	}
	byDev := map[string][]Held{}
	for _, h := range held {
		byDev[h.DeviceID] = append(byDev[h.DeviceID], h)
	}
	// Earliest first sight per seat name, to spot a computer whose key changed.
	seatFirst := map[string]Device{}
	for _, d := range devs {
		if f, ok := seatFirst[d.Seat]; !ok || d.FirstSeen.Before(f.FirstSeen) {
			seatFirst[d.Seat] = d
		}
	}
	inSet := map[string]bool{}
	for _, d := range v.Dates {
		inSet[d] = true
	}
	appMin := map[string]int{}
	trend := map[string]DayPoint{}
	var ins []status.PCInput
	var pcs []status.PC
	for _, d := range devs {
		pv := PCView{Device: d}
		in := status.PCInput{DeviceID: d.ID, Seat: d.Seat, Invalid: d.Invalid + readBadBy[d.ID], Missing: int(d.HeadSeq - d.Count),
			Moved: d.Moved}
		if f := seatFirst[d.Seat]; d.Seat != "" && f.ID != d.ID && s.Store.Now().Sub(d.FirstSeen) < 30*24*time.Hour {
			in.NewKey, pv.NewKey = true, true
		}
		mins := map[string]int{}
		for _, h := range byDev[d.ID] {
			b := h.Body
			in.Days = append(in.Days, status.Day{Date: b.Date, MadeAt: b.MadeAt, Usage: b.Usage, Health: b.Health})
			if inSet[b.Date] || b.Date >= addDays(today, -period) {
				pv.Days = append(pv.Days, h)
				if b.Usage.OnMinutes > 0 {
					pv.DaysOn++
				}
				mins[b.Date] = b.Usage.ActiveMinutes
				for c, m := range b.Usage.Apps {
					appMin[c] += m
				}
				v.Minutes += b.Usage.ActiveMinutes
				t := trend[b.Date]
				t.Date, t.Minutes, t.PCs = b.Date, t.Minutes+b.Usage.ActiveMinutes, t.PCs+1
				trend[b.Date] = t
			}
			pv.Last = b
		}
		if st := statuses[d.ID]; st != nil {
			in.Status = &status.Day{Date: st.Date, MadeAt: st.MadeAt, Usage: st.Usage, Health: st.Health}
			if pv.Last == nil || st.Date >= pv.Last.Date {
				pv.Last = st
			}
		}
		if pv.DaysOn > 0 {
			total := 0
			for _, m := range mins {
				total += m
			}
			pv.AvgUse = total / pv.DaysOn
		}
		sort.Slice(pv.Days, func(i, j int) bool { return pv.Days[i].Seq > pv.Days[j].Seq })
		for _, date := range v.Dates {
			c := Cell{Date: date, State: "none"}
			if m, ok := mins[date]; ok {
				c.State, c.Minutes, c.Shade = "use", m, shade(m)
			}
			if badDay[d.ID][date] {
				c.State = "bad"
			}
			pv.Register = append(pv.Register, c)
		}
		pv.In = in
		pv.Status = status.ForPC(in, today)
		if pv.Status.LastSeen > v.LastSeen {
			v.LastSeen = pv.Status.LastSeen
		}
		v.Verified += d.Count
		v.Missing += d.HeadSeq - d.Count
		v.Invalid += in.Invalid
		ins = append(ins, in)
		pcs = append(pcs, pv.Status)
		v.PCs = append(v.PCs, pv)
	}
	v.Status = status.ForSchool(ins, pcs, today)
	// Update state: against the newest system version any computer of the
	// school runs, since the server does not know the release itself.
	newest := ""
	for _, pv := range v.PCs {
		if ver := pv.Status.Health.OS.Version; newerVersion(ver, newest) {
			newest = ver
		}
	}
	for i := range v.PCs {
		pv := &v.PCs[i]
		os := pv.Status.Health.OS
		switch {
		case os.Staged:
			pv.Update = "staged"
		case os.Version != "" && newerVersion(newest, os.Version):
			pv.Update = "behind"
		case os.Version != "":
			pv.Update = "current"
		}
		for _, p := range probs {
			if p.DeviceID == pv.Device.ID {
				pv.Problems = append(pv.Problems, p)
			}
		}
	}
	// The school's own register row: average use of the computers that reported.
	for i, date := range v.Dates {
		c := Cell{Date: date, State: "none"}
		n, total := 0, 0
		for _, pv := range v.PCs {
			switch pv.Register[i].State {
			case "use":
				n++
				total += pv.Register[i].Minutes
			case "bad":
				c.State = "bad"
			}
		}
		if n > 0 && c.State != "bad" {
			c.State, c.Minutes, c.Shade = "use", total/n, shade(total/n)
		}
		v.Register = append(v.Register, c)
	}
	for _, date := range v.Dates {
		p := trend[date]
		p.Date = date
		v.Trend = append(v.Trend, p)
	}
	largest := 0
	for c, m := range appMin {
		if m > 0 {
			v.Apps = append(v.Apps, AppShare{Cat: c, Minutes: m})
			largest = max(largest, m)
		}
	}
	sort.Slice(v.Apps, func(i, j int) bool {
		if v.Apps[i].Minutes != v.Apps[j].Minutes {
			return v.Apps[i].Minutes > v.Apps[j].Minutes
		}
		return v.Apps[i].Cat < v.Apps[j].Cat
	})
	for i := range v.Apps {
		if v.Minutes > 0 {
			v.Apps[i].Pct = (v.Apps[i].Minutes*100 + v.Minutes/2) / v.Minutes
		}
		v.Apps[i].Width = max(1, v.Apps[i].Minutes*100/largest)
	}
	// Computers sorted: most concern first, then by name.
	sort.SliceStable(v.PCs, func(i, j int) bool {
		a, b := v.PCs[i], v.PCs[j]
		if a.Status.Level != b.Status.Level {
			return a.Status.Level > b.Status.Level
		}
		return a.Device.Seat < b.Device.Seat
	})
	return v, nil
}

func probsAsProblems(ps []ProblemRow) []record.Problem {
	out := make([]record.Problem, len(ps))
	for i, p := range ps {
		out[i] = p.Problem
	}
	return out
}

// Overview is the list of schools.
type Overview struct {
	Schools  []*SchoolView
	Counts   [3]int // green, amber, red
	PCs      int
	Working  int
	Minutes  int
	Verified int64
	Expected int // computers the labs should have, where schools set it
	Joined   int // computers that have sent records, in those schools
}

// Overview builds every school's view. It is cached for a short while.
func (s *Server) Overview(ctx context.Context, period int, today string) (*Overview, error) {
	key := fmt.Sprintf("%s/%d", today, period)
	s.cacheMu.Lock()
	if c, ok := s.cache[key]; ok && time.Since(c.at) < 20*time.Second && c.gen == s.gen {
		s.cacheMu.Unlock()
		return c.ov, nil
	}
	gen := s.gen
	s.cacheMu.Unlock()
	rows, err := s.Store.Schools(ctx)
	if err != nil {
		return nil, err
	}
	ov := &Overview{}
	for _, r := range rows {
		v, err := s.School(ctx, r, period, today)
		if err != nil {
			return nil, err
		}
		ov.Schools = append(ov.Schools, v)
		ov.Counts[v.Status.Level]++
		ov.PCs += v.Status.Total
		ov.Working += v.Status.Working
		ov.Minutes += v.Minutes
		ov.Verified += v.Verified
		if r.Computers > 0 {
			ov.Expected += r.Computers
			ov.Joined += min(v.Status.Total, r.Computers)
		}
	}
	// Most concern first, then by name.
	sort.SliceStable(ov.Schools, func(i, j int) bool {
		a, b := ov.Schools[i], ov.Schools[j]
		if a.Status.Level != b.Status.Level {
			return a.Status.Level > b.Status.Level
		}
		return a.Row.Name < b.Row.Name
	})
	s.cacheMu.Lock()
	s.cache[key] = cached{ov: ov, at: time.Now(), gen: gen}
	s.cacheMu.Unlock()
	return ov, nil
}

type cached struct {
	ov  *Overview
	at  time.Time
	gen int
}

// newerVersion reports whether version a is after b ("1.10" after "1.9";
// "" is before everything).
func newerVersion(a, b string) bool {
	if a == "" || a == b {
		return false
	}
	if b == "" {
		return true
	}
	pa, pb := strings.FieldsFunc(a, notDigit), strings.FieldsFunc(b, notDigit)
	for i := 0; i < len(pa) && i < len(pb); i++ {
		na, ea := strconv.Atoi(pa[i])
		nb, eb := strconv.Atoi(pb[i])
		if ea != nil || eb != nil {
			if pa[i] != pb[i] {
				return pa[i] > pb[i]
			}
			continue
		}
		if na != nb {
			return na > nb
		}
	}
	return len(pa) > len(pb)
}

func notDigit(r rune) bool { return r < '0' || r > '9' }
