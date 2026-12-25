// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"net/http"
	"time"
)

// UpdateCheckGap is the least time between two "Update now" checks.
const UpdateCheckGap = time.Minute

// postUpdateCheck is Settings' "Update now" (docs/contracts.md, "Core
// apps"): it starts khoj-update.service. No PIN: a check installs nothing
// the policy does not already allow (channel, pause and night-only stay
// the guardian's), so it is refused only while updates are paused.
func (d *Daemon) postUpdateCheck(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct{}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	d.mu.Lock()
	if d.policyLocked().UpdatesPaused {
		d.mu.Unlock()
		return nil, fail(http.StatusConflict, "updates_paused")
	}
	boot := d.bootLocked()
	if d.lastUpdateCheck != 0 {
		if wait := UpdateCheckGap - (boot - d.lastUpdateCheck); wait > 0 && boot >= d.lastUpdateCheck {
			d.mu.Unlock()
			return nil, lockedError(wait)
		}
	}
	d.lastUpdateCheck = boot
	d.mu.Unlock()
	if err := d.cfg.Enforcer.StartUpdate(r.Context()); err != nil {
		d.cfg.Log.Error("starting the update check", "err", err)
		d.mu.Lock()
		d.lastUpdateCheck = 0
		d.mu.Unlock()
		return nil, fail(http.StatusServiceUnavailable, "update_unavailable")
	}
	return accepted{map[string]bool{"started": true}}, nil
}
