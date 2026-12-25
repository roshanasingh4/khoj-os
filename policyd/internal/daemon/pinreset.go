// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"crypto/rand"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// Forgotten PIN (docs/contracts.md, "Forgotten PIN"). Every path needs
// something a child at the keyboard does not have: the parent's dashboard
// sign-in, the school's admin code, or the paper recovery code from setup.
const (
	// PINResetWait is how long a request to the dashboard waits.
	PINResetWait = 24 * time.Hour
	// PINResetGap is the least time between two requests.
	PINResetGap = 10 * time.Minute
	// RecoveryCodeLen is the recovery code's length, without the dashes.
	RecoveryCodeLen  = 12
	recoveryAlphabet = "ABCDEFGHJKMNPQRSTVWXYZ23456789"
)

// PINResetResponse is /v1/state's pin_reset.
type PINResetResponse struct {
	RequestedAt string `json:"requested_at"`
	State       string `json:"state"`
}

func (d *Daemon) pinResetRoutes(route func(path, method string, h handler)) {
	route("/v1/pin/reset-request", http.MethodPost, d.postPINResetRequest)
	route("/v1/pin/recover", http.MethodPost, d.postPINRecover)
	route("/v1/pin/recovery-code", http.MethodPost, d.postRecoveryCode)
}

// pinResetLocked is the request as /v1/state shows it, nil if none.
func (d *Daemon) pinResetLocked(now time.Time) *PINResetResponse {
	r := d.st.PINReset
	if r == nil {
		return nil
	}
	st := r.State
	if st == state.PINResetWaiting && now.Sub(r.RequestedAt) >= PINResetWait {
		st = state.PINResetExpired
	}
	return &PINResetResponse{RequestedAt: r.RequestedAt.UTC().Format(time.RFC3339), State: st}
}

// pinResetRequestedLocked is the waiting request's time for the command
// poll's state, nil if none waits.
func (d *Daemon) pinResetRequestedLocked(now time.Time) *string {
	if r := d.pinResetLocked(now); r != nil && r.State == state.PINResetWaiting && d.st.Linked {
		return &r.RequestedAt
	}
	return nil
}

// postPINResetRequest asks the linked dashboard for a new PIN. No PIN: the
// parent finishes it, signed in on the dashboard.
func (d *Daemon) postPINResetRequest(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct{}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.st.Onboarded {
		return nil, fail(http.StatusConflict, "not_onboarded")
	}
	if !d.st.Linked {
		return nil, fail(http.StatusConflict, "not_linked")
	}
	now := d.nowLocked()
	if cur := d.pinResetLocked(now); cur != nil {
		if cur.State == state.PINResetWaiting {
			return accepted{cur}, nil
		}
		if wait := PINResetGap - now.Sub(d.st.PINReset.RequestedAt); wait > 0 && !now.Before(d.st.PINReset.RequestedAt) {
			return nil, lockedError(wait)
		}
	}
	d.st.PINReset = &state.PINReset{RequestedAt: now.UTC().Truncate(time.Second), State: state.PINResetWaiting}
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.restate)
	return accepted{d.pinResetLocked(now)}, nil
}

// setPINLocked carries out the dashboard's set_pin: it must answer the
// waiting request, and the hash must be one pin.Verify can check.
func (d *Daemon) setPINLocked(c dashboard.Command) (result, code string) {
	now := d.nowLocked()
	cur := d.pinResetLocked(now)
	if cur == nil || cur.State != state.PINResetWaiting || c.RequestedAt != cur.RequestedAt || !pin.ValidHash(c.PINHash) {
		return dashboard.ResultFailed, "bad_command"
	}
	d.st.PINHash = c.PINHash
	d.st.PINLockout.Succeed()
	d.st.PINReset.State = state.PINResetDone
	d.st.AddEvent(state.EventPINReset, now)
	return dashboard.ResultDone, ""
}

// postPINRecover resets the PIN offline with the school's admin code (a
// school computer) or the recovery code from setup (an unlinked one).
// Wrong codes count as wrong PINs.
func (d *Daemon) postPINRecover(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct {
		AdminCode    string `json:"admin_code"`
		RecoveryCode string `json:"recovery_code"`
		NewPIN       string `json:"new_pin"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if (req.AdminCode == "") == (req.RecoveryCode == "") {
		return nil, fail(http.StatusBadRequest, "bad_request")
	}
	if err := pinError(req.NewPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	onboarded, linked := d.st.Onboarded, d.st.Linked
	isSchool := school.IsSchool(d.ownershipLocked())
	adminHash, recoveryHash := d.st.AdminPINHash, d.st.RecoveryHash
	d.mu.Unlock()
	if !onboarded {
		return nil, fail(http.StatusConflict, "not_onboarded")
	}
	var hash, code string
	switch {
	case req.AdminCode != "":
		if adminHash == "" {
			return nil, fail(http.StatusConflict, "no_admin_code")
		}
		hash, code = adminHash, req.AdminCode
	default:
		// A linked computer resets through the dashboard; a school one with
		// the school's code.
		if linked || isSchool || adminHash != "" || recoveryHash == "" {
			return nil, fail(http.StatusConflict, "no_recovery_code")
		}
		hash, code = recoveryHash, normalizeRecovery(req.RecoveryCode)
	}
	if err := d.checkHashLockout(code, hash); err != nil {
		return nil, err
	}
	newHash, err := pin.Hash(req.NewPIN)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.st.PINHash = newHash
	d.st.PINLockout.Succeed()
	d.st.AddEvent(state.EventPINReset, d.nowLocked())
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	d.cfg.Log.Info("guardian PIN reset with a recovery code")
	signal(d.kick)
	return noContent{}, nil
}

// RecoveryCodeResponse is POST /v1/pin/recovery-code.
type RecoveryCodeResponse struct {
	RecoveryCode string `json:"recovery_code"`
}

// postRecoveryCode makes a new recovery code (the old one stops working).
func (d *Daemon) postRecoveryCode(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req pinRequest
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	if err := d.checkPIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	code, hash, err := newRecoveryCode()
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.st.RecoveryHash = hash
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	return RecoveryCodeResponse{RecoveryCode: code}, nil
}

// newRecoveryCode returns a code to show ("ABCD-EFGH-JKMN") and its hash.
func newRecoveryCode() (code, hash string, err error) {
	b := make([]byte, RecoveryCodeLen)
	out := make([]byte, 0, RecoveryCodeLen)
	for len(out) < RecoveryCodeLen {
		if _, err := rand.Read(b); err != nil {
			return "", "", err
		}
		for _, x := range b {
			// 240 = 8 * 30: no bias.
			if x < 240 && len(out) < RecoveryCodeLen {
				out = append(out, recoveryAlphabet[int(x)%len(recoveryAlphabet)])
			}
		}
	}
	hash, err = pin.Hash(string(out))
	if err != nil {
		return "", "", err
	}
	s := string(out)
	return s[0:4] + "-" + s[4:8] + "-" + s[8:12], hash, nil
}

// normalizeRecovery reads a typed code: case, spaces and dashes do not
// matter. Anything else is kept, so it simply does not match.
func normalizeRecovery(s string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(strings.TrimSpace(s)))
}

// checkHashLockout checks p against hash under the guardian PIN's
// wrong-PIN limit and waits.
func (d *Daemon) checkHashLockout(p, hash string) error {
	if d.broken {
		return fail(http.StatusServiceUnavailable, ReasonStateError)
	}
	d.pinMu.Lock()
	defer d.pinMu.Unlock()
	d.mu.Lock()
	wait := d.st.PINLockout.Wait(d.nowLocked())
	d.mu.Unlock()
	if wait > 0 {
		return lockedError(wait)
	}
	if p == "" {
		return fail(http.StatusUnauthorized, "pin_required")
	}
	ok := pin.Verify(p, hash)
	d.mu.Lock()
	defer d.mu.Unlock()
	if ok {
		if d.st.PINLockout.Failures > 0 {
			d.st.PINLockout.Succeed()
			d.saveLocked()
		}
		return nil
	}
	now := d.nowLocked()
	d.st.PINLockout.Fail(now)
	d.saveLocked()
	e := fail(http.StatusForbidden, "pin_wrong")
	e.extra = map[string]any{"attempts_left": max(0, pin.FreeTries-d.st.PINLockout.Failures)}
	if wait := d.st.PINLockout.Wait(now); wait > 0 {
		e.extra["retry_after"] = int((wait + time.Second - 1) / time.Second)
	}
	return e
}
