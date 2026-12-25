// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

// A stand-in for the Requests component (requests/), for the demo server
// and CI only (Config.DemoRequests, set by -demo). It is not a request
// model: it keeps open requests and their button tokens in memory, and
// only plays Requests' side of the agreed interface (docs/contracts.md,
// "Guardian notifications"): it hands notify.Service.RequestCreated a
// request with one-time Approve and Deny tokens per guardian, answers the
// service worker's {"token"} post as Requests' quick action endpoint
// does, sends add_time over the command channel on approval, and calls
// RequestClosed. Once requests/ is wired into the dashboard, the
// notification test creates requests through its device endpoint and this
// file goes.

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/api"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

const demoAnswerURL = "/api/demo/requests/actions"

type demoRequests struct {
	app *App
	mu  sync.Mutex
	// tokens maps a button token to what it does, until the request closes.
	tokens map[string]demoToken
}

type demoToken struct {
	device  string
	user    int64
	approve bool
	req     notify.Request
}

func (app *App) registerDemoRequests(mux *http.ServeMux) {
	d := &demoRequests{app: app, tokens: map[string]demoToken{}}
	mux.HandleFunc("POST /api/demo/requests", d.create)
	mux.HandleFunc("POST "+demoAnswerURL, d.action)
}

func demoJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// create is POST /api/demo/requests { "device_id", "minutes" }: a child's
// "Ask for more time" on that computer.
func (d *demoRequests) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID string `json:"device_id"`
		Minutes  int    `json:"minutes"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil ||
		(body.Minutes != 15 && body.Minutes != 30 && body.Minutes != 60) {
		demoJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
		return
	}
	ctx := r.Context()
	dev, err := d.app.Store.OSDevice(ctx, body.DeviceID)
	if err != nil {
		demoJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}
	members, err := d.app.Store.GroupMemberIDs(ctx, dev.GroupID)
	if err != nil {
		demoJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	req := notify.Request{ID: auth.NewUUID(), Kind: notify.RequestMoreTime, Minutes: body.Minutes,
		ExpiresAt: d.app.Notify.Now().Add(api.CommandTTL), Buttons: map[int64]notify.Buttons{}, AnswerURL: demoAnswerURL}
	d.mu.Lock()
	for _, uid := range members {
		b := notify.Buttons{Approve: auth.NewToken(), Deny: auth.NewToken()}
		req.Buttons[uid] = b
		d.tokens[b.Approve] = demoToken{device: dev.ID, user: uid, approve: true, req: req}
		d.tokens[b.Deny] = demoToken{device: dev.ID, user: uid, req: req}
	}
	d.mu.Unlock()
	d.app.Notify.RequestCreated(dev.ID, req)
	demoJSON(w, http.StatusCreated, map[string]string{"id": req.ID, "state": "pending"})
}

// action is the quick action endpoint: { "token" } from a notification
// button, as Requests' POST /api/requests/v1/actions.
func (d *demoRequests) action(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		demoJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
		return
	}
	d.mu.Lock()
	t, ok := d.tokens[body.Token]
	if ok {
		for k, o := range d.tokens {
			if o.req.ID == t.req.ID {
				delete(d.tokens, k)
			}
		}
	}
	d.mu.Unlock()
	if !ok {
		demoJSON(w, http.StatusConflict, map[string]string{"error": "token_used"})
		return
	}
	if !d.app.Notify.Now().Before(t.req.ExpiresAt) {
		demoJSON(w, http.StatusGone, map[string]string{"error": "expired"})
		return
	}
	ctx := r.Context()
	out := notify.Outcome{State: "denied"}
	if t.approve {
		u, err1 := d.app.Store.UserByID(ctx, t.user)
		dev, err2 := d.app.Store.OSDevice(ctx, t.device)
		if err1 != nil || err2 != nil {
			demoJSON(w, http.StatusUnauthorized, map[string]string{"error": "bad_token"})
			return
		}
		if _, _, err := d.app.API.IssueCommand(ctx, u, dev, store.CommandAddTime, t.req.Minutes, t.req.ID); err != nil {
			d.app.Log.Error("demo request: add_time", "err", err)
			demoJSON(w, http.StatusBadGateway, map[string]string{"error": "failed"})
			return
		}
		out = notify.Outcome{State: "approved", Minutes: t.req.Minutes}
	}
	d.app.Notify.RequestClosed(t.device, t.req, out)
	demoJSON(w, http.StatusOK, map[string]any{"request": map[string]any{"key": t.req.ID, "state": out.State, "kind": t.req.Kind}})
}
