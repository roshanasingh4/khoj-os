// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package aggregate_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/aggregate"
	"github.com/roshanasingh4/khoj-os/impact/internal/dp"
	"github.com/roshanasingh4/khoj-os/impact/internal/sim"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

var after = time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

func envelopes(s *sim.School) []record.Envelope {
	var out []record.Envelope
	for _, e := range s.Records {
		out = append(out, e...)
	}
	return out
}

// Every simulated school's reports match the truth within the noise bounds,
// show exactly the groups of k or more, and pass the privacy check.
func TestSimulatedSchools(t *testing.T) {
	var res sim.Result
	for i, spec := range sim.Specs {
		s := sim.Make(spec, uint64(100+i))
		store := aggregate.Store{Dir: t.TempDir()}
		out, err := aggregate.Run(s.Config, envelopes(s), nil, nil, store, s.Key, dp.Seeded(uint64(i+1)), true, after)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 3 {
			t.Fatalf("%s: %+v", spec.Code, out)
		}
		for _, o := range out {
			if o.Action != "released" {
				t.Fatalf("%s: %+v", spec.Code, o)
			}
		}
		entries, errs := store.List()
		if len(errs) > 0 || len(entries) != 3 {
			t.Fatalf("%s: %d reports, %v", spec.Code, len(entries), errs)
		}
		for _, e := range entries {
			if p := e.Report.Check(); len(p) > 0 {
				t.Errorf("%s %s: %v", spec.Code, e.ID, p)
			}
			sim.Compare(s.Truth.Periods[e.ID], e.Report, 10, 1e-9, &res)
		}
	}
	for _, p := range res.Problems {
		t.Error(p)
	}
	if res.Bins < 1000 || float64(res.Noisy) < 0.3*float64(res.Bins) {
		t.Fatalf("%d counts, %d noisy", res.Bins, res.Noisy)
	}
}

// The small school's small classes are left out, and nothing about them
// is in the report.
func TestSuppression(t *testing.T) {
	s := sim.Make(sim.Specs[1], 7)
	store := aggregate.Store{Dir: t.TempDir()}
	if _, err := aggregate.Run(s.Config, envelopes(s), nil, nil, store, s.Key, dp.Seeded(3), true, after); err != nil {
		t.Fatal(err)
	}
	entries, _ := store.List()
	for _, e := range entries {
		for _, g := range e.Report.Grades {
			if g.Grade == 2 || g.Grade == 4 {
				t.Errorf("%s: class %d (under 10 profiles) is shown", e.ID, g.Grade)
			}
		}
		supp := map[int]bool{}
		for _, x := range e.Report.Suppressed {
			supp[x.Grade] = true
		}
		if !supp[2] || !supp[4] {
			t.Errorf("%s: suppressed %v", e.ID, e.Report.Suppressed)
		}
		if bytes.Contains(e.Data, []byte(`"grade":2,"paired"`)) {
			t.Errorf("%s: class 2 data in the file", e.ID)
		}
	}
}

// A term is released once: running again keeps the file byte for byte, so
// the noise can't be redrawn and averaged away.
func TestReleaseOnce(t *testing.T) {
	s := sim.Make(sim.Specs[2], 9)
	store := aggregate.Store{Dir: t.TempDir()}
	if _, err := aggregate.Run(s.Config, envelopes(s), nil, nil, store, s.Key, dp.Crypto, false, after); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(store.Path("2025-26-T2"))
	out, err := aggregate.Run(s.Config, envelopes(s), nil, nil, store, s.Key, dp.Crypto, false, after)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range out {
		if o.Action != "kept" {
			t.Fatalf("second run: %+v", o)
		}
	}
	second, _ := os.ReadFile(store.Path("2025-26-T2"))
	if !bytes.Equal(first, second) {
		t.Fatal("the released report changed")
	}
	entries, _ := store.List()
	if entries[0].Report.Test {
		t.Fatal("a real report is marked as a test")
	}
}

// Terms still open are not released, the year's budget is enforced, and a
// school that has not opted in gets nothing.
func TestRefusals(t *testing.T) {
	s := sim.Make(sim.Specs[2], 11)
	mid := time.Date(2025, 12, 5, 0, 0, 0, 0, time.UTC)
	store := aggregate.Store{Dir: t.TempDir()}
	out, err := aggregate.Run(s.Config, envelopes(s), nil, nil, store, s.Key, dp.Seeded(1), true, mid)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, o := range out {
		got[o.Period] = o.Action
	}
	if got["2025-26-T1"] != "released" || got["2025-26-T2"] != "open" || got["2025-26-T3"] != "open" {
		t.Fatalf("mid-year: %v", got)
	}

	c := s.Config
	c.EpsYearCap = 5.0
	store = aggregate.Store{Dir: t.TempDir()}
	out, _ = aggregate.Run(c, envelopes(s), nil, nil, store, s.Key, dp.Seeded(1), true, after)
	if out[2].Action != "refused" || !strings.Contains(out[2].Detail, "budget") {
		t.Fatalf("budget: %+v", out)
	}

	c = s.Config
	c.OptIn = nil
	out, _ = aggregate.Run(c, envelopes(s), nil, nil, aggregate.Store{Dir: t.TempDir()}, s.Key, dp.Seeded(1), true, after)
	if out[0].Action != "refused" {
		t.Fatalf("no opt-in: %+v", out)
	}

	c = s.Config
	c.K = 5
	if err := c.Validate(); err == nil {
		t.Fatal("k = 5 accepted")
	}
	c = s.Config
	c.EpsLevels = 2
	if err := c.Validate(); err == nil {
		t.Fatal("a looser epsilon accepted")
	}
}

// Forged and broken records are rejected and counted; the report is the
// same as without them.
func TestRejected(t *testing.T) {
	dir := t.TempDir()
	s := sim.Make(sim.Specs[0], 13)
	if err := s.Write(dir, true); err != nil {
		t.Fatal(err)
	}
	envs, probs, err := aggregate.ReadInbox(filepath.Join(dir, "SIM-A", "inbox"))
	if err != nil {
		t.Fatal(err)
	}
	store := aggregate.Store{Dir: t.TempDir()}
	if _, err := aggregate.Run(s.Config, envs, probs, nil, store, s.Key, dp.Seeded(5), true, after); err != nil {
		t.Fatal(err)
	}
	entries, _ := store.List()
	var res sim.Result
	for _, e := range entries {
		if e.Report.Inputs.Rejected != 2 {
			t.Errorf("%s: %d rejected, want 2", e.ID, e.Report.Inputs.Rejected)
		}
		sim.Compare(s.Truth.Periods[e.ID], e.Report, 10, 1e-9, &res)
	}
	for _, p := range res.Problems {
		t.Error(p)
	}
}

// Old records are removed after the retention time, and the chains that go
// on from them still verify.
func TestPrune(t *testing.T) {
	dir := t.TempDir()
	s := sim.Make(sim.Specs[2], 17)
	if err := s.Write(dir, false); err != nil {
		t.Fatal(err)
	}
	inbox := filepath.Join(dir, "SIM-C", "inbox")
	anchors := filepath.Join(dir, "anchors.json")
	// 400 days after 2025-12-31: everything before 31 December 2025 goes.
	now := time.Date(2027, 2, 4, 0, 0, 0, 0, time.UTC)
	n, err := aggregate.Prune(inbox, anchors, now)
	if err != nil || n == 0 {
		t.Fatalf("pruned %d: %v", n, err)
	}
	envs, probs, _ := aggregate.ReadInbox(inbox)
	a, err := aggregate.LoadAnchors(anchors)
	if err != nil || len(a) != 2 {
		t.Fatalf("anchors %v: %v", a, err)
	}
	chains, cp := record.VerifyChainFrom(envs, a)
	if len(cp) != 0 || len(probs) != 0 {
		t.Fatalf("after pruning: %v %v", cp, probs)
	}
	for _, c := range chains {
		if len(c.Days) == 0 || c.Days[0].Date < "2025-12-31" {
			t.Fatalf("kept %d days from %s", len(c.Days), c.Days[0].Date)
		}
	}
	if _, cp := record.VerifyChain(envs); len(cp) == 0 {
		t.Fatal("without anchors the missing start is not reported")
	}
}
