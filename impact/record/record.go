// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package record is the impact day record a lab computer sends to its
// school hub: one day's learning totals for the computer, summed over every
// practice profile on it. It never holds an item, an answer, a skill, a
// profile or a name. See impact/METHOD.md and docs/contracts.md.
//
// A record is signed like a fleet day record (fleet/): a compact JSON body
// plus an ed25519 signature over a domain prefix and the body's exact bytes,
// made with the computer's fleet key. Records of one computer are chained by
// sequence number and the SHA-256 of the previous body, so a hub that drops
// or edits a day can be caught.
package record

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"time"
)

// Schema is the body version of day records and reports.
const Schema = 1

// TypeDay is the type of a day record.
const TypeDay = "impact-day"

// DomainDay prefixes the signed bytes of a day record.
const DomainDay = "khoj-impact/day/v1\n"

// MaxBody is the largest day record body accepted.
const MaxBody = 64 << 10

// MaxLevel is the highest learning level: Class 8 finished.
const MaxLevel = 8

// Areas are the skill areas a level is reported for. "overall" is the
// placement test's own level; the others group the practice strands.
var Areas = []string{"overall", "number", "fractions", "measure", "algebra"}

// Categories are the only app categories in Lab.Apps (the fleet list).
var Categories = []string{"books", "tutor", "reference", "coding", "learning", "office", "creative", "web", "other"}

// Envelope is one signed record: {"body":{...},"sig":"<base64>"}.
type Envelope struct {
	Body []byte
	Sig  []byte
}

// MarshalJSON writes the body as raw JSON.
func (e Envelope) MarshalJSON() ([]byte, error) {
	if !Canonical(e.Body) {
		return nil, ErrMalformed
	}
	var b bytes.Buffer
	b.WriteString(`{"body":`)
	b.Write(e.Body)
	b.WriteString(`,"sig":"`)
	b.WriteString(base64.StdEncoding.EncodeToString(e.Sig))
	b.WriteString(`"}`)
	return b.Bytes(), nil
}

// UnmarshalJSON keeps the body's bytes exactly as they appear.
func (e *Envelope) UnmarshalJSON(data []byte) error {
	var raw struct {
		Body json.RawMessage `json:"body"`
		Sig  []byte          `json:"sig"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return err
	}
	e.Body = append([]byte(nil), raw.Body...)
	e.Sig = raw.Sig
	return nil
}

// Line is the envelope as one JSON line, newline included.
func (e Envelope) Line() []byte {
	b, err := e.MarshalJSON()
	if err != nil {
		return nil
	}
	return append(b, '\n')
}

// Canonical is true for compact JSON with <, >, &, U+2028 and U+2029
// escaped, as encoding/json writes it.
func Canonical(body []byte) bool {
	if len(body) == 0 || !json.Valid(body) || bytes.ContainsAny(body, "<>&\u2028\u2029") {
		return false
	}
	var c bytes.Buffer
	if json.Compact(&c, body) != nil {
		return false
	}
	return bytes.Equal(c.Bytes(), body)
}

// Practice is one class's practice on this computer that day.
// Profiles is how many practice profiles of that class are on the computer
// and counted (guardians can leave a child out). Minutes are summed after
// each profile is capped at the weekly limit (ClipMinutesPerWeek).
type Practice struct {
	Grade    int `json:"grade"`
	Profiles int `json:"profiles"`
	Active   int `json:"active"`
	Minutes  int `json:"minutes"`
	Items    int `json:"items"`
	Mastered int `json:"mastered"`
}

// Checkpoint counts the placement checkpoints finished that day, by class,
// area and level. Baseline is nil for a profile's first checkpoint (its
// baseline), and otherwise that profile's baseline level in the same area.
// Every profile adds one entry for each area.
type Checkpoint struct {
	Grade    int    `json:"grade"`
	Area     string `json:"area"`
	Baseline *int   `json:"baseline"`
	Level    int    `json:"level"`
	Count    int    `json:"count"`
}

// Books is reading in the NCERT books on this computer that day.
type Books struct {
	Minutes int `json:"minutes"`
	Opened  int `json:"opened"`
}

// Lab is the computer's own use that day (the fleet agent's totals).
type Lab struct {
	OnMinutes     int            `json:"on_minutes"`
	ActiveMinutes int            `json:"active_minutes"`
	Apps          map[string]int `json:"apps"`
}

// Day is one computer's day.
type Day struct {
	Schema      int          `json:"schema"`
	Type        string       `json:"type"`
	DeviceID    string       `json:"device_id"`
	PubKey      []byte       `json:"pubkey"`
	Seq         int64        `json:"seq"`
	Prev        string       `json:"prev"`
	Date        string       `json:"date"`
	TZ          string       `json:"tz"`
	MadeAt      time.Time    `json:"made_at"`
	School      string       `json:"school"`
	Practice    []Practice   `json:"practice"`
	Checkpoints []Checkpoint `json:"checkpoints"`
	Books       Books        `json:"books"`
	Lab         Lab          `json:"lab"`
}

// Errors.
var (
	ErrMalformed = errors.New("malformed record")
	ErrSignature = errors.New("signature does not match")
)

// DeviceID is the fleet device id of a public key: the first 8 bytes of
// its SHA-256, in hex.
func DeviceID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

// Hash is the hex SHA-256 of a record's body, as used in Prev.
func Hash(e Envelope) string {
	h := sha256.Sum256(e.Body)
	return hex.EncodeToString(h[:])
}

// Sign fills in the key fields of d, checks it and signs it.
func Sign(priv ed25519.PrivateKey, d *Day) (Envelope, error) {
	pub := priv.Public().(ed25519.PublicKey)
	d.Schema = Schema
	d.Type = TypeDay
	d.PubKey = append([]byte(nil), pub...)
	d.DeviceID = DeviceID(pub)
	if d.Practice == nil {
		d.Practice = []Practice{}
	}
	if d.Checkpoints == nil {
		d.Checkpoints = []Checkpoint{}
	}
	if d.Lab.Apps == nil {
		d.Lab.Apps = map[string]int{}
	}
	if err := d.Check(); err != nil {
		return Envelope{}, err
	}
	body, err := json.Marshal(d)
	if err != nil {
		return Envelope{}, err
	}
	if len(body) > MaxBody {
		return Envelope{}, fmt.Errorf("%w: body too large", ErrMalformed)
	}
	sig := ed25519.Sign(priv, append([]byte(DomainDay), body...))
	return Envelope{Body: body, Sig: sig}, nil
}

// Open checks the signature and the fields of a record and returns its day.
func Open(e Envelope) (*Day, error) {
	if len(e.Body) > MaxBody || !Canonical(e.Body) {
		return nil, ErrMalformed
	}
	var d Day
	dec := json.NewDecoder(bytes.NewReader(e.Body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if len(d.PubKey) != ed25519.PublicKeySize || d.DeviceID != DeviceID(d.PubKey) {
		return nil, fmt.Errorf("%w: key and device id do not match", ErrMalformed)
	}
	if !ed25519.Verify(ed25519.PublicKey(d.PubKey), append([]byte(DomainDay), e.Body...), e.Sig) {
		return nil, ErrSignature
	}
	if err := d.Check(); err != nil {
		return nil, err
	}
	return &d, nil
}

var (
	reDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	reHex  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reCode = regexp.MustCompile(`^[A-Za-z0-9._-]{0,32}$`)
)

func bad(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrMalformed, fmt.Sprintf(format, args...))
}

func isArea(a string) bool {
	for _, x := range Areas {
		if x == a {
			return true
		}
	}
	return false
}

func isCategory(c string) bool {
	for _, x := range Categories {
		if x == c {
			return true
		}
	}
	return false
}

// Check checks every field's range.
func (d *Day) Check() error {
	if d.Schema != Schema || d.Type != TypeDay {
		return bad("schema %d type %q", d.Schema, d.Type)
	}
	if d.Seq < 1 {
		return bad("seq %d", d.Seq)
	}
	if (d.Seq == 1) != (d.Prev == "") || (d.Prev != "" && !reHex.MatchString(d.Prev)) {
		return bad("prev %q for seq %d", d.Prev, d.Seq)
	}
	if !reDate.MatchString(d.Date) {
		return bad("date %q", d.Date)
	}
	if _, err := time.Parse("2006-01-02", d.Date); err != nil {
		return bad("date %q", d.Date)
	}
	if !reCode.MatchString(d.School) || len(d.TZ) > 64 {
		return bad("school or tz")
	}
	seen := map[int]bool{}
	for _, p := range d.Practice {
		if p.Grade < 1 || p.Grade > 12 || seen[p.Grade] {
			return bad("practice grade %d", p.Grade)
		}
		seen[p.Grade] = true
		if p.Profiles < 0 || p.Profiles > 500 || p.Active < 0 || p.Active > p.Profiles {
			return bad("practice profiles")
		}
		if p.Minutes < 0 || p.Minutes > 1440*p.Profiles || p.Items < 0 || p.Items > 100000 || p.Mastered < 0 || p.Mastered > 10000 {
			return bad("practice totals")
		}
	}
	for _, c := range d.Checkpoints {
		if c.Grade < 1 || c.Grade > 12 || !isArea(c.Area) || c.Level < 0 || c.Level > MaxLevel || c.Count < 1 || c.Count > 500 {
			return bad("checkpoint %+v", c)
		}
		if c.Baseline != nil && (*c.Baseline < 0 || *c.Baseline > MaxLevel) {
			return bad("checkpoint baseline")
		}
	}
	if d.Books.Minutes < 0 || d.Books.Minutes > 1440 || d.Books.Opened < 0 || d.Books.Opened > 1000 {
		return bad("books")
	}
	if d.Lab.OnMinutes < 0 || d.Lab.OnMinutes > 1440 || d.Lab.ActiveMinutes < 0 || d.Lab.ActiveMinutes > d.Lab.OnMinutes {
		return bad("lab minutes")
	}
	for k, v := range d.Lab.Apps {
		if !isCategory(k) || v < 0 || v > 1440 {
			return bad("lab app %q", k)
		}
	}
	return nil
}

// Problem is something wrong with the records of one computer.
type Problem struct {
	DeviceID string
	Seq      int64
	Kind     string
	Detail   string
}

// Problem kinds.
const (
	BadRecord    = "bad_record"
	BadSignature = "bad_signature"
	Conflict     = "conflict"
	Gap          = "gap"
	Broken       = "broken_chain"
)

// Chain is the verified days of one computer, by sequence number.
type Chain struct {
	DeviceID string
	Days     []*Day
	Hashes   []string
}

// VerifyChain opens every record and sorts them into chains. Records that do
// not verify, a second different record for the same sequence number, and a
// record whose prev is not the hash of the record before it are left out and
// reported. A missing sequence number is reported as a gap; the records
// around it are kept.
func VerifyChain(envs []Envelope) (map[string]*Chain, []Problem) {
	return VerifyChainFrom(envs, nil)
}

// Anchor is the last record of a computer that was removed from the hub
// after its retention time: its chain goes on from there.
type Anchor struct {
	Seq  int64  `json:"seq"`
	Hash string `json:"hash"`
	Date string `json:"date"`
}

// VerifyChainFrom is VerifyChain for chains whose first records were
// removed: each computer's chain starts after its anchor.
func VerifyChainFrom(envs []Envelope, anchors map[string]Anchor) (map[string]*Chain, []Problem) {
	type rec struct {
		d *Day
		h string
	}
	var problems []Problem
	byDev := map[string]map[int64]rec{}
	for _, e := range envs {
		d, err := Open(e)
		if err != nil {
			kind := BadRecord
			if errors.Is(err, ErrSignature) {
				kind = BadSignature
			}
			problems = append(problems, Problem{Kind: kind, Detail: err.Error()})
			continue
		}
		h := Hash(e)
		m := byDev[d.DeviceID]
		if m == nil {
			m = map[int64]rec{}
			byDev[d.DeviceID] = m
		}
		if old, ok := m[d.Seq]; ok {
			if old.h != h {
				problems = append(problems, Problem{DeviceID: d.DeviceID, Seq: d.Seq, Kind: Conflict, Detail: "two different records"})
			}
			continue
		}
		m[d.Seq] = rec{d, h}
	}
	chains := map[string]*Chain{}
	for id, m := range byDev {
		seqs := make([]int64, 0, len(m))
		for s := range m {
			seqs = append(seqs, s)
		}
		sort.Slice(seqs, func(i, j int) bool { return seqs[i] < seqs[j] })
		c := &Chain{DeviceID: id}
		var last int64
		var lastHash, lastDate string
		if a, ok := anchors[id]; ok {
			last, lastHash, lastDate = a.Seq, a.Hash, a.Date
		}
		for _, s := range seqs {
			if s <= last {
				continue
			}
			r := m[s]
			if s != last+1 {
				problems = append(problems, Problem{DeviceID: id, Seq: s, Kind: Gap, Detail: fmt.Sprintf("records %d to %d missing", last+1, s-1)})
			} else if last > 0 && r.d.Prev != lastHash {
				problems = append(problems, Problem{DeviceID: id, Seq: s, Kind: Broken, Detail: "prev does not match"})
				continue
			}
			if lastDate != "" && r.d.Date <= lastDate {
				problems = append(problems, Problem{DeviceID: id, Seq: s, Kind: Broken, Detail: "date does not move forward"})
				continue
			}
			c.Days = append(c.Days, r.d)
			c.Hashes = append(c.Hashes, r.h)
			last, lastHash, lastDate = s, r.h, r.d.Date
		}
		chains[id] = c
	}
	return chains, problems
}

// ReadLines parses JSON lines of envelopes. Lines that do not parse are
// returned as problems.
func ReadLines(data []byte) ([]Envelope, []Problem) {
	var out []Envelope
	var problems []Problem
	for _, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		var e Envelope
		if err := json.Unmarshal(line, &e); err != nil {
			problems = append(problems, Problem{Kind: BadRecord, Detail: err.Error()})
			continue
		}
		out = append(out, e)
	}
	return out, problems
}
