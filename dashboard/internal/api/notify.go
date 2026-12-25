// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

// Guardian notifications ("Guardian notifications" in Khoj OS
// docs/contracts.md):
//
//	POST /api/devices/events              device: generic events, each pushed once
//	GET  /api/notify/config               guardian: is push set up, the VAPID key
//	POST /api/notify/subscriptions        guardian: this browser's subscription
//	POST /api/notify/unsubscribe          guardian: forget this browser
//	POST /api/notify/test                 guardian: a test notification
//
// A request notification's buttons post to Requests' own quick action
// endpoint (requests/, POST /api/requests/v1/actions), not to these.

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/ratelimit"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Notification limits.
const (
	EventsLimit    = 60
	EventsWindow   = time.Hour
	MaxEvents      = 20
	SubscribeLimit = 30
	NotifyWindow   = 15 * time.Minute
	// Events older than these are recorded but not pushed: a late time
	// warning is noise.
	staleTimeEvent  = 15 * time.Minute
	staleOtherEvent = 24 * time.Hour
)

// eventKinds are the device events the dashboard pushes. Other kinds are
// accepted and ignored, so a computer can send new kinds to an older
// dashboard.
var eventKinds = map[string]bool{
	notify.KindClock: true, notify.KindTimeWarning: true, notify.KindTimeOver: true,
	notify.KindSafety: true, notify.KindUpdate: true,
}

// Notify serves the notification endpoints. It shares the device API's
// helpers (token check, JSON, the guardian session).
type Notify struct {
	*API
	Svc *notify.Service

	events, subscribe *ratelimit.Limiter
}

// NewNotify returns the notification endpoints for a and svc.
func NewNotify(a *API, svc *notify.Service) *Notify {
	return &Notify{API: a, Svc: svc,
		events:    ratelimit.New(EventsLimit, EventsWindow),
		subscribe: ratelimit.New(SubscribeLimit, NotifyWindow),
	}
}

// SetClock replaces the limiters' clock; for tests.
func (n *Notify) SetClock(now func() time.Time) {
	for _, l := range []*ratelimit.Limiter{n.events, n.subscribe} {
		l.SetClock(now)
	}
}

// Register adds the routes to mux.
func (n *Notify) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/devices/events", n.deviceEvents)
	mux.HandleFunc("GET /api/notify/config", n.config)
	mux.HandleFunc("POST /api/notify/subscriptions", n.subscribeBrowser)
	mux.HandleFunc("POST /api/notify/unsubscribe", n.unsubscribe)
	mux.HandleFunc("POST /api/notify/test", n.test)
}

type eventBody struct {
	Kind string `json:"kind"`
	At   string `json:"at"`
}

type eventsRequest struct {
	Schema *int        `json:"schema"`
	Events []eventBody `json:"events"`
}

func (n *Notify) deviceEvents(w http.ResponseWriter, r *http.Request) {
	dev, ok := n.authOSDevice(w, r)
	if !ok {
		return
	}
	if !n.events.Allow(dev.ID) {
		rateLimited(w, EventsWindow)
		return
	}
	var req eventsRequest
	if err := decodeStrict(w, r, &req); err != nil || (req.Schema != nil && *req.Schema != 1) ||
		len(req.Events) < 1 || len(req.Events) > MaxEvents {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	now := n.Now()
	pushed := 0
	for _, e := range req.Events {
		at, err := time.Parse(time.RFC3339, e.At)
		if err != nil || len(e.Kind) > 32 || at.After(now.Add(24*time.Hour)) {
			writeError(w, http.StatusBadRequest, errBadRequest)
			return
		}
		if !eventKinds[e.Kind] {
			continue
		}
		fresh, err := n.Store.ClaimNotifyOnce(r.Context(), dev.ID, e.Kind+"@"+at.UTC().Format(time.RFC3339), now)
		if err != nil {
			n.internal(w, "event once", err)
			return
		}
		stale := staleOtherEvent
		if e.Kind == notify.KindTimeWarning || e.Kind == notify.KindTimeOver {
			stale = staleTimeEvent
		}
		if !fresh || now.Sub(at) > stale {
			continue
		}
		n.Svc.Notify(notify.Event{Kind: e.Kind, DeviceID: dev.ID})
		pushed++
	}
	writeJSON(w, http.StatusOK, map[string]int{"accepted": len(req.Events), "notified": pushed})
}

// guardian checks the dashboard session, and for writes the CSRF header
// and origin, and writes the error itself.
func (n *Notify) guardian(w http.ResponseWriter, r *http.Request, write bool) (store.User, bool) {
	u, csrf, ok := n.Session(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return u, false
	}
	if write {
		if err := crossOrigin.Check(r); err != nil || !auth.Equal(r.Header.Get("X-CSRF-Token"), csrf) {
			writeError(w, http.StatusForbidden, errCSRF)
			return u, false
		}
	}
	return u, true
}

func (n *Notify) config(w http.ResponseWriter, r *http.Request) {
	if _, ok := n.guardian(w, r, false); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": n.Svc.Enabled(), "public_key": n.Svc.PublicKey()})
}

type subscribeRequest struct {
	Endpoint       string  `json:"endpoint"`
	ExpirationTime *int64  `json:"expirationTime"`
	Keys           subKeys `json:"keys"`
	Lang           string  `json:"lang"`
}

type subKeys struct {
	P256dh string `json:"p256dh"`
	Auth   string `json:"auth"`
}

func (n *Notify) subscribeBrowser(w http.ResponseWriter, r *http.Request) {
	u, ok := n.guardian(w, r, true)
	if !ok {
		return
	}
	if !n.Svc.Enabled() {
		writeError(w, http.StatusServiceUnavailable, "push_unavailable")
		return
	}
	if !n.subscribe.Allow(strconv.FormatInt(u.ID, 10)) {
		rateLimited(w, NotifyWindow)
		return
	}
	var req subscribeRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if _, err := n.Svc.Sender.Hosts.Check(req.Endpoint); err != nil {
		writeError(w, http.StatusBadRequest, "bad_endpoint")
		return
	}
	keys, err := notify.ParseKeys(req.Keys.P256dh, req.Keys.Auth)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_keys")
		return
	}
	if req.Lang != "hi" {
		req.Lang = "en"
	}
	err = n.Store.SavePushSubscription(r.Context(), store.PushSubscription{UserID: u.ID, Endpoint: req.Endpoint,
		P256dh: keys.P256dh, Auth: keys.Auth, Lang: req.Lang, CreatedAt: n.Now()}, notify.MaxSubscriptionsPerUser)
	if errors.Is(err, store.ErrLimit) {
		writeError(w, http.StatusConflict, "too_many_browsers")
		return
	}
	if err != nil {
		n.internal(w, "save subscription", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"subscribed": true})
}

type endpointRequest struct {
	Endpoint string `json:"endpoint"`
}

func (n *Notify) unsubscribe(w http.ResponseWriter, r *http.Request) {
	u, ok := n.guardian(w, r, true)
	if !ok {
		return
	}
	var req endpointRequest
	if err := decodeStrict(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, errBadRequest)
		return
	}
	if err := n.Store.DeletePushSubscription(r.Context(), u.ID, req.Endpoint); err != nil && !errors.Is(err, store.ErrNotFound) {
		n.internal(w, "delete subscription", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (n *Notify) test(w http.ResponseWriter, r *http.Request) {
	u, ok := n.guardian(w, r, true)
	if !ok {
		return
	}
	if !n.subscribe.Allow("test-" + strconv.FormatInt(u.ID, 10)) {
		rateLimited(w, NotifyWindow)
		return
	}
	st, err := n.Svc.Deliver(r.Context(), notify.Event{Kind: notify.KindTest, OnlyFor: u.ID})
	if errors.Is(err, notify.ErrUnavailable) {
		writeError(w, http.StatusServiceUnavailable, "push_unavailable")
		return
	}
	if err != nil {
		n.internal(w, "test notification", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"sent": st.Sent, "failed": st.Failed + st.Gone})
}
