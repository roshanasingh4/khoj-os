// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package aggregate

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/dp"
	"github.com/roshanasingh4/khoj-os/impact/internal/period"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

// Store keeps the released reports, one file per term, in Dir. A term is
// released once: its noise is drawn once and the file is never rewritten,
// so making the report again can't be used to average the noise away.
type Store struct{ Dir string }

// Path is the file of a term's report.
func (s Store) Path(id string) string { return filepath.Join(s.Dir, id+".json") }

// Entry is one released report.
type Entry struct {
	ID     string
	Report *record.Report
	Data   []byte
}

// List opens every report in the store, newest term first. Files that do
// not verify are skipped and returned as errors.
func (s Store) List() ([]Entry, []error) {
	names, err := filepath.Glob(filepath.Join(s.Dir, "*.json"))
	if err != nil {
		return nil, []error{err}
	}
	var out []Entry
	var errs []error
	for _, n := range names {
		id := strings.TrimSuffix(filepath.Base(n), ".json")
		if _, err := period.Parse(id); err != nil {
			continue
		}
		data, err := os.ReadFile(n)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		r, _, _, err := record.OpenReport(data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %v", n, err))
			continue
		}
		if r.Period.ID != id {
			errs = append(errs, fmt.Errorf("%s: holds the report of %s", n, r.Period.ID))
			continue
		}
		out = append(out, Entry{ID: id, Report: r, Data: data})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Report.Period.Start > out[j].Report.Period.Start })
	return out, errs
}

// YearSpent is the epsilon spent by the reports of an academic year.
func (s Store) YearSpent(year string) float64 {
	entries, _ := s.List()
	var e float64
	for _, x := range entries {
		if x.Report.Period.Year == year {
			e += x.Report.Privacy.EpsPeriod
		}
	}
	return e
}

// save writes a new report file. It fails if the term was already released.
func (s Store) save(id string, data []byte) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.Dir, ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// A hard link never replaces an existing file.
	if err := os.Link(tmp.Name(), s.Path(id)); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s was already released", id)
		}
		return err
	}
	return nil
}

// Outcome is what Run did with one term.
type Outcome struct {
	Period string
	Action string // released, kept, open, refused
	Detail string
}

// ReadInbox reads every *.jsonl file in dir.
func ReadInbox(dir string) ([]record.Envelope, []record.Problem, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(names)
	var envs []record.Envelope
	var probs []record.Problem
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			return nil, nil, err
		}
		e, p := record.ReadLines(data)
		envs = append(envs, e...)
		probs = append(probs, p...)
	}
	return envs, probs, nil
}

// Run releases every term that has records, has closed, and has not been
// released yet. Terms already released are kept as they are.
func Run(c Config, envs []record.Envelope, readProblems []record.Problem, anchors map[string]record.Anchor, store Store, key ed25519.PrivateKey, src dp.Source, test bool, now time.Time) ([]Outcome, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	chains, probs := record.VerifyChainFrom(envs, anchors)
	probs = append(probs, readProblems...)
	rejected, chainProblems := 0, 0
	for _, p := range probs {
		switch p.Kind {
		case record.BadRecord, record.BadSignature:
			rejected++
		default:
			chainProblems++
		}
	}
	periods := map[string]period.Period{}
	for _, ch := range chains {
		for _, d := range ch.Days {
			if d.School != c.School.Code {
				continue
			}
			if p, err := period.Of(d.Date); err == nil {
				periods[p.ID] = p
			}
		}
	}
	ids := make([]string, 0, len(periods))
	for id := range periods {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []Outcome
	for _, id := range ids {
		p := periods[id]
		if _, err := os.Stat(store.Path(id)); err == nil {
			out = append(out, Outcome{id, "kept", "already released"})
			continue
		}
		if !p.ClosedBy(now, c.GraceDays) {
			out = append(out, Outcome{id, "open", fmt.Sprintf("released %d days after %s", c.GraceDays, p.End)})
			continue
		}
		t := Tally(p, c.School.Code, c.ClipWeekMinutes, chains)
		r, err := Build(c, p, t, src, test, store.YearSpent(p.Year), now)
		if err != nil {
			out = append(out, Outcome{id, "refused", err.Error()})
			continue
		}
		r.Inputs.Rejected = rejected
		r.Inputs.ChainProblems = chainProblems
		data, err := record.SignReport(key, r)
		if err != nil {
			return out, err
		}
		if err := store.save(id, data); err != nil {
			return out, err
		}
		out = append(out, Outcome{id, "released", fmt.Sprintf("%d computers, %d records", t.Devices, t.Records)})
	}
	return out, nil
}

// RetentionDays is how long day records stay in the inbox. Every term they
// belong to was released long before.
const RetentionDays = 400

// LoadAnchors reads the anchors file; a missing file is no anchors.
func LoadAnchors(path string) (map[string]record.Anchor, error) {
	a := map[string]record.Anchor{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	return a, nil
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Prune removes verified day records older than RetentionDays from the
// inbox, and keeps each computer's last removed record as its anchor so the
// rest of its chain can still be checked. It returns how many it removed.
func Prune(inbox, anchorsPath string, now time.Time) (int, error) {
	anchors, err := LoadAnchors(anchorsPath)
	if err != nil {
		return 0, err
	}
	cutoff := now.UTC().AddDate(0, 0, -RetentionDays).Format("2006-01-02")
	names, err := filepath.Glob(filepath.Join(inbox, "*.jsonl"))
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, n := range names {
		data, err := os.ReadFile(n)
		if err != nil {
			return removed, err
		}
		var keep bytes.Buffer
		changed := false
		for _, line := range bytes.Split(data, []byte("\n")) {
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}
			var e record.Envelope
			if json.Unmarshal(line, &e) == nil {
				if d, err := record.Open(e); err == nil && d.Date < cutoff {
					if a, ok := anchors[d.DeviceID]; !ok || d.Seq > a.Seq {
						anchors[d.DeviceID] = record.Anchor{Seq: d.Seq, Hash: record.Hash(e), Date: d.Date}
					}
					removed++
					changed = true
					continue
				}
			}
			keep.Write(line)
			keep.WriteByte('\n')
		}
		if changed {
			if err := writeAtomic(n, keep.Bytes(), 0o660); err != nil {
				return removed, err
			}
		}
	}
	if removed == 0 {
		return 0, nil
	}
	data, err := json.MarshalIndent(anchors, "", "  ")
	if err != nil {
		return removed, err
	}
	return removed, writeAtomic(anchorsPath, append(data, '\n'), 0o640)
}
