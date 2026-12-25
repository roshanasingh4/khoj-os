// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

// Guardian notifications for computer time: "5 minutes left" and "time is
// over" go to the linked dashboard as generic events (POST
// /api/devices/events, docs/contracts.md "Guardian notifications"), at
// once rather than with the next poll, so the guardian hears in time. Only
// the kind and the minute are sent. They are not kept in the state file
// or shown on the guardian screen: a missed one is not worth sending late.

import (
	"context"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// Event kinds for computer time.
const (
	EventTimeWarning = "time_warning"
	EventTimeOver    = "time_over"
	// WarnMinutes is when the warning goes out, as the shell's own warning.
	WarnMinutes = 5
)

// timeNotices remembers what was already sent this boot.
type timeNotices struct {
	warnedAt    time.Time // last time_warning
	wasAllowed  bool      // the computer was allowed at the last tick
	initialised bool
}

// minutesLeft is the time until the computer stops being allowed: the
// daily limit or the end of the allowed hours, whichever comes first
// (-1 when neither is within a day).
func minutesLeft(s policy.Status, now time.Time) int {
	left := s.MinutesLeft
	if !s.NextChange.IsZero() {
		if m := int(s.NextChange.Sub(now) / time.Minute); m >= 0 && m < 24*60 && (left < 0 || m < left) {
			left = m
		}
	}
	return left
}

// timeEventsLocked returns the events to send for this tick; d.mu held.
func (d *Daemon) timeEventsLocked(now time.Time, s policy.Status) []dashboard.Event {
	n := &d.notices
	was := n.wasAllowed
	first := !n.initialised
	n.wasAllowed, n.initialised = s.Allowed, true
	if !d.st.Linked || !d.st.Onboarded || d.broken {
		return nil
	}
	at := now.UTC().Truncate(time.Minute).Format(time.RFC3339)
	switch {
	case s.Allowed:
		left := minutesLeft(s, now)
		if left >= 0 && left < WarnMinutes && now.Sub(n.warnedAt) > 2*WarnMinutes*time.Minute {
			n.warnedAt = now
			return []dashboard.Event{{Kind: EventTimeWarning, At: at}}
		}
	case was && !first && (s.Reason == policy.ReasonDailyLimit || s.Reason == policy.ReasonRunHours):
		return []dashboard.Event{{Kind: EventTimeOver, At: at}}
	}
	return nil
}

// sendTimeEvents posts events to the linked dashboard, once, best effort.
func (d *Daemon) sendTimeEvents(ctx context.Context, events []dashboard.Event) {
	d.mu.Lock()
	base, token, linked := d.st.DashboardURL, d.token, d.st.Linked
	d.mu.Unlock()
	if !linked || token == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := d.cfg.Dashboard.ReportEvents(ctx, base, token, events); err != nil {
		d.cfg.Log.Debug("time notice not sent", "err", err)
	}
}
