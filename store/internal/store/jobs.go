// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"time"
)

// Job is one install or removal. Jobs run one at a time, in order.
type Job struct {
	ID         string     `json:"id"`
	App        string     `json:"app"`
	Action     string     `json:"action"` // install, remove
	Source     string     `json:"source"` // internet, usb, hub (installs)
	State      string     `json:"state"`  // queued, running, done, failed, cancelled
	Phase      string     `json:"phase"`  // waiting, preparing, copying, downloading, installing, removing
	Percent    float64    `json:"percent"`
	BytesDone  int64      `json:"bytes_done"`
	BytesTotal int64      `json:"bytes_total"`
	Error      string     `json:"error,omitempty"`
	RequestID  string     `json:"request_id,omitempty"`
	Created    time.Time  `json:"created"`
	Ended      *time.Time `json:"ended,omitempty"`

	remote   string // the app's remote
	sideload string // a local repository (USB stick)
	hubURL   string // a school hub's create-usb folder, mirrored first
	cancel   context.CancelFunc
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func finished(state string) bool { return state == "done" || state == "failed" || state == "cancelled" }

// enqueue adds a job unless the same app already has one waiting or running. It returns a copy of the job (new or
// already there), taken under the lock: the worker changes the job itself while it runs.
func (s *Server) enqueue(j *Job) (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.jobs {
		if o.App == j.App && !finished(o.State) {
			return *o, false
		}
	}
	j.ID, j.State, j.Phase, j.Created = newID(), "queued", "waiting", time.Now()
	if a := s.catalog.App(j.App); a != nil {
		j.remote = a.Remote
	}
	s.jobs = append(s.jobs, j)
	if len(s.jobs) > 40 {
		// Keep the newest finished jobs only.
		kept := s.jobs[:0]
		for i, o := range s.jobs {
			if !finished(o.State) || i >= len(s.jobs)-20 {
				kept = append(kept, o)
			}
		}
		s.jobs = kept
	}
	select {
	case s.queue <- j:
	default:
		j.State, j.Error = "failed", "busy"
		now := time.Now()
		j.Ended = &now
	}
	return *j, true
}

// jobsCopy returns a snapshot of the jobs for the API.
func (s *Server) jobsCopy() []Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		out = append(out, *j)
	}
	return out
}

func (s *Server) cancelJob(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if j.ID != id || finished(j.State) {
			continue
		}
		if j.cancel != nil {
			j.cancel()
		} else {
			j.State, j.Error = "cancelled", ""
			now := time.Now()
			j.Ended = &now
		}
		return true
	}
	return false
}

// worker runs queued jobs one after another until ctx ends.
func (s *Server) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-s.queue:
			s.run(ctx, j)
		}
	}
}

func (s *Server) update(j *Job, f func(*Job)) {
	s.mu.Lock()
	f(j)
	s.mu.Unlock()
}

func (s *Server) run(parent context.Context, j *Job) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	s.mu.Lock()
	if j.State != "queued" { // cancelled while waiting
		s.mu.Unlock()
		return
	}
	j.State, j.Phase, j.cancel = "running", "preparing", cancel
	s.mu.Unlock()
	s.log.Info("job", "id", j.ID, "action", j.Action, "app", j.App, "source", j.Source)

	code, msg := "", ""
	progress := func(ev helperEvent) {
		s.update(j, func(j *Job) {
			if ev.Phase != "" {
				j.Phase = ev.Phase
			}
			j.Percent, j.BytesDone, j.BytesTotal = ev.Percent, ev.BytesDone, ev.BytesTotal
		})
	}
	switch j.Action {
	case "install":
		args := []string{"install", j.App, "--remote", j.remote}
		repo := j.sideload
		if j.hubURL != "" {
			s.update(j, func(j *Job) { j.Phase = "copying" })
			var err error
			if repo, err = s.mirrorHub(ctx, j.hubURL, s.catalog.Remote(j.remote).CollectionID, j.App); err != nil {
				code, msg = "hub_failed", err.Error()
				if ctx.Err() != nil {
					code = "cancelled"
				}
			}
			defer os.RemoveAll(s.hubDir())
		}
		if code == "" {
			if repo != "" {
				args = append(args, "--sideload", repo)
			}
			code, msg = s.runHelper(ctx, progress, args...)
		}
	case "remove":
		s.update(j, func(j *Job) { j.Phase = "removing" })
		code, msg = s.runHelper(ctx, progress, "uninstall", j.App)
	}
	if code == "already_installed" || (code == "not_installed" && j.Action == "remove") {
		code = ""
	}
	s.refreshInstalled(parent)
	now := time.Now()
	s.update(j, func(j *Job) {
		j.cancel, j.Ended = nil, &now
		switch code {
		case "":
			j.State, j.Percent, j.Phase = "done", 100, ""
		case "cancelled":
			j.State, j.Phase = "cancelled", ""
		default:
			j.State, j.Error, j.Phase = "failed", code, ""
		}
	})
	if code != "" && code != "cancelled" {
		s.log.Warn("job failed", "id", j.ID, "app", j.App, "code", code, "detail", msg)
	} else {
		s.log.Info("job finished", "id", j.ID, "state", j.State)
	}
	if j.RequestID != "" {
		s.requestJobDone(j.RequestID, code)
	}
}

// refreshInstalled updates the cached list of installed apps and runtimes.
func (s *Server) refreshInstalled(ctx context.Context) {
	in, err := s.listInstalled(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.log.Warn("listing installed apps failed", "err", err)
		s.flatpakOK = false
		return
	}
	s.flatpakOK = true
	s.installed = in
	s.installedAt = time.Now()
}
