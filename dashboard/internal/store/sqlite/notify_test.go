// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

func openTest(t *testing.T) *DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestPushSubscriptions(t *testing.T) {
	db, ctx := openTest(t), context.Background()
	now := time.Unix(1_800_000_000, 0)
	a, _ := db.CreateUser(ctx, "a@example.com", "x", store.RoleViewer, now)
	b, _ := db.CreateUser(ctx, "b@example.com", "x", store.RoleViewer, now)
	sub := func(user int64, ep, lang string) store.PushSubscription {
		return store.PushSubscription{UserID: user, Endpoint: ep, P256dh: []byte{4, 1}, Auth: []byte{2}, Lang: lang, CreatedAt: now}
	}
	if err := db.SavePushSubscription(ctx, sub(a, "https://push.example/1", "en"), 2); err != nil {
		t.Fatal(err)
	}
	if err := db.SavePushSubscription(ctx, sub(a, "https://push.example/2", "hi"), 2); err != nil {
		t.Fatal(err)
	}
	// The same endpoint again is an update, not a third browser.
	if err := db.SavePushSubscription(ctx, sub(a, "https://push.example/2", "en"), 2); err != nil {
		t.Fatal(err)
	}
	if err := db.SavePushSubscription(ctx, sub(a, "https://push.example/3", "en"), 2); !errors.Is(err, store.ErrLimit) {
		t.Fatalf("third browser: %v", err)
	}
	// The same browser signed in as another guardian moves to them.
	if err := db.SavePushSubscription(ctx, sub(b, "https://push.example/1", "hi"), 2); err != nil {
		t.Fatal(err)
	}
	as, _ := db.PushSubscriptions(ctx, a)
	bs, _ := db.PushSubscriptions(ctx, b)
	if len(as) != 1 || as[0].Endpoint != "https://push.example/2" || as[0].Lang != "en" {
		t.Fatalf("a: %+v", as)
	}
	if len(bs) != 1 || bs[0].Lang != "hi" || bs[0].UserID != b {
		t.Fatalf("b: %+v", bs)
	}
	if err := db.TouchPushSubscription(ctx, bs[0].ID, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	bs, _ = db.PushSubscriptions(ctx, b)
	if !bs[0].LastUsedAt.Equal(now.Add(time.Minute)) {
		t.Fatalf("last used %v", bs[0].LastUsedAt)
	}
	if err := db.DeletePushSubscription(ctx, a, "https://push.example/1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleting another guardian's subscription: %v", err)
	}
	if err := db.DeletePushSubscription(ctx, b, "https://push.example/1"); err != nil {
		t.Fatal(err)
	}
	if err := db.DropPushSubscription(ctx, "https://push.example/2"); err != nil {
		t.Fatal(err)
	}
	if as, _ = db.PushSubscriptions(ctx, a); len(as) != 0 {
		t.Fatalf("after drop: %+v", as)
	}
}

func TestNotifyPrefs(t *testing.T) {
	db, ctx := openTest(t), context.Background()
	u, _ := db.CreateUser(ctx, "a@example.com", "x", store.RoleViewer, time.Now())
	p, err := db.NotifyPrefs(ctx, u)
	if err != nil || len(p.Off) != 0 || p.QuietStart != -1 || p.QuietEnd != -1 {
		t.Fatalf("defaults: %+v %v", p, err)
	}
	want := store.NotifyPrefs{UserID: u, Off: []string{"weekly", "update"}, QuietStart: 22 * 60, QuietEnd: 7 * 60}
	if err := db.SaveNotifyPrefs(ctx, want); err != nil {
		t.Fatal(err)
	}
	p, _ = db.NotifyPrefs(ctx, u)
	if !slices.Equal(p.Off, want.Off) || p.QuietStart != want.QuietStart || p.QuietEnd != want.QuietEnd {
		t.Fatalf("got %+v", p)
	}
	if err := db.SaveNotifyPrefs(ctx, store.NotifyPrefs{UserID: u, QuietStart: 2000, QuietEnd: 0}); err == nil {
		t.Fatal("quiet start out of range accepted")
	}
}

func TestNotifyOnce(t *testing.T) {
	db, ctx := openTest(t), context.Background()
	now := time.Unix(1_800_000_000, 0)
	u, _ := db.CreateUser(ctx, "a@example.com", "x", store.RoleViewer, now)
	g, _ := db.CreateGroup(ctx, "Home", now)
	_ = db.AddMember(ctx, g, u)
	if ids, _ := db.GroupMemberIDs(ctx, g); !slices.Equal(ids, []int64{u}) {
		t.Fatalf("members %v", ids)
	}
	dev := "11111111-1111-4111-8111-111111111111"
	if _, err := db.db.ExecContext(ctx, `INSERT INTO devices(id, group_id, token_hash, nickname, device_name, platform, khoj_version, created_at)
		VALUES (?, ?, x'01', 'PC', 'pc', 'khoj-os', '', 0)`, dev, g); err != nil {
		t.Fatal(err)
	}
	fresh, _ := db.ClaimNotifyOnce(ctx, dev, "clock_changed@x", now)
	again, _ := db.ClaimNotifyOnce(ctx, dev, "clock_changed@x", now)
	if !fresh || again {
		t.Fatalf("once: %v %v", fresh, again)
	}
	n, err := db.PurgeNotify(ctx, now.Add(NotifyOnceRetention+time.Second))
	if err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	// Erasing a computer erases its notification data.
	_, _ = db.ClaimNotifyOnce(ctx, dev, "k", now)
	if err := db.DeleteDevice(ctx, dev); err != nil {
		t.Fatal(err)
	}
	var left int
	_ = db.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notify_once`).Scan(&left)
	if left != 0 {
		t.Fatalf("%d rows left after the computer was deleted", left)
	}
}
