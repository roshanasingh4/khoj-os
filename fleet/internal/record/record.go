// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package record is the signed daily lab record: its fields, how a computer
// signs it, how records are chained by hash, and how anyone can check them.
//
// A record is a JSON body plus an ed25519 signature over the body's exact
// bytes (with a domain prefix), so verifying never depends on re-encoding
// JSON. Each day record carries the SHA-256 of the previous day record of
// the same computer, and a sequence number, so editing, deleting or
// reordering a day breaks the chain. See fleet/README.md for what this
// proves and what it cannot.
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
	"strings"
	"time"
	"unicode/utf8"
)

// Schema is the record body version.
const Schema = 1

// Record types.
const (
	TypeDay    = "day"    // a finished day, chained
	TypeStatus = "status" // today so far, signed but not chained
)

const (
	domainDay    = "khoj-fleet/record/v1\n"
	domainStatus = "khoj-fleet/status/v1\n"
	// MaxBody is the largest record body accepted.
	MaxBody = 16 << 10
)

// Categories are the only keys allowed in Usage.Apps. Minutes are counted
// per category, never per site or file.
var Categories = []string{"books", "tutor", "reference", "coding", "learning", "office", "creative", "web", "other"}

// Envelope is one signed record as stored and sent: one JSON line,
//
//	{"body":{...the signed JSON, byte for byte...},"sig":"<base64>"}
//
// The body stays readable JSON (and compresses well in bundles). It must be
// compact JSON exactly as encoding/json writes it, so that copying it into
// a bundle never changes a byte.
type Envelope struct {
	Body []byte
	Sig  []byte
}

// MarshalJSON writes the body as raw JSON.
func (e Envelope) MarshalJSON() ([]byte, error) {
	if !canonical(e.Body) {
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

// canonical is true for compact JSON with the characters encoding/json
// escapes (<, >, &, U+2028, U+2029) escaped.
func canonical(body []byte) bool {
	if len(body) == 0 || !json.Valid(body) || bytes.ContainsAny(body, "<>&\u2028\u2029") {
		return false
	}
	var c bytes.Buffer
	if json.Compact(&c, body) != nil {
		return false
	}
	return bytes.Equal(c.Bytes(), body)
}

// Body is what a computer reports about one day. Nothing in it names or
// identifies a student: no accounts, no sites, no files, no screens.
type Body struct {
	Schema   int       `json:"schema"`
	Type     string    `json:"type"`
	DeviceID string    `json:"device_id"`
	PubKey   []byte    `json:"pubkey"`
	Seq      int64     `json:"seq"`  // 1, 2, 3... per computer; 0 for status
	Prev     string    `json:"prev"` // hex SHA-256 of the previous day body; "" for seq 1
	Date     string    `json:"date"` // YYYY-MM-DD, the computer's local day
	TZ       string    `json:"tz"`
	MadeAt   time.Time `json:"made_at"` // the computer's clock when it signed
	School   string    `json:"school"`  // school code set on the computer, may be ""
	Seat     string    `json:"seat"`    // the computer's name, such as "Lab PC 3"
	Agent    string    `json:"agent"`   // agent version
	Usage    Usage     `json:"usage"`
	Health   Health    `json:"health"`
}

// Usage is the day's totals.
type Usage struct {
	OnMinutes     int            `json:"on_minutes"`     // minutes the computer was on
	ActiveMinutes int            `json:"active_minutes"` // minutes with keyboard, mouse or touch input
	Sessions      int            `json:"sessions"`       // runs of activity split by 10 idle minutes
	Apps          map[string]int `json:"apps"`           // active minutes per category
}

// Health is the computer's state, as last sampled that day.
type Health struct {
	SampledAt        time.Time `json:"sampled_at"`
	Boots            int       `json:"boots"`
	UncleanShutdowns int       `json:"unclean_shutdowns"` // power cuts and hard resets
	UptimeSeconds    int64     `json:"uptime_s"`
	LastBoot         time.Time `json:"last_boot"`
	OS               OS        `json:"os"`
	Disks            []Disk    `json:"disks"`
	Filesystems      []FS      `json:"fs"`
	FailedUnits      []string  `json:"failed_units"`
	Power            Power     `json:"power"`
	Hardware         Hardware  `json:"hw"`
}

// OS is the installed system and its OSTree deployment.
type OS struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Deployment string `json:"deployment"` // booted OSTree commit, first 12 hex digits
	Staged     bool   `json:"staged"`     // an update waits for the next boot
	Rollback   bool   `json:"rollback"`   // a previous deployment is kept
}

// Disk is one disk's SMART summary.
type Disk struct {
	Name         string `json:"name"`
	Model        string `json:"model"`
	SizeGB       int64  `json:"size_gb"`
	Smart        string `json:"smart"` // passed, failed or unknown
	Reallocated  int64  `json:"reallocated"`
	Pending      int64  `json:"pending"`
	PowerOnHours int64  `json:"power_on_hours"`
	WearPct      *int   `json:"wear_pct"` // NVMe percentage used, or SSD wear
	TempC        *int   `json:"temp_c"`
}

// FS is free space on one mount.
type FS struct {
	Mount   string `json:"mount"`
	TotalMB int64  `json:"total_mb"`
	FreeMB  int64  `json:"free_mb"`
}

// FreePct is the free share, 0 to 100.
func (f FS) FreePct() float64 {
	if f.TotalMB <= 0 {
		return 100
	}
	return float64(f.FreeMB) * 100 / float64(f.TotalMB)
}

// Power is mains, battery and UPS.
type Power struct {
	OnBatteryMinutes int      `json:"on_battery_minutes"` // minutes on battery or UPS power
	Battery          *Battery `json:"battery"`
	UPS              *UPS     `json:"ups"`
}

// Battery is a laptop battery.
type Battery struct {
	Percent   int    `json:"percent"`
	HealthPct *int   `json:"health_pct"` // full charge as a share of design capacity
	Status    string `json:"status"`
}

// UPS is a UPS reported by NUT.
type UPS struct {
	Status   string `json:"status"` // NUT ups.status, such as "OL", "OB LB", "OL RB"
	Charge   *int   `json:"charge"`
	RuntimeS *int   `json:"runtime_s"`
}

// Hardware is the asset: maker, model and serial number of the computer.
type Hardware struct {
	Vendor string `json:"vendor"`
	Model  string `json:"model"`
	Serial string `json:"serial"`
	CPU    string `json:"cpu"`
	RAMMB  int64  `json:"ram_mb"`
}

// DeviceID is derived from the public key: the first 8 bytes of its
// SHA-256, in hex. A record's device_id must match its key.
func DeviceID(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:8])
}

// Fingerprint groups a device id for people: "3f9a-21c0-d4e5-f601".
func Fingerprint(id string) string {
	var b strings.Builder
	for i, r := range id {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func domain(typ string) string {
	if typ == TypeStatus {
		return domainStatus
	}
	return domainDay
}

// Sign fills in the key fields, encodes the body and signs it.
func Sign(priv ed25519.PrivateKey, b *Body) (Envelope, error) {
	pub := priv.Public().(ed25519.PublicKey)
	b.Schema = Schema
	b.PubKey = append([]byte(nil), pub...)
	b.DeviceID = DeviceID(pub)
	if b.Usage.Apps == nil {
		b.Usage.Apps = map[string]int{}
	}
	if b.Health.FailedUnits == nil {
		b.Health.FailedUnits = []string{}
	}
	if b.Health.Disks == nil {
		b.Health.Disks = []Disk{}
	}
	if b.Health.Filesystems == nil {
		b.Health.Filesystems = []FS{}
	}
	if err := check(b); err != nil {
		return Envelope{}, err
	}
	body, err := json.Marshal(b)
	if err != nil {
		return Envelope{}, err
	}
	if len(body) > MaxBody {
		return Envelope{}, fmt.Errorf("record body is %d bytes, over %d", len(body), MaxBody)
	}
	msg := append([]byte(domain(b.Type)), body...)
	return Envelope{Body: body, Sig: ed25519.Sign(priv, msg)}, nil
}

// Errors from Open.
var (
	ErrSignature = errors.New("signature does not match")
	ErrMalformed = errors.New("malformed record")
)

// Open checks the signature and the fields, and returns the body. A record
// that opens was signed by the key inside it and not changed since.
func Open(e Envelope) (*Body, error) {
	if len(e.Body) == 0 || len(e.Body) > MaxBody || len(e.Sig) != ed25519.SignatureSize || !canonical(e.Body) {
		return nil, ErrMalformed
	}
	var b Body
	dec := json.NewDecoder(bytes.NewReader(e.Body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if len(b.PubKey) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("%w: bad public key", ErrMalformed)
	}
	if b.Type != TypeDay && b.Type != TypeStatus {
		return nil, fmt.Errorf("%w: unknown type %q", ErrMalformed, b.Type)
	}
	msg := append([]byte(domain(b.Type)), e.Body...)
	if !ed25519.Verify(ed25519.PublicKey(b.PubKey), msg, e.Sig) {
		return nil, ErrSignature
	}
	if err := check(&b); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return &b, nil
}

// Peek reads a body without checking it, to say which record failed.
func Peek(e Envelope) (deviceID string, seq int64, date string) {
	var b struct {
		DeviceID string `json:"device_id"`
		Seq      int64  `json:"seq"`
		Date     string `json:"date"`
	}
	_ = json.Unmarshal(e.Body, &b)
	return b.DeviceID, b.Seq, b.Date
}

var (
	reHex     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reCat     = regexp.MustCompile(`^[a-z]{1,16}$`)
	reUnit    = regexp.MustCompile(`^[A-Za-z0-9@._:\\-]{1,128}$`)
	reSchool  = regexp.MustCompile(`^[A-Za-z0-9._-]{0,32}$`)
	knownCats = func() map[string]bool {
		m := map[string]bool{}
		for _, c := range Categories {
			m[c] = true
		}
		return m
	}()
)

func printable(s string, max int) bool {
	if len(s) > max || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// check enforces the schema: limits keep records small and keep anything
// that is not an aggregate (a site, a file, a name) out of them.
func check(b *Body) error {
	if b.Schema != Schema {
		return fmt.Errorf("schema %d", b.Schema)
	}
	if b.DeviceID != DeviceID(ed25519.PublicKey(b.PubKey)) {
		return errors.New("device_id does not match the key")
	}
	switch b.Type {
	case TypeDay:
		if b.Seq < 1 {
			return errors.New("seq must start at 1")
		}
		if b.Seq == 1 && b.Prev != "" {
			return errors.New("the first record has no prev")
		}
		if b.Seq > 1 && !reHex.MatchString(b.Prev) {
			return errors.New("prev must be a SHA-256")
		}
	case TypeStatus:
		if b.Seq != 0 {
			return errors.New("status records have seq 0")
		}
		if b.Prev != "" && !reHex.MatchString(b.Prev) {
			return errors.New("prev must be a SHA-256")
		}
	default:
		return fmt.Errorf("unknown type %q", b.Type)
	}
	if _, err := time.Parse("2006-01-02", b.Date); err != nil {
		return errors.New("bad date")
	}
	if !printable(b.TZ, 64) || !printable(b.Seat, 64) || !printable(b.Agent, 32) || !reSchool.MatchString(b.School) {
		return errors.New("bad text field")
	}
	u := b.Usage
	if u.OnMinutes < 0 || u.OnMinutes > 1440 || u.ActiveMinutes < 0 || u.ActiveMinutes > u.OnMinutes ||
		u.Sessions < 0 || u.Sessions > 1440 {
		return errors.New("usage out of range")
	}
	sum := 0
	for k, v := range u.Apps {
		if !reCat.MatchString(k) || !knownCats[k] || v < 0 || v > 1440 {
			return fmt.Errorf("bad app category %q", k)
		}
		sum += v
	}
	if sum > u.ActiveMinutes {
		return errors.New("app minutes exceed active minutes")
	}
	h := b.Health
	if h.Boots < 0 || h.Boots > 1000 || h.UncleanShutdowns < 0 || h.UncleanShutdowns > 1000 || h.UptimeSeconds < 0 {
		return errors.New("health out of range")
	}
	if h.Power.OnBatteryMinutes < 0 || h.Power.OnBatteryMinutes > 1440 {
		return errors.New("power out of range")
	}
	if len(h.Disks) > 16 || len(h.Filesystems) > 8 || len(h.FailedUnits) > 64 {
		return errors.New("too many entries")
	}
	for _, u := range h.FailedUnits {
		if !reUnit.MatchString(u) {
			return fmt.Errorf("bad unit name %q", u)
		}
	}
	for _, d := range h.Disks {
		if !printable(d.Name, 32) || !printable(d.Model, 64) {
			return errors.New("bad disk field")
		}
		if d.Smart != "passed" && d.Smart != "failed" && d.Smart != "unknown" {
			return errors.New("bad smart state")
		}
	}
	for _, f := range h.Filesystems {
		if !printable(f.Mount, 64) {
			return errors.New("bad mount")
		}
	}
	o, hw := h.OS, h.Hardware
	if !printable(o.Name, 64) || !printable(o.Version, 64) || !printable(o.Deployment, 64) ||
		!printable(hw.Vendor, 64) || !printable(hw.Model, 64) || !printable(hw.Serial, 64) || !printable(hw.CPU, 96) {
		return errors.New("bad system field")
	}
	if h.Power.UPS != nil && !printable(h.Power.UPS.Status, 32) {
		return errors.New("bad ups status")
	}
	if h.Power.Battery != nil && !printable(h.Power.Battery.Status, 32) {
		return errors.New("bad battery status")
	}
	return nil
}

// Hash is the hex SHA-256 of the body: what the next record's prev holds.
func Hash(e Envelope) string {
	h := sha256.Sum256(e.Body)
	return hex.EncodeToString(h[:])
}

// MarshalLine encodes the envelope as one JSON line, newline included.
func (e Envelope) MarshalLine() []byte {
	b, err := e.MarshalJSON()
	if err != nil {
		return nil
	}
	return append(b, '\n')
}

// ParseLine decodes one JSON line.
func ParseLine(line []byte) (Envelope, error) {
	var e Envelope
	if err := e.UnmarshalJSON(bytes.TrimSpace(line)); err != nil {
		return Envelope{}, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	return e, nil
}

// Problem kinds found by VerifyChain. Their meaning is in fleet/README.md.
const (
	BadSignature = "bad_signature" // edited after signing, or not signed by its key
	BadRecord    = "bad_record"    // not a valid record
	Gap          = "gap"           // records missing between two others (deleted?)
	BrokenLink   = "broken_link"   // prev does not match the record before
	Fork         = "fork"          // two different records with the same number
	DateOrder    = "date_order"    // a day not after the day before
)

// Problem is one thing that does not verify.
type Problem struct {
	DeviceID string `json:"device_id"`
	Seq      int64  `json:"seq"`
	Date     string `json:"date,omitempty"`
	Kind     string `json:"kind"`
	Detail   string `json:"detail"`
}

// Chain is the verified history of one computer.
type Chain struct {
	DeviceID string
	Seat     string
	School   string
	Records  []Verified // sorted by seq, duplicates removed
	Starts   int64      // the first seq present (1 for a full history)
}

// Verified is a record that opened, with its hash.
type Verified struct {
	Env  Envelope
	Body *Body
	Hash string
}

// VerifyChain checks a set of day records from any number of computers:
// each signature, then each computer's chain. A set may start after seq 1
// (an export of recent days); everything after its first record must link.
func VerifyChain(envs []Envelope) (map[string]*Chain, []Problem) {
	var problems []Problem
	chains := map[string]*Chain{}
	for _, e := range envs {
		b, err := Open(e)
		if err != nil {
			id, seq, date := Peek(e)
			kind := BadRecord
			if errors.Is(err, ErrSignature) {
				kind = BadSignature
			}
			problems = append(problems, Problem{DeviceID: id, Seq: seq, Date: date, Kind: kind, Detail: err.Error()})
			continue
		}
		if b.Type != TypeDay {
			problems = append(problems, Problem{DeviceID: b.DeviceID, Kind: BadRecord, Detail: "status record among day records"})
			continue
		}
		c := chains[b.DeviceID]
		if c == nil {
			c = &Chain{DeviceID: b.DeviceID}
			chains[b.DeviceID] = c
		}
		c.Records = append(c.Records, Verified{Env: e, Body: b, Hash: Hash(e)})
	}
	for _, c := range chains {
		sort.SliceStable(c.Records, func(i, j int) bool { return c.Records[i].Body.Seq < c.Records[j].Body.Seq })
		var out []Verified
		for _, r := range c.Records {
			if n := len(out); n > 0 && out[n-1].Body.Seq == r.Body.Seq {
				if out[n-1].Hash != r.Hash {
					problems = append(problems, Problem{DeviceID: c.DeviceID, Seq: r.Body.Seq, Date: r.Body.Date, Kind: Fork,
						Detail: fmt.Sprintf("two different records numbered %d (%s and %s)", r.Body.Seq, out[n-1].Body.Date, r.Body.Date)})
				}
				continue
			}
			out = append(out, r)
		}
		c.Records = out
		c.Starts = out[0].Body.Seq
		last := out[len(out)-1].Body
		c.Seat, c.School = last.Seat, last.School
		problems = append(problems, Links(c.DeviceID, out)...)
	}
	sort.SliceStable(problems, func(i, j int) bool {
		if problems[i].DeviceID != problems[j].DeviceID {
			return problems[i].DeviceID < problems[j].DeviceID
		}
		return problems[i].Seq < problems[j].Seq
	})
	return chains, problems
}

// Links checks consecutive records of one computer, sorted by seq with no
// duplicates: numbers without holes, each prev the hash of the one before,
// and each day after the day before.
func Links(deviceID string, recs []Verified) []Problem {
	var problems []Problem
	for i := 1; i < len(recs); i++ {
		a, b := recs[i-1], recs[i]
		if b.Body.Seq != a.Body.Seq+1 {
			problems = append(problems, Problem{DeviceID: deviceID, Seq: a.Body.Seq + 1, Date: b.Body.Date, Kind: Gap,
				Detail: gapText(a.Body.Seq+1, b.Body.Seq-1, a.Body.Date, b.Body.Date)})
			continue
		}
		if b.Body.Prev != a.Hash {
			problems = append(problems, Problem{DeviceID: deviceID, Seq: b.Body.Seq, Date: b.Body.Date, Kind: BrokenLink,
				Detail: fmt.Sprintf("record %d does not follow record %d", b.Body.Seq, a.Body.Seq)})
		}
		if b.Body.Date <= a.Body.Date {
			problems = append(problems, Problem{DeviceID: deviceID, Seq: b.Body.Seq, Date: b.Body.Date, Kind: DateOrder,
				Detail: fmt.Sprintf("%s comes after %s", b.Body.Date, a.Body.Date)})
		}
	}
	return problems
}

func gapText(from, to int64, after, before string) string {
	if from == to {
		return fmt.Sprintf("record %d is missing (between %s and %s)", from, after, before)
	}
	return fmt.Sprintf("records %d to %d are missing (between %s and %s)", from, to, after, before)
}
