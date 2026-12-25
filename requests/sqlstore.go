// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLStore is a Store on a database/sql database with SQLite syntax (the
// dashboards use modernc.org/sqlite). It needs no driver of its own: the
// host passes its open *sql.DB, and Migrate creates the tables.
type SQLStore struct{ db *sql.DB }

var _ Store = (*SQLStore)(nil)

// NewSQLStore returns a store on db. Call Migrate once at start.
func NewSQLStore(db *sql.DB) *SQLStore { return &SQLStore{db: db} }

const schema = `
CREATE TABLE IF NOT EXISTS khoj_requests (
  key        TEXT PRIMARY KEY,
  device_id  TEXT NOT NULL,
  id         TEXT NOT NULL,
  kind       TEXT NOT NULL,
  state      TEXT NOT NULL,
  created_ms INTEGER NOT NULL,
  version    INTEGER NOT NULL,
  body       TEXT NOT NULL,
  UNIQUE (device_id, id)
);
CREATE INDEX IF NOT EXISTS khoj_requests_device ON khoj_requests (device_id, created_ms);
CREATE INDEX IF NOT EXISTS khoj_requests_state ON khoj_requests (state, created_ms);
CREATE TABLE IF NOT EXISTS khoj_request_rules (
  scope TEXT PRIMARY KEY,
  body  TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS khoj_request_names (
  actor_id TEXT PRIMARY KEY,
  name     TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS khoj_request_audit (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  at_ms       INTEGER NOT NULL,
  device_id   TEXT NOT NULL,
  request_key TEXT NOT NULL DEFAULT '',
  kind        TEXT NOT NULL DEFAULT '',
  action      TEXT NOT NULL,
  actor       TEXT NOT NULL DEFAULT '',
  detail      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS khoj_request_audit_device ON khoj_request_audit (device_id, id);
`

// Migrate creates the tables if they are missing.
func (s *SQLStore) Migrate(ctx context.Context) error {
	for _, stmt := range strings.Split(schema, ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("requests schema: %w", err)
		}
	}
	return nil
}

func ms(t time.Time) int64 { return t.UnixMilli() }

func isUnique(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}

// stored is the JSON body: the Request plus the fields kept out of its
// JSON form.
type stored struct {
	Request
	DeciderID string `json:"decider_id,omitempty"`
}

func encode(r Request) (string, error) {
	b, err := json.Marshal(stored{Request: r, DeciderID: r.DeciderID})
	return string(b), err
}

func decodeBody(body string) (Request, error) {
	var st stored
	if err := json.Unmarshal([]byte(body), &st); err != nil {
		return Request{}, err
	}
	st.Request.DeciderID = st.DeciderID
	return st.Request, nil
}

func (s *SQLStore) Insert(ctx context.Context, r Request) error {
	body, err := encode(r)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO khoj_requests (key, device_id, id, kind, state, created_ms, version, body)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, r.Key, r.DeviceID, r.ID, string(r.Kind), string(r.State), ms(r.CreatedAt), r.Version, body)
	if isUnique(err) {
		return ErrDuplicate
	}
	return err
}

func (s *SQLStore) one(ctx context.Context, q string, args ...any) (Request, error) {
	var body string
	err := s.db.QueryRowContext(ctx, q, args...).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, ErrNoRow
	}
	if err != nil {
		return Request{}, err
	}
	return decodeBody(body)
}

func (s *SQLStore) ByKey(ctx context.Context, key string) (Request, error) {
	return s.one(ctx, `SELECT body FROM khoj_requests WHERE key = ?`, key)
}

func (s *SQLStore) ByDeviceID(ctx context.Context, deviceID, id string) (Request, error) {
	return s.one(ctx, `SELECT body FROM khoj_requests WHERE device_id = ? AND id = ?`, deviceID, id)
}

func (s *SQLStore) Update(ctx context.Context, r Request) error {
	body, err := encode(r)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE khoj_requests SET state = ?, version = ?, body = ? WHERE key = ? AND version = ?`,
		string(r.State), r.Version, body, r.Key, r.Version-1)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if _, err := s.ByKey(ctx, r.Key); err != nil {
			return err
		}
		return ErrConflict
	}
	return nil
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?, ", n), ", ") }

func (s *SQLStore) List(ctx context.Context, f Filter) ([]Request, error) {
	var where []string
	var args []any
	if f.DeviceIDs != nil {
		if len(f.DeviceIDs) == 0 {
			return nil, nil
		}
		where = append(where, "device_id IN ("+placeholders(len(f.DeviceIDs))+")")
		for _, d := range f.DeviceIDs {
			args = append(args, d)
		}
	}
	if f.States != nil {
		if len(f.States) == 0 {
			return nil, nil
		}
		where = append(where, "state IN ("+placeholders(len(f.States))+")")
		for _, st := range f.States {
			args = append(args, string(st))
		}
	}
	if f.Kind != "" {
		where = append(where, "kind = ?")
		args = append(args, string(f.Kind))
	}
	if !f.Since.IsZero() {
		where = append(where, "created_ms >= ?")
		args = append(args, ms(f.Since))
	}
	q := "SELECT body FROM khoj_requests"
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 200
	}
	q += fmt.Sprintf(" ORDER BY created_ms DESC, key LIMIT %d", limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Request
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		r, err := decodeBody(body)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) Created(ctx context.Context, deviceID string, kind Kind, since time.Time) (int, time.Time, error) {
	var n int
	var oldest sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), MIN(created_ms) FROM khoj_requests WHERE device_id = ? AND kind = ? AND created_ms >= ?`,
		deviceID, string(kind), ms(since)).Scan(&n, &oldest)
	if err != nil {
		return 0, time.Time{}, err
	}
	var t time.Time
	if oldest.Valid {
		t = time.UnixMilli(oldest.Int64).UTC()
	}
	return n, t, nil
}

func (s *SQLStore) Rules(ctx context.Context, scope string) ([]Rule, error) {
	var body string
	err := s.db.QueryRowContext(ctx, `SELECT body FROM khoj_request_rules WHERE scope = ?`, scope).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rules []Rule
	return rules, json.Unmarshal([]byte(body), &rules)
}

func (s *SQLStore) SetRules(ctx context.Context, scope string, rules []Rule) error {
	if rules == nil {
		rules = []Rule{}
	}
	b, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO khoj_request_rules (scope, body) VALUES (?, ?)
		ON CONFLICT (scope) DO UPDATE SET body = excluded.body`, scope, string(b))
	return err
}

func (s *SQLStore) ApproverName(ctx context.Context, actorID string) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT name FROM khoj_request_names WHERE actor_id = ?`, actorID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

func (s *SQLStore) SetApproverName(ctx context.Context, actorID, name string) error {
	if name == "" {
		_, err := s.db.ExecContext(ctx, `DELETE FROM khoj_request_names WHERE actor_id = ?`, actorID)
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO khoj_request_names (actor_id, name) VALUES (?, ?)
		ON CONFLICT (actor_id) DO UPDATE SET name = excluded.name`, actorID, name)
	return err
}

func (s *SQLStore) AddAudit(ctx context.Context, e AuditEntry) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO khoj_request_audit (at_ms, device_id, request_key, kind, action, actor, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, ms(e.At), e.DeviceID, e.RequestKey, string(e.Kind), e.Action, e.Actor, e.Detail)
	return err
}

func (s *SQLStore) Audit(ctx context.Context, deviceIDs []string, limit int) ([]AuditEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	q := `SELECT id, at_ms, device_id, request_key, kind, action, actor, detail FROM khoj_request_audit`
	var args []any
	if deviceIDs != nil {
		if len(deviceIDs) == 0 {
			return nil, nil
		}
		q += " WHERE device_id IN (" + placeholders(len(deviceIDs)) + ")"
		for _, d := range deviceIDs {
			args = append(args, d)
		}
	}
	q += fmt.Sprintf(" ORDER BY id DESC LIMIT %d", limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		var at int64
		var kind string
		if err := rows.Scan(&e.ID, &at, &e.DeviceID, &e.RequestKey, &kind, &e.Action, &e.Actor, &e.Detail); err != nil {
			return nil, err
		}
		e.At, e.Kind = time.UnixMilli(at).UTC(), Kind(kind)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *SQLStore) Purge(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM khoj_requests WHERE state != ? AND created_ms < ?`, string(Pending), ms(before))
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM khoj_request_audit WHERE at_ms < ?`, ms(before)); err != nil {
		return n, err
	}
	return n, nil
}
