// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	impact "github.com/roshanasingh4/khoj-os/impact/record"
)

// The impact day record (docs/contracts.md, "Impact reports"): one a day,
// signed with this computer's fleet key under khoj-impact/day/v1 and kept in
// its own chain (impact.jsonl), apart from the fleet chain. It carries the
// day's practice totals and checkpoints (posted by apps/practice), books
// (posted by khoj-web), and the agent's own lab totals. It goes to the
// school's hub and no further.

// ImpactInput is what POST /v1/impact/day takes. Each part that is present
// replaces the one held for that date: the senders post running totals.
type ImpactInput struct {
	Date        string               `json:"date"`
	Practice    *[]impact.Practice   `json:"practice,omitempty"`
	Checkpoints *[]impact.Checkpoint `json:"checkpoints,omitempty"`
	Books       *impact.Books        `json:"books,omitempty"`
}

type impactPart struct {
	Practice    []impact.Practice   `json:"practice"`
	Checkpoints []impact.Checkpoint `json:"checkpoints"`
	Books       impact.Books        `json:"books"`
}

// ImpactOptIn is what the collector says about the school's learning
// reports: opted in once the hub has /etc/khoj/impact.json.
type ImpactOptIn struct {
	OptIn  bool   `json:"opt_in"`
	School string `json:"school,omitempty"`
}

// PracticeDay is one date of POST /v1/impact/practice.
type PracticeDay struct {
	Date        string              `json:"date"`
	Practice    []impact.Practice   `json:"practice"`
	Checkpoints []impact.Checkpoint `json:"checkpoints"`
}

func (a *Agent) optInPath() string { return filepath.Join(a.Dir, "impact-optin.json") }

// ImpactOptIn returns the school's setting as last heard from the collector.
func (a *Agent) ImpactOptIn() ImpactOptIn {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.optIn
}

// SetImpactOptIn keeps the collector's answer. Totals posted while the
// school was opted in are dropped when it opts out.
func (a *Agent) SetImpactOptIn(o ImpactOptIn) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !o.OptIn {
		o.School = ""
	}
	if o == a.optIn {
		return nil
	}
	a.optIn = o
	if !o.OptIn && len(a.pending) > 0 {
		a.pending = map[string]impactPart{}
		if err := a.savePendingLocked(); err != nil {
			return err
		}
	}
	b, _ := json.Marshal(o)
	return atomicfile.Write(a.optInPath(), b, 0o644)
}

// AddPractice keeps practice's lists for each date not yet signed. Dates
// already signed are skipped: the app resends its last 7 days each time.
func (a *Agent) AddPractice(days []PracticeDay) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.optIn.OptIn {
		return ErrNotOptedIn
	}
	today := a.today(a.now())
	next := map[string]impactPart{}
	for _, d := range days {
		if _, err := time.Parse("2006-01-02", d.Date); err != nil || d.Date > today {
			return fmt.Errorf("%w: date %q", impact.ErrMalformed, d.Date)
		}
		if d.Date <= a.ihead.Date {
			continue
		}
		p, ok := next[d.Date]
		if !ok {
			p = a.pending[d.Date]
		}
		p.Practice, p.Checkpoints = d.Practice, d.Checkpoints
		if err := a.checkPartLocked(d.Date, p); err != nil {
			return err
		}
		next[d.Date] = p
	}
	if a.pending == nil {
		a.pending = map[string]impactPart{}
	}
	for date, p := range next {
		a.pending[date] = p
	}
	// Dates the computer was never on for are not signed; keep a month.
	cut := a.now().AddDate(0, 0, -31).In(a.Loc).Format("2006-01-02")
	for date := range a.pending {
		if date < cut {
			delete(a.pending, date)
		}
	}
	return a.savePendingLocked()
}

func (a *Agent) checkPartLocked(date string, p impactPart) error {
	trial := impact.Day{Schema: impact.Schema, Type: impact.TypeDay, Seq: 1, Date: date, School: a.Conf.School,
		Practice: p.Practice, Checkpoints: p.Checkpoints, Books: p.Books}
	return trial.Check()
}

// ErrNotOptedIn is a hand-off while the school has not opted in.
var ErrNotOptedIn = errors.New("the school has not opted in to learning reports")

func (a *Agent) impactPath() string  { return filepath.Join(a.Dir, "impact.jsonl") }
func (a *Agent) pendingPath() string { return filepath.Join(a.Dir, "impact-pending.json") }

// ErrImpactDate is a date that is closed already or in the future.
var ErrImpactDate = errors.New("date is closed or not yet begun")

// AddImpact keeps posted totals for a day not yet signed.
func (a *Agent) AddImpact(in ImpactInput) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	today := a.today(a.now())
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		return fmt.Errorf("%w: date %q", impact.ErrMalformed, in.Date)
	}
	if !a.optIn.OptIn {
		return ErrNotOptedIn
	}
	if in.Date > today || in.Date <= a.ihead.Date {
		return ErrImpactDate
	}
	p := a.pending[in.Date]
	if in.Practice != nil {
		p.Practice = *in.Practice
	}
	if in.Checkpoints != nil {
		p.Checkpoints = *in.Checkpoints
	}
	if in.Books != nil {
		p.Books = *in.Books
	}
	// The same checks the signed record gets, before anything is kept.
	if err := a.checkPartLocked(in.Date, p); err != nil {
		return err
	}
	if a.pending == nil {
		a.pending = map[string]impactPart{}
	}
	a.pending[in.Date] = p
	return a.savePendingLocked()
}

func (a *Agent) savePendingLocked() error {
	b, err := json.Marshal(a.pending)
	if err != nil {
		return err
	}
	return atomicfile.Write(a.pendingPath(), b, 0o600)
}

func (a *Agent) loadImpactLocked() error {
	a.pending = map[string]impactPart{}
	if b, err := os.ReadFile(a.pendingPath()); err == nil {
		_ = json.Unmarshal(b, &a.pending)
	}
	a.optIn = ImpactOptIn{}
	if b, err := os.ReadFile(a.optInPath()); err == nil {
		_ = json.Unmarshal(b, &a.optIn)
	}
	recs, err := a.ImpactRecords(0)
	if err != nil {
		return err
	}
	a.ihead = Head{}
	if n := len(recs); n > 0 {
		d, err := impact.Open(recs[n-1])
		if err != nil {
			return fmt.Errorf("last impact record does not verify: %w", err)
		}
		a.ihead = Head{Seq: d.Seq, Hash: impact.Hash(recs[n-1]), Date: d.Date}
	}
	return nil
}

// signImpactLocked signs the impact record of a day just closed. A failure
// is logged and leaves the fleet chain alone.
func (a *Agent) signImpactLocked(s day, now time.Time) {
	if !a.optIn.OptIn || s.Date <= a.ihead.Date {
		return // learning reports are made only once the school opts in
	}
	p := a.pending[s.Date]
	apps := map[string]int{}
	for k, v := range s.Apps {
		apps[k] = v
	}
	d := &impact.Day{Seq: a.ihead.Seq + 1, Prev: a.ihead.Hash, Date: s.Date, TZ: a.Loc.String(), MadeAt: now.In(a.Loc),
		School: a.Conf.School, Practice: p.Practice, Checkpoints: p.Checkpoints, Books: p.Books,
		Lab: impact.Lab{OnMinutes: s.OnMinutes, ActiveMinutes: s.ActiveMinutes, Apps: apps}}
	env, err := impact.Sign(a.Key, d)
	if err != nil {
		a.logf("impact record for %s: %v", s.Date, err)
		return
	}
	if err := atomicfile.Append(a.impactPath(), env.Line(), 0o644); err != nil {
		a.logf("impact record for %s: %v", s.Date, err)
		return
	}
	a.ihead = Head{Seq: d.Seq, Hash: impact.Hash(env), Date: s.Date}
	for date := range a.pending {
		if date <= s.Date {
			delete(a.pending, date)
		}
	}
	if err := a.savePendingLocked(); err != nil {
		a.logf("impact totals: %v", err)
	}
}

// ImpactHead is the last impact record.
func (a *Agent) ImpactHead() Head {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ihead
}

// ImpactRecords returns the impact records after seq.
func (a *Agent) ImpactRecords(after int64) ([]impact.Envelope, error) {
	f, err := os.Open(a.impactPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []impact.Envelope
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		var e impact.Envelope
		if err := json.Unmarshal(line, &e); err != nil {
			continue // a torn last line
		}
		var seq struct {
			Seq int64 `json:"seq"`
		}
		if json.Unmarshal(e.Body, &seq) == nil && seq.Seq > after {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}
