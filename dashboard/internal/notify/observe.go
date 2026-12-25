// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package notify

import (
	"context"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// observedStore tells guardians when a computer is linked or unlinked,
// whichever code path does it, without touching those paths: it wraps the
// store and every other method passes through unchanged.
type observedStore struct {
	store.Store
	svc *Service
}

// Observe returns st with linking and unlinking reported to svc.
func Observe(st store.Store, svc *Service) store.Store {
	return &observedStore{Store: st, svc: svc}
}

// CollectDeviceClaim is the moment a computer is linked.
func (o *observedStore) CollectDeviceClaim(ctx context.Context, claimHash, tokenHash []byte, newID string, defaultPolicy []byte, now time.Time) (store.OSDevice, error) {
	d, err := o.Store.CollectDeviceClaim(ctx, claimHash, tokenHash, newID, defaultPolicy, now)
	if err == nil {
		o.svc.Notify(Event{Kind: KindLinked, DeviceID: d.ID, Name: d.Nickname, GroupID: d.GroupID})
	}
	return d, err
}

// DeleteDevice is unlinking (from the dashboard, or erasure asked by the
// computer). The name and family are read first: they are gone after.
func (o *observedStore) DeleteDevice(ctx context.Context, id string) error {
	d, lookErr := o.Store.OSDevice(ctx, id)
	err := o.Store.DeleteDevice(ctx, id)
	if err == nil && lookErr == nil {
		o.svc.Notify(Event{Kind: KindUnlinked, DeviceID: d.ID, Name: d.Nickname, GroupID: d.GroupID})
	}
	return err
}

// EraseOSDevice is "Delete this child's data", from the dashboard or the
// computer: the computer is unlinked too.
func (o *observedStore) EraseOSDevice(ctx context.Context, id string) error {
	d, lookErr := o.Store.OSDevice(ctx, id)
	err := o.Store.EraseOSDevice(ctx, id)
	if err == nil && lookErr == nil {
		o.svc.Notify(Event{Kind: KindUnlinked, DeviceID: d.ID, Name: d.Nickname, GroupID: d.GroupID})
	}
	return err
}
