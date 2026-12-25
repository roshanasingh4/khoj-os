// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
)

// PolicyState is the part of khoj-policyd's GET /v1/state the store uses.
type PolicyState struct {
	Onboarded  bool `json:"onboarded"`
	NowAllowed bool `json:"now_allowed"`
	Linked     bool `json:"linked"`
	School     *struct {
		Host string `json:"host"` // host[:port] of the school server this computer enrolled with
	} `json:"school"`
	Policy struct {
		InstallAllowed bool     `json:"install_allowed"`
		AllowedApps    []string `json:"allowed_apps"`
		ExamMode       bool     `json:"exam_mode"`
	} `json:"policy"`
}

// Approved reports whether a guardian allowed this app in the policy (allowed_apps).
func (p *PolicyState) Approved(app string) bool { return slices.Contains(p.Policy.AllowedApps, app) }

// denial is a refused write, with the status and body to send.
type denial struct {
	status int
	code   string
	body   []byte      // passed on as is (policyd's PIN errors), instead of code
	hdr    http.Header // Retry-After from policyd
}

func (d *denial) Error() string { return d.code }

func refuse(status int, code string) *denial { return &denial{status: status, code: code} }

var errPolicyd = errors.New("policyd unreachable")

func (s *Server) policyGet(ctx context.Context) (*PolicyState, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.Policyd+"/v1/state", nil)
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errPolicyd, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s", errPolicyd, res.Status)
	}
	var st PolicyState
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&st); err != nil {
		return nil, fmt.Errorf("%w: %v", errPolicyd, err)
	}
	return &st, nil
}

// policydPost sends a JSON write to khoj-policyd. It returns the status, body and headers.
func (s *Server) policydPost(ctx context.Context, path string, v any) (int, []byte, http.Header, error) {
	b, _ := json.Marshal(v)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.Policyd+path, bytes.NewReader(b))
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, body, res.Header, nil
}

// checkPIN asks khoj-policyd (POST /v1/pin/check, which counts towards its wrong-PIN limit).
func (s *Server) checkPIN(ctx context.Context, pin string) *denial {
	code, body, hdr, err := s.policydPost(ctx, "/v1/pin/check", map[string]string{"guardian_pin": pin})
	if err != nil {
		return refuse(http.StatusServiceUnavailable, "policy_unavailable")
	}
	if code == http.StatusNoContent || code == http.StatusOK {
		return nil
	}
	if code < 400 || len(body) == 0 || !json.Valid(body) {
		return refuse(http.StatusForbidden, "pin_wrong")
	}
	return &denial{status: code, body: body, hdr: hdr}
}

// authorize decides whether app may be installed or removed now. The order matters: the catalog first (only
// allowlisted apps, ever), then the policy (fail closed when khoj-policyd can't be reached), then the guardian.
//   - install_allowed: anyone at the computer may install and remove catalog apps;
//   - an app in allowed_apps was approved by a guardian (on the dashboard), so it may be installed;
//   - otherwise the guardian PIN is needed, checked by khoj-policyd.
func (s *Server) authorize(ctx context.Context, app, action, pin string) *denial {
	if s.catalog.App(app) == nil {
		return refuse(http.StatusForbidden, "not_allowlisted")
	}
	st, err := s.policyGet(ctx)
	if err != nil {
		s.log.Warn("policy check failed; refusing", "err", err)
		return refuse(http.StatusServiceUnavailable, "policy_unavailable")
	}
	if !st.NowAllowed {
		return refuse(http.StatusForbidden, "time_over")
	}
	if st.Policy.ExamMode {
		return refuse(http.StatusForbidden, "exam_mode")
	}
	if st.Policy.InstallAllowed {
		return nil
	}
	if action == "install" && st.Approved(app) {
		return nil
	}
	if pin == "" {
		return refuse(http.StatusForbidden, "install_locked")
	}
	return s.checkPIN(ctx, pin)
}

// authorizeApproved is the check before installing an app whose request was approved: the catalog, and the
// policy's time and exam rules (the approval stands in for install_allowed and the PIN).
func (s *Server) authorizeApproved(ctx context.Context, app string) *denial {
	if s.catalog.App(app) == nil {
		return refuse(http.StatusForbidden, "not_allowlisted")
	}
	st, err := s.policyGet(ctx)
	switch {
	case err != nil:
		return refuse(http.StatusServiceUnavailable, "policy_unavailable")
	case !st.NowAllowed:
		return refuse(http.StatusForbidden, "time_over")
	case st.Policy.ExamMode:
		return refuse(http.StatusForbidden, "exam_mode")
	}
	return nil
}
