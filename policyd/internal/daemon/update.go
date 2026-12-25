// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/pin"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// UpdateStatusPath is khoj-update's status file (docs/contracts.md, "OS
// updates"); main sets it under -root.
var UpdateStatusPath = "/run/khoj-update/status.json"

// maxUpdateStatus caps how much of the status file is read.
const maxUpdateStatus = 64 << 10

// UpdateResponse is GET and PUT /v1/update.
type UpdateResponse struct {
	Channel   string          `json:"channel"`
	Paused    bool            `json:"paused"`
	NightOnly bool            `json:"night_only"`
	Status    json.RawMessage `json:"status"`
}

func (d *Daemon) updateRoutes(route func(path, method string, h handler)) {
	route("/v1/update", http.MethodGet+" "+http.MethodPut, func(w http.ResponseWriter, r *http.Request, admin bool) (any, error) {
		if r.Method == http.MethodPut {
			return d.putUpdate(w, r, admin)
		}
		return d.getUpdate(w, r, admin)
	})
}

// allowsMethod: got is one of the space-separated methods in want (HEAD
// counts as GET).
func allowsMethod(want, got string) bool {
	if got == http.MethodHead {
		got = http.MethodGet
	}
	return slices.Contains(strings.Fields(want), got)
}

// updateStatus is khoj-update's status.json, or JSON null when it is
// missing, too big or not a JSON object.
func updateStatus() json.RawMessage {
	f, err := os.Open(UpdateStatusPath)
	if err != nil {
		return json.RawMessage("null")
	}
	defer f.Close()
	b := make([]byte, maxUpdateStatus+1)
	n, _ := f.Read(b)
	b = b[:n]
	var obj map[string]json.RawMessage
	if n > maxUpdateStatus || json.Unmarshal(b, &obj) != nil || obj == nil {
		return json.RawMessage("null")
	}
	return json.RawMessage(b)
}

func (d *Daemon) updateResponseLocked() UpdateResponse {
	p := d.st.Policy
	ch, ok := policy.NormalizeChannel(p.UpdateChannel)
	if !ok {
		ch = policy.UpdateStable
	}
	return UpdateResponse{Channel: ch, Paused: p.UpdatesPaused, NightOnly: p.UpdateNightOnly}
}

func (d *Daemon) getUpdate(_ http.ResponseWriter, _ *http.Request, _ bool) (any, error) {
	d.mu.Lock()
	out := d.updateResponseLocked()
	d.mu.Unlock()
	out.Status = updateStatus()
	return out, nil
}

// putUpdate changes the update settings in the local policy: the guardian
// PIN at home, the school admin PIN in school mode (the guardian PIN only
// while no admin PIN is stored). A linked computer takes them from the
// dashboard (409 linked).
func (d *Daemon) putUpdate(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	var req struct {
		GuardianPIN string  `json:"guardian_pin"`
		Channel     *string `json:"channel"`
		Paused      *bool   `json:"paused"`
		NightOnly   *bool   `json:"night_only"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.More() {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, fail(http.StatusRequestEntityTooLarge, "too_large")
		}
		return nil, fail(http.StatusBadRequest, "invalid_update")
	}
	channel := ""
	if req.Channel != nil {
		ch, ok := policy.NormalizeChannel(*req.Channel)
		if !ok || *req.Channel == "" {
			return nil, fail(http.StatusBadRequest, "invalid_update")
		}
		channel = ch
	}
	if err := d.checkUpdatePIN(admin, req.GuardianPIN); err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.st.Linked {
		return nil, fail(http.StatusConflict, "linked")
	}
	p := d.st.Policy
	if channel != "" {
		p.UpdateChannel = channel
	}
	if req.Paused != nil {
		p.UpdatesPaused = *req.Paused
	}
	if req.NightOnly != nil {
		p.UpdateNightOnly = *req.NightOnly
	}
	d.st.Policy = p
	d.st.PolicyETag = ""
	if err := d.saveLocked(); err != nil {
		return nil, err
	}
	signal(d.kick)
	out := d.updateResponseLocked()
	out.Status = updateStatus()
	return out, nil
}

// checkUpdatePIN is checkPIN with the school admin PIN in school mode.
func (d *Daemon) checkUpdatePIN(admin bool, p string) error {
	d.mu.Lock()
	school, adminHash := d.st.Mode == "school", d.st.AdminPINHash
	d.mu.Unlock()
	if admin || !school || adminHash == "" {
		return d.checkPIN(admin, p)
	}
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
	ok := pin.Verify(p, adminHash)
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
