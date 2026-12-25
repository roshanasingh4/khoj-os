// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Instant commands from the dashboard ("Instant commands" in
// docs/contracts.md): a long-poll held open while linked, each command
// carried out at most once and acknowledged with its result.

// ReasonLocked is the blocked_reason while a guardian has locked the
// computer from the dashboard.
const ReasonLocked = "locked"

// Command channel timing.
const (
	CommandWait       = 25 * time.Second
	CommandRetryFirst = 5 * time.Second
	CommandRetryMax   = time.Minute
	unlinkedRecheck   = 5 * time.Second
)

// remoteControl is the command channel's state that is not saved.
type remoteControl struct {
	// noAppUsage: the dashboard refused a usage report with per-app
	// minutes (it predates them); send totals only until restart.
	noAppUsage bool
	// noClockChanges: the same for the daily count of clock changes.
	noClockChanges bool
	// retry overrides the first retry delay; for tests.
	retry time.Duration
}

// remoteStateLocked is the state sent with polls and acks; d.mu must be held.
func (d *Daemon) remoteStateLocked() dashboard.RemoteState {
	now := d.nowLocked()
	s := d.statusLocked(now)
	rs := dashboard.RemoteState{
		Locked:         d.st.Locked,
		InternetPaused: d.st.InternetPaused,
		NowAllowed:     s.Allowed,
		BlockedReason:  strPtr(s.Reason),
	}
	if d.st.Onboarded && s.MinutesLeft >= 0 {
		m := s.MinutesLeft
		rs.TimeLeftMinutes = &m
	}
	if !d.st.LockAt.IsZero() {
		at := d.st.LockAt.UTC().Format(time.RFC3339)
		rs.LockAt = &at
	}
	return rs
}

// lockLocked locks the computer after warning, or at once if warning is
// 0 or a lock is already due sooner. While a lock waits, the child's
// screen shows a countdown and asks them to save their work.
func (d *Daemon) lockLocked(warning time.Duration) {
	if d.st.Locked {
		return
	}
	if warning <= 0 {
		d.st.Locked = true
		d.st.LockAt = time.Time{}
		return
	}
	at := d.nowLocked().Add(warning)
	if d.st.LockAt.IsZero() || at.Before(d.st.LockAt) {
		d.st.LockAt = at
	}
	d.armLockLocked()
}

// unlockLocked ends a lock, or cancels one that is waiting.
func (d *Daemon) unlockLocked() {
	d.st.Locked = false
	d.st.LockAt = time.Time{}
}

// lockDueLocked turns a waiting lock into a lock once its time comes. It
// reports whether the state changed.
func (d *Daemon) lockDueLocked(now time.Time) bool {
	if d.st.LockAt.IsZero() || now.Before(d.st.LockAt) {
		return false
	}
	if d.st.Onboarded {
		d.st.Locked = true
	}
	d.st.LockAt = time.Time{}
	return true
}

// armLockLocked wakes the loop when a waiting lock is due, as the tick
// may be up to Config.Tick away.
func (d *Daemon) armLockLocked() {
	if d.lockTimer != nil {
		d.lockTimer.Stop()
		d.lockTimer = nil
	}
	if d.st.LockAt.IsZero() {
		return
	}
	wait := max(0, d.st.LockAt.Sub(d.nowLocked())) + 100*time.Millisecond
	d.lockTimer = time.AfterFunc(wait, func() { signal(d.kick) })
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// commandLoop keeps a command poll open while the computer is linked.
func (d *Daemon) commandLoop(ctx context.Context) {
	first := CommandRetryFirst
	if d.rc.retry > 0 {
		first = d.rc.retry
	}
	backoff := first
	for ctx.Err() == nil {
		d.mu.Lock()
		linked, base, token := d.st.Linked, d.st.DashboardURL, d.token
		st := d.remoteStateLocked()
		d.mu.Unlock()
		if !linked || token == "" {
			// Linking signals restate, so the first poll starts at once.
			t := time.NewTimer(min(unlinkedRecheck, first))
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-d.restate:
			case <-t.C:
			}
			t.Stop()
			continue
		}
		pollCtx, cancel := context.WithCancel(ctx)
		stopWatch := make(chan struct{})
		restated := make(chan struct{})
		go func() {
			select {
			case <-d.restate:
				close(restated)
				cancel()
			case <-stopWatch:
			}
		}()
		cmds, err := d.cfg.Dashboard.PollCommands(pollCtx, base, token, CommandWait, st)
		close(stopWatch)
		cancel()
		if ctx.Err() != nil {
			return
		}
		select {
		case <-restated:
			// The computer's state changed: poll again with it now.
			continue
		default:
		}
		if errors.Is(err, dashboard.ErrUnauthorized) {
			d.forgetLink(token, "dashboard revoked the device token")
			continue
		}
		if err != nil {
			// A dashboard without commands (404) is asked again slowly.
			d.cfg.Log.Debug("command poll", "err", err)
			if !sleepCtx(ctx, backoff) {
				return
			}
			backoff = min(backoff*2, CommandRetryMax)
			continue
		}
		backoff = first
		for _, c := range cmds {
			d.handleCommand(ctx, base, token, c)
		}
	}
}

// handleCommand carries out c once and acknowledges it. A command seen
// before is acknowledged again with the result it had.
func (d *Daemon) handleCommand(ctx context.Context, base, token string, c dashboard.Command) {
	d.mu.Lock()
	var done *state.DoneCommand
	for i := range d.st.DoneCommands {
		if d.st.DoneCommands[i].ID == c.ID {
			done = &d.st.DoneCommands[i]
			break
		}
	}
	var result, code string
	if done != nil {
		result, code = done.Result, done.Error
	} else {
		result, code = d.executeLocked(c)
		d.rememberCommandLocked(c.ID, result, code)
		d.saveLocked()
		d.cfg.Log.Info("dashboard command", "type", c.Type, "result", result, "error", code)
	}
	st := d.remoteStateLocked()
	d.mu.Unlock()
	if done == nil {
		signal(d.kick)
	}
	actx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// A lost ack is not retried here: the dashboard sends the command
	// again and it is acknowledged from DoneCommands.
	if err := d.cfg.Dashboard.AckCommand(actx, base, token, c.ID, result, code, st); err != nil {
		d.cfg.Log.Warn("command ack", "err", err)
	}
}

// executeLocked carries out one command; d.mu must be held.
func (d *Daemon) executeLocked(c dashboard.Command) (result, code string) {
	if c.TTLSeconds <= 0 {
		return dashboard.ResultExpired, ""
	}
	if !d.st.Onboarded || d.broken {
		return dashboard.ResultFailed, "not_onboarded"
	}
	switch c.Type {
	case dashboard.CmdLock:
		w := time.Duration(c.WarningSeconds) * time.Second
		if c.WarningSeconds < 0 || w > dashboard.MaxLockWarning {
			return dashboard.ResultFailed, "bad_command"
		}
		d.lockLocked(w)
	case dashboard.CmdUnlock:
		d.unlockLocked()
	case dashboard.CmdPauseInternet:
		d.st.InternetPaused = true
	case dashboard.CmdResumeInternet:
		d.st.InternetPaused = false
	case dashboard.CmdAddTime:
		if c.Minutes < MinExtendMinutes || c.Minutes > MaxExtendMinutes {
			return dashboard.ResultFailed, "bad_command"
		}
		if !d.addExtraLocked(c.Minutes) {
			return dashboard.ResultFailed, "extend_limit"
		}
	default:
		return dashboard.ResultFailed, "unsupported"
	}
	return dashboard.ResultDone, ""
}

// rememberCommandLocked records a carried-out command, dropping old ones.
func (d *Daemon) rememberCommandLocked(id, result, code string) {
	now := d.nowLocked()
	keep := d.st.DoneCommands[:0]
	for _, c := range d.st.DoneCommands {
		if now.Sub(c.At) < state.DoneCommandKeep && !now.Before(c.At.Add(-state.DoneCommandKeep)) {
			keep = append(keep, c)
		}
	}
	keep = append(keep, state.DoneCommand{ID: id, Result: result, Error: code, At: now})
	if len(keep) > state.MaxDoneCommands {
		keep = keep[len(keep)-state.MaxDoneCommands:]
	}
	d.st.DoneCommands = keep
}

// addExtraLocked gives minutes more today, within MaxExtraMinutesPerDay.
// It reports false if that would go over; d.mu must be held.
func (d *Daemon) addExtraLocked(minutes int) bool {
	now := d.nowLocked()
	today := policy.DateKey(now, d.loc.Load())
	if d.st.ExtraDate != today {
		d.st.ExtraDate, d.st.ExtraMinutes = today, 0
	}
	if d.st.ExtraMinutes+minutes > MaxExtraMinutesPerDay {
		return false
	}
	from := now
	if d.st.ExtraUntil.After(now) {
		from = d.st.ExtraUntil
	}
	d.st.ExtraUntil = from.Add(time.Duration(minutes) * time.Minute)
	d.st.ExtraMinutes += minutes
	return true
}

// postUnlock ends a dashboard lock with the guardian PIN on the computer.
func (d *Daemon) postUnlock(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.st.Locked || !d.st.LockAt.IsZero() {
		d.unlockLocked()
		if err := d.saveLocked(); err != nil {
			return nil, err
		}
		d.cfg.Log.Info("unlocked with the guardian PIN")
		signal(d.kick)
		signal(d.restate)
	}
	return d.stateLocked(), nil
}

// sendUsage reports days, with per-app minutes unless the dashboard has
// refused them; a dashboard from before per-app minutes answers 400, and
// the report is sent again without them.
func (d *Daemon) sendUsage(ctx context.Context, base, token string, days []dashboard.UsageDay) error {
	d.mu.Lock()
	noApps, noClock := d.rc.noAppUsage, d.rc.noClockChanges
	d.mu.Unlock()
	hasApps, hasClock := false, false
	for i := range days {
		if noApps {
			days[i].Apps = nil
		}
		if noClock {
			days[i].ClockChanges = 0
		}
		hasApps = hasApps || len(days[i].Apps) > 0
		hasClock = hasClock || days[i].ClockChanges > 0
	}
	err := d.cfg.Dashboard.ReportUsage(ctx, base, token, days)
	var he *dashboard.HTTPError
	if (hasApps || hasClock) && errors.As(err, &he) && he.Status == http.StatusBadRequest {
		d.cfg.Log.Info("dashboard does not take per-app minutes or clock changes; sending totals only")
		d.mu.Lock()
		d.rc.noAppUsage = d.rc.noAppUsage || hasApps
		d.rc.noClockChanges = d.rc.noClockChanges || hasClock
		d.mu.Unlock()
		for i := range days {
			days[i].Apps = nil
			days[i].ClockChanges = 0
		}
		err = d.cfg.Dashboard.ReportUsage(ctx, base, token, days)
	}
	return err
}
