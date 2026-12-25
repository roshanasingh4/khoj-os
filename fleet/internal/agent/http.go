// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"regexp"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// The shell (khoj-web's origin) may tell the agent which app is in front.
var shellOrigins = map[string]bool{"http://127.0.0.1:8730": true, "http://localhost:8730": true}

var reApp = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// Handler is the agent's loopback API on 127.0.0.1:8764:
//
//	POST /v1/foreground {"app": "khoj-books"}  the app in front (from the shell)
//	GET  /v1/today                              today's counts so far
//	GET  /v1/id                                 this computer's key fingerprint
func (a *Agent) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/foreground", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Methods", "POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		case http.MethodPost:
		default:
			writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			writeErr(w, http.StatusUnsupportedMediaType, "json_only")
			return
		}
		var req struct {
			App string `json:"app"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req); err != nil || !reApp.MatchString(req.App) {
			writeErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		a.Foreground(req.App)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/v1/impact/day", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Methods", "POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		case http.MethodPost:
		default:
			writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			writeErr(w, http.StatusUnsupportedMediaType, "json_only")
			return
		}
		var in ImpactInput
		dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		switch err := a.AddImpact(in); {
		case errors.Is(err, ErrNotOptedIn):
			writeErr(w, http.StatusConflict, "not_opted_in")
		case errors.Is(err, ErrImpactDate):
			writeErr(w, http.StatusConflict, "date_closed")
		case err != nil:
			writeErr(w, http.StatusBadRequest, "bad_request")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	mux.HandleFunc("GET /v1/impact", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.ImpactOptIn())
	})
	mux.HandleFunc("/v1/impact/practice", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Methods", "POST")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		case http.MethodPost:
		default:
			writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed")
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			writeErr(w, http.StatusUnsupportedMediaType, "json_only")
			return
		}
		var in struct {
			Days []PracticeDay `json:"days"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 256<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil || len(in.Days) > 31 {
			writeErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		switch err := a.AddPractice(in.Days); {
		case errors.Is(err, ErrNotOptedIn):
			writeErr(w, http.StatusConflict, "not_opted_in")
		case err != nil:
			writeErr(w, http.StatusBadRequest, "bad_request")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
	mux.HandleFunc("GET /v1/today", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, a.Today())
	})
	mux.HandleFunc("GET /v1/id", func(w http.ResponseWriter, r *http.Request) {
		h := a.Head()
		writeJSON(w, map[string]any{
			"device_id": a.DeviceID(), "fingerprint": record.Fingerprint(a.DeviceID()),
			"seat": a.Conf.Seat, "school": a.Conf.School, "records": h.Seq, "last_date": h.Date,
		})
	})
	return guard(mux)
}

// guard allows only loopback Host names and, from a browser, the shell's
// origin.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			writeErr(w, http.StatusMisdirectedRequest, "forbidden_host")
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			if !shellOrigins[o] {
				writeErr(w, http.StatusForbidden, "forbidden_origin")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
