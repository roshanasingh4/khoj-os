// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package aggregate turns computers' verified day records into a school's
// term report: it adds the records up by class, leaves out every group
// under k, adds differentially private noise to every count, and releases
// each term once.
package aggregate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/dp"
	"github.com/roshanasingh4/khoj-os/impact/internal/period"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

// OptIn is the school's decision to take part, as set on the school
// dashboard: who decided (a role, never a name), when, and which notice
// guardians were given.
type OptIn struct {
	By     string `json:"by"`
	At     string `json:"at"`
	Notice string `json:"notice"`
}

// Config is the hub's impact settings (impact.json).
type Config struct {
	School          record.School `json:"school"`
	K               int           `json:"k"`
	EpsLevels       float64       `json:"eps_levels"`
	EpsGains        float64       `json:"eps_gains"`
	EpsUsage        float64       `json:"eps_usage"`
	EpsYearCap      float64       `json:"eps_year_cap"`
	ClipWeekMinutes int           `json:"clip_week_minutes"`
	GraceDays       int           `json:"grace_days"`
	OptIn           *OptIn        `json:"opt_in"`
}

// Defaults are the published settings. A school may make them stricter
// (a larger k, smaller epsilons), never looser.
var Defaults = Config{K: 10, EpsLevels: 0.5, EpsGains: 0.2, EpsUsage: 0.5, EpsYearCap: 7.5, ClipWeekMinutes: 120, GraceDays: 14}

// Notice is the guardian notice version this aggregator works with.
const Notice = "impact-2026-12-v1"

// LoadConfig reads the defaults file and then the school's file over it.
// Either may be missing.
func LoadConfig(paths ...string) (Config, error) {
	c := Defaults
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return c, err
		}
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return c, fmt.Errorf("%s: %v", p, err)
		}
	}
	return c, c.Validate()
}

// Validate refuses settings looser than the defaults.
func (c Config) Validate() error {
	d := Defaults
	switch {
	case c.K < record.MinK:
		return fmt.Errorf("k must be at least %d", record.MinK)
	case !(c.EpsLevels > 0 && c.EpsLevels <= d.EpsLevels), !(c.EpsGains > 0 && c.EpsGains <= d.EpsGains),
		!(c.EpsUsage > 0 && c.EpsUsage <= d.EpsUsage), !(c.EpsYearCap > 0 && c.EpsYearCap <= d.EpsYearCap):
		return errors.New("each epsilon must be above 0 and no more than the default")
	case c.ClipWeekMinutes < 30 || c.ClipWeekMinutes > 600:
		return errors.New("clip_week_minutes must be 30 to 600")
	case c.GraceDays < 0 || c.GraceDays > 60:
		return errors.New("grace_days must be 0 to 60")
	}
	return nil
}

// EpsPeriod is what one term's report spends for one profile: two level
// distributions, a gain distribution per area, and practice minutes.
func (c Config) EpsPeriod() float64 {
	return 2*c.EpsLevels + float64(len(record.Areas))*c.EpsGains + c.EpsUsage
}

// GradeTotals are a class's exact totals, before suppression and noise.
// They never leave the hub.
type GradeTotals struct {
	PairedN  int
	Baseline [record.Bins]int
	Now      [record.Bins]int
	Gains    map[string]*[record.GainBins]int
	NewN     int
	New      [record.Bins]int
	Profiles int
	Minutes  int
}

// Totals are a term's exact totals for a school.
type Totals struct {
	Grades      map[int]*GradeTotals
	Devices     int
	Records     int
	Digest      string
	BooksOpened int
	BookMinutes int
	LabOn       int
	LabActive   int
	Apps        map[string]int
}

// GainBin is the gain bin of a level change.
func GainBin(delta int) int {
	switch {
	case delta <= -1:
		return 0
	case delta == 0:
		return 1
	case delta == 1:
		return 2
	default:
		return 3
	}
}

func (t *Totals) grade(g int) *GradeTotals {
	gt := t.Grades[g]
	if gt == nil {
		gt = &GradeTotals{Gains: map[string]*[record.GainBins]int{}}
		for _, a := range record.Areas {
			gt.Gains[a] = &[record.GainBins]int{}
		}
		t.Grades[g] = gt
	}
	return gt
}

// Tally adds up the days of one school and one term. A day's minutes for a
// class are capped at its profiles times the weekly cap, in case a computer
// is broken.
func Tally(p period.Period, school string, clipWeek int, chains map[string]*record.Chain) *Totals {
	t := &Totals{Grades: map[int]*GradeTotals{}, Apps: map[string]int{}}
	var hashes []string
	ids := make([]string, 0, len(chains))
	for id := range chains {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := chains[id]
		maxProfiles := map[int]int{}
		used := false
		for i, d := range c.Days {
			if d.School != school || !p.Contains(d.Date) {
				continue
			}
			used = true
			t.Records++
			hashes = append(hashes, c.Hashes[i])
			for _, pr := range d.Practice {
				gt := t.grade(pr.Grade)
				if pr.Profiles > maxProfiles[pr.Grade] {
					maxProfiles[pr.Grade] = pr.Profiles
				}
				gt.Minutes += min(pr.Minutes, pr.Profiles*clipWeek)
			}
			for _, cp := range d.Checkpoints {
				gt := t.grade(cp.Grade)
				if cp.Baseline == nil {
					if cp.Area == "overall" {
						gt.NewN += cp.Count
						gt.New[cp.Level] += cp.Count
					}
					continue
				}
				if cp.Area == "overall" {
					gt.PairedN += cp.Count
					gt.Baseline[*cp.Baseline] += cp.Count
					gt.Now[cp.Level] += cp.Count
				}
				gt.Gains[cp.Area][GainBin(cp.Level-*cp.Baseline)] += cp.Count
			}
			t.BooksOpened += d.Books.Opened
			t.BookMinutes += d.Books.Minutes
			t.LabOn += d.Lab.OnMinutes
			t.LabActive += d.Lab.ActiveMinutes
			for k, v := range d.Lab.Apps {
				t.Apps[k] += v
			}
		}
		if used {
			t.Devices++
		}
		for g, n := range maxProfiles {
			t.grade(g).Profiles += n
		}
	}
	sort.Strings(hashes)
	h := sha256.Sum256([]byte(strings.Join(hashes, "\n")))
	t.Digest = hex.EncodeToString(h[:])
	return t
}

// MarginP is the chance the noise falls outside the margins shown.
const MarginP = 0.05

func noisyBins(src dp.Source, bins []int, eps float64) []int {
	out := make([]int, len(bins))
	for i, v := range bins {
		out[i] = int(dp.Add(src, int64(v), eps, 1))
	}
	return out
}

// Build makes the report body for a term from its totals. yearSpent is the
// epsilon already spent by earlier reports of the same academic year.
func Build(c Config, p period.Period, t *Totals, src dp.Source, test bool, yearSpent float64, now time.Time) (*record.Report, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if c.OptIn == nil || c.OptIn.By == "" || c.OptIn.At == "" || c.OptIn.Notice != Notice {
		return nil, errors.New("the school has not opted in with the current guardian notice")
	}
	ep := c.EpsPeriod()
	if yearSpent+ep > c.EpsYearCap+1e-9 {
		return nil, fmt.Errorf("the year's privacy budget is spent (%.2f of %.2f)", yearSpent, c.EpsYearCap)
	}
	weeks := p.Weeks()
	usageSens := float64(c.ClipWeekMinutes * weeks)
	r := &record.Report{
		Schema: record.Schema,
		Kind:   record.KindReport,
		Test:   test,
		School: c.School,
		Period: record.Period{ID: p.ID, Year: p.Year, Term: p.Term, Start: p.Start, End: p.End},
		MadeAt: now.UTC().Truncate(time.Second),
		Privacy: record.Privacy{
			K:               c.K,
			Mechanism:       "two-sided geometric",
			Unit:            "practice profile",
			EpsLevels:       c.EpsLevels,
			EpsGains:        c.EpsGains,
			EpsUsage:        c.EpsUsage,
			EpsPeriod:       ep,
			EpsYearSpent:    yearSpent + ep,
			EpsYearCap:      c.EpsYearCap,
			ClipWeekMinutes: c.ClipWeekMinutes,
			MarginP:         MarginP,
		},
		Inputs:     record.Inputs{Devices: t.Devices, Records: t.Records, Digest: t.Digest},
		Grades:     []record.Grade{},
		Suppressed: []record.Suppressed{},
		Usage:      record.SchoolUsage{Apps: map[string]int{}},
	}
	levelMargin := int(dp.Margin(c.EpsLevels, 1, MarginP))
	gainMargin := int(dp.Margin(c.EpsGains, 1, MarginP))
	usageMargin := int(dp.Margin(c.EpsUsage, usageSens, MarginP))
	grades := make([]int, 0, len(t.Grades))
	for g := range t.Grades {
		grades = append(grades, g)
	}
	sort.Ints(grades)
	pooledProfiles, pooledMinutes := 0, 0
	var noisyGroups int
	for _, g := range grades {
		gt := t.Grades[g]
		out := record.Grade{Grade: g}
		if gt.PairedN >= c.K {
			pd := &record.Paired{N: gt.PairedN, LevelMargin: levelMargin, GainMargin: gainMargin}
			pd.Baseline = noisyBins(src, gt.Baseline[:], c.EpsLevels)
			pd.Now = noisyBins(src, gt.Now[:], c.EpsLevels)
			for _, a := range record.Areas {
				*pd.Gains.ByArea(a) = noisyBins(src, gt.Gains[a][:], c.EpsGains)
			}
			out.Paired = pd
		} else if gt.PairedN > 0 {
			r.Suppressed = append(r.Suppressed, record.Suppressed{Grade: g, Group: "paired"})
		}
		if gt.NewN >= c.K {
			out.New = &record.Hist{N: gt.NewN, Bins: noisyBins(src, gt.New[:], c.EpsLevels), Margin: levelMargin}
		} else if gt.NewN > 0 {
			r.Suppressed = append(r.Suppressed, record.Suppressed{Grade: g, Group: "new"})
		}
		if gt.Profiles >= c.K {
			m := int(dp.Add(src, int64(gt.Minutes), c.EpsUsage, usageSens))
			out.Usage = &record.GradeUsage{Profiles: gt.Profiles, Weeks: weeks, Minutes: m, Margin: usageMargin}
			r.Usage.Profiles += gt.Profiles
			r.Usage.PracticeMinutes += m
			noisyGroups++
		} else if gt.Profiles > 0 {
			r.Suppressed = append(r.Suppressed, record.Suppressed{Grade: g, Group: "usage"})
			pooledProfiles += gt.Profiles
			pooledMinutes += gt.Minutes
		}
		if out.Paired != nil || out.New != nil || out.Usage != nil {
			r.Grades = append(r.Grades, out)
		}
	}
	// The classes left out, together, as one group (they are disjoint from
	// the classes shown, so this costs no more privacy).
	if pooledProfiles >= c.K {
		r.Usage.Profiles += pooledProfiles
		r.Usage.PracticeMinutes += int(dp.Add(src, int64(pooledMinutes), c.EpsUsage, usageSens))
		noisyGroups++
	}
	if noisyGroups > 0 {
		r.Usage.PracticeMargin = int(math.Ceil(1.96 * math.Sqrt(float64(noisyGroups)*dp.Variance(c.EpsUsage, usageSens))))
	}
	if t.Devices >= record.MinDevices && r.Usage.Profiles >= c.K {
		u := &r.Usage
		u.Released = true
		u.Devices = t.Devices
		u.BooksOpened, u.BookMinutes = t.BooksOpened, t.BookMinutes
		u.LabOnMinutes, u.LabActiveMinutes = t.LabOn, t.LabActive
		for k, v := range t.Apps {
			if v > 0 {
				u.Apps[k] = v
			}
		}
	}
	if probs := r.Check(); len(probs) > 0 {
		return nil, fmt.Errorf("the report fails its privacy check: %s", strings.Join(probs, "; "))
	}
	return r, nil
}
