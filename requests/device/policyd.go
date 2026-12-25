// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

// Policyd talks to khoj-policyd: its HTTP API on 127.0.0.1:8731 for the
// state and PIN checks (which count towards policyd's wrong-PIN limit), and
// its root-only admin socket to carry out what an approver approved.
type Policyd struct {
	HTTP     string // http://127.0.0.1:8731
	Socket   string // /run/khoj/policyd.sock
	StateDir string // /var/lib/khoj-policyd, for the link fallback
	web      *http.Client
	admin    *http.Client
}

// NewPolicyd returns a client.
func NewPolicyd(httpURL, socket, stateDir string) *Policyd {
	return &Policyd{HTTP: strings.TrimSuffix(httpURL, "/"), Socket: socket, StateDir: stateDir,
		web: &http.Client{Timeout: 5 * time.Second},
		admin: &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", socket)
			},
		}},
	}
}

// State is the part of khoj-policyd's GET /v1/state the Requests system
// reads. The ownership, policy_context, school and lab fields are modes'
// (docs/contracts.md); older policyd answers only "mode".
type State struct {
	Onboarded     bool            `json:"onboarded"`
	Mode          string          `json:"mode"`
	Language      string          `json:"language"`
	Linked        bool            `json:"linked"`
	DeviceName    string          `json:"device_name"`
	NowAllowed    bool            `json:"now_allowed"`
	BlockedReason *string         `json:"blocked_reason"`
	Ownership     string          `json:"ownership"`
	PolicyContext string          `json:"policy_context"`
	Policy        json.RawMessage `json:"policy"`
	School        *struct {
		Exam          bool `json:"exam"`
		InSchoolHours bool `json:"in_school_hours"`
		Enrolled      bool `json:"enrolled"`
	} `json:"school"`
	Lab *struct {
		Session *struct {
			StudentID string `json:"student_id"`
		} `json:"session"`
	} `json:"lab"`
	Clock struct {
		Now string `json:"now"`
	} `json:"clock"`
}

// Exam reports exam mode: the policy's exam_mode, the school's exam
// switch, or modes' "exam" context.
func (s *State) Exam() bool {
	var p struct {
		ExamMode bool `json:"exam_mode"`
	}
	_ = json.Unmarshal(s.Policy, &p)
	return p.ExamMode || s.PolicyContext == "exam" || (s.School != nil && s.School.Exam)
}

// Context is the Requests context of the computer now.
func (s *State) Context() requests.Context {
	o := s.Ownership
	if !requests.ValidOwnership(o) {
		o = requests.Family
		if s.Mode == "school" {
			o = requests.Lab
		}
	}
	c := requests.Context{Ownership: o, Exam: s.Exam()}
	if o != requests.Family {
		c.SchoolHours = s.PolicyContext == "school_hours" || (s.School != nil && s.School.InSchoolHours)
	}
	return c
}

// Profile is the lab student signed in, if any.
func (s *State) Profile() string {
	if s.Lab != nil && s.Lab.Session != nil {
		return strings.ToLower(s.Lab.Session.StudentID)
	}
	return ""
}

// APIError is an error answer from khoj-policyd, passed on as it is.
type APIError struct {
	Status int
	Body   map[string]any
}

func (e *APIError) Error() string { return fmt.Sprintf("policyd: %d %v", e.Status, e.Body["error"]) }

// Code is the error code.
func (e *APIError) Code() string { s, _ := e.Body["error"].(string); return s }

func (p *Policyd) do(ctx context.Context, c *http.Client, base, method, path string, body any, out any) (int, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, rd)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		e := &APIError{Status: res.StatusCode, Body: map[string]any{}}
		_ = json.Unmarshal(b, &e.Body)
		return res.StatusCode, e
	}
	if out != nil && len(bytes.TrimSpace(b)) > 0 {
		if err := json.Unmarshal(b, out); err != nil {
			return res.StatusCode, err
		}
	}
	return res.StatusCode, nil
}

// State reads GET /v1/state.
func (p *Policyd) State(ctx context.Context) (*State, error) {
	var s State
	if _, err := p.do(ctx, p.web, p.HTTP, http.MethodGet, "/v1/state", nil, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// CheckPIN checks a guardian PIN or the school admin's credentials with
// POST /v1/pin/check and returns whose they were. khoj-policyd answers 204
// (any PIN that may write) or, when it knows roles (modes), 200
// { "role": "guardian"|"parent"|"school_admin"|... }.
func (p *Policyd) CheckPIN(ctx context.Context, pin string, ownership string) (requests.Role, error) {
	var out struct {
		Role string `json:"role"`
	}
	if _, err := p.do(ctx, p.web, p.HTTP, http.MethodPost, "/v1/pin/check", map[string]string{"guardian_pin": pin}, &out); err != nil {
		return "", err
	}
	switch out.Role {
	case "school_admin", "root":
		return requests.RoleSchoolAdmin, nil
	case "parent":
		return requests.RoleParent, nil
	case "teacher", "lab_incharge":
		return requests.RoleTeacher, nil
	}
	// The guardian PIN: the parent's on a family computer; on a school
	// computer it is the lab in-charge's.
	if ownership == requests.Family {
		return requests.RoleParent, nil
	}
	return requests.RoleTeacher, nil
}

// Extend gives extra minutes now (admin socket, no PIN: the approver
// already decided).
func (p *Policyd) Extend(ctx context.Context, minutes int) error {
	_, err := p.do(ctx, p.admin, "http://localhost", http.MethodPost, "/v1/extend", map[string]int{"minutes": minutes}, nil)
	return err
}

// EditPolicy changes the local policy through the admin socket (only on a
// computer that is not linked: a linked computer gets its policy from the
// dashboard, which makes the same change there).
func (p *Policyd) EditPolicy(ctx context.Context, edit func(map[string]any) bool) error {
	st, err := p.State(ctx)
	if err != nil {
		return err
	}
	if st.Linked {
		return &APIError{Status: http.StatusConflict, Body: map[string]any{"error": "linked"}}
	}
	pol := map[string]any{}
	if err := json.Unmarshal(st.Policy, &pol); err != nil {
		return err
	}
	if !edit(pol) {
		return nil
	}
	_, err = p.do(ctx, p.admin, "http://localhost", http.MethodPut, "/v1/policy", map[string]any{"policy": pol}, nil)
	return err
}

// Link is where and how this computer reaches its dashboards.
type Link struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

// Links are the computer's parent dashboard and school links.
type Links struct {
	Dashboard *Link `json:"dashboard"`
	School    *Link `json:"school"`
}

// Links asks the admin socket (GET /v1/link/credentials, asked of
// policyd) and falls back to policyd's state files for the parent
// dashboard (state.json's dashboard_url and the device-token file).
func (p *Policyd) Links(ctx context.Context) (Links, error) {
	var l Links
	if _, err := p.do(ctx, p.admin, "http://localhost", http.MethodGet, "/v1/link/credentials", nil, &l); err == nil {
		return l, nil
	}
	if p.StateDir == "" {
		return Links{}, nil
	}
	b, rerr := os.ReadFile(filepath.Join(p.StateDir, "state.json"))
	if rerr != nil {
		return Links{}, nil
	}
	var st struct {
		Linked       bool   `json:"linked"`
		DashboardURL string `json:"dashboard_url"`
	}
	if json.Unmarshal(b, &st) != nil || !st.Linked || st.DashboardURL == "" {
		return Links{}, nil
	}
	tok, rerr := os.ReadFile(filepath.Join(p.StateDir, "device-token"))
	if rerr != nil || len(bytes.TrimSpace(tok)) == 0 {
		return Links{}, nil
	}
	return Links{Dashboard: &Link{URL: st.DashboardURL, Token: string(bytes.TrimSpace(tok))}}, nil
}
