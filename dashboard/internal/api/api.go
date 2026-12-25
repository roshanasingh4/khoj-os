// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package api is the device API. This file holds the parts copied from the
// browser dashboard's server/internal/api/api.go (JSON helpers, bearer
// token check, health check) so the module runs on its own; the Khoj OS
// endpoints are in devicepolicy.go, which is the part to merge.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// Protocol limits shared with the browser protocol.
const (
	MaxBodyBytes      = 64 << 10
	MaxDeviceNameLen  = 64
	MaxPastDays       = 60
	FutureSlackDays   = 1
	deviceTokenLength = 43
)

// Error codes.
const (
	errBadRequest   = "bad_request"
	errRateLimited  = "rate_limited"
	errUnauthorized = "unauthorized"
	errNotFound     = "not_found"
	errInternal     = "internal_error"
)

// API serves the device API and /healthz.
type API struct {
	Store    store.Store
	Log      *slog.Logger
	Now      func() time.Time
	ClientIP func(*http.Request) string
	// Session returns the signed-in dashboard account of a request and
	// its CSRF token, for the one guardian endpoint under /api/.
	Session func(*http.Request) (store.User, string, bool)
	// BaseURL returns the dashboard's public URL for QR links.
	BaseURL func(*http.Request) string

	dp   devicePolicyLimits
	cmds *broker
}

// New returns an API with protocol rate limits.
func New(st store.Store, log *slog.Logger, clientIP func(*http.Request) string) *API {
	return &API{
		Store:    st,
		Log:      log,
		Now:      time.Now,
		ClientIP: clientIP,
		dp:       newDevicePolicyLimits(),
		cmds:     newBroker(),
	}
}

// SetClock replaces the clock, including the rate limiters'; for tests.
func (a *API) SetClock(now func() time.Time) {
	a.Now = now
	a.dp.setClock(now)
}

// Register adds the API routes to mux.
func (a *API) Register(mux *http.ServeMux) {
	a.registerDevicePolicy(mux)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if allow := devicePolicyAllow(r.URL.Path); allow != "" {
			w.Header().Set("Allow", allow)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		writeError(w, http.StatusNotFound, errNotFound)
	})
	mux.HandleFunc("GET /healthz", a.healthz)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (a *API) audit(ctx context.Context, action, detail string) {
	if err := a.Store.AddAudit(ctx, store.AuditEntry{At: a.Now(), Action: action, Detail: detail}); err != nil {
		a.Log.Error("audit log write failed", "action", action, "err", err)
	}
}

// authDevice returns the device named by the bearer token, or writes 401.
func (a *API) authDevice(w http.ResponseWriter, r *http.Request) (store.Device, bool) {
	h := r.Header.Get("Authorization")
	scheme, tok, ok := strings.Cut(h, " ")
	tok = strings.TrimSpace(tok)
	if !ok || !strings.EqualFold(scheme, "Bearer") || len(tok) != deviceTokenLength {
		w.Header().Set("WWW-Authenticate", `Bearer realm="khoj"`)
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return store.Device{}, false
	}
	dev, err := a.Store.DeviceByTokenHash(r.Context(), auth.HashToken(tok))
	if errors.Is(err, store.ErrNotFound) {
		w.Header().Set("WWW-Authenticate", `Bearer realm="khoj", error="invalid_token"`)
		writeError(w, http.StatusUnauthorized, errUnauthorized)
		return store.Device{}, false
	}
	if err != nil {
		a.internal(w, "device lookup", err)
		return store.Device{}, false
	}
	return dev, true
}

func (a *API) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.Store.Ping(ctx); err != nil {
		a.Log.Error("health check failed", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) internal(w http.ResponseWriter, what string, err error) {
	a.Log.Error("api error", "op", what, "err", err)
	writeError(w, http.StatusInternalServerError, errInternal)
}
