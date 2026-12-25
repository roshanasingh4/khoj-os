// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"net/http"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
	"github.com/roshanasingh4/khoj-os/policyd/internal/state"
)

// UsageAppsResponse is GET /v1/usage/apps.
type UsageAppsResponse struct {
	Date string         `json:"date"`
	Apps map[string]int `json:"apps"`
}

func (d *Daemon) usageRoutes(route func(path, method string, h handler)) {
	route("/v1/usage/apps", http.MethodGet, d.getUsageApps)
}

// getUsageApps is the fleet agent's read of one local date's per-app
// minutes, counted as for the usage report. Only a caller with no Origin
// (a local program, not a page) may read it; a date before the kept days
// or after today is 404.
func (d *Daemon) getUsageApps(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	if r.Header.Get("Origin") != "" {
		return nil, fail(http.StatusForbidden, "forbidden_origin")
	}
	date := r.URL.Query().Get("date")
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return nil, fail(http.StatusBadRequest, "bad_date")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.nowLocked()
	loc := d.loc.Load()
	today := policy.DateKey(now, loc)
	oldest := policy.DateKey(now.AddDate(0, 0, -(state.KeepDays-1)), loc)
	if date > today || date < oldest {
		return nil, fail(http.StatusNotFound, "not_kept")
	}
	apps := d.appMinutesLocked(date)
	if apps == nil {
		apps = map[string]int{}
	}
	return UsageAppsResponse{Date: date, Apps: apps}, nil
}
