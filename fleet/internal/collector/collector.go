// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package collector is khoj-fleet-collect, which runs on the school's hub
// (or a teacher's computer). Lab computers send it their signed records
// over the LAN. It checks and keeps them, and makes the signed bundle that
// goes to the district: uploaded when there is internet, or saved to a USB
// stick, shown as QR codes or put in a PDF when there is not.
package collector

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// Collector holds a school's records.
type Collector struct {
	Dir    string // devices/, status/, rejected.jsonl, uploaded.json
	Key    ed25519.PrivateKey
	School record.School
	Seat   string // this computer's own name
	Loc    *time.Location
	Now    func() time.Time
	Log    *log.Logger
	// Deny lists networks the LAN API refuses even though they are private,
	// such as hub mode's phone network.
	Deny []*net.IPNet
	// ImpactInbox is impact's inbox folder, or "" to refuse impact records.
	ImpactInbox string
	// ImpactConfig is impact's config file; it exists once the school opts
	// in. Default /etc/khoj/impact.json.
	ImpactConfig string

	mu     sync.Mutex
	iheads map[string]ImpactHead
	devs   map[string]*device
	marks  map[string]int64 // uploaded up to, per computer
	upload UploadState
}

type device struct {
	id     string
	seat   string
	hashes map[int64]string
	head   int64
	items  []record.Item // sorted by seq
	bodies map[int64]*record.Body
	status *record.Item
	stBody *record.Body
	last   time.Time // last received
}

// UploadState is the last upload attempt.
type UploadState struct {
	At     time.Time `json:"at"`
	OK     bool      `json:"ok"`
	Error  string    `json:"error,omitempty"`
	New    int       `json:"new"`
	Server string    `json:"server"`
}

var reID = regexp.MustCompile(`^[0-9a-f]{16}$`)

func (c *Collector) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Collector) logf(format string, args ...any) {
	if c.Log != nil {
		c.Log.Printf(format, args...)
	}
}

// Load reads what the collector holds.
func (c *Collector) Load() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.devs = map[string]*device{}
	c.marks = map[string]int64{}
	files, _ := filepath.Glob(filepath.Join(c.Dir, "devices", "*.jsonl"))
	for _, f := range files {
		id := filepath.Base(f[:len(f)-len(".jsonl")])
		if !reID.MatchString(id) {
			continue
		}
		d := c.dev(id)
		if err := readLines(f, func(line []byte) {
			var it record.Item
			if json.Unmarshal(line, &it) != nil {
				return
			}
			b, err := record.Open(it.R)
			if err != nil || b.DeviceID != id || d.hashes[b.Seq] != "" {
				return
			}
			d.add(it, b)
		}); err != nil {
			return err
		}
		if st, err := os.ReadFile(filepath.Join(c.Dir, "status", id+".json")); err == nil {
			var it record.Item
			if json.Unmarshal(st, &it) == nil {
				if b, err := record.Open(it.R); err == nil && b.DeviceID == id {
					d.status, d.stBody = &it, b
				}
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(c.Dir, "uploaded.json")); err == nil {
		_ = json.Unmarshal(b, &c.marks)
	}
	if b, err := os.ReadFile(filepath.Join(c.Dir, "upload-state.json")); err == nil {
		_ = json.Unmarshal(b, &c.upload)
	}
	return nil
}

func readLines(path string, fn func([]byte)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if line := bytes.TrimSpace(sc.Bytes()); len(line) > 0 {
			fn(line)
		}
	}
	return sc.Err()
}

func (c *Collector) dev(id string) *device {
	d := c.devs[id]
	if d == nil {
		d = &device{id: id, hashes: map[int64]string{}, bodies: map[int64]*record.Body{}}
		c.devs[id] = d
	}
	return d
}

func (d *device) add(it record.Item, b *record.Body) {
	d.hashes[b.Seq] = record.Hash(it.R)
	d.bodies[b.Seq] = b
	d.items = append(d.items, it)
	sort.Slice(d.items, func(i, j int) bool {
		_, a, _ := record.Peek(d.items[i].R)
		_, z, _ := record.Peek(d.items[j].R)
		return a < z
	})
	if b.Seq > d.head {
		d.head = b.Seq
		d.seat = b.Seat
	}
	if it.ReceivedAt.After(d.last) {
		d.last = it.ReceivedAt
	}
}

// Head returns what the collector holds for a computer.
func (c *Collector) Head(id string) (int64, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if d := c.devs[id]; d != nil {
		return d.head, d.hashes[d.head]
	}
	return 0, ""
}

// Result is what happened to one sent record.
type Result struct {
	Seq    int64  `json:"seq"`
	Reason string `json:"reason"`
}

// Add checks and keeps day records sent by a computer. Records that do not
// verify, or that conflict with what is held, are kept aside as rejected,
// and passed on in the bundle so the district sees the attempt.
func (c *Collector) Add(lines [][]byte) (accepted int, rejected []Result, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for _, line := range lines {
		reason := ""
		var seq int64
		e, perr := record.ParseLine(line)
		var b *record.Body
		if perr != nil {
			reason = "not a record"
		} else if b, perr = record.Open(e); perr != nil {
			_, seq, _ = record.Peek(e)
			reason = perr.Error()
		} else if b.Type != record.TypeDay {
			seq, reason = b.Seq, "not a day record"
		} else {
			seq = b.Seq
			d := c.dev(b.DeviceID)
			h := record.Hash(e)
			switch have := d.hashes[b.Seq]; {
			case have == h:
				continue // already held
			case have != "":
				reason = fmt.Sprintf("a different record %d is already held", b.Seq)
			case d.hashes[b.Seq-1] != "" && d.hashes[b.Seq-1] != b.Prev:
				reason = fmt.Sprintf("does not follow record %d", b.Seq-1)
			case d.bodies[b.Seq-1] != nil && d.bodies[b.Seq-1].Date >= b.Date:
				reason = "date out of order"
			case d.bodies[b.Seq+1] != nil && d.bodies[b.Seq+1].Prev != h:
				reason = fmt.Sprintf("record %d does not follow it", b.Seq+1)
			}
			if reason == "" {
				it := record.Item{R: e, ReceivedAt: now}
				data, _ := json.Marshal(it)
				if err := atomicfile.Append(filepath.Join(c.Dir, "devices", b.DeviceID+".jsonl"), append(data, '\n'), 0o644); err != nil {
					return accepted, rejected, err
				}
				d.add(it, b)
				accepted++
				continue
			}
		}
		rejected = append(rejected, Result{Seq: seq, Reason: reason})
		rj := record.Rejected{Line: bytes.TrimSpace(line), Reason: reason, ReceivedAt: now}
		if len(rj.Line) > 32<<10 {
			rj.Line = rj.Line[:32<<10]
		}
		data, _ := json.Marshal(rj)
		if err := atomicfile.Append(filepath.Join(c.Dir, "rejected.jsonl"), append(data, '\n'), 0o644); err != nil {
			return accepted, rejected, err
		}
		c.logf("refused a record (seq %d): %s", seq, reason)
	}
	return accepted, rejected, nil
}

// AddStatus keeps a computer's latest "today so far".
func (c *Collector) AddStatus(line []byte) error {
	e, err := record.ParseLine(line)
	if err != nil {
		return err
	}
	b, err := record.Open(e)
	if err != nil {
		return err
	}
	if b.Type != record.TypeStatus {
		return errors.New("not a status record")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	d := c.dev(b.DeviceID)
	if d.stBody != nil && !b.MadeAt.After(d.stBody.MadeAt) {
		return nil
	}
	it := record.Item{R: e, ReceivedAt: c.now()}
	data, _ := json.Marshal(it)
	if err := atomicfile.Write(filepath.Join(c.Dir, "status", b.DeviceID+".json"), data, 0o644); err != nil {
		return err
	}
	d.status, d.stBody, d.last = &it, b, it.ReceivedAt
	if d.seat == "" {
		d.seat = b.Seat
	}
	return nil
}

// Bundle makes a signed bundle. With since set, only day records dated on
// or after it; with marks set, only records after each computer's mark.
func (c *Collector) Bundle(since string, marks map[string]int64) ([]byte, map[string]int64, int, error) {
	c.mu.Lock()
	b := &record.Bundle{Kind: record.KindBundle, MadeAt: c.now(), School: c.School, Collector: c.Seat}
	heads := map[string]int64{}
	ids := make([]string, 0, len(c.devs))
	for id := range c.devs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		d := c.devs[id]
		heads[id] = d.head
		for _, it := range d.items {
			id, seq, date := record.Peek(it.R)
			if (since != "" && date < since) || (marks != nil && seq <= marks[id]) {
				continue
			}
			b.Records = append(b.Records, it)
		}
		if d.status != nil {
			b.Status = append(b.Status, d.status.R)
		}
	}
	c.mu.Unlock()
	_ = readLines(filepath.Join(c.Dir, "rejected.jsonl"), func(line []byte) {
		var rj record.Rejected
		if json.Unmarshal(line, &rj) == nil && (since == "" || rj.ReceivedAt.In(c.Loc).Format("2006-01-02") >= since) {
			b.Rejected = append(b.Rejected, rj)
		}
	})
	if len(b.Rejected) > 500 {
		b.Rejected = b.Rejected[len(b.Rejected)-500:]
	}
	data, err := record.Seal(b, c.Key)
	return data, heads, len(b.Records), err
}

// Marks returns the upload marks.
func (c *Collector) Marks() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]int64{}
	for k, v := range c.marks {
		out[k] = v
	}
	return out
}

// SetMarks saves the upload marks after a successful upload.
func (c *Collector) SetMarks(m map[string]int64, st UploadState) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if st.OK {
		c.marks = m
		data, _ := json.Marshal(m)
		if err := atomicfile.Write(filepath.Join(c.Dir, "uploaded.json"), data, 0o644); err != nil {
			return err
		}
	}
	c.upload = st
	data, _ := json.Marshal(st)
	return atomicfile.Write(filepath.Join(c.Dir, "upload-state.json"), data, 0o644)
}

// PCData is what the hub's page and report know about one computer.
type PCData struct {
	ID     string
	Seat   string
	Days   []*record.Body // sorted by seq
	Status *record.Body
	Last   time.Time
	Head   int64
	Count  int
}

// Snapshot copies what is held, for pages and reports.
func (c *Collector) Snapshot() ([]PCData, UploadState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []PCData
	for _, d := range c.devs {
		p := PCData{ID: d.id, Seat: d.seat, Status: d.stBody, Last: d.last, Head: d.head, Count: len(d.items)}
		for _, it := range d.items {
			_, seq, _ := record.Peek(it.R)
			p.Days = append(p.Days, d.bodies[seq])
		}
		if p.Seat == "" && p.Status != nil {
			p.Seat = p.Status.Seat
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seat < out[j].Seat })
	return out, c.upload
}
