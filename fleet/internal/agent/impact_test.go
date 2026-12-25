// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"errors"
	"testing"
	"time"

	impact "github.com/roshanasingh4/khoj-os/impact/record"
)

func TestImpactDayIsSignedInItsOwnChain(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	practice := []impact.Practice{{Grade: 6, Profiles: 4, Active: 2, Minutes: 50, Items: 120, Mastered: 1}}
	if err := a.AddImpact(ImpactInput{Date: "2026-12-21", Practice: &practice}); err != nil {
		t.Fatal(err)
	}
	// khoj-web posts books later; practice stays as it was.
	if err := a.AddImpact(ImpactInput{Date: "2026-12-21", Books: &impact.Books{Minutes: 20, Opened: 2}}); err != nil {
		t.Fatal(err)
	}
	bad := []impact.Practice{{Grade: 13, Profiles: 1}}
	if err := a.AddImpact(ImpactInput{Date: "2026-12-21", Practice: &bad}); err == nil {
		t.Fatal("grade 13 was taken")
	}
	if err := a.AddImpact(ImpactInput{Date: "2026-12-23"}); !errors.Is(err, ErrImpactDate) {
		t.Fatalf("a future date: %v", err)
	}
	a.Foreground("khoj-books")
	r.run(a, 30, true)
	if err := a.Stop(); err != nil {
		t.Fatal(err)
	}
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b2"
	a = r.agent()
	if err := a.AddImpact(ImpactInput{Date: "2026-12-21"}); !errors.Is(err, ErrImpactDate) {
		t.Fatalf("a signed date: %v", err)
	}
	recs, err := a.ImpactRecords(0)
	if err != nil || len(recs) != 1 {
		t.Fatalf("impact records %d, %v", len(recs), err)
	}
	d, err := impact.Open(recs[0])
	if err != nil {
		t.Fatal(err)
	}
	if d.Seq != 1 || d.Date != "2026-12-21" || d.DeviceID != a.DeviceID() || d.School != "UD-0001" {
		t.Fatalf("day %+v", d)
	}
	if len(d.Practice) != 1 || d.Practice[0].Minutes != 50 || d.Books.Opened != 2 || d.Lab.OnMinutes != 30 || d.Lab.Apps["books"] != 30 {
		t.Fatalf("totals %+v %+v %+v", d.Practice, d.Books, d.Lab)
	}
	// The fleet chain is unchanged by it.
	if n := len(a.Envelopes()); n != 1 {
		t.Fatalf("fleet records %d", n)
	}
	// A second day links to the first; a day with nothing posted still has a record.
	r.run(a, 10, true)
	if err := a.Stop(); err != nil {
		t.Fatal(err)
	}
	r.clock = time.Date(2026, 12, 23, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b3"
	a = r.agent()
	recs, _ = a.ImpactRecords(0)
	chains, probs := impact.VerifyChain(recs)
	if len(probs) != 0 || len(chains[a.DeviceID()].Days) != 2 {
		t.Fatalf("chain %v problems %v", chains, probs)
	}
	if h := a.ImpactHead(); h.Seq != 2 || h.Date != "2026-12-22" {
		t.Fatalf("head %+v", h)
	}
	if later, _ := a.ImpactRecords(1); len(later) != 1 {
		t.Fatalf("records after 1: %d", len(later))
	}
}
