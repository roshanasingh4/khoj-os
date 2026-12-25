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
// or what happened (docs/contracts.md, "Guardian notifications"). A day
// marked time_over is pushed as "time is over", once per computer and
// date, and only for a date near today (a late report of an old day says
// nothing about today).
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
	if o.svc.Enabled() {
		o.timeOver(ctx, deviceID, days)
	}
	return nil
}

// timeOver pushes "time is over" for the newest day marked time_over
// that is within a day of today in the service's time zone.
func (o *observedStore) timeOver(ctx context.Context, deviceID string, days []store.UsageDay) {
	today := o.svc.Now().In(o.svc.Location)
	near := map[string]bool{}
	for _, n := range []int{-1, 0, 1} {
		near[today.AddDate(0, 0, n).Format(time.DateOnly)] = true
	}
	date := ""
	for _, d := range days {
		if d.TimeOver && near[d.Date] && d.Date > date {
			date = d.Date
		}
	}
	if date == "" {
		return
	}
	fresh, err := o.Store.ClaimNotifyOnce(ctx, deviceID, KindTimeOver+"@"+date, o.svc.Now())
	if err != nil {
		o.svc.Log.Error("notify: time over", "err", err)
		return
	}
	if fresh {
		o.svc.Notify(Event{Kind: KindTimeOver, DeviceID: deviceID})
	}
}
