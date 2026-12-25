// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package server is khoj-fleet-server, the district or NGO server: it
// takes school bundles (uploaded, or added from a USB stick, QR codes or a
// PDF), verifies every record, keeps them, and shows each school's status
// and use, with CSV and PDF exports.
package server

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // the "sqlite" driver, pure Go

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

const schema = `
CREATE TABLE IF NOT EXISTS schools (
  code TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  district TEXT NOT NULL DEFAULT '',
  block TEXT NOT NULL DEFAULT '',
  token_hash TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS devices (
  device_id TEXT PRIMARY KEY,
  pubkey BLOB NOT NULL,
  school TEXT NOT NULL,
  seat TEXT NOT NULL DEFAULT '',
  first_seen TEXT NOT NULL,
  moved INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS devices_school ON devices(school);
CREATE TABLE IF NOT EXISTS records (
  device_id TEXT NOT NULL,
  seq INTEGER NOT NULL,
  date TEXT NOT NULL,
  hash TEXT NOT NULL,
  prev TEXT NOT NULL,
  body TEXT NOT NULL,
  sig BLOB NOT NULL,
  made_at TEXT NOT NULL,
  received_at TEXT NOT NULL DEFAULT '',
  import_id INTEGER NOT NULL,
  active INTEGER NOT NULL,
  on_min INTEGER NOT NULL,
  sessions INTEGER NOT NULL,
  PRIMARY KEY (device_id, seq)
);
CREATE INDEX IF NOT EXISTS records_date ON records(date);
CREATE TABLE IF NOT EXISTS status (
  device_id TEXT PRIMARY KEY,
  date TEXT NOT NULL,
  body TEXT NOT NULL,
  sig BLOB NOT NULL,
  made_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS problems (
  id INTEGER PRIMARY KEY,
  school TEXT NOT NULL,
  device_id TEXT NOT NULL,
  seq INTEGER NOT NULL,
  date TEXT NOT NULL DEFAULT '',
  kind TEXT NOT NULL,
  detail TEXT NOT NULL,
  import_id INTEGER NOT NULL,
  found_at TEXT NOT NULL,
  UNIQUE (device_id, seq, kind, detail)
);
CREATE INDEX IF NOT EXISTS problems_school ON problems(school);
CREATE TABLE IF NOT EXISTS imports (
  id INTEGER PRIMARY KEY,
  school TEXT NOT NULL,
  source TEXT NOT NULL,
  sha256 TEXT NOT NULL,
  signer TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL,
  records_new INTEGER NOT NULL,
  records_known INTEGER NOT NULL,
  problems INTEGER NOT NULL,
  by_user TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS imports_school ON imports(school);
CREATE TABLE IF NOT EXISTS users (
  name TEXT PRIMARY KEY,
  pass TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  id_hash TEXT PRIMARY KEY,
  user TEXT NOT NULL,
  csrf TEXT NOT NULL,
  expires TEXT NOT NULL
);
`

// Store is the server's database.
type Store struct {
	db  *sql.DB
	mu  sync.Mutex // one import at a time
	Now func() time.Time
}

// Open opens (or creates) the database.
func Open(path string) (*Store, error) {
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)" +
		"&_pragma=synchronous(NORMAL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("creating tables: %w", err)
	}
	// Added after the first release: how many computers a school's lab
	// should have, for "38 of 40 joined".
	if _, err := db.Exec(`ALTER TABLE schools ADD COLUMN computers INTEGER NOT NULL DEFAULT 0`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column") {
		db.Close()
		return nil, fmt.Errorf("updating tables: %w", err)
	}
	return &Store{db: db, Now: time.Now}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func parseTS(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// SchoolRow is a school.
type SchoolRow struct {
	Code, Name, District, Block string
	HasToken                    bool
	Computers                   int // how many the lab should have; 0 if not set
}

// AddSchool creates or renames a school. With token set, it also sets the
// school's upload token (stored as a hash).
func (s *Store) AddSchool(ctx context.Context, sc SchoolRow, token string) error {
	th := ""
	if token != "" {
		th = hashToken(token)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO schools(code, name, district, block, token_hash, created_at, computers)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(code) DO UPDATE SET name = excluded.name, district = excluded.district, block = excluded.block,
		token_hash = CASE WHEN excluded.token_hash != '' THEN excluded.token_hash ELSE schools.token_hash END,
		computers = CASE WHEN excluded.computers > 0 THEN excluded.computers ELSE schools.computers END`,
		sc.Code, sc.Name, sc.District, sc.Block, th, ts(s.Now()), max(sc.Computers, 0))
	return err
}

func hashToken(t string) string {
	h := sha256.Sum256([]byte("khoj-fleet-token\n" + t))
	return hex.EncodeToString(h[:])
}

// SetToken gives a school a new upload token; the old one stops working.
func (s *Store) SetToken(ctx context.Context, code, token string) error {
	r, err := s.db.ExecContext(ctx, `UPDATE schools SET token_hash = ? WHERE code = ?`, hashToken(token), code)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// SchoolForToken returns the school an upload token belongs to.
func (s *Store) SchoolForToken(ctx context.Context, token string) (string, error) {
	var code string
	err := s.db.QueryRowContext(ctx, `SELECT code FROM schools WHERE token_hash = ? AND token_hash != ''`, hashToken(token)).Scan(&code)
	return code, err
}

// Schools lists every school.
func (s *Store) Schools(ctx context.Context) ([]SchoolRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT code, name, district, block, token_hash != '', computers FROM schools ORDER BY name, code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SchoolRow
	for rows.Next() {
		var r SchoolRow
		if err := rows.Scan(&r.Code, &r.Name, &r.District, &r.Block, &r.HasToken, &r.Computers); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ImportResult says what an import did.
type ImportResult struct {
	ID       int64
	School   record.School
	Source   string
	SHA256   string
	Signed   bool
	Signer   string
	New      int
	Known    int
	Status   int
	Problems []record.Problem
	// Repeat is set when the same file was imported before: no second
	// receipt is kept, and RepeatAt is when the first one came.
	Repeat   bool
	RepeatAt time.Time
}

// Kinds of problem kept by the server. Gaps are not kept: they depend on
// what else arrives, and are worked out from the records held.
var keptKinds = map[string]bool{record.BadSignature: true, record.BadRecord: true, record.BrokenLink: true,
	record.Fork: true, record.DateOrder: true, "moved": true}

// ErrWrongSchool means an upload token was used for another school's bundle.
var ErrWrongSchool = errors.New("this upload token belongs to another school")

// Import verifies a bundle and keeps what verifies. tokenSchool, when not
// empty, is the school the uploader's token is for.
func (s *Store) Import(ctx context.Context, data []byte, source, user, tokenSchool string) (*ImportResult, error) {
	b, info, err := record.OpenBundle(data)
	if err != nil {
		return nil, err
	}
	sc := b.School
	sc.Code = strings.TrimSpace(sc.Code)
	if sc.Code == "" || len(sc.Code) > 32 || strings.ContainsAny(sc.Code, "/?#&<>\"' ") {
		return nil, errors.New("the bundle has no valid school code")
	}
	if tokenSchool != "" && tokenSchool != sc.Code {
		return nil, ErrWrongSchool
	}
	if sc.Name == "" {
		sc.Name = sc.Code
	}
	res := &ImportResult{School: sc, Source: source, SHA256: info.SHA256, Signed: info.Signed, Signer: info.SignerID}

	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := s.Now()
	// The school: created on first sight; an admin import or upload keeps the
	// name the server already has unless it had none.
	if _, err := tx.ExecContext(ctx, `INSERT INTO schools(code, name, district, block, created_at) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(code) DO NOTHING`, sc.Code, sc.Name, sc.District, sc.Block, ts(now)); err != nil {
		return nil, err
	}
	var firstAt string
	switch err := tx.QueryRowContext(ctx, `SELECT id, at FROM imports WHERE school = ? AND sha256 = ? ORDER BY id LIMIT 1`,
		sc.Code, info.SHA256).Scan(&res.ID, &firstAt); {
	case err == nil:
		res.Repeat, res.RepeatAt = true, parseTS(firstAt)
	case errors.Is(err, sql.ErrNoRows):
		r, err := tx.ExecContext(ctx, `INSERT INTO imports(school, source, sha256, signer, at, records_new, records_known, problems, by_user)
			VALUES(?, ?, ?, ?, ?, 0, 0, 0, ?)`, sc.Code, source, info.SHA256, info.SignerID, ts(now), user)
		if err != nil {
			return nil, err
		}
		res.ID, _ = r.LastInsertId()
	default:
		return nil, err
	}

	received := map[string]time.Time{}
	envs := b.Envelopes()
	for _, it := range b.Records {
		received[record.Hash(it.R)] = it.ReceivedAt
	}
	// What the collector refused is checked again here, so nothing is hidden.
	for _, rj := range b.Rejected {
		if e, err := record.ParseLine(rj.Line); err == nil {
			envs = append(envs, e)
		} else {
			res.Problems = append(res.Problems, record.Problem{Kind: record.BadRecord, Detail: "unreadable line refused by the hub: " + rj.Reason})
		}
	}
	chains, problems := record.VerifyChain(envs)
	for _, p := range problems {
		if keptKinds[p.Kind] {
			res.Problems = append(res.Problems, p)
		}
	}
	ids := make([]string, 0, len(chains))
	for id := range chains {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := chains[id]
		if err := s.importChain(ctx, tx, c, sc.Code, res, received, now); err != nil {
			return nil, err
		}
	}
	for _, e := range b.Status {
		body, err := record.Open(e)
		if err != nil || body.Type != record.TypeStatus {
			continue
		}
		var school string
		if err := tx.QueryRowContext(ctx, `SELECT school FROM devices WHERE device_id = ?`, body.DeviceID).Scan(&school); err != nil {
			if err := s.addDevice(ctx, tx, body, sc.Code, now); err != nil {
				return nil, err
			}
		} else if school != sc.Code {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO status(device_id, date, body, sig, made_at) VALUES(?, ?, ?, ?, ?)
			ON CONFLICT(device_id) DO UPDATE SET date = excluded.date, body = excluded.body, sig = excluded.sig,
			made_at = excluded.made_at WHERE excluded.made_at > status.made_at`,
			body.DeviceID, body.Date, string(e.Body), e.Sig, ts(body.MadeAt)); err != nil {
			return nil, err
		}
		res.Status++
	}
	for _, p := range res.Problems {
		if _, err := tx.ExecContext(ctx, `INSERT INTO problems(school, device_id, seq, date, kind, detail, import_id, found_at)
			VALUES(?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`, sc.Code, p.DeviceID, p.Seq, p.Date, p.Kind, p.Detail,
			res.ID, ts(now)); err != nil {
			return nil, err
		}
	}
	if !res.Repeat {
		if _, err := tx.ExecContext(ctx, `UPDATE imports SET records_new = ?, records_known = ?, problems = ? WHERE id = ?`,
			res.New, res.Known, len(res.Problems), res.ID); err != nil {
			return nil, err
		}
	} else if res.New > 0 {
		// Records the server had lost came back with the same file.
		if _, err := tx.ExecContext(ctx, `UPDATE imports SET records_new = records_new + ? WHERE id = ?`, res.New, res.ID); err != nil {
			return nil, err
		}
	}
	return res, tx.Commit()
}

func (s *Store) addDevice(ctx context.Context, tx *sql.Tx, b *record.Body, school string, now time.Time) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO devices(device_id, pubkey, school, seat, first_seen) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(device_id) DO NOTHING`, b.DeviceID, []byte(b.PubKey), school, b.Seat, ts(now))
	return err
}

type held struct {
	hash, prev, date string
}

func (s *Store) importChain(ctx context.Context, tx *sql.Tx, c *record.Chain, school string, res *ImportResult,
	received map[string]time.Time, now time.Time) error {
	first := c.Records[0].Body
	var devSchool string
	switch err := tx.QueryRowContext(ctx, `SELECT school FROM devices WHERE device_id = ?`, c.DeviceID).Scan(&devSchool); {
	case errors.Is(err, sql.ErrNoRows):
		if err := s.addDevice(ctx, tx, first, school, now); err != nil {
			return err
		}
		devSchool = school
	case err != nil:
		return err
	}
	if devSchool != school {
		// The same computer (the same key) reporting for two schools: one
		// lab's machines shown off as another's. Keep the records with the
		// first school and flag both.
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET moved = 1 WHERE device_id = ?`, c.DeviceID); err != nil {
			return err
		}
		res.Problems = append(res.Problems, record.Problem{DeviceID: c.DeviceID, Kind: "moved",
			Detail: fmt.Sprintf("also sent in a report from %s (first seen at %s)", school, devSchool)})
		return nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET seat = ? WHERE device_id = ?`, c.Seat, c.DeviceID); err != nil {
		return err
	}
	get := func(seq int64) (held, bool, error) {
		var h held
		err := tx.QueryRowContext(ctx, `SELECT hash, prev, date FROM records WHERE device_id = ? AND seq = ?`, c.DeviceID, seq).
			Scan(&h.hash, &h.prev, &h.date)
		if errors.Is(err, sql.ErrNoRows) {
			return h, false, nil
		}
		return h, err == nil, err
	}
	for _, v := range c.Records {
		b := v.Body
		have, ok, err := get(b.Seq)
		if err != nil {
			return err
		}
		if ok {
			if have.hash == v.Hash {
				res.Known++
			} else {
				res.Problems = append(res.Problems, record.Problem{DeviceID: c.DeviceID, Seq: b.Seq, Date: b.Date, Kind: record.Fork,
					Detail: fmt.Sprintf("a different record %d (%s) was received earlier", b.Seq, have.date)})
			}
			continue
		}
		// It must fit between the records already held.
		if before, ok, err := get(b.Seq - 1); err != nil {
			return err
		} else if ok && (before.hash != b.Prev || before.date >= b.Date) {
			res.Problems = append(res.Problems, record.Problem{DeviceID: c.DeviceID, Seq: b.Seq, Date: b.Date, Kind: record.BrokenLink,
				Detail: fmt.Sprintf("record %d does not follow record %d held", b.Seq, b.Seq-1)})
			continue
		}
		if after, ok, err := get(b.Seq + 1); err != nil {
			return err
		} else if ok && (after.prev != v.Hash || after.date <= b.Date) {
			res.Problems = append(res.Problems, record.Problem{DeviceID: c.DeviceID, Seq: b.Seq, Date: b.Date, Kind: record.BrokenLink,
				Detail: fmt.Sprintf("record %d held does not follow this record %d", b.Seq+1, b.Seq)})
			continue
		}
		rcv := ""
		if t := received[v.Hash]; !t.IsZero() {
			rcv = ts(t)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO records(device_id, seq, date, hash, prev, body, sig, made_at, received_at,
			import_id, active, on_min, sessions) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			c.DeviceID, b.Seq, b.Date, v.Hash, b.Prev, string(v.Env.Body), v.Env.Sig, ts(b.MadeAt), rcv, res.ID,
			b.Usage.ActiveMinutes, b.Usage.OnMinutes, b.Usage.Sessions); err != nil {
			return err
		}
		res.New++
	}
	return nil
}

// Device is a computer known to the server.
type Device struct {
	ID        string
	PubKey    ed25519.PublicKey
	School    string
	Seat      string
	FirstSeen time.Time
	Moved     bool
	HeadSeq   int64
	Count     int64
	Invalid   int
}

// Devices lists a school's computers, or all computers when school is "".
func (s *Store) Devices(ctx context.Context, school string) ([]Device, error) {
	q := `SELECT d.device_id, d.pubkey, d.school, d.seat, d.first_seen, d.moved,
		COALESCE((SELECT MAX(seq) FROM records r WHERE r.device_id = d.device_id), 0),
		(SELECT COUNT(*) FROM records r WHERE r.device_id = d.device_id),
		(SELECT COUNT(*) FROM problems p WHERE p.device_id = d.device_id AND p.kind != 'moved')
		FROM devices d`
	args := []any{}
	if school != "" {
		q += ` WHERE d.school = ?`
		args = append(args, school)
	}
	q += ` ORDER BY d.school, d.seat, d.device_id`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Device
	for rows.Next() {
		var d Device
		var pub []byte
		var first string
		if err := rows.Scan(&d.ID, &pub, &d.School, &d.Seat, &first, &d.Moved, &d.HeadSeq, &d.Count, &d.Invalid); err != nil {
			return nil, err
		}
		d.PubKey, d.FirstSeen = pub, parseTS(first)
		out = append(out, d)
	}
	return out, rows.Err()
}

// Held is a record as stored.
type Held struct {
	DeviceID   string
	Seq        int64
	Hash       string
	Body       *record.Body
	Env        record.Envelope
	ReceivedAt time.Time
}

// Records returns the records of the given computers from date on (all
// when since is ""), sorted by computer and seq. They are verified again
// as they are read, so a database edited by hand shows up as invalid.
func (s *Store) Records(ctx context.Context, school, since string) ([]Held, []record.Problem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.device_id, r.seq, r.hash, r.body, r.sig, r.received_at FROM records r
		JOIN devices d ON d.device_id = r.device_id WHERE (? = '' OR d.school = ?) AND r.date >= ? ORDER BY r.device_id, r.seq`,
		school, school, since)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var out []Held
	var bad []record.Problem
	for rows.Next() {
		var h Held
		var body string
		var rcv string
		if err := rows.Scan(&h.DeviceID, &h.Seq, &h.Hash, &body, &h.Env.Sig, &rcv); err != nil {
			return nil, nil, err
		}
		h.Env.Body = []byte(body)
		b, err := record.Open(h.Env)
		if err != nil || b.DeviceID != h.DeviceID || b.Seq != h.Seq || record.Hash(h.Env) != h.Hash {
			bad = append(bad, record.Problem{DeviceID: h.DeviceID, Seq: h.Seq, Kind: record.BadSignature, Detail: "stored record no longer verifies"})
			continue
		}
		h.Body, h.ReceivedAt = b, parseTS(rcv)
		out = append(out, h)
	}
	return out, bad, rows.Err()
}

// Statuses returns the latest "today so far" of each computer of a school.
func (s *Store) Statuses(ctx context.Context, school string) (map[string]*record.Body, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT st.body, st.sig FROM status st JOIN devices d ON d.device_id = st.device_id
		WHERE ? = '' OR d.school = ?`, school, school)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*record.Body{}
	for rows.Next() {
		var e record.Envelope
		var body string
		if err := rows.Scan(&body, &e.Sig); err != nil {
			return nil, err
		}
		e.Body = []byte(body)
		if b, err := record.Open(e); err == nil {
			out[b.DeviceID] = b
		}
	}
	return out, rows.Err()
}

// ProblemRow is a kept problem.
type ProblemRow struct {
	record.Problem
	FoundAt time.Time
}

// Problems lists a school's problems, newest first.
func (s *Store) Problems(ctx context.Context, school string) ([]ProblemRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT device_id, seq, date, kind, detail, found_at FROM problems
		WHERE ? = '' OR school = ? ORDER BY found_at DESC, device_id, seq LIMIT 500`, school, school)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProblemRow
	for rows.Next() {
		var p ProblemRow
		var at string
		if err := rows.Scan(&p.DeviceID, &p.Seq, &p.Date, &p.Kind, &p.Detail, &at); err != nil {
			return nil, err
		}
		p.FoundAt = parseTS(at)
		out = append(out, p)
	}
	return out, rows.Err()
}

// ImportRow is a received report.
type ImportRow struct {
	ID                     int64
	Source, SHA256, Signer string
	At                     time.Time
	New, Known, Problems   int
}

// Imports lists a school's received reports, newest first.
func (s *Store) Imports(ctx context.Context, school string, limit int) ([]ImportRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, source, sha256, signer, at, records_new, records_known, problems FROM imports
		WHERE school = ? ORDER BY id DESC LIMIT ?`, school, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ImportRow
	for rows.Next() {
		var r ImportRow
		var at string
		if err := rows.Scan(&r.ID, &r.Source, &r.SHA256, &r.Signer, &at, &r.New, &r.Known, &r.Problems); err != nil {
			return nil, err
		}
		r.At = parseTS(at)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Export makes an unsigned bundle of a school's records since a date, for
// anyone to check with khoj-fleet-verify. The records keep their own
// signatures; the server adds none of its own.
func (s *Store) Export(ctx context.Context, school record.School, since string) ([]byte, error) {
	held, _, err := s.Records(ctx, school.Code, since)
	if err != nil {
		return nil, err
	}
	b := &record.Bundle{Kind: record.KindExport, MadeAt: s.Now(), School: school}
	for _, h := range held {
		b.Records = append(b.Records, record.Item{R: h.Env, ReceivedAt: h.ReceivedAt})
	}
	rows, err := s.db.QueryContext(ctx, `SELECT st.body, st.sig FROM status st JOIN devices d ON d.device_id = st.device_id
		WHERE d.school = ? ORDER BY st.device_id`, school.Code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e record.Envelope
		var body string
		if err := rows.Scan(&body, &e.Sig); err != nil {
			return nil, err
		}
		e.Body = []byte(body)
		b.Status = append(b.Status, e)
	}
	return record.Seal(b, nil)
}
