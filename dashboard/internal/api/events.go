// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Limits on an events report (docs/contracts.md, POST /api/devices/events).
const (
	MaxEvents       = 20
	EventsSchema    = 1
	maxEventPastAge = 62 * 24 * time.Hour
)

type eventItem struct {
	Kind string `json:"kind"`
	At   string `json:"at"`
}

type eventsRequest struct {
	Schema *int        `json:"schema"`
	Events []eventItem `json:"events"`
}

// ValidateEvents checks an events report: 1 to 20 events, each a known
// kind at a whole minute in UTC, not in the future and not older than the
// usage window.
func ValidateEvents(req eventsRequest, now time.Time) ([]store.OSEvent, error) {
	if req.Schema != nil && *req.Schema != EventsSchema {
		return nil, errors.New("unsupported schema")
	}
	if len(req.Events) < 1 || len(req.Events) > MaxEvents {
		return nil, fmt.Errorf("events must have 1 to %d entries", MaxEvents)
	}
	out := make([]store.OSEvent, 0, len(req.Events))
	for i, e := range req.Events {
		if e.Kind != store.EventClockChanged {
			return nil, fmt.Errorf("events[%d]: unknown kind", i)
		}
		at, err := time.Parse(time.RFC3339, e.At)
		if err != nil || at.Second() != 0 || at.Nanosecond() != 0 {
			return nil, fmt.Errorf("events[%d]: at must be an RFC 3339 time in whole minutes", i)
		}
		if _, off := at.Zone(); off != 0 {
			return nil, fmt.Errorf("events[%d]: at must be in UTC", i)
		}
		// The computer's clock may be the thing that changed, so allow a
		// day either way of the dashboard's own time.
		if at.After(now.Add(24*time.Hour)) || at.Before(now.Add(-maxEventPastAge)) {
			return nil, fmt.Errorf("events[%d]: at out of range", i)
		}
		out = append(out, store.OSEvent{Kind: e.Kind, At: at.UTC()})
	}
	return out, nil
}

// deviceEvents takes events a computer reports for its guardian. Each is
// stored once; a repeat is accepted and ignored.
func (a *API) deviceEvents(w http.ResponseWriter, r *http.Request) {
	dev, ok := a.authOSDevice(w, r)
	if !ok {
		return
	}
	if !a.dp.events.Allow(dev.ID) {
		rateLimited(w, EventsWindow)
		return
	}
	var req eventsRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	events, err := ValidateEvents(req, a.Now())
	if err != nil {
		a.Log.Debug("events rejected", "device", dev.ID, "reason", err.Error())
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if err := a.Store.AddOSEvents(r.Context(), dev.ID, events); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, errUnauthorized)
			return
		}
		a.internal(w, "store events", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"accepted": len(events)})
}
