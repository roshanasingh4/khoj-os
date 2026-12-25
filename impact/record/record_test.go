// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package record

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func key(b byte) ed25519.PrivateKey { return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{b}, 32)) }

func day(seq int64, prev, date string) *Day {
	three := 3
	return &Day{
		Seq:         seq,
		Prev:        prev,
		Date:        date,
		TZ:          "Asia/Kolkata",
		School:      "S1",
		MadeAt:      time.Date(2026, 7, 1, 17, 0, 0, 0, time.UTC),
		Practice:    []Practice{{Grade: 6, Profiles: 4, Active: 2, Minutes: 50, Items: 120, Mastered: 1}},
		Checkpoints: []Checkpoint{{Grade: 6, Area: "overall", Baseline: &three, Level: 4, Count: 1}},
		Books:       Books{Minutes: 20, Opened: 2},
		Lab:         Lab{OnMinutes: 300, ActiveMinutes: 200, Apps: map[string]int{"books": 50}},
	}
}

func chain(t *testing.T, k ed25519.PrivateKey, n int) []Envelope {
	var out []Envelope
	prev := ""
	for i := 0; i < n; i++ {
		e, err := Sign(k, day(int64(i+1), prev, time.Date(2026, 7, 1+i, 0, 0, 0, 0, time.UTC).Format("2006-01-02")))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
		prev = Hash(e)
	}
	return out
}

func TestSignOpen(t *testing.T) {
	envs := chain(t, key(1), 1)
	line := envs[0].Line()
	var e Envelope
	if err := json.Unmarshal(line, &e); err != nil {
		t.Fatal(err)
	}
	d, err := Open(e)
	if err != nil {
		t.Fatal(err)
	}
	if d.DeviceID != DeviceID(key(1).Public().(ed25519.PublicKey)) || d.Practice[0].Minutes != 50 {
		t.Fatalf("got %+v", d)
	}
	// One changed byte breaks the signature.
	e.Body = bytes.Replace(e.Body, []byte(`"minutes":50`), []byte(`"minutes":51`), 1)
	if _, err := Open(e); !errors.Is(err, ErrSignature) {
		t.Fatalf("edited record: %v", err)
	}
	// Fields that are not in the schema are refused, even when signed.
	body := bytes.Replace(envs[0].Body, []byte(`"school":"S1"`), []byte(`"school":"S1","student":"x"`), 1)
	sig := ed25519.Sign(key(1), append([]byte(DomainDay), body...))
	if _, err := Open(Envelope{Body: body, Sig: sig}); !errors.Is(err, ErrMalformed) {
		t.Fatalf("extra field: %v", err)
	}
}

func TestCheckRanges(t *testing.T) {
	bad := []func(d *Day){
		func(d *Day) { d.Checkpoints[0].Area = "reading" },
		func(d *Day) { d.Checkpoints[0].Level = 9 },
		func(d *Day) { d.Checkpoints[0].Count = 0 },
		func(d *Day) { d.Practice[0].Active = 5 },
		func(d *Day) { d.Lab.Apps["youtube.com"] = 3 },
		func(d *Day) { d.Date = "2026-13-01" },
		func(d *Day) { d.Seq = 2 },
	}
	for i, f := range bad {
		d := day(1, "", "2026-07-01")
		f(d)
		if _, err := Sign(key(1), d); err == nil {
			t.Errorf("case %d: signed a bad day", i)
		}
	}
}

func TestVerifyChain(t *testing.T) {
	envs := chain(t, key(2), 5)
	chains, probs := VerifyChain(envs)
	if len(probs) != 0 || len(chains) != 1 {
		t.Fatalf("clean chain: %v", probs)
	}
	// A dropped day is a gap; the rest is kept.
	gapped := append(append([]Envelope{}, envs[:2]...), envs[3:]...)
	chains, probs = VerifyChain(gapped)
	if len(probs) != 1 || probs[0].Kind != Gap {
		t.Fatalf("gap: %v", probs)
	}
	for _, c := range chains {
		if len(c.Days) != 4 {
			t.Fatalf("gap: kept %d days", len(c.Days))
		}
	}
	// A second, different record for day 3, re-signed by the same key, is a conflict.
	d := day(3, Hash(envs[1]), "2026-07-03")
	d.Books.Minutes = 99
	other, _ := Sign(key(2), d)
	_, probs = VerifyChain(append(append([]Envelope{}, envs...), other))
	if len(probs) != 1 || probs[0].Kind != Conflict {
		t.Fatalf("conflict: %v", probs)
	}
	// A record whose prev is wrong is left out.
	wrong, _ := Sign(key(2), day(6, strings.Repeat("0", 64), "2026-07-09"))
	chains, probs = VerifyChain(append(append([]Envelope{}, envs...), wrong))
	if len(probs) != 1 || probs[0].Kind != Broken {
		t.Fatalf("broken: %v", probs)
	}
	for _, c := range chains {
		if len(c.Days) != 5 {
			t.Fatalf("broken: kept %d days", len(c.Days))
		}
	}
}

var goodPrivacy = Privacy{K: 10, EpsLevels: 0.5, EpsGains: 0.2, EpsUsage: 0.5, EpsPeriod: 2.5, EpsYearSpent: 2.5, EpsYearCap: 7.5, ClipWeekMinutes: 120}

func TestReportSignature(t *testing.T) {
	r := &Report{Privacy: goodPrivacy, Grades: []Grade{}, Suppressed: []Suppressed{}, Usage: SchoolUsage{Apps: map[string]int{}}}
	data, err := SignReport(key(3), r)
	if err != nil {
		t.Fatal(err)
	}
	got, pub, _, err := OpenReport(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.Signer != DeviceID(pub) || len(got.Check()) != 0 {
		t.Fatalf("signer %s, problems %v", got.Signer, got.Check())
	}
	edited := bytes.Replace(data, []byte(`"k":10`), []byte(`"k":11`), 1)
	if _, _, _, err := OpenReport(edited); !errors.Is(err, ErrReportSignature) {
		t.Fatalf("edited report: %v", err)
	}
}

func TestReportCheck(t *testing.T) {
	ok := func() *Report {
		gains := Gains{Overall: make([]int, 4), Number: make([]int, 4), Fractions: make([]int, 4), Measure: make([]int, 4), Algebra: make([]int, 4)}
		paired := &Paired{N: 10, Baseline: make([]int, Bins), Now: make([]int, Bins), Gains: gains}
		g := Grade{Grade: 6, New: &Hist{N: 12, Bins: make([]int, Bins)}, Paired: paired}
		return &Report{Schema: Schema, Kind: KindReport, Privacy: goodPrivacy, Grades: []Grade{g}, Usage: SchoolUsage{Profiles: 22}}
	}
	if p := ok().Check(); len(p) != 0 {
		t.Fatalf("good report: %v", p)
	}
	breaks := map[string]func(r *Report){
		"k under 10":       func(r *Report) { r.Privacy.K = 5 },
		"group under k":    func(r *Report) { r.Grades[0].New.N = 9 },
		"paired under k":   func(r *Report) { r.Grades[0].Paired.N = 3 },
		"usage under k":    func(r *Report) { r.Grades[0].Usage = &GradeUsage{Profiles: 4} },
		"school under k":   func(r *Report) { r.Usage.Profiles = 4 },
		"shown suppressed": func(r *Report) { r.Suppressed = []Suppressed{{Grade: 6, Group: "new"}} },
		"no noise":         func(r *Report) { r.Privacy.EpsLevels = 0 },
		"over budget":      func(r *Report) { r.Privacy.EpsYearSpent = 9 },
		"wrong bins":       func(r *Report) { r.Grades[0].New.Bins = []int{1, 2} },
		"lab few devices":  func(r *Report) { r.Usage.Released = true; r.Usage.Devices = 2 },
	}
	for name, f := range breaks {
		r := ok()
		f(r)
		if len(r.Check()) == 0 {
			t.Errorf("%s: passed the check", name)
		}
	}
	// A per-student field is refused by the decoder.
	if _, err := DecodeReport([]byte(`{"schema":1,"students":[{"roll":1}]}`)); err == nil {
		t.Error("a per-student field was decoded")
	}
}
