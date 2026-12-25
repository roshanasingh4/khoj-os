// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package requests

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// API is the HTTP API of a Service. The host gives it its own checks:
//
//	DeviceAuth: the computer's bearer token (Authorization: Bearer ...)
//	Session:    the approver's dashboard session and its CSRF token
//
// Routes (DevicePrefix is /api/devices/requests on the parent dashboard and
// /api/school/v1/devices/requests on the school's; ApproverPrefix is
// /api/requests/v1 on both):
//
//	POST DevicePrefix                      a new request (201, or 200 for one that exists)
//	POST DevicePrefix/poll                 { wait, ids? } long poll for changes
//	POST DevicePrefix/{id}/cancel          the child takes it back
//	POST DevicePrefix/{id}/applied         { result, error? }
//	POST DevicePrefix/{id}/decided         { state, role, at } decided on the computer
//	GET  ApproverPrefix/inbox?state=       the approver's requests
//	POST ApproverPrefix/{key}/decide       { decision: approve|deny }
//	GET  ApproverPrefix/rules?scope=       PUT the same with { rules }
//	GET  ApproverPrefix/audit?device=
//	PUT  ApproverPrefix/name               { name } what the children call you
//	POST ApproverPrefix/actions            { token } a push notification's button
type API struct {
	S              *Service
	DevicePrefix   string
	ApproverPrefix string
	DeviceAuth     func(*http.Request) (Device, bool)
	Session        func(*http.Request) (a Actor, csrf string, ok bool)
	// MaxWait is the longest long poll (default 25 s).
	MaxWait time.Duration
	// DeviceOnly registers only the device routes (a second device prefix
	// on the same server).
	DeviceOnly bool
}

// Register adds the routes to mux.
func (h *API) Register(mux *http.ServeMux) {
	if h.DevicePrefix == "" {
		h.DevicePrefix = "/api/devices/requests"
	}
	if h.ApproverPrefix == "" {
		h.ApproverPrefix = "/api/requests/v1"
	}
	if h.MaxWait == 0 {
		h.MaxWait = 25 * time.Second
	}
	d, a := h.DevicePrefix, h.ApproverPrefix
	mux.HandleFunc("POST "+d, h.device(h.create))
	mux.HandleFunc("POST "+d+"/poll", h.device(h.poll))
	mux.HandleFunc("POST "+d+"/{id}/cancel", h.device(h.cancel))
	mux.HandleFunc("POST "+d+"/{id}/applied", h.device(h.applied))
	mux.HandleFunc("POST "+d+"/{id}/decided", h.device(h.decided))
	if h.DeviceOnly {
		return
	}
	mux.HandleFunc("GET "+a+"/inbox", h.approver(h.inbox))
	mux.HandleFunc("POST "+a+"/{key}/decide", h.approver(h.decide))
	mux.HandleFunc("GET "+a+"/rules", h.approver(h.getRules))
	mux.HandleFunc("PUT "+a+"/rules", h.approver(h.putRules))
	mux.HandleFunc("GET "+a+"/audit", h.approver(h.audit))
	mux.HandleFunc("PUT "+a+"/name", h.approver(h.putName))
	mux.HandleFunc("POST "+a+"/actions", h.action)
}

// MaxBody is the largest request body.
const MaxBody = 16 << 10

// WriteJSON writes v with status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes err as { "error": code, ... }.
func WriteError(w http.ResponseWriter, err error) {
	var e *Error
	if errors.As(err, &e) {
		if e.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(e.RetryAfter))
		}
		WriteJSON(w, e.Status, e)
		return
	}
	WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_error"})
}

// DecodeStrict reads a JSON body of at most MaxBody bytes, refusing
// unknown fields and anything after the value.
func DecodeStrict(w http.ResponseWriter, r *http.Request, v any) error {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		return &Error{Status: http.StatusUnsupportedMediaType, Code: "unsupported_media_type"}
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	if err != nil {
		return &Error{Status: http.StatusRequestEntityTooLarge, Code: "too_large"}
	}
	if len(bytes.TrimSpace(b)) == 0 {
		b = []byte("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return bad("bad_request", "")
	}
	if dec.More() {
		return bad("bad_request", "")
	}
	return nil
}

type deviceHandler func(http.ResponseWriter, *http.Request, Device)

func (h *API) device(fn deviceHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dev, ok := h.DeviceAuth(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", `Bearer realm="khoj"`)
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		fn(w, r, dev)
	}
}

type approverHandler func(http.ResponseWriter, *http.Request, Actor)

func (h *API) approver(fn approverHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, csrf, ok := h.Session(r)
		if !ok {
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		if r.Method != http.MethodGet && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(csrf)) != 1 {
			WriteJSON(w, http.StatusForbidden, map[string]string{"error": "csrf"})
			return
		}
		fn(w, r, a)
	}
}

func deviceList(rs []Request) []ForDevice {
	out := make([]ForDevice, 0, len(rs))
	for _, r := range rs {
		out = append(out, r.Device())
	}
	return out
}

func (h *API) create(w http.ResponseWriter, r *http.Request, dev Device) {
	var a Ask
	if err := DecodeStrict(w, r, &a); err != nil {
		WriteError(w, err)
		return
	}
	q, created, err := h.S.Create(r.Context(), dev, a)
	if err != nil {
		WriteError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	WriteJSON(w, status, map[string]any{"request": q.Device(), "server_time": h.S.Now().UTC()})
}

func (h *API) poll(w http.ResponseWriter, r *http.Request, dev Device) {
	var body struct {
		Wait int      `json:"wait"`
		IDs  []string `json:"ids"`
		// Versions: the versions the computer has, by id; the poll answers
		// at once when any differs.
		Versions map[string]int64 `json:"versions"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	if body.Wait < 0 || time.Duration(body.Wait)*time.Second > h.MaxWait || len(body.IDs) > 100 || len(body.Versions) > 100 {
		WriteError(w, bad("bad_request", "wait"))
		return
	}
	ids := body.IDs
	for id := range body.Versions {
		ids = append(ids, id)
	}
	deadline := time.Now().Add(time.Duration(body.Wait) * time.Second)
	for {
		list, err := h.S.DeviceRequests(r.Context(), dev.ID, ids)
		if err != nil {
			WriteError(w, err)
			return
		}
		changed := body.Versions == nil
		for _, q := range list {
			if v, ok := body.Versions[q.ID]; !ok || v != q.Version {
				changed = true
			}
		}
		left := time.Until(deadline)
		if changed || left <= 0 || r.Context().Err() != nil {
			WriteJSON(w, http.StatusOK, map[string]any{"requests": deviceList(list), "server_time": h.S.Now().UTC()})
			return
		}
		h.S.Wait(r.Context(), dev.ID, left)
	}
}

func (h *API) cancel(w http.ResponseWriter, r *http.Request, dev Device) {
	if err := DecodeStrict(w, r, &struct{}{}); err != nil {
		WriteError(w, err)
		return
	}
	q, err := h.S.Cancel(r.Context(), dev.ID, r.PathValue("id"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"request": q.Device()})
}

func (h *API) applied(w http.ResponseWriter, r *http.Request, dev Device) {
	var body struct {
		Result string `json:"result"`
		Error  string `json:"error"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	q, err := h.S.Applied(r.Context(), dev.ID, r.PathValue("id"), body.Result, body.Error)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"request": q.Device()})
}

func (h *API) decided(w http.ResponseWriter, r *http.Request, dev Device) {
	var body struct {
		State State     `json:"state"`
		Role  Role      `json:"role"`
		At    time.Time `json:"at"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	q, err := h.S.DecidedOnComputer(r.Context(), dev.ID, r.PathValue("id"), body.State, body.Role, body.At)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"request": q.Device()})
}

// InboxItem is a request as an approver sees it.
type InboxItem struct {
	Request
	MayDecide bool `json:"may_decide"`
}

func (h *API) inbox(w http.ResponseWriter, r *http.Request, a Actor) {
	var states []State
	if s := r.URL.Query().Get("state"); s != "" {
		for _, x := range strings.Split(s, ",") {
			states = append(states, State(x))
		}
	}
	list, err := h.S.Inbox(r.Context(), a, states, 200)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]InboxItem, 0, len(list))
	for _, q := range list {
		out = append(out, InboxItem{Request: q, MayDecide: q.State == Pending && a.MayDecide(q.Approver)})
	}
	WriteJSON(w, http.StatusOK, map[string]any{"requests": out})
}

func (h *API) decide(w http.ResponseWriter, r *http.Request, a Actor) {
	var body struct {
		Decision string `json:"decision"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	if body.Decision != "approve" && body.Decision != "deny" {
		WriteError(w, bad("bad_request", "decision"))
		return
	}
	q, err := h.S.Decide(r.Context(), a, r.PathValue("key"), body.Decision == "approve", "")
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"request": q})
}

func (h *API) getRules(w http.ResponseWriter, r *http.Request, a Actor) {
	rules, err := h.S.Rules(r.Context(), a, r.URL.Query().Get("scope"))
	if err != nil {
		WriteError(w, err)
		return
	}
	if rules == nil {
		rules = []Rule{}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

func (h *API) putRules(w http.ResponseWriter, r *http.Request, a Actor) {
	var body struct {
		Rules []Rule `json:"rules"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	rules, err := h.S.SaveRules(r.Context(), a, r.URL.Query().Get("scope"), body.Rules)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"rules": rules})
}

func (h *API) audit(w http.ResponseWriter, r *http.Request, a Actor) {
	list, err := h.S.Audit(r.Context(), a, r.URL.Query().Get("device"), r.URL.Query()["scope"], 200)
	if err != nil {
		WriteError(w, err)
		return
	}
	if list == nil {
		list = []AuditEntry{}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"audit": list})
}

func (h *API) putName(w http.ResponseWriter, r *http.Request, a Actor) {
	var body struct {
		Name string `json:"name"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	if err := h.S.SetApproverName(r.Context(), a, body.Name); err != nil {
		WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *API) action(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if err := DecodeStrict(w, r, &body); err != nil {
		WriteError(w, err)
		return
	}
	q, err := h.S.UseAction(r.Context(), body.Token)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{"request": map[string]any{"key": q.Key, "state": q.State, "kind": q.Kind}})
}
