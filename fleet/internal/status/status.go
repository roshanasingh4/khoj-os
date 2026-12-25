// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package status turns verified records into one green, amber or red
// status per computer and per school, each with reasons in words. The same
// rules run on the school's collector and on the district server.
package status

import (
	"sort"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// Level is green, amber or red.
type Level int

// Levels, in order of concern.
const (
	Green Level = iota
	Amber
	Red
)

func (l Level) String() string {
	switch l {
	case Red:
		return "red"
	case Amber:
		return "amber"
	}
	return "green"
}

// Reason codes. The words for each are in the UI's messages.
const (
	NotReporting   = "not_reporting"   // red: no record for 6 or more school days
	Late           = "late"            // amber: no record for 2 to 5 school days
	DiskFailing    = "disk_failing"    // red: SMART says the disk is failing
	DiskWarning    = "disk_warning"    // amber: reallocated or pending sectors, or worn out
	DiskFull       = "disk_full"       // red: under 3% free
	LowSpace       = "low_space"       // amber: under 10% free
	FailedUnits    = "failed_units"    // amber: a system service has failed
	PowerCuts      = "power_cuts"      // amber: 3 or more power cuts in the last 7 days on
	OnBattery      = "on_battery"      // amber: over 20% of the time on battery
	UPSBattery     = "ups_battery"     // amber: the UPS asks for a new battery
	BatteryWorn    = "battery_worn"    // amber: a laptop battery holds under half its charge
	RecordsInvalid = "records_invalid" // amber: records that do not verify (the computer may be fine)
	RecordsMissing = "records_missing" // amber: records missing from the chain
	SomeRejected   = "pcs_rejected"    // amber: some computers' records were rejected
	NewKey         = "new_key"         // amber: a new key for a computer that had one
	Moved          = "moved"           // amber: the computer's records came from another school
	AllWorking     = "all_working"     // green
	NoReports      = "no_reports"      // red: no computer has reported for 6 school days
	MostDown       = "most_pcs_down"   // red: half the computers or more are red
	LabUnused      = "lab_unused"      // red: no use at all in the last 10 school days
	SomeDown       = "pcs_down"        // amber: some computers are red
	SomeAttention  = "pcs_attention"   // amber: some computers need attention
	LowUse         = "low_use"         // amber: under 30 minutes a computer a school day
	BatchMade      = "batch_made"      // amber: many days' records were signed within one hour
	NoData         = "no_data"         // red: nothing received yet
)

// Reason is one cause of a status.
type Reason struct {
	Code   string `json:"code"`
	Level  Level  `json:"level"`
	N      int    `json:"n,omitempty"`  // a count: computers, school days, minutes
	Of     int    `json:"of,omitempty"` // out of
	Detail string `json:"detail,omitempty"`
}

// Day is one verified day record of a computer.
type Day struct {
	Date   string
	MadeAt time.Time
	Usage  record.Usage
	Health record.Health
}

// PCInput is what is known about one computer.
type PCInput struct {
	DeviceID string
	Seat     string
	Days     []Day // sorted by date
	Status   *Day  // the latest "today so far", if any
	Invalid  int   // records that failed verification (bad signature, fork, broken link)
	Missing  int   // records missing from the chain
	NewKey   bool
	Moved    bool
}

// PC is a computer's status.
type PC struct {
	Level    Level
	Reasons  []Reason
	LastSeen string // the last day with a record or status
	Health   record.Health
	Missed   int // school days with no report since LastSeen
}

// SchoolDaysBetween counts Monday to Saturday days strictly between two
// dates.
func SchoolDaysBetween(from, to string) int {
	a, err1 := time.Parse("2006-01-02", from)
	b, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil {
		return 0
	}
	n := 0
	for d := a.AddDate(0, 0, 1); d.Before(b); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Sunday {
			n++
		}
	}
	return n
}

func add(rs *[]Reason, r Reason) { *rs = append(*rs, r) }

// ForPC rates one computer as of today.
func ForPC(in PCInput, today string) PC {
	var p PC
	var latest *Day
	if n := len(in.Days); n > 0 {
		latest = &in.Days[n-1]
	}
	if in.Status != nil && (latest == nil || in.Status.Date >= latest.Date) {
		latest = in.Status
	}
	if latest == nil {
		p.Level = Red
		p.Reasons = []Reason{{Code: NoData, Level: Red}}
		return p
	}
	p.LastSeen, p.Health = latest.Date, latest.Health
	if latest.Date == today {
		p.Missed = 0
	} else {
		p.Missed = SchoolDaysBetween(latest.Date, today)
	}
	var rs []Reason
	switch {
	case p.Missed >= 6:
		add(&rs, Reason{Code: NotReporting, Level: Red, N: p.Missed})
	case p.Missed >= 2:
		add(&rs, Reason{Code: Late, Level: Amber, N: p.Missed})
	}
	if in.Invalid > 0 {
		add(&rs, Reason{Code: RecordsInvalid, Level: Amber, N: in.Invalid})
	}
	if in.Missing > 0 {
		add(&rs, Reason{Code: RecordsMissing, Level: Amber, N: in.Missing})
	}
	h := p.Health
	for _, d := range h.Disks {
		switch {
		case d.Smart == "failed":
			add(&rs, Reason{Code: DiskFailing, Level: Red, Detail: d.Name})
		case d.Reallocated > 0 || d.Pending > 0 || (d.WearPct != nil && *d.WearPct >= 90):
			add(&rs, Reason{Code: DiskWarning, Level: Amber, Detail: d.Name, N: int(d.Reallocated + d.Pending)})
		}
	}
	for _, f := range h.Filesystems {
		switch pct := f.FreePct(); {
		case pct < 3:
			add(&rs, Reason{Code: DiskFull, Level: Red, N: int(pct + 0.5), Detail: f.Mount})
		case pct < 10:
			add(&rs, Reason{Code: LowSpace, Level: Amber, N: int(pct + 0.5), Detail: f.Mount})
		}
	}
	if len(h.FailedUnits) > 0 {
		add(&rs, Reason{Code: FailedUnits, Level: Amber, N: len(h.FailedUnits), Detail: strings.Join(h.FailedUnits, ", ")})
	}
	// Power over the last 7 days on.
	cuts, onBatt, on := 0, 0, 0
	recent := in.Days
	if len(recent) > 7 {
		recent = recent[len(recent)-7:]
	}
	for _, d := range recent {
		cuts += d.Health.UncleanShutdowns
		onBatt += d.Health.Power.OnBatteryMinutes
		on += d.Usage.OnMinutes
	}
	if cuts >= 3 {
		add(&rs, Reason{Code: PowerCuts, Level: Amber, N: cuts})
	}
	if on > 0 && onBatt*5 > on {
		add(&rs, Reason{Code: OnBattery, Level: Amber, N: onBatt * 100 / on})
	}
	if u := h.Power.UPS; u != nil && strings.Contains(" "+u.Status+" ", " RB ") {
		add(&rs, Reason{Code: UPSBattery, Level: Amber})
	}
	if b := h.Power.Battery; b != nil && b.HealthPct != nil && *b.HealthPct < 50 {
		add(&rs, Reason{Code: BatteryWorn, Level: Amber, N: *b.HealthPct})
	}
	if in.NewKey {
		add(&rs, Reason{Code: NewKey, Level: Amber})
	}
	if in.Moved {
		add(&rs, Reason{Code: Moved, Level: Amber})
	}
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].Level > rs[j].Level })
	p.Reasons = rs
	for _, r := range rs {
		if r.Level > p.Level {
			p.Level = r.Level
		}
	}
	return p
}

// School is a school's status.
type School struct {
	Level   Level
	Reasons []Reason
	Working int // computers not red
	Total   int
}

// Lookback is how many school days the usage rules look at.
const Lookback = 10

// ForSchool rates a school from its computers.
func ForSchool(ins []PCInput, pcs []PC, today string) School {
	s := School{Total: len(pcs)}
	if len(pcs) == 0 {
		s.Level, s.Reasons = Red, []Reason{{Code: NoData, Level: Red}}
		return s
	}
	red, amber, invalid, reporting := 0, 0, 0, 0
	for i, p := range pcs {
		switch p.Level {
		case Red:
			red++
		case Amber:
			amber++
		}
		if p.Level != Red {
			s.Working++
		}
		if ins[i].Invalid > 0 {
			invalid++
		}
		if p.LastSeen != "" && p.Missed < 6 {
			reporting++
		}
	}
	var rs []Reason
	if invalid > 0 {
		add(&rs, Reason{Code: SomeRejected, Level: Amber, N: invalid, Of: s.Total})
	}
	if reporting == 0 {
		add(&rs, Reason{Code: NoReports, Level: Red})
	}
	if red*2 >= s.Total && red > 0 {
		add(&rs, Reason{Code: MostDown, Level: Red, N: red, Of: s.Total})
	} else if red > 0 {
		add(&rs, Reason{Code: SomeDown, Level: Amber, N: red, Of: s.Total})
	}
	if amber > 0 {
		add(&rs, Reason{Code: SomeAttention, Level: Amber, N: amber, Of: s.Total})
	}
	// Use over the last 10 school days that have any record.
	if reporting > 0 {
		perDay := UsageByDay(ins)
		dates := make([]string, 0, len(perDay))
		for d := range perDay {
			if d < today {
				if t, err := time.Parse("2006-01-02", d); err == nil && t.Weekday() != time.Sunday {
					dates = append(dates, d)
				}
			}
		}
		sort.Strings(dates)
		if len(dates) > Lookback {
			dates = dates[len(dates)-Lookback:]
		}
		total, pcDays := 0, 0
		for _, d := range dates {
			total += perDay[d].Active
			pcDays += perDay[d].PCs
		}
		switch {
		case len(dates) >= 3 && total == 0:
			add(&rs, Reason{Code: LabUnused, Level: Red, N: len(dates)})
		case pcDays > 0 && total/pcDays < 30:
			add(&rs, Reason{Code: LowUse, Level: Amber, N: total / pcDays})
		}
	}
	if n := batchMade(ins); n >= 7 {
		add(&rs, Reason{Code: BatchMade, Level: Amber, N: n})
	}
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].Level > rs[j].Level })
	for _, r := range rs {
		if r.Level > s.Level {
			s.Level = r.Level
		}
	}
	if len(rs) == 0 {
		rs = []Reason{{Code: AllWorking, Level: Green, N: s.Working, Of: s.Total}}
	}
	s.Reasons = rs
	return s
}

// DayTotal is the lab's use on one day.
type DayTotal struct {
	Active   int // active minutes, all computers
	On       int
	Sessions int
	PCs      int // computers with a record that day
}

// UsageByDay adds up the computers' records per date.
func UsageByDay(ins []PCInput) map[string]DayTotal {
	out := map[string]DayTotal{}
	for _, in := range ins {
		for _, d := range in.Days {
			t := out[d.Date]
			t.Active += d.Usage.ActiveMinutes
			t.On += d.Usage.OnMinutes
			t.Sessions += d.Usage.Sessions
			t.PCs++
			out[d.Date] = t
		}
	}
	return out
}

// batchMade finds the most records of one computer signed within an hour
// of each other for different days. The agent signs one day at a time, when
// it ends (or at the next boot), so many days signed at once suggest
// records made up after the fact. It is a hint, not proof; see the README.
func batchMade(ins []PCInput) int {
	best := 0
	for _, in := range ins {
		times := make([]time.Time, 0, len(in.Days))
		for _, d := range in.Days {
			times = append(times, d.MadeAt)
		}
		sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
		j := 0
		for i := range times {
			for times[i].Sub(times[j]) > time.Hour {
				j++
			}
			if n := i - j + 1; n > best {
				best = n
			}
		}
	}
	return best
}
