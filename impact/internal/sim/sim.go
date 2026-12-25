// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sim makes simulated schools of synthetic students, for CI only.
// Each student has a true level that grows over the year; the simulated lab
// computers sum their students' days into signed impact day records,
// exactly as a real computer would, and the true totals are kept apart so a
// report can be checked against them. No real child is in here.
package sim

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	mrand "math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/aggregate"
	"github.com/roshanasingh4/khoj-os/impact/internal/period"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

// Spec describes one simulated school.
type Spec struct {
	Code     string
	Name     string
	District string
	Block    string
	Devices  int
	Grades   map[int]int
}

// Specs are the schools CI simulates: a large school, a small one whose
// classes fall under k, and one with too few computers for lab totals.
var Specs = []Spec{
	{
		Code:     "SIM-A",
		Name:     "Simulated Upper Primary School A",
		District: "Sim District",
		Block:    "Sim Block 1",
		Devices:  15,
		Grades:   map[int]int{3: 42, 4: 38, 5: 45, 6: 52, 7: 36, 8: 31},
	},
	{
		Code:     "SIM-B",
		Name:     "Simulated Primary School B",
		District: "Sim District",
		Block:    "Sim Block 2",
		Devices:  5,
		Grades:   map[int]int{1: 12, 2: 8, 3: 15, 4: 9, 5: 11},
	},
	{
		Code:     "SIM-C",
		Name:     "Simulated Middle School C",
		District: "Sim District",
		Block:    "Sim Block 2",
		Devices:  2,
		Grades:   map[int]int{6: 24, 7: 26, 8: 22},
	},
}

// Year is the simulated academic year.
const Year = 2025

// Start and End bound the simulated days.
var (
	Start = time.Date(Year, 4, 1, 0, 0, 0, 0, time.UTC)
	End   = time.Date(Year+1, 3, 31, 0, 0, 0, 0, time.UTC)
)

// GradeTruth is a class's exact totals in a term.
type GradeTruth struct {
	PairedN  int               `json:"paired_n"`
	NewN     int               `json:"new_n"`
	Profiles int               `json:"profiles"`
	Minutes  int               `json:"minutes"`
	Baseline [record.Bins]int  `json:"baseline"`
	Now      [record.Bins]int  `json:"now"`
	New      [record.Bins]int  `json:"new"`
	Gains    map[string][4]int `json:"gains"`
}

// PeriodTruth is a school's exact totals in a term.
type PeriodTruth struct {
	Grades      map[int]*GradeTruth `json:"grades"`
	Devices     int                 `json:"devices"`
	BooksOpened int                 `json:"books_opened"`
	BookMinutes int                 `json:"book_minutes"`
	LabOn       int                 `json:"lab_on"`
	LabActive   int                 `json:"lab_active"`
	Apps        map[string]int      `json:"apps"`
}

// SchoolTruth is one school's truth, by term id.
type SchoolTruth struct {
	Periods map[string]*PeriodTruth `json:"periods"`
}

// School is one simulated school's output.
type School struct {
	Spec    Spec
	Key     ed25519.PrivateKey
	Config  aggregate.Config
	Records map[string][]record.Envelope
	Truth   *SchoolTruth
}

type student struct {
	grade, device int
	optOut        bool
	theta, gain   float64
	area          [5]float64
	engage        float64
	checkDays     map[int]string
	baseline      *[5]int
}

func clampLevel(x float64) int {
	l := int(math.Floor(x))
	return max(0, min(record.MaxLevel, l))
}

func seedKey(parts ...string) ed25519.PrivateKey {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p + "\x00"))
	}
	return ed25519.NewKeyFromSeed(h.Sum(nil))
}

func (pt *PeriodTruth) grade(g int) *GradeTruth {
	gt := pt.Grades[g]
	if gt == nil {
		gt = &GradeTruth{Gains: map[string][4]int{}}
		for _, a := range record.Areas {
			gt.Gains[a] = [4]int{}
		}
		pt.Grades[g] = gt
	}
	return gt
}

func schoolDays() []time.Time {
	var out []time.Time
	for d := Start; !d.After(End); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			out = append(out, d)
		}
	}
	return out
}

// Make simulates one school.
func Make(spec Spec, seed uint64) *School {
	rng := mrand.New(mrand.NewPCG(seed, uint64(len(spec.Code))*7919))
	days := schoolDays()
	// The school days of each term, to place checkpoints.
	termDays := map[int][]string{}
	for _, d := range days {
		p, _ := period.Of(d.Format("2006-01-02"))
		termDays[p.Term] = append(termDays[p.Term], d.Format("2006-01-02"))
	}
	grades := make([]int, 0, len(spec.Grades))
	for g := range spec.Grades {
		grades = append(grades, g)
	}
	sort.Ints(grades)
	var students []*student
	for _, g := range grades {
		for i := 0; i < spec.Grades[g]; i++ {
			s := &student{grade: g, optOut: rng.Float64() < 0.03, checkDays: map[int]string{}}
			s.theta = math.Max(0, math.Min(8.5, float64(g)-1.8+rng.NormFloat64()*1.2))
			s.engage = 0.25 + 0.6*rng.Float64()
			s.gain = math.Max(-0.2, 0.15+0.5*s.engage+0.25*rng.NormFloat64())
			for a := range s.area {
				if a > 0 {
					s.area[a] = 0.5 * rng.NormFloat64()
				}
			}
			if rng.Float64() < 0.9 {
				td := termDays[1][:15]
				s.checkDays[1] = td[rng.IntN(len(td))]
			}
			for _, t := range []int{2, 3} {
				if rng.Float64() < 0.85 {
					td := termDays[t][len(termDays[t])-20:]
					s.checkDays[t] = td[rng.IntN(len(td))]
				}
			}
			students = append(students, s)
		}
	}
	rng.Shuffle(len(students), func(i, j int) { students[i], students[j] = students[j], students[i] })
	for i, s := range students {
		s.device = i % spec.Devices
	}

	out := &School{Spec: spec, Key: seedKey("hub", spec.Code), Records: map[string][]record.Envelope{}, Truth: &SchoolTruth{Periods: map[string]*PeriodTruth{}}}
	out.Config = aggregate.Defaults
	out.Config.School = record.School{Code: spec.Code, Name: spec.Name, District: spec.District, Block: spec.Block}
	out.Config.OptIn = &aggregate.OptIn{By: "Head teacher", At: "2025-03-20", Notice: aggregate.Notice}

	devKeys := make([]ed25519.PrivateKey, spec.Devices)
	prev := make([]string, spec.Devices)
	seq := make([]int64, spec.Devices)
	devInPeriod := map[string]map[int]bool{}
	for i := range devKeys {
		devKeys[i] = seedKey("device", spec.Code, fmt.Sprint(i))
	}
	weekUsed := map[*student]map[string]int{}
	for _, s := range students {
		weekUsed[s] = map[string]int{}
	}
	clip := out.Config.ClipWeekMinutes
	termIndex := map[int]float64{1: 0, 2: 1, 3: 2}

	for _, d := range days {
		date := d.Format("2006-01-02")
		y, w := d.ISOWeek()
		wk := fmt.Sprintf("%d-%d", y, w)
		p, _ := period.Of(date)
		pt := out.Truth.Periods[p.ID]
		if pt == nil {
			pt = &PeriodTruth{Grades: map[int]*GradeTruth{}, Apps: map[string]int{}}
			out.Truth.Periods[p.ID] = pt
			devInPeriod[p.ID] = map[int]bool{}
		}
		type cpKey struct {
			grade int
			area  string
			base  int
			level int
		}
		for dev := 0; dev < spec.Devices; dev++ {
			practice := map[int]*record.Practice{}
			cps := map[cpKey]int{}
			for _, s := range students {
				if s.device != dev || s.optOut {
					continue
				}
				pr := practice[s.grade]
				if pr == nil {
					pr = &record.Practice{Grade: s.grade}
					practice[s.grade] = pr
				}
				pr.Profiles++
				if rng.Float64() < s.engage*0.6 {
					m := 10 + rng.IntN(31)
					m = min(m, clip-weekUsed[s][wk])
					weekUsed[s][wk] += m
					pr.Active++
					pr.Minutes += m
					pr.Items += 3 * m
					if rng.Float64() < 0.1 {
						pr.Mastered++
					}
					pt.grade(s.grade).Minutes += m
				}
				if s.checkDays[p.Term] == date {
					ability := s.theta + s.gain*termIndex[p.Term]
					var lv [5]int
					for a := range lv {
						lv[a] = clampLevel(ability + s.area[a] + 0.3*rng.NormFloat64())
					}
					gt := pt.grade(s.grade)
					for a, area := range record.Areas {
						base := -1
						if s.baseline != nil {
							base = s.baseline[a]
							g := gt.Gains[area]
							g[aggregate.GainBin(lv[a]-base)]++
							gt.Gains[area] = g
						}
						cps[cpKey{s.grade, area, base, lv[a]}]++
					}
					if s.baseline == nil {
						gt.NewN++
						gt.New[lv[0]]++
						b := lv
						s.baseline = &b
					} else {
						gt.PairedN++
						gt.Baseline[s.baseline[0]]++
						gt.Now[lv[0]]++
					}
				}
			}
			day := &record.Day{Seq: seq[dev] + 1, Prev: prev[dev], Date: date, TZ: "Asia/Kolkata", School: spec.Code}
			day.MadeAt = d.Add(17 * time.Hour)
			gs := make([]int, 0, len(practice))
			for g := range practice {
				gs = append(gs, g)
			}
			sort.Ints(gs)
			for _, g := range gs {
				day.Practice = append(day.Practice, *practice[g])
			}
			keys := make([]cpKey, 0, len(cps))
			for k := range cps {
				keys = append(keys, k)
			}
			sort.Slice(keys, func(i, j int) bool {
				a, b := keys[i], keys[j]
				if a.grade != b.grade {
					return a.grade < b.grade
				}
				if a.area != b.area {
					return a.area < b.area
				}
				if a.base != b.base {
					return a.base < b.base
				}
				return a.level < b.level
			})
			for _, k := range keys {
				c := record.Checkpoint{Grade: k.grade, Area: k.area, Level: k.level, Count: cps[k]}
				if k.base >= 0 {
					b := k.base
					c.Baseline = &b
				}
				day.Checkpoints = append(day.Checkpoints, c)
			}
			on := 300 + rng.IntN(120)
			active := 100 + rng.IntN(150)
			day.Books = record.Books{Opened: rng.IntN(5), Minutes: rng.IntN(90)}
			apps := map[string]int{"books": active / 4, "learning": active / 3, "coding": active / 6}
			apps["other"] = active - apps["books"] - apps["learning"] - apps["coding"]
			day.Lab = record.Lab{OnMinutes: on, ActiveMinutes: active, Apps: apps}
			env, err := record.Sign(devKeys[dev], day)
			if err != nil {
				panic(fmt.Sprintf("sim: %v", err))
			}
			id := record.DeviceID(devKeys[dev].Public().(ed25519.PublicKey))
			out.Records[id] = append(out.Records[id], env)
			seq[dev]++
			prev[dev] = record.Hash(env)
			devInPeriod[p.ID][dev] = true
			pt.BooksOpened += day.Books.Opened
			pt.BookMinutes += day.Books.Minutes
			pt.LabOn += on
			pt.LabActive += active
			for k, v := range day.Lab.Apps {
				pt.Apps[k] += v
			}
		}
	}
	// Profiles: every counted student is on one computer all year.
	for id, pt := range out.Truth.Periods {
		pt.Devices = len(devInPeriod[id])
		for _, s := range students {
			if !s.optOut {
				pt.grade(s.grade).Profiles++
			}
		}
	}
	return out
}

// Forge returns a copy of a record with its minutes changed but its old
// signature: what an edited record looks like.
func Forge(e record.Envelope) record.Envelope {
	var d record.Day
	_ = json.Unmarshal(e.Body, &d)
	d.Books.Minutes = (d.Books.Minutes + 7) % 1440
	body, _ := json.Marshal(d)
	return record.Envelope{Body: body, Sig: e.Sig}
}

// Write puts a school on disk the way a hub would hold it:
//
//	<dir>/<code>/inbox/<device>.jsonl   the computers' records
//	<dir>/<code>/hub.key                the hub's fleet key
//	<dir>/<code>/impact.json            the school's settings
//	<dir>/<code>/truth.json             the exact totals (never on a real hub)
//
// The first school also gets one forged record and one broken line, which
// the aggregator must reject.
func (s *School) Write(dir string, tamper bool) error {
	base := filepath.Join(dir, s.Spec.Code)
	inbox := filepath.Join(base, "inbox")
	if err := os.MkdirAll(inbox, 0o755); err != nil {
		return err
	}
	ids := make([]string, 0, len(s.Records))
	for id := range s.Records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for i, id := range ids {
		var b []byte
		for _, e := range s.Records[id] {
			b = append(b, e.Line()...)
		}
		if tamper && i == 0 {
			b = append(b, Forge(s.Records[id][40]).Line()...)
			b = append(b, []byte("{\"body\":{\"schema\":1},\"sig\":\"AAAA\"}\n")...)
		}
		if err := os.WriteFile(filepath.Join(inbox, id+".jsonl"), b, 0o644); err != nil {
			return err
		}
	}
	key := "khoj-fleet-ed25519-seed-v1 " + base64.StdEncoding.EncodeToString(s.Key.Seed()) + "\n"
	if err := os.WriteFile(filepath.Join(base, "hub.key"), []byte(key), 0o600); err != nil {
		return err
	}
	cfg, _ := json.MarshalIndent(s.Config, "", "  ")
	if err := os.WriteFile(filepath.Join(base, "impact.json"), append(cfg, '\n'), 0o644); err != nil {
		return err
	}
	tr, _ := json.MarshalIndent(s.Truth, "", "  ")
	return os.WriteFile(filepath.Join(base, "truth.json"), append(tr, '\n'), 0o644)
}
