// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// --- Khoj OS device claims, policies and usage (0004_os_devices.sql) ---

const claimSelect = `SELECT id, os_device_id, device_name, created_at, expires_at, state,
	COALESCE(group_id, 0), nickname, decided_by, device_id FROM device_claims`

func scanClaim(r scanner) (store.DeviceClaim, error) {
	var c store.DeviceClaim
	var created, expires int64
	if err := r.Scan(&c.ID, &c.OSDeviceID, &c.DeviceName, &created, &expires, &c.State,
		&c.GroupID, &c.Nickname, &c.DecidedBy, &c.DeviceID); err != nil {
		return c, notFound(err)
	}
	c.CreatedAt, c.ExpiresAt = fromUnix(created), fromUnix(expires)
	return c, nil
}

// CreateDeviceClaim stores a waiting claim.
func (s *DB) CreateDeviceClaim(ctx context.Context, claimHash, linkHash []byte, osID, name string, now, exp time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO device_claims(claim_hash, link_hash, os_device_id, device_name, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)`, claimHash, linkHash, osID, name, unix(now), unix(exp))
	return err
}

// DeviceClaimByLink looks a claim up by the hash of its link code.
func (s *DB) DeviceClaimByLink(ctx context.Context, h []byte) (store.DeviceClaim, error) {
	return scanClaim(s.db.QueryRowContext(ctx, claimSelect+` WHERE link_hash = ?`, h))
}

// DeviceClaimByClaim looks a claim up by the hash of its claim token.
func (s *DB) DeviceClaimByClaim(ctx context.Context, h []byte) (store.DeviceClaim, error) {
	return scanClaim(s.db.QueryRowContext(ctx, claimSelect+` WHERE claim_hash = ?`, h))
}

// ApproveDeviceClaim approves a waiting, unexpired claim.
func (s *DB) ApproveDeviceClaim(ctx context.Context, h []byte, groupID int64, nickname, by string, now, collectBy time.Time) error {
	return affected(s.db.ExecContext(ctx, `UPDATE device_claims SET state = 'approved', group_id = ?, nickname = ?,
		decided_by = ?, decided_at = ?, expires_at = ? WHERE link_hash = ? AND state = 'waiting' AND expires_at > ?`,
		groupID, nickname, by, unix(now), unix(collectBy), h, unix(now)))
}

// DenyDeviceClaim denies a waiting, unexpired claim.
func (s *DB) DenyDeviceClaim(ctx context.Context, h []byte, by string, now time.Time) error {
	return affected(s.db.ExecContext(ctx, `UPDATE device_claims SET state = 'denied', decided_by = ?, decided_at = ?
		WHERE link_hash = ? AND state = 'waiting' AND expires_at > ?`, by, unix(now), h, unix(now)))
}

// CollectDeviceClaim hands out the device token of an approved claim, once.
func (s *DB) CollectDeviceClaim(ctx context.Context, claimHash, tokenHash []byte, newID string, defaultPolicy []byte, now time.Time) (store.OSDevice, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return store.OSDevice{}, err
	}
	defer tx.Rollback()
	var claimID, groupID, decidedAt int64
	var osID, name, nickname, by string
	err = tx.QueryRowContext(ctx, `UPDATE device_claims SET state = 'used'
		WHERE claim_hash = ? AND state = 'approved' AND expires_at > ? AND group_id IS NOT NULL
		RETURNING id, group_id, os_device_id, device_name, nickname, decided_by, COALESCE(decided_at, 0)`, claimHash, unix(now)).
		Scan(&claimID, &groupID, &osID, &name, &nickname, &by, &decidedAt)
	if err != nil {
		return store.OSDevice{}, notFound(err)
	}
	// A link never takes over an existing entry (security review D1): the
	// id in a claim is whatever the caller says, so a second link with a
	// known id is a new computer, and the old entry keeps its token. A
	// computer linked again to the same group (after a reset, say) starts
	// from the rules its old entry had; usage is not copied.
	pol := string(defaultPolicy)
	var old string
	err = tx.QueryRowContext(ctx, `SELECT o.policy FROM devices d JOIN os_devices o ON o.device_id = d.id
		WHERE d.group_id = ? AND d.platform = ? AND o.os_device_id = ? ORDER BY d.created_at DESC LIMIT 1`,
		groupID, store.PlatformKhojOS, osID).Scan(&old)
	switch {
	case err == nil:
		pol = old
	case !errors.Is(err, sql.ErrNoRows):
		return store.OSDevice{}, err
	}
	id := newID
	if _, err := tx.ExecContext(ctx, `INSERT INTO devices(id, group_id, token_hash, nickname, device_name, platform, khoj_version, created_at)
		VALUES (?, ?, ?, ?, ?, ?, '', ?)`, id, groupID, tokenHash, nickname, name, store.PlatformKhojOS, unix(now)); err != nil {
		return store.OSDevice{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO os_devices(device_id, os_device_id, policy, revision, updated_by, updated_at)
		VALUES (?, ?, ?, 1, '', ?)`, id, osID, pol, unix(now)); err != nil {
		return store.OSDevice{}, err
	}
	// The approval is the guardian's consent (compliance/CONSENT.md).
	if _, err := tx.ExecContext(ctx, `UPDATE os_devices SET consent_by = ?, consent_at = ?, consent_notice = ? WHERE device_id = ?`,
		by, decidedAt, store.ConsentNotice, id); err != nil {
		return store.OSDevice{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE device_claims SET device_id = ? WHERE id = ?`, id, claimID); err != nil {
		return store.OSDevice{}, err
	}
	d, err := s.scanOSDevice(tx.QueryRowContext(ctx, osDeviceSelect+` WHERE d.id = ?`, id))
	if err != nil {
		return d, err
	}
	return d, tx.Commit()
}

const osDeviceSelect = `SELECT d.id, d.group_id, d.nickname, d.device_name, d.platform, d.khoj_version, d.created_at,
	COALESCE(d.last_report_at, 0), g.name, o.os_device_id, o.policy, o.revision, o.updated_by, o.updated_at,
	COALESCE(o.last_seen_at, 0), o.consent_by, COALESCE(o.consent_at, 0), o.consent_notice
	FROM devices d JOIN os_devices o ON o.device_id = d.id JOIN groups g ON g.id = d.group_id`

func (s *DB) scanOSDevice(r scanner) (store.OSDevice, error) {
	var d store.OSDevice
	var created, report, updated, seen, consentAt int64
	var pol string
	if err := r.Scan(&d.ID, &d.GroupID, &d.Nickname, &d.DeviceName, &d.Platform, &d.KhojVersion, &created, &report,
		&d.GroupName, &d.OSDeviceID, &pol, &d.Revision, &d.UpdatedBy, &updated, &seen,
		&d.ConsentBy, &consentAt, &d.ConsentNotice); err != nil {
		return d, notFound(err)
	}
	if consentAt != 0 {
		d.ConsentAt = fromUnix(consentAt)
	}
	d.Policy = []byte(pol)
	d.CreatedAt, d.UpdatedAt = fromUnix(created), fromUnix(updated)
	if report != 0 {
		d.LastReportAt = fromUnix(report)
	}
	if seen != 0 {
		d.LastSeenAt = fromUnix(seen)
	}
	if v, ok := s.live.Load(d.ID); ok {
		d.LiveAt = v.(time.Time)
	}
	return d, nil
}

// OSDevice returns one Khoj OS computer.
func (s *DB) OSDevice(ctx context.Context, id string) (store.OSDevice, error) {
	return s.scanOSDevice(s.db.QueryRowContext(ctx, osDeviceSelect+` WHERE d.id = ?`, id))
}

// ListOSDevices lists Khoj OS computers, all (userID 0) or one account's.
func (s *DB) ListOSDevices(ctx context.Context, userID int64) ([]store.OSDevice, error) {
	q, args := osDeviceSelect, []any{}
	if userID != 0 {
		q += ` WHERE d.group_id IN (SELECT group_id FROM group_members WHERE user_id = ?)`
		args = append(args, userID)
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY g.name COLLATE NOCASE, d.nickname COLLATE NOCASE, d.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.OSDevice
	for rows.Next() {
		d, err := s.scanOSDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// SaveDevicePolicy stores a new policy revision.
func (s *DB) SaveDevicePolicy(ctx context.Context, id string, policy []byte, ifRevision int64, by string, now time.Time) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var rev int64
	if err := tx.QueryRowContext(ctx, `SELECT revision FROM os_devices WHERE device_id = ?`, id).Scan(&rev); err != nil {
		return 0, notFound(err)
	}
	if ifRevision != 0 && ifRevision != rev {
		return rev, store.ErrConflict
	}
	rev++
	if _, err := tx.ExecContext(ctx, `UPDATE os_devices SET policy = ?, revision = ?, updated_by = ?, updated_at = ? WHERE device_id = ?`,
		string(policy), rev, by, unix(now), id); err != nil {
		return 0, err
	}
	return rev, tx.Commit()
}

// TouchOSDevice records that the computer fetched its policy or polled.
// The database keeps one value, the hour (rounded down), so it holds no
// record of when the child was at the computer (compliance/DATA-MAP.md C1);
// the exact time stays in memory for "online now".
func (s *DB) TouchOSDevice(ctx context.Context, id string, now time.Time) error {
	if err := affected(s.db.ExecContext(ctx, `UPDATE os_devices SET last_seen_at = ? WHERE device_id = ?`,
		unix(now.UTC().Truncate(time.Hour)), id)); err != nil {
		return err
	}
	s.live.Store(id, now)
	return nil
}

// ReplaceUsage stores reported days, replacing earlier reports for the same dates.
func (s *DB) ReplaceUsage(ctx context.Context, id string, days []store.UsageDay, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := affected(tx.ExecContext(ctx, `UPDATE devices SET last_report_at = ? WHERE id = ?`, unix(now), id)); err != nil {
		return err
	}
	for _, d := range days {
		var pm, ps sql.NullInt64
		if p := d.Practice; p != nil {
			pm = sql.NullInt64{Int64: int64(p.Minutes), Valid: true}
			ps = sql.NullInt64{Int64: int64(p.SkillsMastered), Valid: true}
		}
		rs, rm, rw := readingArgs(d.Reading)
		if _, err := tx.ExecContext(ctx, `INSERT INTO os_usage(device_id, date, minutes, safety_alerts, clock_changes, practice_minutes, practice_skills,
			reading_sessions, reading_minutes, reading_words)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(device_id, date) DO UPDATE SET minutes = excluded.minutes, safety_alerts = excluded.safety_alerts,
			clock_changes = excluded.clock_changes,
			practice_minutes = coalesce(excluded.practice_minutes, practice_minutes),
			practice_skills = coalesce(excluded.practice_skills, practice_skills),
			reading_sessions = coalesce(excluded.reading_sessions, reading_sessions),
			reading_minutes = coalesce(excluded.reading_minutes, reading_minutes),
			reading_words = coalesce(excluded.reading_words, reading_words)`,
			id, d.Date, d.Minutes, d.SafetyAlerts, d.ClockChanges, pm, ps, rs, rm, rw); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Usage returns reported days in a date range, oldest first.
func (s *DB) Usage(ctx context.Context, id, from, to string) ([]store.UsageDay, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT date, minutes, safety_alerts, clock_changes, practice_minutes, practice_skills,
		reading_sessions, reading_minutes, reading_words FROM os_usage
		WHERE device_id = ? AND date >= ? AND date <= ? ORDER BY date`, id, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.UsageDay
	for rows.Next() {
		var d store.UsageDay
		var pm, ps, rs, rm, rw sql.NullInt64
		if err := rows.Scan(&d.Date, &d.Minutes, &d.SafetyAlerts, &d.ClockChanges, &pm, &ps, &rs, &rm, &rw); err != nil {
			return nil, err
		}
		d.Reading = readingOf(rs, rm, rw)
		if pm.Valid && ps.Valid {
			d.Practice = &store.Practice{Minutes: int(pm.Int64), SkillsMastered: int(ps.Int64)}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// EraseOSDevice deletes a Khoj OS computer and everything about it, then
// checkpoints the WAL so the deleted rows (overwritten in the database file
// by secure_delete) do not linger in it either.
func (s *DB) EraseOSDevice(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var nickname, name, group, osID string
	err = tx.QueryRowContext(ctx, `SELECT d.nickname, d.device_name, g.name, o.os_device_id
		FROM devices d JOIN os_devices o ON o.device_id = d.id JOIN groups g ON g.id = d.group_id
		WHERE d.id = ? AND d.platform = ?`, id, store.PlatformKhojOS).Scan(&nickname, &name, &group, &osID)
	if err != nil {
		return notFound(err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM device_claims WHERE device_id = ? OR os_device_id = ?`, id, osID); err != nil {
		return err
	}
	// Audit entries name a computer as "nickname (group)", or by the name
	// the computer gave itself (a denied link).
	erased := store.ErasedName + " (" + group + ")"
	for _, old := range []string{nickname + " (" + group + ")", name + " (" + group + ")"} {
		if _, err := tx.ExecContext(ctx, `UPDATE audit_log SET detail = ? WHERE detail = ?`, erased, old); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE audit_log SET detail = ? WHERE action = 'device.deny' AND detail IN (?, ?)`,
		store.ErasedName, name, nickname); err != nil {
		return err
	}
	if err := affected(tx.ExecContext(ctx, `DELETE FROM devices WHERE id = ?`, id)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.live.Delete(id)
	_, _ = s.db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return nil
}

// PurgeOSDevices deletes old usage and finished claims.
func (s *DB) PurgeOSDevices(ctx context.Context, now time.Time, retentionDays int) (int64, int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM device_claims WHERE expires_at < ? OR (state IN ('used', 'denied') AND decided_at < ?)`,
		unix(now.Add(-store.DeviceClaimRetention)), unix(now.Add(-store.DeviceClaimRetention)))
	if err != nil {
		return 0, 0, err
	}
	claims, _ := res.RowsAffected()
	res, err = s.db.ExecContext(ctx, `DELETE FROM os_usage WHERE date < ?`, now.UTC().AddDate(0, 0, -retentionDays).Format(time.DateOnly))
	if err != nil {
		return claims, 0, err
	}
	usage, _ := res.RowsAffected()
	apps, err := s.purgeCommands(ctx, now, retentionDays)
	return claims, usage + apps, err
}

// readingArgs are a Reading's three columns, NULL for nil.
func readingArgs(r *store.Reading) (sessions, minutes, words sql.NullInt64) {
	if r == nil {
		return
	}
	return sql.NullInt64{Int64: int64(r.Sessions), Valid: true}, sql.NullInt64{Int64: int64(r.Minutes), Valid: true},
		sql.NullInt64{Int64: int64(r.Words), Valid: true}
}

// readingOf is the Reading in three columns, nil if any is NULL.
func readingOf(sessions, minutes, words sql.NullInt64) *store.Reading {
	if !sessions.Valid || !minutes.Valid || !words.Valid {
		return nil
	}
	return &store.Reading{Sessions: int(sessions.Int64), Minutes: int(minutes.Int64), Words: int(words.Int64)}
}
