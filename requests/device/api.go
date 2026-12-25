// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// View is a request as the screens get it.
type View struct {
	ID         string            `json:"id"`
	Kind       requests.Kind     `json:"kind"`
	Minutes    int               `json:"minutes,omitempty"`
	App        string            `json:"app,omitempty"`
	AppName    string            `json:"app_name,omitempty"`
	Domain     string            `json:"domain,omitempty"`
	Date       string            `json:"date,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	State      requests.State    `json:"state"`
	Approver   requests.Role     `json:"approver"`
	CreatedAt  time.Time         `json:"created_at"`
	ExpiresAt  time.Time         `json:"expires_at"`
	DecidedAt  time.Time         `json:"decided_at,omitzero"`
	DecidedBy  *requests.Decider `json:"decided_by,omitempty"`
	Relay      string            `json:"relay"`
	RelayError string            `json:"relay_error,omitempty"`
	Applied    string            `json:"applied,omitempty"`
	ApplyError string            `json:"apply_error,omitempty"`
}

func view(r Local) View {
	return View{ID: r.ID, Kind: r.Kind, Minutes: r.Minutes, App: r.App, AppName: r.AppName, Domain: r.Domain, Date: r.Date,
		Reason: r.Reason, State: r.State, Approver: r.Approver, CreatedAt: r.CreatedAt, ExpiresAt: r.ExpiresAt,
		DecidedAt: r.DecidedAt, DecidedBy: r.DecidedBy, Relay: r.Relay, RelayError: r.RelayError,
		Applied: r.Applied, ApplyError: r.ApplyError}
}

// Handler is the local API, on 127.0.0.1:8748 and under khoj-web's
// /api/requests/ (both prefixes work):
//
//	GET  /v1/requests[?kind=]           { requests, can_ask, context, online }
//	GET  /v1/requests/{id}              Request (as View; flat, as the store reads it)
//	POST /v1/requests                   { kind, minutes?, app?, domain?, date?, reason? }
//	POST /v1/requests/{id}/cancel       {}
//	POST /v1/requests/{id}/decide       { decision: approve|deny, pin }  (offline: a grown-up here)
//	POST /v1/requests/{id}/applied      { result, error? }  (the store, after an install)
//
// Static files (www) are served too when set (tests, and a computer
// without khoj-web's proxy).
func (s *Service) Handler(www http.Handler) http.Handler {
	mux := http.NewServeMux()
	for _, p := range []string{"", "/api/requests"} {
		mux.HandleFunc("GET "+p+"/v1/requests", s.hList)
		mux.HandleFunc("GET "+p+"/v1/requests/{id}", s.hGet)
		mux.HandleFunc("POST "+p+"/v1/requests", s.hAsk)
		mux.HandleFunc("POST "+p+"/v1/requests/{id}/cancel", s.hCancel)
		mux.HandleFunc("POST "+p+"/v1/requests/{id}/decide", s.hDecide)
		mux.HandleFunc("POST "+p+"/v1/requests/{id}/applied", s.hApplied)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	if www != nil {
		mux.Handle("GET /", www)
	}
	return s.guard(mux)
}

// guard: a loopback Host only; a browser Origin, if sent, must be khoj-web
// (or this service's own pages); writes must be JSON.
func (s *Service) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" && host != "::1" && host != "[::1]" {
			requests.WriteJSON(w, http.StatusMisdirectedRequest, map[string]string{"error": "forbidden_host"})
			return
		}
		if o := r.Header.Get("Origin"); o != "" && !okOrigin(o, r.Host) {
			requests.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden_origin"})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			requests.WriteJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "unsupported_media_type"})
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		next.ServeHTTP(w, r)
	})
}

func okOrigin(o, host string) bool {
	switch o {
	case "http://127.0.0.1:8730", "http://localhost:8730":
		return true
	}
	return o == "http://"+host
}

func (s *Service) hList(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	st, err := s.cfg.Policyd.State(ctx)
	profile := ""
	can := map[requests.Kind]map[string]any{}
	var c requests.Context
	if err == nil {
		profile = st.Profile()
		c = st.Context()
		for _, k := range requests.Kinds {
			role, rerr := requests.Route(k, c)
			e := map[string]any{"allowed": rerr == nil}
			if rerr == nil {
				e["approver"] = role
			} else {
				e["reason"] = "exam_mode"
			}
			can[k] = e
		}
	}
	list := s.List(profile, requests.Kind(r.URL.Query().Get("kind")))
	out := make([]View, 0, len(list))
	for _, x := range list {
		out = append(out, view(x))
	}
	resp := map[string]any{"requests": out, "can_ask": can, "policy_available": err == nil}
	if err == nil {
		resp["context"] = c
		l := s.links(ctx)
		resp["linked"] = map[string]bool{"dashboard": l.Dashboard != nil, "school": l.School != nil}
	}
	requests.WriteJSON(w, http.StatusOK, resp)
}

func (s *Service) hGet(w http.ResponseWriter, r *http.Request) {
	x, ok := s.Get(r.PathValue("id"))
	if !ok {
		requests.WriteError(w, requests.ErrNotFound)
		return
	}
	requests.WriteJSON(w, http.StatusOK, view(x))
}

func (s *Service) hAsk(w http.ResponseWriter, r *http.Request) {
	var b AskBody
	if err := requests.DecodeStrict(w, r, &b); err != nil {
		requests.WriteError(w, err)
		return
	}
	x, created, err := s.Ask(r.Context(), b)
	if err != nil {
		requests.WriteError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	requests.WriteJSON(w, status, view(*x))
}

func (s *Service) hCancel(w http.ResponseWriter, r *http.Request) {
	if err := requests.DecodeStrict(w, r, &struct{}{}); err != nil {
		requests.WriteError(w, err)
		return
	}
	x, err := s.Cancel(r.PathValue("id"))
	if err != nil {
		requests.WriteError(w, err)
		return
	}
	requests.WriteJSON(w, http.StatusOK, view(*x))
}

func (s *Service) hDecide(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Decision string `json:"decision"`
		PIN      string `json:"pin"`
	}
	if err := requests.DecodeStrict(w, r, &b); err != nil {
		requests.WriteError(w, err)
		return
	}
	if b.Decision != "approve" && b.Decision != "deny" {
		requests.WriteError(w, &requests.Error{Status: http.StatusBadRequest, Code: "bad_request", Field: "decision"})
		return
	}
	x, err := s.DecideHere(r.Context(), r.PathValue("id"), b.Decision == "approve", b.PIN)
	var ae *APIError
	if errors.As(err, &ae) {
		// khoj-policyd's PIN answer (pin_wrong with attempts_left, rate_limited with retry_after) as it is.
		if ra, ok := ae.Body["retry_after"].(float64); ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(ra)))
		}
		requests.WriteJSON(w, ae.Status, ae.Body)
		return
	}
	if err != nil {
		requests.WriteError(w, err)
		return
	}
	requests.WriteJSON(w, http.StatusOK, view(*x))
}

func (s *Service) hApplied(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Result string `json:"result"`
		Error  string `json:"error"`
	}
	if err := requests.DecodeStrict(w, r, &b); err != nil {
		requests.WriteError(w, err)
		return
	}
	x, err := s.MarkApplied(r.PathValue("id"), b.Result, b.Error)
	if err != nil {
		requests.WriteError(w, err)
		return
	}
	requests.WriteJSON(w, http.StatusOK, view(*x))
}
