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
	if in.Date > today || in.Date <= a.ihead.Date || in.Date < a.st.Date {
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
	trial := impact.Day{Schema: impact.Schema, Type: impact.TypeDay, Seq: 1, Date: in.Date, School: a.Conf.School,
		Practice: p.Practice, Checkpoints: p.Checkpoints, Books: p.Books}
	if err := trial.Check(); err != nil {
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
	if s.Date <= a.ihead.Date {
		return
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
