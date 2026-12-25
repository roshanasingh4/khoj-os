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

// ReplaceUsage is the computer's usage report. A day whose help count
// (safety_alerts) or clock-change count went up since the last report is
// pushed as a safety alert or a clock change: counts only, never a time
// or what happened. The first report with time_over for a date (today or
// yesterday in India) is pushed as "time is over", once per computer per
// date (docs/contracts.md, "Guardian notifications").
func (o *observedStore) ReplaceUsage(ctx context.Context, deviceID string, days []store.UsageDay, now time.Time) error {
	before := map[string]store.UsageDay{}
	if len(days) > 0 {
		from, to := days[0].Date, days[0].Date
		for _, d := range days {
			from, to = min(from, d.Date), max(to, d.Date)
		}
		if old, err := o.Store.Usage(ctx, deviceID, from, to); err == nil {
			for _, d := range old {
				before[d.Date] = d
			}
		}
	}
	err := o.Store.ReplaceUsage(ctx, deviceID, days, now)
	if err != nil {
		return err
	}
	safety, clock := false, false
	for _, d := range days {
		b := before[d.Date]
		safety = safety || d.SafetyAlerts > b.SafetyAlerts
		clock = clock || d.ClockChanges > b.ClockChanges
	}
	if safety {
		o.svc.Notify(Event{Kind: KindSafety, DeviceID: deviceID})
	}
	if clock {
		o.svc.Notify(Event{Kind: KindClock, DeviceID: deviceID})
	}
	loc := o.svc.Location
	if loc == nil {
		loc = time.UTC
	}
	today := now.In(loc).Format(time.DateOnly)
	yesterday := now.In(loc).AddDate(0, 0, -1).Format(time.DateOnly)
	for _, d := range days {
		if !d.TimeOver || (d.Date != today && d.Date != yesterday) {
			continue
		}
		if fresh, err := o.Store.ClaimNotifyOnce(ctx, deviceID, "time_over:"+d.Date, now); err == nil && fresh {
			o.svc.Notify(Event{Kind: KindTimeOver, DeviceID: deviceID})
		}
	}
	return nil
}
