// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/clock"
	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// readLocked reads the clocks and returns the trusted time estimate, which
// everything in the daemon uses instead of the wall clock: run hours, the
// daily limit's date, extra time and the PIN lockout. d.mu must be held.
func (d *Daemon) readLocked() (time.Time, clock.Reading) {
	r := d.cfg.Clock.Read()
	now, setBack, jumped := d.st.Clock.Observe(r, d.cfg.Clock.RTC)
	switch {
	case setBack:
		d.clockChangedLocked(now)
	case jumped && d.settingClock:
		// The guardian is setting the clock (POST /v1/clock).
	case jumped && d.cfg.Timedate != nil:
		// timesyncd steps the clock when it synchronises. clockLoop asks
		// timedated at once: synchronised explains the jump, otherwise it
		// is reported.
		if d.jumpAt.IsZero() {
			d.jumpAt = now
		}
		signal(d.checkClock)
	case jumped:
		d.clockChangedLocked(now)
	}
	return now, r
}

// nowLocked is the trusted time estimate; d.mu must be held.
func (d *Daemon) nowLocked() time.Time {
	now, _ := d.readLocked()
	return now
}

// now is the trusted time estimate.
func (d *Daemon) now() time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.nowLocked()
}

// clockChangedLocked records that the clock was changed, for the guardian
// screen and the dashboard.
func (d *Daemon) clockChangedLocked(now time.Time) {
	if d.st.AddEvent(state.EventClockChanged, now) {
		d.cfg.Log.Warn("the clock was changed; using khoj-policyd's own time",
			"estimate", now.Format(time.RFC3339), "source", d.st.Clock.Source)
		d.saveLocked()
	}
}

// trustTime moves the estimate to t from a trusted source. A zero t means
// the wall clock (NTP has synchronised it).
func (d *Daemon) trustTime(source string, t time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, r := d.readLocked()
	if t.IsZero() {
		t = r.Wall
	}
	if source == clock.SourceNTP {
		d.jumpAt = time.Time{}
	}
	before := d.st.Clock.Source
	moved, changed := d.st.Clock.Trust(r, t, source)
	// The guardian may set the clock back; only other sources can show
	// that it had been set forward.
	if changed && source != clock.SourceGuardian {
		d.clockChangedLocked(t)
	}
	if moved && before != source {
		d.cfg.Log.Info("clock confirmed", "source", source)
		d.saveLocked()
		signal(d.kick)
	}
}

// clockLoop checks NTP every ClockCheck, and the hub's time every HubCheck
// while NTP has not synchronised the clock.
func (d *Daemon) clockLoop(ctx context.Context) {
	t := time.NewTicker(d.cfg.ClockCheck)
	defer t.Stop()
	for {
		d.CheckClock(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-d.checkClock:
		}
	}
}

// CheckClock asks timedated whether NTP has synchronised the clock, and the
// hub for its time (at most every HubCheck) when it has not. A wall clock
// jump seen since the last check is reported unless NTP explains it.
func (d *Daemon) CheckClock(ctx context.Context) {
	synced := false
	if d.cfg.Timedate != nil {
		ok, err := d.cfg.Timedate.NTPSynced(ctx)
		if err == nil && ok {
			synced = true
			d.trustTime(clock.SourceNTP, time.Time{})
		}
	}
	d.mu.Lock()
	if !d.jumpAt.IsZero() && !d.settingClock {
		d.clockChangedLocked(d.jumpAt)
		d.jumpAt = time.Time{}
	}
	d.mu.Unlock()
	if synced || d.cfg.Hub == nil {
		return
	}
	boot := d.cfg.Clock.Read().Boot
	if d.hubAsked && boot-d.lastHub < d.cfg.HubCheck {
		return
	}
	d.hubAsked, d.lastHub = true, boot
	if ht, err := d.cfg.Hub.Fetch(ctx); err == nil {
		d.trustTime(clock.SourceHub, ht)
	} else if ctx.Err() == nil {
		d.cfg.Log.Debug("hub time", "err", err)
	}
}

// ClockResponse is the clock part of GET /v1/state.
type ClockResponse struct {
	Now     string `json:"now"`
	Trusted bool   `json:"trusted"`
	Source  string `json:"source"`
}

// EventResponse is one of GET /v1/state's events.
type EventResponse struct {
	Kind string `json:"kind"`
	At   string `json:"at"`
}

func (d *Daemon) eventsLocked() []EventResponse {
	out := []EventResponse{}
	for _, e := range d.st.Events {
		out = append(out, EventResponse{Kind: e.Kind, At: e.At.In(d.loc.Load()).Format(time.RFC3339)})
	}
	return out
}

// reportEvents sends events the dashboard does not have yet. A dashboard
// without the events endpoint (404) is not sent them again.
func (d *Daemon) reportEvents(ctx context.Context, base, token string) error {
	d.mu.Lock()
	var events []dashboard.Event
	for _, e := range d.st.Events {
		if !e.Sent {
			events = append(events, dashboard.Event{Kind: e.Kind, At: e.At.UTC().Format(time.RFC3339)})
		}
	}
	d.mu.Unlock()
	if len(events) == 0 {
		return nil
	}
	err := d.cfg.Dashboard.ReportEvents(ctx, base, token, events)
	if errors.Is(err, dashboard.ErrUnauthorized) {
		d.forgetLink(token, "dashboard revoked the device token")
		return err
	}
	if err != nil && !errors.Is(err, dashboard.ErrNotFound) {
		return err
	}
	d.mu.Lock()
	if d.token == token {
		sent := map[string]bool{}
		for _, e := range events {
			sent[e.Kind+e.At] = true
		}
		for i, e := range d.st.Events {
			if sent[e.Kind+e.At.UTC().Format(time.RFC3339)] {
				d.st.Events[i].Sent = true
			}
		}
		d.saveLocked()
	}
	d.mu.Unlock()
	return nil
}
