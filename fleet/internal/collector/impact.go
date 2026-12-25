// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	impact "github.com/roshanasingh4/khoj-os/impact/record"
)

// Impact day records (docs/contracts.md, "Impact reports") are checked here
// and written to impact's inbox, one file per computer. The collector keeps
// each computer's last impact record in impact-heads.json, so records impact
// has pruned are not sent again. Each write replaces the computer's file
// (write and rename), which needs only the inbox folder's group write: the
// file may belong to khoj-impact after a prune.

// ImpactHead is the last impact record accepted from a computer.
type ImpactHead struct {
	Seq  int64  `json:"seq"`
	Hash string `json:"hash"`
	Date string `json:"date"`
}

func (c *Collector) impactHeadsPath() string { return filepath.Join(c.Dir, "impact-heads.json") }

func (c *Collector) loadImpactHeadsLocked() {
	if c.iheads != nil {
		return
	}
	c.iheads = map[string]ImpactHead{}
	if b, err := os.ReadFile(c.impactHeadsPath()); err == nil {
		_ = json.Unmarshal(b, &c.iheads)
	}
}

// ImpactOn reports whether the collector writes an impact inbox.
func (c *Collector) ImpactOn() bool { return c.ImpactInbox != "" }

// ImpactOptedIn reports whether the school opted in to learning reports:
// the school dashboard writes impact's config on the hub when it does.
func (c *Collector) ImpactOptedIn() bool {
	if !c.ImpactOn() {
		return false
	}
	path := c.ImpactConfig
	if path == "" {
		path = "/etc/khoj/impact.json"
	}
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular()
}

// ErrNotOptedIn refuses impact records while the school has not opted in.
var ErrNotOptedIn = errors.New("the school has not opted in to learning reports")

// ImpactHeadOf returns the last impact record accepted from a computer.
func (c *Collector) ImpactHeadOf(id string) ImpactHead {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadImpactHeadsLocked()
	return c.iheads[id]
}

// AddImpact checks impact lines and appends those that continue each
// computer's chain to the inbox. Lines already held are counted as known.
func (c *Collector) AddImpact(lines [][]byte) (accepted int, rejected []Result, err error) {
	if !c.ImpactOn() {
		return 0, nil, errors.New("no impact inbox")
	}
	if !c.ImpactOptedIn() {
		return 0, nil, ErrNotOptedIn
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.loadImpactHeadsLocked()
	add := map[string][][]byte{}
	for _, line := range lines {
		var e impact.Envelope
		if err := json.Unmarshal(line, &e); err != nil {
			rejected = append(rejected, Result{Reason: "bad_record"})
			continue
		}
		d, err := impact.Open(e)
		switch {
		case errors.Is(err, impact.ErrSignature):
			rejected = append(rejected, Result{Reason: "bad_signature"})
			continue
		case err != nil:
			rejected = append(rejected, Result{Reason: "bad_record"})
			continue
		}
		if c.School.Code != "" && d.School != c.School.Code {
			rejected = append(rejected, Result{Seq: d.Seq, Reason: "wrong_school"})
			continue
		}
		h := c.iheads[d.DeviceID]
		hash := impact.Hash(e)
		switch {
		case d.Seq <= h.Seq:
			continue // known, or pruned already
		case d.Seq != h.Seq+1 && h.Seq > 0:
			rejected = append(rejected, Result{Seq: d.Seq, Reason: "gap"})
			continue
		case h.Seq > 0 && d.Prev != h.Hash:
			rejected = append(rejected, Result{Seq: d.Seq, Reason: "broken_link"})
			continue
		case d.Date <= h.Date:
			rejected = append(rejected, Result{Seq: d.Seq, Reason: "date_order"})
			continue
		}
		// A computer the collector has not seen may start after seq 1: its
		// earlier records may have gone to a hub that was replaced.
		c.iheads[d.DeviceID] = ImpactHead{Seq: d.Seq, Hash: hash, Date: d.Date}
		add[d.DeviceID] = append(add[d.DeviceID], e.Line())
		accepted++
	}
	for id, ls := range add {
		if err := c.appendInbox(id, ls); err != nil {
			c.iheads = nil // read back what was kept
			return 0, nil, err
		}
	}
	if accepted > 0 {
		b, _ := json.Marshal(c.iheads)
		if err := atomicfile.Write(c.impactHeadsPath(), b, 0o600); err != nil {
			return accepted, rejected, fmt.Errorf("impact heads: %w", err)
		}
	}
	return accepted, rejected, nil
}

func (c *Collector) appendInbox(id string, lines [][]byte) error {
	path := filepath.Join(c.ImpactInbox, id+".jsonl")
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var b bytes.Buffer
	b.Write(old)
	if len(old) > 0 && old[len(old)-1] != '\n' {
		b.WriteByte('\n') // a torn last line stays torn; impact reports it
	}
	for _, l := range lines {
		b.Write(l)
	}
	return atomicfile.Write(path, b.Bytes(), 0o644)
}
