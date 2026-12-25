// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Update status on the dashboard (docs/contracts.md): the computer reports
// its OS version and update state when it changes, at most once every 15
// minutes and at least once a day.
const (
	UpdateStatusLimit  = 120 // per device
	UpdateStatusWindow = time.Hour
)

// UpdateStates are status.json's states.
var UpdateStates = map[string]bool{
	"idle": true, "paused": true, "checking": true, "downloading": true, "staging": true, "staged": true,
	"rebooting": true, "booting": true, "rolled_back": true, "error": true,
}

var (
	versionRe = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,64}$`)
	commitRe  = regexp.MustCompile(`^[0-9a-f]{0,128}$`)
)

type updateStatusRequest struct {
	Schema        int     `json:"schema"`
	Channel       string  `json:"channel"`
	Version       *string `json:"version"`
	Commit        string  `json:"commit"`
	State         string  `json:"state"`
	StagedVersion *string `json:"staged_version"`
	UpdatedAt     string  `json:"updated_at"`

	// CheckedAt is status.json's checked_at: RFC3339, null or left out.
	CheckedAt *string `json:"checked_at"`
}

var errBadUpdateStatus = errors.New("bad update status")

// validateUpdateStatus checks a report and returns it as stored.
func validateUpdateStatus(req updateStatusRequest, now time.Time) (store.UpdateStatus, error) {
	st := store.UpdateStatus{Channel: req.Channel, Commit: req.Commit, State: req.State, ReceivedAt: now}
	if req.Schema != 1 || !validChannel(req.Channel) || !UpdateStates[req.State] || !commitRe.MatchString(req.Commit) {
		return st, errBadUpdateStatus
	}
	if req.Version != nil {
		if !versionRe.MatchString(*req.Version) {
			return st, errBadUpdateStatus
		}
		st.Version = *req.Version
	}
	if req.StagedVersion != nil {
		if !versionRe.MatchString(*req.StagedVersion) {
			return st, errBadUpdateStatus
		}
		st.StagedVersion = *req.StagedVersion
	}
	t, err := time.Parse(time.RFC3339, req.UpdatedAt)
	if err != nil {
		return st, errBadUpdateStatus
	}
	st.UpdatedAt = t
	if req.CheckedAt != nil {
		c, err := time.Parse(time.RFC3339, *req.CheckedAt)
		if err != nil {
			return st, errBadUpdateStatus
		}
		// A computer clock ahead of ours does not make a check in the future.
		if c.After(now) {
			c = now
		}
		st.CheckedAt = c
	}
	return st, nil
}

func validChannel(c string) bool { return c == "canary" || c == "beta" || c == "stable" }

func (a *API) deviceUpdateStatus(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.updates.Allow(dev.ID) {
		rateLimited(w, UpdateStatusWindow)
		return
	}
	var req updateStatusRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	st, err := validateUpdateStatus(req, a.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if err := a.Store.SaveUpdateStatus(r.Context(), dev.ID, st); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, errUnauthorized)
			return
		}
		a.internal(w, "store update status", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
