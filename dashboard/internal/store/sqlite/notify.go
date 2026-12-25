// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// NotifyOnceRetention is how long once-keys are kept: longer than a week,
// so a weekly summary is never sent twice.
const NotifyOnceRetention = 14 * 24 * time.Hour

// SavePushSubscription implements store.NotifyStore.
func (s *DB) SavePushSubscription(ctx context.Context, p store.PushSubscription, maxPerUser int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM push_subscriptions WHERE user_id = ? AND endpoint <> ?`,
		p.UserID, p.Endpoint).Scan(&n); err != nil {
		return err
	}
	if n >= maxPerUser {
		return store.ErrLimit
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO push_subscriptions(user_id, endpoint, p256dh, auth, lang, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET user_id = excluded.user_id, p256dh = excluded.p256dh,
			auth = excluded.auth, lang = excluded.lang`,
		p.UserID, p.Endpoint, p.P256dh, p.Auth, p.Lang, unix(p.CreatedAt)); err != nil {
		return err
	}
	return tx.Commit()
}

// DeletePushSubscription implements store.NotifyStore.
func (s *DB) DeletePushSubscription(ctx context.Context, userID int64, endpoint string) error {
	return affected(s.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE user_id = ? AND endpoint = ?`, userID, endpoint))
}

// DropPushSubscription implements store.NotifyStore.
func (s *DB) DropPushSubscription(ctx context.Context, endpoint string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM push_subscriptions WHERE endpoint = ?`, endpoint)
	return err
}

// TouchPushSubscription implements store.NotifyStore.
func (s *DB) TouchPushSubscription(ctx context.Context, id int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE push_subscriptions SET last_used_at = ? WHERE id = ?`, unix(now), id)
	return err
}

// PushSubscriptions implements store.NotifyStore.
func (s *DB) PushSubscriptions(ctx context.Context, userID int64) ([]store.PushSubscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, endpoint, p256dh, auth, lang, created_at, COALESCE(last_used_at, 0)
		FROM push_subscriptions WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.PushSubscription
	for rows.Next() {
		var p store.PushSubscription
		var created, used int64
		if err := rows.Scan(&p.ID, &p.UserID, &p.Endpoint, &p.P256dh, &p.Auth, &p.Lang, &created, &used); err != nil {
			return nil, err
		}
		p.CreatedAt = fromUnix(created)
		if used != 0 {
			p.LastUsedAt = fromUnix(used)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// NotifyPrefs implements store.NotifyStore.
func (s *DB) NotifyPrefs(ctx context.Context, userID int64) (store.NotifyPrefs, error) {
	p := store.NotifyPrefs{UserID: userID, QuietStart: -1, QuietEnd: -1}
	var off string
	err := s.db.QueryRowContext(ctx, `SELECT off, quiet_start, quiet_end FROM notify_prefs WHERE user_id = ?`, userID).
		Scan(&off, &p.QuietStart, &p.QuietEnd)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if off != "" {
		p.Off = strings.Split(off, ",")
	}
	return p, nil
}

// SaveNotifyPrefs implements store.NotifyStore.
func (s *DB) SaveNotifyPrefs(ctx context.Context, p store.NotifyPrefs) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO notify_prefs(user_id, off, quiet_start, quiet_end) VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET off = excluded.off, quiet_start = excluded.quiet_start, quiet_end = excluded.quiet_end`,
		p.UserID, strings.Join(p.Off, ","), p.QuietStart, p.QuietEnd)
	return err
}

// GroupMemberIDs implements store.NotifyStore.
func (s *DB) GroupMemberIDs(ctx context.Context, groupID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT user_id FROM group_members WHERE group_id = ? ORDER BY user_id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ClaimNotifyOnce implements store.NotifyStore.
func (s *DB) ClaimNotifyOnce(ctx context.Context, deviceID, key string, now time.Time) (bool, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO notify_once(device_id, key, at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`,
		deviceID, key, unix(now))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// PurgeNotify implements store.NotifyStore.
func (s *DB) PurgeNotify(ctx context.Context, now time.Time) (int64, error) {
	var total int64
	for _, q := range []struct {
		sql string
		arg int64
	}{
		{`DELETE FROM notify_once WHERE at < ?`, unix(now.Add(-NotifyOnceRetention))},
	} {
		res, err := s.db.ExecContext(ctx, q.sql, q.arg)
		if err != nil {
			return total, err
		}
		n, _ := res.RowsAffected()
		total += n
	}
	return total, nil
}
