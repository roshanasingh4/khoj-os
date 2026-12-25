// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sqlitedrv "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// --- Khoj OS instant commands, remote state and per-app usage (0006_os_commands.sql) ---

const commandSelect = `SELECT id, device_id, created_by, request_id, type, minutes, warning_seconds, issued_at, expires_at,
	COALESCE(delivered_at, 0), COALESCE(acked_at, 0), result, error, pin_hash, requested_at FROM os_commands`

func scanCommand(r scanner) (store.OSCommand, error) {
	var c store.OSCommand
	var issued, expires, delivered, acked int64
	if err := r.Scan(&c.ID, &c.DeviceID, &c.CreatedBy, &c.RequestID, &c.Type, &c.Minutes, &c.WarningSeconds, &issued, &expires,
		&delivered, &acked, &c.Result, &c.Error, &c.PinHash, &c.RequestedAt); err != nil {
		return c, notFound(err)
	}
	c.IssuedAt, c.ExpiresAt = fromUnix(issued), fromUnix(expires)
	if delivered != 0 {
		c.DeliveredAt = fromUnix(delivered)
	}
	if acked != 0 {
		c.AckedAt = fromUnix(acked)
	}
	return c, nil
}

// CreateOSCommand stores a command, once per guardian request id.
func (s *DB) CreateOSCommand(ctx context.Context, c store.OSCommand) (store.OSCommand, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return c, false, err
	}
	defer tx.Rollback()
	if c.RequestID != "" {
		old, err := scanCommand(tx.QueryRowContext(ctx, commandSelect+` WHERE device_id = ? AND created_by = ? AND request_id = ?`,
			c.DeviceID, c.CreatedBy, c.RequestID))
		if err == nil {
			return old, false, nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return c, false, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO os_commands(id, device_id, created_by, request_id, type, minutes, warning_seconds, issued_at, expires_at,
		pin_hash, requested_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, c.ID, c.DeviceID, c.CreatedBy, c.RequestID, c.Type, c.Minutes,
		c.WarningSeconds, unix(c.IssuedAt), unix(c.ExpiresAt), c.PinHash, c.RequestedAt); err != nil {
		if isForeignKey(err) {
			return c, false, store.ErrNotFound
		}
		return c, false, err
	}
	out, err := scanCommand(tx.QueryRowContext(ctx, commandSelect+` WHERE id = ?`, c.ID))
	if err != nil {
		return c, false, err
	}
	return out, true, tx.Commit()
}

// OSCommand returns one of a device's commands.
func (s *DB) OSCommand(ctx context.Context, deviceID, id string) (store.OSCommand, error) {
	return scanCommand(s.db.QueryRowContext(ctx, commandSelect+` WHERE device_id = ? AND id = ?`, deviceID, id))
}

// DeliverOSCommands returns the open commands, oldest first, and marks the
// first delivery of each.
func (s *DB) DeliverOSCommands(ctx context.Context, deviceID string, now time.Time) ([]store.OSCommand, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, commandSelect+` WHERE device_id = ? AND acked_at IS NULL AND expires_at > ?
		ORDER BY issued_at, rowid`, deviceID, unix(now))
	if err != nil {
		return nil, err
	}
	var out []store.OSCommand
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		if !out[i].DeliveredAt.IsZero() {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE os_commands SET delivered_at = ? WHERE id = ? AND delivered_at IS NULL`,
			unix(now), out[i].ID); err != nil {
			return nil, err
		}
		out[i].DeliveredAt = now.UTC().Truncate(time.Second)
	}
	return out, tx.Commit()
}

// AckOSCommand keeps the first acknowledgement of a command.
func (s *DB) AckOSCommand(ctx context.Context, deviceID, id, result, errCode string, now time.Time) (store.OSCommand, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return store.OSCommand{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE os_commands SET acked_at = ?, result = ?, error = ?, pin_hash = ''
		WHERE device_id = ? AND id = ? AND acked_at IS NULL`, unix(now), result, errCode, deviceID, id); err != nil {
		return store.OSCommand{}, err
	}
	c, err := scanCommand(tx.QueryRowContext(ctx, commandSelect+` WHERE device_id = ? AND id = ?`, deviceID, id))
	if err != nil {
		return c, err
	}
	return c, tx.Commit()
}

// SaveRemoteState stores what the computer last said about itself.
func (s *DB) SaveRemoteState(ctx context.Context, deviceID string, st store.RemoteState) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO os_remote_state(device_id, locked, internet_paused, state_at) VALUES (?, ?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET locked = excluded.locked, internet_paused = excluded.internet_paused,
		state_at = excluded.state_at`, deviceID, boolInt(st.Locked), boolInt(st.InternetPaused), unix(st.At))
	if isForeignKey(err) {
		return store.ErrNotFound
	}
	return err
}

// RemoteState returns the computer's last reported state (zero if none).
func (s *DB) RemoteState(ctx context.Context, deviceID string) (store.RemoteState, error) {
	var st store.RemoteState
	var locked, paused, at int64
	err := s.db.QueryRowContext(ctx, `SELECT locked, internet_paused, state_at FROM os_remote_state WHERE device_id = ?`, deviceID).
		Scan(&locked, &paused, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return store.RemoteState{}, nil
	}
	if err != nil {
		return st, err
	}
	st.Locked, st.InternetPaused, st.At = locked != 0, paused != 0, fromUnix(at)
	return st, nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func isForeignKey(err error) bool {
	var se *sqlitedrv.Error
	return errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}

// ReplaceAppUsage replaces the per-app minutes of each date given.
func (s *DB) ReplaceAppUsage(ctx context.Context, deviceID string, days map[string][]store.AppUsage) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for date, apps := range days {
		if _, err := tx.ExecContext(ctx, `DELETE FROM os_app_usage WHERE device_id = ? AND date = ?`, deviceID, date); err != nil {
			return err
		}
		for _, a := range apps {
			if _, err := tx.ExecContext(ctx, `INSERT INTO os_app_usage(device_id, date, app, minutes) VALUES (?, ?, ?, ?)`,
				deviceID, date, a.App, a.Minutes); err != nil {
				if isForeignKey(err) {
					return store.ErrNotFound
				}
				return err
			}
		}
	}
	return tx.Commit()
}

// AppUsage returns per-app minutes in a date range, by date then app.
func (s *DB) AppUsage(ctx context.Context, deviceID, from, to string) ([]store.AppUsage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date, app, minutes FROM os_app_usage
		WHERE device_id = ? AND date >= ? AND date <= ? ORDER BY date, app`, deviceID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.AppUsage
	for rows.Next() {
		var a store.AppUsage
		if err := rows.Scan(&a.Date, &a.App, &a.Minutes); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// purgeCommands deletes old commands and per-app usage; part of PurgeOSDevices.
func (s *DB) purgeCommands(ctx context.Context, now time.Time, retentionDays int) (int64, error) {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM os_commands WHERE issued_at < ?`, unix(now.Add(-store.CommandRetention))); err != nil {
		return 0, err
	}
	// A hash nobody took is of no use once its command has expired.
	if _, err := s.db.ExecContext(ctx, `UPDATE os_commands SET pin_hash = '' WHERE pin_hash <> '' AND expires_at <= ?`, unix(now)); err != nil {
		return 0, err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM os_pin_reset WHERE received_at <= ?`, unix(now.Add(-2*store.PinResetTTL))); err != nil {
		return 0, err
	}
	cut := now.UTC().AddDate(0, 0, -retentionDays).Format(time.DateOnly)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM os_profile_usage WHERE date < ?`, cut); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM os_app_usage WHERE date < ?`, cut)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SavePinReset records a computer's waiting forgotten-PIN request.
func (s *DB) SavePinReset(ctx context.Context, deviceID, requestedAt string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO os_pin_reset(device_id, requested_at, received_at) VALUES (?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET requested_at = excluded.requested_at, received_at = excluded.received_at,
		command_id = '' WHERE os_pin_reset.requested_at <> excluded.requested_at`, deviceID, requestedAt, unix(now))
	if isForeignKey(err) {
		return store.ErrNotFound
	}
	return err
}

// PinReset returns the computer's waiting forgotten-PIN request.
func (s *DB) PinReset(ctx context.Context, deviceID string) (store.PinReset, error) {
	var p store.PinReset
	var at int64
	if err := s.db.QueryRowContext(ctx, `SELECT requested_at, received_at, command_id FROM os_pin_reset WHERE device_id = ?`, deviceID).
		Scan(&p.RequestedAt, &at, &p.CommandID); err != nil {
		return p, notFound(err)
	}
	p.ReceivedAt = fromUnix(at)
	return p, nil
}

// SetPinResetCommand records the set_pin sent for the request.
func (s *DB) SetPinResetCommand(ctx context.Context, deviceID, requestedAt, commandID string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE os_pin_reset SET command_id = ? WHERE device_id = ? AND requested_at = ?`,
		commandID, deviceID, requestedAt)
	return err
}

// ClearPinReset deletes the request if it is still requestedAt.
func (s *DB) ClearPinReset(ctx context.Context, deviceID, requestedAt string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM os_pin_reset WHERE device_id = ? AND requested_at = ?`, deviceID, requestedAt)
	return err
}

// SaveUpdateStatus stores the computer's last update report.
func (s *DB) SaveUpdateStatus(ctx context.Context, deviceID string, st store.UpdateStatus) error {
	var checked int64
	if !st.CheckedAt.IsZero() {
		checked = unix(st.CheckedAt)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO os_update_status(device_id, channel, version, commit_id, state, staged_version,
		updated_at, received_at, checked_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET channel = excluded.channel, version = excluded.version, commit_id = excluded.commit_id,
		state = excluded.state, staged_version = excluded.staged_version, updated_at = excluded.updated_at,
		received_at = excluded.received_at, checked_at = excluded.checked_at`,
		deviceID, st.Channel, st.Version, st.Commit, st.State, st.StagedVersion, unix(st.UpdatedAt), unix(st.ReceivedAt), checked)
	if isForeignKey(err) {
		return store.ErrNotFound
	}
	return err
}

// UpdateStatus returns the computer's last update report (zero if none).
func (s *DB) UpdateStatus(ctx context.Context, deviceID string) (store.UpdateStatus, error) {
	var st store.UpdateStatus
	var updated, received, checked int64
	err := s.db.QueryRowContext(ctx, `SELECT channel, version, commit_id, state, staged_version, updated_at, received_at, checked_at
		FROM os_update_status WHERE device_id = ?`, deviceID).
		Scan(&st.Channel, &st.Version, &st.Commit, &st.State, &st.StagedVersion, &updated, &received, &checked)
	if errors.Is(err, sql.ErrNoRows) {
		return store.UpdateStatus{}, nil
	}
	if err != nil {
		return st, err
	}
	st.UpdatedAt, st.ReceivedAt = fromUnix(updated), fromUnix(received)
	if checked != 0 {
		st.CheckedAt = fromUnix(checked)
	}
	return st, nil
}

// ReplaceProfileUsage stores per-profile minutes for the dates of a report.
func (s *DB) ReplaceProfileUsage(ctx context.Context, deviceID string, dates []string, rows []store.ProfileUsage) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, date := range dates {
		if _, err := tx.ExecContext(ctx, `DELETE FROM os_profile_usage WHERE device_id = ? AND date = ?`, deviceID, date); err != nil {
			return err
		}
	}
	for _, p := range rows {
		rs, rm, rw := readingArgs(p.Reading)
		if _, err := tx.ExecContext(ctx, `INSERT INTO os_profile_usage(device_id, date, profile_id, name, kind, minutes,
			reading_sessions, reading_minutes, reading_words) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			deviceID, p.Date, p.ProfileID, p.Name, p.Kind, p.Minutes, rs, rm, rw); err != nil {
			if isForeignKey(err) {
				return store.ErrNotFound
			}
			return err
		}
	}
	return tx.Commit()
}

// ProfileUsage returns per-profile minutes in a date range, by date then profile.
func (s *DB) ProfileUsage(ctx context.Context, deviceID, from, to string) ([]store.ProfileUsage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date, profile_id, name, kind, minutes, reading_sessions, reading_minutes, reading_words FROM os_profile_usage
		WHERE device_id = ? AND date >= ? AND date <= ? ORDER BY date, profile_id`, deviceID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.ProfileUsage
	for rows.Next() {
		var p store.ProfileUsage
		var rs, rm, rw sql.NullInt64
		if err := rows.Scan(&p.Date, &p.ProfileID, &p.Name, &p.Kind, &p.Minutes, &rs, &rm, &rw); err != nil {
			return nil, err
		}
		p.Reading = readingOf(rs, rm, rw)
		out = append(out, p)
	}
	return out, rows.Err()
}
