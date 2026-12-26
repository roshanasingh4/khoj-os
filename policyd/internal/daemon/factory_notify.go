// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
)

// Results of POST /v1/factory-reset/notify, for each dashboard.
const (
	NotifySent        = "sent"
	NotifyFailed      = "failed"
	NotifyUnsupported = "not_supported"
	NotifyNone        = "none"
)

// FactoryResetNotice is what the school is told before a factory reset:
// that it happens and when, nothing about anyone who used the computer.
type FactoryResetNotice struct {
	Schema    int    `json:"schema"`
	Ownership string `json:"ownership"`
	ResetAt   string `json:"reset_at"`
}

// postFactoryResetNotify is called by the recovery menu just before its
// factory reset, which erases /var (and with it anything queued here), so
// the dashboards are told now, each within 30 seconds:
//   - a linked parent dashboard is asked to erase this computer and all it
//     holds about it, as an unlink does, and the link is dropped; if it
//     cannot be reached the erase stays queued, in case the reset does not
//     happen;
//   - the school (a school computer keeps its enrolment through the reset)
//     gets a FactoryResetNotice.
//
// Admin socket only. It answers { "dashboard", "school" }, each "sent",
// "failed", "not_supported" (the school does not take it) or "none".
func (d *Daemon) postFactoryResetNotify(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var req struct{}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	ctx := r.Context()
	out := map[string]string{"dashboard": NotifyNone, "school": NotifyNone}

	d.mu.Lock()
	linked, base, token := d.st.Linked && d.token != "", d.st.DashboardURL, d.token
	ownership := d.ownershipLocked()
	var schoolBase, schoolToken string
	if school.IsSchool(ownership) && d.st.School != nil && d.schoolToken != "" {
		schoolBase, schoolToken = d.st.School.URL, d.schoolToken
	}
	now := d.nowLocked()
	if linked {
		d.clearLinkLocked()
		d.saveLocked()
	}
	d.mu.Unlock()

	if linked {
		if err := d.eraseAt(ctx, base, token); err != nil {
			d.cfg.Log.Warn("factory reset: the dashboard could not be told", "err", err)
			out["dashboard"] = NotifyFailed
			d.mu.Lock()
			d.queueEraseLocked(base, token)
			d.mu.Unlock()
		} else {
			out["dashboard"] = NotifySent
		}
	}
	if schoolToken != "" {
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := d.cfg.School.NotifyFactoryReset(cctx, schoolBase, schoolToken,
			FactoryResetNotice{Schema: 1, Ownership: ownership, ResetAt: now.UTC().Format(time.RFC3339)})
		cancel()
		switch {
		case err == nil:
			out["school"] = NotifySent
		case errors.Is(err, school.ErrNotFound):
			out["school"] = NotifyUnsupported
		default:
			d.cfg.Log.Warn("factory reset: the school could not be told", "err", err)
			out["school"] = NotifyFailed
		}
	}
	d.cfg.Log.Warn("factory reset notice", "dashboard", out["dashboard"], "school", out["school"])
	return out, nil
}
