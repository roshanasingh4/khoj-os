// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package collector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
)

// LAN is the API lab computers send to, on the lab network (port 8762):
//
//	GET  /v1/head?device=<id>   {"seq": n, "hash": "..."}: what is held
//	POST /v1/records            day records, one JSON line each
//	POST /v1/status             one status record
//
// Only private, link-local and loopback addresses may use it. Nothing here
// reads records back out: the bundle leaves only through the hub's page,
// an upload, or the command line.
func (c *Collector) LAN() http.Handler {
	lim := &rate{max: 120, window: time.Minute, hits: map[string][]time.Time{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/head", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("device")
		if !reID.MatchString(id) {
			jsonErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		seq, hash := c.Head(id)
		writeJSON(w, map[string]any{"seq": seq, "hash": hash})
	})
	mux.HandleFunc("POST /v1/records", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20+1))
		if err != nil || len(body) > 2<<20 {
			jsonErr(w, http.StatusRequestEntityTooLarge, "too_large")
			return
		}
		var lines [][]byte
		for _, l := range bytes.Split(body, []byte("\n")) {
			if l = bytes.TrimSpace(l); len(l) > 0 {
				lines = append(lines, l)
			}
		}
		if len(lines) > 1000 {
			jsonErr(w, http.StatusRequestEntityTooLarge, "too_many")
			return
		}
		acc, rej, err := c.Add(lines)
		if err != nil {
			c.logf("storing records: %v", err)
			jsonErr(w, http.StatusInternalServerError, "store_failed")
			return
		}
		var head int64
		if len(lines) > 0 {
			if e, err := parseFirst(lines); err == nil {
				head, _ = c.Head(e)
			}
		}
		if rej == nil {
			rej = []Result{}
		}
		writeJSON(w, map[string]any{"accepted": acc, "seq": head, "rejected": rej})
	})
	mux.HandleFunc("GET /v1/impact/opt-in", func(w http.ResponseWriter, r *http.Request) {
		if !c.ImpactOn() {
			jsonErr(w, http.StatusNotFound, "no_impact_inbox")
			return
		}
		out := map[string]any{"opt_in": false}
		if c.ImpactOptedIn() {
			out = map[string]any{"opt_in": true, "school": c.School.Code}
		}
		writeJSON(w, out)
	})
	mux.HandleFunc("GET /v1/impact/head", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("device")
		if !c.ImpactOn() {
			jsonErr(w, http.StatusNotFound, "no_impact_inbox")
			return
		}
		if !reID.MatchString(id) {
			jsonErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		h := c.ImpactHeadOf(id)
		writeJSON(w, map[string]any{"seq": h.Seq, "hash": h.Hash})
	})
	mux.HandleFunc("POST /v1/impact", func(w http.ResponseWriter, r *http.Request) {
		if !c.ImpactOn() {
			jsonErr(w, http.StatusNotFound, "no_impact_inbox")
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20+1))
		if err != nil || len(body) > 2<<20 {
			jsonErr(w, http.StatusRequestEntityTooLarge, "too_large")
			return
		}
		var lines [][]byte
		for _, l := range bytes.Split(body, []byte("\n")) {
			if l = bytes.TrimSpace(l); len(l) > 0 {
				lines = append(lines, l)
			}
		}
		if len(lines) > 1000 {
			jsonErr(w, http.StatusRequestEntityTooLarge, "too_many")
			return
		}
		acc, rej, err := c.AddImpact(lines)
		if errors.Is(err, ErrNotOptedIn) {
			jsonErr(w, http.StatusConflict, "not_opted_in")
			return
		}
		if err != nil {
			c.logf("storing impact records: %v", err)
			jsonErr(w, http.StatusInternalServerError, "store_failed")
			return
		}
		if rej == nil {
			rej = []Result{}
		}
		writeJSON(w, map[string]any{"accepted": acc, "rejected": rej})
	})
	mux.HandleFunc("POST /v1/status", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			jsonErr(w, http.StatusBadRequest, "bad_request")
			return
		}
		if err := c.AddStatus(bytes.TrimSpace(body)); err != nil {
			jsonErr(w, http.StatusBadRequest, "bad_record")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		denied := false
		for _, n := range c.Deny {
			denied = denied || (ip != nil && n.Contains(ip))
		}
		if ip == nil || denied || !(ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) {
			jsonErr(w, http.StatusForbidden, "forbidden")
			return
		}
		if !lim.allow(host) {
			w.Header().Set("Retry-After", "60")
			jsonErr(w, http.StatusTooManyRequests, "rate_limited")
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func parseFirst(lines [][]byte) (string, error) {
	var e struct {
		Body struct {
			DeviceID string `json:"device_id"`
		} `json:"body"`
	}
	err := json.Unmarshal(lines[0], &e)
	return e.Body.DeviceID, err
}

type rate struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func (l *rate) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	h := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			h = append(h, t)
		}
	}
	if len(h) >= l.max {
		l.hits[key] = h
		return false
	}
	l.hits[key] = append(h, now)
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`+"\n", msg)
}

// Upload sends what the district server does not have yet.
func (c *Collector) Upload(ctx context.Context, server, token string) (UploadState, error) {
	st := UploadState{At: c.now(), Server: server}
	data, heads, n, err := c.Bundle("", c.Marks())
	if err != nil {
		return st, err
	}
	st.New = n
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server+"/api/v1/bundles", bytes.NewReader(data))
	if err != nil {
		return st, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/gzip")
	resp, err := (&http.Client{Timeout: 2 * time.Minute}).Do(req)
	if err != nil {
		st.Error = "offline"
		_ = c.SetMarks(nil, st)
		return st, err
	}
	defer resp.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		st.Error = fmt.Sprintf("%s %s", resp.Status, bytes.TrimSpace(msg))
		_ = c.SetMarks(nil, st)
		return st, fmt.Errorf("upload: %s", st.Error)
	}
	st.OK = true
	return st, c.SetMarks(heads, st)
}
