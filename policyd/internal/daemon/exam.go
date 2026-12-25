// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// The exam agent's exam (docs/contracts.md, "School lab exam mode"): the
// agent sends POST /v1/exam on the admin socket and again every 30 seconds
// while the exam runs. An exam not sent again for ExamKeep ends, so an agent
// that stopped never leaves the computer in exam mode. Nothing is stored:
// after a restart the agent sends it again.
const (
	ExamKeep     = 2 * time.Minute
	maxExamSites = 200
	maxExamApps  = 50
)

var examID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

type examRuntime struct {
	s         *policy.ExamSession
	sites     []string
	seen      time.Duration // boot clock
	appliedAt time.Time
}

// ExamResponse is POST /v1/exam's answer.
type ExamResponse struct {
	Exam ExamState `json:"exam"`
}

// ExamState is the exam as policyd applies it.
type ExamState struct {
	Active    bool   `json:"active"`
	ExamID    string `json:"exam_id"`
	AppliedAt string `json:"applied_at"`
}

func (d *Daemon) postExam(_ http.ResponseWriter, r *http.Request, admin bool) (any, error) {
	if !admin {
		return nil, fail(http.StatusForbidden, "admin_only")
	}
	var req struct {
		Active      bool     `json:"active"`
		ExamID      string   `json:"exam_id"`
		StartURL    string   `json:"start_url"`
		Sites       []string `json:"sites"`
		Apps        []string `json:"apps"`
		Printing    bool     `json:"printing"`
		Screenshots bool     `json:"screenshots"`
		Clipboard   bool     `json:"clipboard"`
		USBStorage  bool     `json:"usb_storage"`
		Downloads   bool     `json:"downloads"`
	}
	if err := decode(r, &req); err != nil {
		return nil, err
	}
	var sites []string
	if req.Active {
		if !examID.MatchString(req.ExamID) || !examURL(req.StartURL) ||
			len(req.Sites) > maxExamSites || len(req.Apps) > maxExamApps {
			return nil, fail(http.StatusBadRequest, "bad_exam")
		}
		for _, s := range req.Sites {
			n, ok := policy.NormalizeSite(s)
			if !ok {
				return nil, fail(http.StatusBadRequest, "bad_exam")
			}
			if !slices.Contains(sites, n) {
				sites = append(sites, n)
			}
		}
		for _, a := range req.Apps {
			if !policy.ValidApp(a) {
				return nil, fail(http.StatusBadRequest, "bad_exam")
			}
		}
	} else if req.ExamID != "" && !examID.MatchString(req.ExamID) {
		return nil, fail(http.StatusBadRequest, "bad_exam")
	}
	d.mu.Lock()
	now := d.nowLocked()
	if req.Active {
		changed := d.exam.s == nil || d.exam.s.ID != req.ExamID
		d.exam.s = &policy.ExamSession{
			ID: req.ExamID, StartURL: req.StartURL, Apps: slices.Clone(req.Apps),
			Printing: req.Printing, Screenshots: req.Screenshots, Clipboard: req.Clipboard,
		}
		d.exam.sites = sites
		d.exam.seen = d.bootLocked()
		if changed {
			d.cfg.Log.Info("exam started", "exam", req.ExamID)
		}
	} else if d.exam.s != nil {
		d.cfg.Log.Info("exam ended", "exam", d.exam.s.ID)
		d.exam.s = nil
	}
	d.mu.Unlock()
	// Answered once applied: the browser policy and the rest are written
	// before the agent hears back.
	d.Tick(r.Context())
	d.mu.Lock()
	defer d.mu.Unlock()
	d.exam.appliedAt = now
	return ExamResponse{Exam: ExamState{
		Active: d.examLocked() != nil, ExamID: req.ExamID,
		AppliedAt: now.UTC().Format(time.RFC3339),
	}}, nil
}

// examURL: an http(s) address with a host and no user name.
func examURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= 2048 && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

// examLocked is the running exam, nil if none (or not sent again for
// ExamKeep).
func (d *Daemon) examLocked() *policy.ExamSession {
	if d.exam.s == nil {
		return nil
	}
	if age := d.bootLocked() - d.exam.seen; age < 0 || age >= ExamKeep {
		d.cfg.Log.Info("exam not renewed, ended", "exam", d.exam.s.ID)
		d.exam.s = nil
		return nil
	}
	return d.exam.s
}

// examPolicy puts the exam on top of p.
func examPolicy(p policy.Policy, e *policy.ExamSession, sites []string) policy.Policy {
	p.ExamMode = true
	p.Exam = e
	p.ExamSites = sites
	p.AllowedApps = append([]string{policy.BrowserApp}, e.Apps...)
	p.AllowedSitesOnly = false
	return p
}
