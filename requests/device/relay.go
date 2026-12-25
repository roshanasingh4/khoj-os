// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// Device endpoint prefixes on the two kinds of dashboard.
const (
	DashboardPrefix = "/api/devices/requests"
	SchoolPrefix    = "/api/school/v1/devices/requests"
)

// target is the dashboard that decides a request: the school for teacher
// and admin requests, the parent dashboard for the parent's.
func target(role requests.Role) string {
	if role == requests.RoleParent {
		return "dashboard"
	}
	return "school"
}

func (l Links) For(t string) (*Link, string) {
	if t == "school" {
		return l.School, SchoolPrefix
	}
	return l.Dashboard, DashboardPrefix
}

type serverError struct {
	status int
	body   requests.Error
}

func (e *serverError) Error() string { return "server: " + e.body.Code }

// call posts body to the dashboard and decodes the answer into out.
func (s *Service) call(ctx context.Context, l *Link, path string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(l.URL, "/")+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+l.Token)
	res, err := s.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		e := &serverError{status: res.StatusCode}
		_ = json.Unmarshal(data, &e.body)
		if e.body.Code == "" {
			e.body.Code = http.StatusText(res.StatusCode)
		}
		return e
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// fromServer copies the server's view of a request into the local copy.
func fromServer(r *Local, f requests.ForDevice) {
	if f.Version < r.Version {
		return
	}
	r.Version = f.Version
	r.Approver = f.Approver
	r.ExpiresAt = f.ExpiresAt
	if r.State == requests.Pending || r.State == requests.Expired {
		r.State = f.State
		r.DecidedAt, r.DecidedBy = f.DecidedAt, f.DecidedBy
	}
}

// send gives a queued request to its approver's dashboard.
func (s *Service) send(ctx context.Context, links Links, r Local) {
	t := target(r.Approver)
	l, prefix := links.For(t)
	if l == nil {
		// Nobody to send it to: a grown-up answers on this computer.
		s.update(r.ID, func(x *Local) { x.Relay, x.Target = RelayLocal, "" })
		return
	}
	var out struct {
		Request requests.ForDevice `json:"request"`
	}
	err := s.call(ctx, l, prefix, r.Ask, &out)
	var se *serverError
	switch {
	case err == nil:
		s.update(r.ID, func(x *Local) {
			x.Relay, x.Target, x.RelayError = RelaySent, t, ""
			fromServer(x, out.Request)
		})
	case errors.As(err, &se) && se.status == http.StatusUnauthorized:
		s.update(r.ID, func(x *Local) { x.Relay, x.RelayError = RelayLocal, "" })
	case errors.As(err, &se) && se.status == http.StatusNotFound:
		// This dashboard has no Requests yet.
		s.update(r.ID, func(x *Local) { x.Relay, x.RelayError = RelayLocal, "" })
	case errors.As(err, &se) && (se.status == http.StatusTooManyRequests || se.status >= 500):
		s.update(r.ID, func(x *Local) { x.RelayError = se.body.Code })
	case errors.As(err, &se):
		// Refused for good (exam mode on the school's side, a bad request).
		s.update(r.ID, func(x *Local) {
			x.Relay, x.RelayError, x.State, x.DecidedAt = RelayRefused, se.body.Code, requests.Cancelled, s.cfg.Now().UTC()
			x.DecidedReported = true
		})
	default:
		s.update(r.ID, func(x *Local) { x.RelayError = "offline" })
	}
	s.cfg.Log.Info("request sent", "kind", r.Kind, "target", t, "ok", err == nil)
}

// poll holds a long poll open to one dashboard while requests wait there.
func (s *Service) poll(ctx context.Context, t string) {
	backoff := 5 * time.Second
	for ctx.Err() == nil && s.waitingOn(t) {
		l, prefix := s.links(ctx).For(t)
		if l == nil {
			return
		}
		versions := map[string]int64{}
		s.mu.Lock()
		for _, r := range s.reqs {
			if r.Target == t && r.Relay == RelaySent && r.State == requests.Pending {
				versions[r.ID] = r.Version
			}
		}
		s.mu.Unlock()
		var out struct {
			Requests []requests.ForDevice `json:"requests"`
		}
		err := s.call(ctx, l, prefix+"/poll", map[string]any{"wait": s.cfg.PollWait, "versions": versions}, &out)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, time.Minute)
			continue
		}
		backoff = 5 * time.Second
		decided := false
		s.mu.Lock()
		for _, f := range out.Requests {
			if r := s.findLocked(f.ID); r != nil && r.Target == t {
				was := r.State
				fromServer(r, f)
				if was == requests.Pending && r.State.Final() {
					decided = true
					r.DecidedReported = true // the server decided it
				}
			}
		}
		s.saveLocked()
		s.mu.Unlock()
		if decided {
			s.wake() // apply at once
		}
	}
}

// reportDecision tells the dashboard about a cancel or a decision made on
// this computer.
func (s *Service) reportDecision(ctx context.Context, links Links, r Local) {
	l, prefix := links.For(r.Target)
	if l == nil {
		return
	}
	var err error
	path := prefix + "/" + r.ID
	switch {
	case r.State == requests.Cancelled:
		err = s.call(ctx, l, path+"/cancel", struct{}{}, nil)
	case r.DecidedBy != nil && r.DecidedBy.Via == requests.ViaComputer:
		err = s.call(ctx, l, path+"/decided", map[string]any{"state": r.State, "role": r.DecidedBy.Role, "at": r.DecidedAt}, nil)
	default:
		err = nil // expired: the server expires it too
	}
	var se *serverError
	if err == nil || errors.As(err, &se) && se.status < 500 && se.status != http.StatusTooManyRequests {
		s.update(r.ID, func(x *Local) { x.DecidedReported = true })
	}
}

func (s *Service) reportApplied(ctx context.Context, links Links, r Local) {
	l, prefix := links.For(r.Target)
	if l == nil {
		return
	}
	err := s.call(ctx, l, prefix+"/"+r.ID+"/applied", map[string]string{"result": r.Applied, "error": r.ApplyError}, nil)
	var se *serverError
	if err == nil || errors.As(err, &se) && se.status < 500 && se.status != http.StatusTooManyRequests {
		s.update(r.ID, func(x *Local) { x.AppliedReported = true })
	}
}
