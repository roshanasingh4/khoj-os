// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package status

import (
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

func healthy() record.Health {
	return record.Health{
		Disks:       []record.Disk{{Name: "sda", Smart: "passed"}},
		Filesystems: []record.FS{{Mount: "/", TotalMB: 100000, FreeMB: 60000}},
	}
}

// days makes n school days of records ending on end.
func days(end string, n, active int, h record.Health) []Day {
	t, _ := time.Parse("2006-01-02", end)
	var out []Day
	for len(out) < n {
		if t.Weekday() != time.Sunday {
			out = append([]Day{{Date: t.Format("2006-01-02"), MadeAt: t.Add(33 * time.Hour),
				Usage: record.Usage{OnMinutes: 360, ActiveMinutes: active}, Health: h}}, out...)
		}
		t = t.AddDate(0, 0, -1)
	}
	return out
}

func codes(rs []Reason) map[string]bool {
	m := map[string]bool{}
	for _, r := range rs {
		m[r.Code] = true
	}
	return m
}

const today = "2026-12-25" // a Friday

func TestHealthyPCIsGreen(t *testing.T) {
	p := ForPC(PCInput{Days: days("2026-12-24", 20, 200, healthy())}, today)
	if p.Level != Green || len(p.Reasons) != 0 || p.Missed != 0 {
		t.Fatalf("%+v", p)
	}
}

func TestPCRules(t *testing.T) {
	failing := healthy()
	failing.Disks[0].Smart = "failed"
	full := healthy()
	full.Filesystems[0].FreeMB = 2000
	worn := healthy()
	worn.Disks[0].Reallocated = 16
	worn.FailedUnits = []string{"khoj-tutor.service"}
	cases := []struct {
		name  string
		in    PCInput
		level Level
		code  string
	}{
		{"failing disk", PCInput{Days: days("2026-12-24", 5, 200, failing)}, Red, DiskFailing},
		{"full disk", PCInput{Days: days("2026-12-24", 5, 200, full)}, Red, DiskFull},
		{"reallocated sectors", PCInput{Days: days("2026-12-24", 5, 200, worn)}, Amber, DiskWarning},
		{"failed unit", PCInput{Days: days("2026-12-24", 5, 200, worn)}, Amber, FailedUnits},
		{"three days late", PCInput{Days: days("2026-12-21", 5, 200, healthy())}, Amber, Late},
		{"two weeks silent", PCInput{Days: days("2026-12-10", 5, 200, healthy())}, Red, NotReporting},
		{"bad records", PCInput{Days: days("2026-12-24", 5, 200, healthy()), Invalid: 1}, Amber, RecordsInvalid},
		{"missing records", PCInput{Days: days("2026-12-24", 5, 200, healthy()), Missing: 2}, Amber, RecordsMissing},
		{"no data", PCInput{}, Red, NoData},
	}
	for _, c := range cases {
		p := ForPC(c.in, today)
		if p.Level != c.level || !codes(p.Reasons)[c.code] {
			t.Errorf("%s: got %v %+v", c.name, p.Level, p.Reasons)
		}
	}
	// Saturday's record seen on Monday is on time (Sunday is not a school day).
	if p := ForPC(PCInput{Days: days("2026-12-26", 3, 200, healthy())}, "2026-12-28"); p.Level != Green {
		t.Fatalf("weekend: %+v", p)
	}
	// Power: three cuts in the last week.
	ds := days("2026-12-24", 7, 200, healthy())
	for i := 0; i < 3; i++ {
		ds[i*2].Health.UncleanShutdowns = 1
	}
	if p := ForPC(PCInput{Days: ds}, today); !codes(p.Reasons)[PowerCuts] {
		t.Fatalf("power: %+v", p)
	}
}

func TestSchoolRules(t *testing.T) {
	ok := PCInput{Days: days("2026-12-24", 12, 200, healthy())}
	failing := healthy()
	failing.Disks[0].Smart = "failed"
	bad := PCInput{Days: days("2026-12-24", 12, 200, failing)}
	rate := func(ins ...PCInput) School {
		var pcs []PC
		for _, in := range ins {
			pcs = append(pcs, ForPC(in, today))
		}
		return ForSchool(ins, pcs, today)
	}
	if s := rate(ok, ok, ok); s.Level != Green || s.Reasons[0].Code != AllWorking || s.Working != 3 {
		t.Fatalf("green: %+v", s)
	}
	if s := rate(ok, ok, bad); s.Level != Amber || !codes(s.Reasons)[SomeDown] || s.Working != 2 {
		t.Fatalf("one down: %+v", s)
	}
	if s := rate(ok, bad, bad); s.Level != Red || !codes(s.Reasons)[MostDown] {
		t.Fatalf("most down: %+v", s)
	}
	idle := PCInput{Days: days("2026-12-24", 12, 0, healthy())}
	if s := rate(idle, idle); s.Level != Red || !codes(s.Reasons)[LabUnused] {
		t.Fatalf("unused: %+v", s)
	}
	little := PCInput{Days: days("2026-12-24", 12, 12, healthy())}
	if s := rate(little, little); s.Level != Amber || !codes(s.Reasons)[LowUse] {
		t.Fatalf("low use: %+v", s)
	}
	forged := PCInput{Days: days("2026-12-24", 12, 200, healthy()), Invalid: 3}
	if s := rate(ok, forged); s.Level != Amber || !codes(s.Reasons)[SomeRejected] {
		t.Fatalf("invalid: %+v", s)
	}
	batch := PCInput{Days: days("2026-12-24", 12, 200, healthy())}
	for i := range batch.Days {
		batch.Days[i].MadeAt = time.Date(2026, 12, 24, 20, i, 0, 0, time.UTC)
	}
	if s := rate(ok, batch); !codes(s.Reasons)[BatchMade] {
		t.Fatalf("batch: %+v", s)
	}
}
