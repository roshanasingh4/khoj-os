// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Request is a student's "Ask guardian" for one app. The request itself belongs to the requests service
// (requests/, docs/contracts.md): it decides who may approve it (a parent, a school admin or a teacher) and
// carries the answer. The store keeps only which requests it made and their last known state
// (/var/lib/khoj-store/requests.json), and installs an app only after its request is approved.
type Request struct {
	ID      string    `json:"id"`
	App     string    `json:"app"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	State   string    `json:"state"` // pending, approved, denied, installed, cancelled, expired

	// Installing is set while the approved install runs, so it is queued once.
	Installing bool `json:"installing,omitempty"`
}

const (
	maxPending   = 20
	keepFinished = 30 * 24 * time.Hour
)

func (s *Server) requestsPath() string { return filepath.Join(s.cfg.StateDir, "requests.json") }

func (s *Server) loadRequests() {
	b, err := os.ReadFile(s.requestsPath())
	if err != nil {
		return
	}
	var rs []*Request
	if json.Unmarshal(b, &rs) == nil {
		s.requests = rs
	}
}

// saveRequestsLocked writes the requests atomically. Call with s.mu held.
func (s *Server) saveRequestsLocked() {
	b, _ := json.MarshalIndent(s.requests, "", " ")
	tmp := s.requestsPath() + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		s.log.Warn("saving requests failed", "err", err)
		return
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, s.requestsPath())
	}
	if err != nil {
		s.log.Warn("saving requests failed", "err", err)
	}
}

func (s *Server) requestsCopy() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Request, 0, len(s.requests))
	for _, r := range s.requests {
		out = append(out, *r)
	}
	return out
}

func (s *Server) findRequestLocked(id string) *Request {
	for _, r := range s.requests {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// requestsCall sends one call to the requests service and decodes its JSON answer into out (if not nil).
func (s *Server) requestsCall(ctx context.Context, method, path string, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, s.cfg.Requests+path, body)
	if err != nil {
		return 0, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if out != nil && res.StatusCode < 300 {
		if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out); err != nil {
			return res.StatusCode, err
		}
	}
	return res.StatusCode, nil
}

// newRequest asks the requests service for an app install, or returns the request already open for that app.
func (s *Server) newRequest(ctx context.Context, app *App) (*Request, *denial) {
	s.mu.Lock()
	pending := 0
	for _, r := range s.requests {
		if r.State != "pending" && r.State != "approved" {
			continue
		}
		if r.App == app.ID {
			c := *r
			s.mu.Unlock()
			return &c, nil
		}
		pending++
	}
	s.mu.Unlock()
	if pending >= maxPending {
		return nil, refuse(http.StatusTooManyRequests, "too_many_requests")
	}
	var out struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	code, err := s.requestsCall(ctx, http.MethodPost, "/v1/requests",
		map[string]string{"kind": "app_install", "app": app.ID, "name": app.Name, "from": "khoj-store"}, &out)
	if err != nil || (code != http.StatusOK && code != http.StatusCreated) || out.ID == "" {
		s.log.Warn("the requests service did not take the request", "code", code, "err", err)
		if code == http.StatusTooManyRequests {
			return nil, refuse(http.StatusTooManyRequests, "too_many_requests")
		}
		return nil, refuse(http.StatusServiceUnavailable, "requests_unavailable")
	}
	if out.State == "" {
		out.State = "pending"
	}
	r := &Request{ID: out.ID, App: app.ID, Name: app.Name, Created: time.Now().UTC(), State: out.State}
	s.mu.Lock()
	s.requests = append(s.requests, r)
	s.saveRequestsLocked()
	c := *r
	s.mu.Unlock()
	return &c, nil
}

// cancelRequest takes a request back (the student changed their mind).
func (s *Server) cancelRequest(ctx context.Context, id string) (*Request, *denial) {
	s.mu.Lock()
	r := s.findRequestLocked(id)
	if r == nil {
		s.mu.Unlock()
		return nil, refuse(http.StatusNotFound, "not_found")
	}
	if r.State != "pending" {
		s.mu.Unlock()
		return nil, refuse(http.StatusConflict, "already_decided")
	}
	s.mu.Unlock()
	code, err := s.requestsCall(ctx, http.MethodPost, "/v1/requests/"+url.PathEscape(id)+"/cancel", map[string]string{}, nil)
	if err != nil || (code >= 300 && code != http.StatusNotFound) {
		return nil, refuse(http.StatusServiceUnavailable, "requests_unavailable")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r.State = "cancelled"
	s.saveRequestsLocked()
	c := *r
	return &c, nil
}

// requestJobDone records the outcome of the install an approval led to (code is empty when it worked) and tells the
// requests service, so the parent or teacher sees whether the app arrived. A failed install stays approved and is
// tried again at the next sync (for example once the computer is back online).
func (s *Server) requestJobDone(id, code string) {
	s.mu.Lock()
	if r := s.findRequestLocked(id); r != nil {
		r.Installing = false
		if code == "" {
			r.State = "installed"
		}
		s.saveRequestsLocked()
	}
	s.mu.Unlock()
	body := map[string]string{"result": "done"}
	if code != "" {
		body = map[string]string{"result": "failed", "error": code}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if st, err := s.requestsCall(ctx, http.MethodPost, "/v1/requests/"+url.PathEscape(id)+"/applied", body, nil); err != nil || st >= 300 {
		s.log.Warn("telling the requests service the install result failed", "id", id, "code", st, "err", err)
	}
}

// syncRequests runs in the background (and right after a request is made): it reads each open request's state
// from the requests service and installs the apps whose request was approved. An approved request still goes
// through the catalog, time and exam checks (authorizeApproved) before anything is installed.
func (s *Server) syncRequests(ctx context.Context) {
	now := time.Now()
	s.mu.Lock()
	kept := s.requests[:0]
	changed := false
	var open []Request
	for _, r := range s.requests {
		if r.State != "pending" && r.State != "approved" && now.Sub(r.Created) > keepFinished {
			changed = true
			continue
		}
		if r.State == "pending" || (r.State == "approved" && !r.Installing) {
			open = append(open, *r)
		}
		kept = append(kept, r)
	}
	s.requests = kept
	if changed {
		s.saveRequestsLocked()
	}
	s.mu.Unlock()

	for _, r := range open {
		state := r.State
		if r.State == "pending" {
			var out struct {
				State string `json:"state"`
			}
			code, err := s.requestsCall(ctx, http.MethodGet, "/v1/requests/"+url.PathEscape(r.ID), nil, &out)
			switch {
			case err != nil || code >= 500:
				continue // try again at the next tick
			case code == http.StatusNotFound:
				state = "expired"
			case code == http.StatusOK:
				switch out.State {
				case "pending", "approved", "denied", "cancelled", "expired":
					state = out.State
				}
			}
		}
		if state == "approved" {
			if d := s.authorizeApproved(ctx, r.App); d != nil {
				s.log.Info("approved install waits", "app", r.App, "reason", d.code)
				s.setRequestState(r.ID, state, false)
				continue
			}
			s.setRequestState(r.ID, state, true)
			s.enqueue(&Job{App: r.App, Action: "install", Source: "internet", RequestID: r.ID})
			continue
		}
		if state != r.State {
			s.setRequestState(r.ID, state, false)
		}
	}
}

func (s *Server) setRequestState(id, state string, installing bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.findRequestLocked(id); r != nil && (r.State != state || r.Installing != installing) {
		r.State, r.Installing = state, installing
		s.saveRequestsLocked()
	}
}

// requestForLocked returns a copy of the latest request for app worth showing, or nil.
func (s *Server) requestForLocked(app string) *Request {
	var best *Request
	for _, r := range s.requests {
		if r.App != app || (r.State != "pending" && r.State != "approved" && r.State != "denied") {
			continue
		}
		if best == nil || r.Created.After(best.Created) {
			best = r
		}
	}
	if best == nil {
		return nil
	}
	c := *best
	return &c
}
