// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"context"
	"time"
)

// Guardian notifications (Web Push): one subscription per guardian per
// browser, each guardian's choices, and the one-time tokens that let a
// notification's buttons answer a child's request. Nothing here holds a
// website, a page title or anything the child typed.

// PushSubscription is one browser's push subscription for one guardian.
type PushSubscription struct {
	ID         int64
	UserID     int64
	Endpoint   string // the push service URL the browser gave
	P256dh     []byte // the browser's public key
	Auth       []byte // the browser's auth secret
	Lang       string // "en" or "hi", for the notification text
	CreatedAt  time.Time
	LastUsedAt time.Time // last successful push; zero if never
}

// NotifyPrefs are a guardian's notification choices. Off lists the
// notification kinds turned off (everything is on by default). Quiet hours
// run from QuietStart to QuietEnd, in minutes after local midnight; both
// -1 means none.
type NotifyPrefs struct {
	UserID     int64
	Off        []string
	QuietStart int
	QuietEnd   int
}

// NotifyStore is the storage for guardian notifications.
type NotifyStore interface {
	// SavePushSubscription stores s, keyed by its endpoint: the same
	// browser subscribing again (also for another guardian) replaces the
	// old row. ErrLimit if the guardian already has maxPerUser others.
	SavePushSubscription(ctx context.Context, s PushSubscription, maxPerUser int) error
	// DeletePushSubscription removes the guardian's subscription with this
	// endpoint. ErrNotFound if there is none.
	DeletePushSubscription(ctx context.Context, userID int64, endpoint string) error
	// DropPushSubscription removes a subscription the push service says is
	// gone, whoever it belongs to.
	DropPushSubscription(ctx context.Context, endpoint string) error
	// TouchPushSubscription records a successful push.
	TouchPushSubscription(ctx context.Context, id int64, now time.Time) error
	// PushSubscriptions returns the guardian's subscriptions.
	PushSubscriptions(ctx context.Context, userID int64) ([]PushSubscription, error)

	// NotifyPrefs returns the guardian's choices (defaults if never saved).
	NotifyPrefs(ctx context.Context, userID int64) (NotifyPrefs, error)
	SaveNotifyPrefs(ctx context.Context, p NotifyPrefs) error

	// GroupMemberIDs returns the accounts in a group (the guardians of its
	// computers).
	GroupMemberIDs(ctx context.Context, groupID int64) ([]int64, error)

	// ClaimNotifyOnce records key for the device and reports whether it is
	// new, so an event sent twice, or a weekly summary, is pushed once.
	ClaimNotifyOnce(ctx context.Context, deviceID, key string, now time.Time) (bool, error)
	// PurgeNotify deletes old once-keys.
	PurgeNotify(ctx context.Context, now time.Time) (int64, error)
}
