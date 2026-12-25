// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sim

import (
	"fmt"

	"github.com/roshanasingh4/khoj-os/impact/internal/dp"
	"github.com/roshanasingh4/khoj-os/impact/internal/period"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

// Result counts what Compare checked.
type Result struct {
	Problems []string
	Bins     int
	Noisy    int
	Exact    int
}

// Compare checks a released report against the truth: the same groups are
// shown and suppressed, the group sizes are exact, and every noisy count is
// within the noise bound that fails with probability p.
func Compare(t *PeriodTruth, r *record.Report, k int, p float64, res *Result) {
	bad := func(format string, args ...any) {
		res.Problems = append(res.Problems, fmt.Sprintf("%s %s: ", r.School.Code, r.Period.ID)+fmt.Sprintf(format, args...))
	}
	pv := r.Privacy
	if pv.K != k {
		bad("k is %d, want %d", pv.K, k)
	}
	lb := dp.Margin(pv.EpsLevels, 1, p)
	gb := dp.Margin(pv.EpsGains, 1, p)
	per, err := period.Parse(r.Period.ID)
	if err != nil {
		bad("%v", err)
		return
	}
	ub := dp.Margin(pv.EpsUsage, float64(pv.ClipWeekMinutes*per.Weeks()), p)
	check := func(where string, noisy []int, truth []int, bound int64) {
		if len(noisy) != len(truth) {
			bad("%s: %d bins, want %d", where, len(noisy), len(truth))
			return
		}
		for i := range truth {
			res.Bins++
			d := int64(noisy[i] - truth[i])
			if d != 0 {
				res.Noisy++
			}
			if d > bound || d < -bound {
				bad("%s bin %d: %d, true %d, bound %d", where, i, noisy[i], truth[i], bound)
			}
		}
	}
	shown := map[int]record.Grade{}
	for _, g := range r.Grades {
		shown[g.Grade] = g
	}
	supp := map[string]bool{}
	for _, s := range r.Suppressed {
		supp[fmt.Sprintf("%d/%s", s.Grade, s.Group)] = true
	}
	want := func(g int, group string, n int, has bool) {
		key := fmt.Sprintf("%d/%s", g, group)
		switch {
		case n >= k && !has:
			bad("class %d %s (%d profiles) not shown", g, group, n)
		case n < k && has:
			bad("class %d %s (%d profiles) shown under k", g, group, n)
		case n > 0 && n < k && !supp[key]:
			bad("class %d %s (%d profiles) not listed as suppressed", g, group, n)
		case n >= k && supp[key]:
			bad("class %d %s listed as suppressed", g, group)
		}
	}
	pooledProfiles := 0
	var usageTruth, released int
	for g, gt := range t.Grades {
		sg, ok := shown[g]
		want(g, "paired", gt.PairedN, ok && sg.Paired != nil)
		want(g, "new", gt.NewN, ok && sg.New != nil)
		want(g, "usage", gt.Profiles, ok && sg.Usage != nil)
		if ok && sg.Paired != nil {
			if sg.Paired.N != gt.PairedN {
				bad("class %d paired n %d, true %d", g, sg.Paired.N, gt.PairedN)
			} else {
				res.Exact++
			}
			check(fmt.Sprintf("class %d baseline", g), sg.Paired.Baseline, gt.Baseline[:], lb)
			check(fmt.Sprintf("class %d now", g), sg.Paired.Now, gt.Now[:], lb)
			for _, a := range record.Areas {
				tg := gt.Gains[a]
				check(fmt.Sprintf("class %d gains %s", g, a), *sg.Paired.Gains.ByArea(a), tg[:], gb)
			}
		}
		if ok && sg.New != nil {
			if sg.New.N != gt.NewN {
				bad("class %d new n %d, true %d", g, sg.New.N, gt.NewN)
			}
			check(fmt.Sprintf("class %d new", g), sg.New.Bins, gt.New[:], lb)
		}
		if ok && sg.Usage != nil {
			if sg.Usage.Profiles != gt.Profiles {
				bad("class %d profiles %d, true %d", g, sg.Usage.Profiles, gt.Profiles)
			}
			check(fmt.Sprintf("class %d minutes", g), []int{sg.Usage.Minutes}, []int{gt.Minutes}, ub)
			usageTruth += gt.Minutes
			released++
		} else if gt.Profiles > 0 && gt.Profiles < k {
			pooledProfiles += gt.Profiles
		}
	}
	for _, g := range r.Grades {
		if _, ok := t.Grades[g.Grade]; !ok {
			bad("class %d shown but has no data", g.Grade)
		}
	}
	// School totals: the pooled group is released when it reaches k.
	if pooledProfiles >= k {
		released++
		for _, gt := range t.Grades {
			if gt.Profiles < k {
				usageTruth += gt.Minutes
			}
		}
	}
	if d := int64(r.Usage.PracticeMinutes - usageTruth); d > int64(released)*ub || d < -int64(released)*ub {
		bad("school practice minutes %d, true %d", r.Usage.PracticeMinutes, usageTruth)
	}
	wantReleased := t.Devices >= record.MinDevices && r.Usage.Profiles >= k
	if r.Usage.Released != wantReleased {
		bad("school books and lab released=%v, want %v (%d computers)", r.Usage.Released, wantReleased, t.Devices)
	}
	if wantReleased {
		if r.Usage.Devices != t.Devices || r.Usage.BooksOpened != t.BooksOpened || r.Usage.BookMinutes != t.BookMinutes ||
			r.Usage.LabOnMinutes != t.LabOn || r.Usage.LabActiveMinutes != t.LabActive {
			bad("school books or lab totals differ from the truth")
		}
		for c, v := range t.Apps {
			if r.Usage.Apps[c] != v {
				bad("lab app %s: %d, true %d", c, r.Usage.Apps[c], v)
			}
		}
	}
}
