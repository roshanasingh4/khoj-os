// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sqlite implements store.Store on SQLite, using the pure-Go
// modernc.org/sqlite driver so the server builds without cgo.
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sqlitedrv "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// DB is a SQLite-backed store.Store.
type DB struct {
	db *sql.DB
	// live is each Khoj OS computer's last poll (device id to time.Time),
	// in memory only; see TouchOSDevice.
	live sync.Map
}

var _ store.Store = (*DB)(nil)

// Open opens (creating if needed) the database at path and applies any
// pending migrations.
func Open(ctx context.Context, path string) (*DB, error) {
	if strings.ContainsAny(path, "?#") {
		return nil, fmt.Errorf("database path %q must not contain '?' or '#'", path)
	}
	// secure_delete: deleted rows (an erased child's data) are overwritten
	// in the file, not left in free pages.
	dsn := path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(10000)&_pragma=synchronous(NORMAL)&_pragma=secure_delete(1)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if path != ":memory:" {
		// The database holds account hashes and children's learning data;
		// keep it readable by the server's user only.
		_ = os.Chmod(path, 0o600)
	}
	s := &DB{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *DB) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL) STRICT`); err != nil {
		return err
	}
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	// Several pieces of work add migrations in parallel, so a lower number
	// can land after a higher one has run: apply every migration not yet
	// recorded, not only those above the highest, and refuse two files
	// with the same number.
	applied := map[int]bool{}
	rows, err := s.db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return err
	}
	current := 0
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			rows.Close()
			return err
		}
		applied[v] = true
		current = max(current, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	known := 0
	seen := map[int]string{}
	for _, e := range entries {
		num, _, ok := strings.Cut(e.Name(), "_")
		v, err := strconv.Atoi(num)
		if !ok || err != nil {
			return fmt.Errorf("bad migration name %q", e.Name())
		}
		if prev, dup := seen[v]; dup {
			return fmt.Errorf("migrations %s and %s have the same number", prev, e.Name())
		}
		seen[v] = e.Name()
		known = max(known, v)
		if applied[v] {
			continue
		}
		body, err := migrationFS.ReadFile("migrations/" + e.Name())
		if err != nil {
			return err
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, v, time.Now().Unix()); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if current > known {
		return fmt.Errorf("database schema version %d is newer than this server (%d); upgrade khoj-server", current, known)
	}
	return nil
}

// Close closes the database.
func (s *DB) Close() error { return s.db.Close() }

// Ping checks the database is reachable.
func (s *DB) Ping(ctx context.Context) error {
	var one int
	return s.db.QueryRowContext(ctx, `SELECT 1`).Scan(&one)
}

// Backup writes a consistent, compacted copy of the database to path.
func (s *DB) Backup(ctx context.Context, path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	_, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path)
	return err
}

func unix(t time.Time) int64 { return t.Unix() }

func fromUnix(v int64) time.Time { return time.Unix(v, 0).UTC() }

func isUnique(err error) bool {
	var se *sqlitedrv.Error
	if errors.As(err, &se) {
		return se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE || se.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
	}
	return false
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrNotFound
	}
	return err
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// --- settings ---

// Settings returns the current settings, with defaults for unset keys.
func (s *DB) Settings(ctx context.Context) (store.Settings, error) {
	out := store.DefaultSettings
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "server_name":
			out.ServerName = v
		case "retention_days":
			if n, err := strconv.Atoi(v); err == nil {
				out.RetentionDays = n
			}
		case "report_interval_hours":
			if n, err := strconv.Atoi(v); err == nil {
				out.ReportIntervalHours = n
			}
		}
	}
	return out, rows.Err()
}

// --- users ---

const userCols = `id, email, password_hash, role, created_at`

type scanner interface{ Scan(...any) error }

func scanUser(r scanner) (store.User, error) {
	var u store.User
	var role string
	var created int64
	if err := r.Scan(&u.ID, &u.Email, &u.PasswordHash, &role, &created); err != nil {
		return u, notFound(err)
	}
	u.Role = store.Role(role)
	u.CreatedAt = fromUnix(created)
	return u, nil
}

// CountAdmins returns the number of admin accounts.
func (s *DB) CountAdmins(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n)
	return n, err
}

// CreateUser creates an account.
func (s *DB) CreateUser(ctx context.Context, email, hash string, role store.Role, now time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO users(email, password_hash, role, created_at) VALUES (?, ?, ?, ?)`,
		email, hash, string(role), unix(now))
	if err != nil {
		if isUnique(err) {
			return 0, store.ErrDuplicate
		}
		return 0, err
	}
	return res.LastInsertId()
}

// UserByID looks up an account.
func (s *DB) UserByID(ctx context.Context, id int64) (store.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

// UserByEmail looks up an account, ignoring case.
func (s *DB) UserByEmail(ctx context.Context, email string) (store.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM users WHERE email = ?`, email))
}

func (s *DB) queryUsers(ctx context.Context, q string, args ...any) ([]store.User, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// SetPassword replaces an account's password hash.
func (s *DB) SetPassword(ctx context.Context, id int64, hash string) error {
	return affected(s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, hash, id))
}

// --- sessions ---

// CreateSession stores a new session.
func (s *DB) CreateSession(ctx context.Context, h []byte, userID int64, csrf string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions(token_hash, user_id, csrf_token, created_at, last_seen_at)
		VALUES (?, ?, ?, ?, ?)`, h, userID, csrf, unix(now), unix(now))
	return err
}

// SessionByHash returns a session and its account.
func (s *DB) SessionByHash(ctx context.Context, h []byte) (store.Session, store.User, error) {
	var se store.Session
	var created, seen int64
	row := s.db.QueryRowContext(ctx, `SELECT s.user_id, s.csrf_token, s.created_at, s.last_seen_at,
		u.id, u.email, u.password_hash, u.role, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.token_hash = ?`, h)
	var u store.User
	var role string
	var ucreated int64
	if err := row.Scan(&se.UserID, &se.CSRF, &created, &seen, &u.ID, &u.Email, &u.PasswordHash, &role, &ucreated); err != nil {
		return se, u, notFound(err)
	}
	se.CreatedAt, se.LastSeenAt = fromUnix(created), fromUnix(seen)
	u.Role, u.CreatedAt = store.Role(role), fromUnix(ucreated)
	return se, u, nil
}

// TouchSession records activity on a session.
func (s *DB) TouchSession(ctx context.Context, h []byte, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, unix(now), h)
	return err
}

// DeleteSession ends a session.
func (s *DB) DeleteSession(ctx context.Context, h []byte) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, h)
	return err
}

// --- groups ---

// CreateGroup creates a group.
func (s *DB) CreateGroup(ctx context.Context, name string, now time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO groups(name, created_at) VALUES (?, ?)`, name, unix(now))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const groupSelect = `SELECT g.id, g.name, g.created_at,
	(SELECT COUNT(*) FROM devices d WHERE d.group_id = g.id),
	(SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id)
	FROM groups g`

func scanGroup(r scanner) (store.Group, error) {
	var g store.Group
	var created int64
	if err := r.Scan(&g.ID, &g.Name, &created, &g.DeviceCount, &g.MemberCount); err != nil {
		return g, notFound(err)
	}
	g.CreatedAt = fromUnix(created)
	return g, nil
}

// Group returns one group.
func (s *DB) Group(ctx context.Context, id int64) (store.Group, error) {
	return scanGroup(s.db.QueryRowContext(ctx, groupSelect+` WHERE g.id = ?`, id))
}

// ListGroups lists all groups (userID 0) or one account's groups.
func (s *DB) ListGroups(ctx context.Context, userID int64) ([]store.Group, error) {
	q, args := groupSelect, []any{}
	if userID != 0 {
		q += ` WHERE g.id IN (SELECT group_id FROM group_members WHERE user_id = ?)`
		args = append(args, userID)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY g.name COLLATE NOCASE, g.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.Group
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// IsMember reports whether userID belongs to groupID.
func (s *DB) IsMember(ctx context.Context, groupID, userID int64) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// AddMember adds an account to a group. Adding twice is not an error.
func (s *DB) AddMember(ctx context.Context, groupID, userID int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO group_members(group_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, groupID, userID)
	return err
}

const deviceSelect = `SELECT id, group_id, nickname, device_name, platform, khoj_version, created_at, COALESCE(last_report_at, 0) FROM devices`

func scanDevice(r scanner) (store.Device, error) {
	var d store.Device
	var created, last int64
	if err := r.Scan(&d.ID, &d.GroupID, &d.Nickname, &d.DeviceName, &d.Platform, &d.KhojVersion, &created, &last); err != nil {
		return d, notFound(err)
	}
	d.CreatedAt = fromUnix(created)
	if last != 0 {
		d.LastReportAt = fromUnix(last)
	}
	return d, nil
}

// DeviceByTokenHash looks a device up by its token hash.
func (s *DB) DeviceByTokenHash(ctx context.Context, h []byte) (store.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, deviceSelect+` WHERE token_hash = ?`, h))
}

// Device looks a device up by id.
func (s *DB) Device(ctx context.Context, id string) (store.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, deviceSelect+` WHERE id = ?`, id))
}

// DeleteDevice removes a device and, by cascade, all its data.
func (s *DB) DeleteDevice(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, `DELETE FROM devices WHERE id = ?`, id))
}

// PurgeAudit deletes audit entries older than before.
func (s *DB) PurgeAudit(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM audit_log WHERE at < ?`, unix(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// AddAudit appends an audit log entry.
func (s *DB) AddAudit(ctx context.Context, e store.AuditEntry) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO audit_log(at, actor, action, detail) VALUES (?, ?, ?, ?)`,
		unix(e.At), e.Actor, e.Action, e.Detail)
	return err
}
