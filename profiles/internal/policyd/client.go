// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package policyd is the small khoj-policyd client khoj-profiles needs: the
// device state (with the device policy) and the guardian PIN check. It uses
// the public HTTP API on 127.0.0.1:8731, never the admin socket, so a PIN
// check counts towards policyd's wrong-PIN limit.
package policyd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/roshanasingh4/khoj-os/profiles/internal/sched"
)

// Policy holds the device policy fields khoj-profiles uses. Raw is the whole
// policy object as policyd sent it.
type Policy struct {
	RunHours          []sched.Range   `json:"run_hours"`
	DailyLimitMinutes *int            `json:"daily_limit_minutes"`
	AllowedApps       []string        `json:"allowed_apps"`
	ExamMode          bool            `json:"exam_mode"`
	Profiles          json.RawMessage `json:"profiles,omitempty"` // docs/contracts.md "Family profiles"
	Rota              json.RawMessage `json:"rota,omitempty"`
	Raw               json.RawMessage `json:"-"`
}

// State is the part of GET /v1/state khoj-profiles uses.
type State struct {
	Onboarded     bool    `json:"onboarded"`
	Linked        bool    `json:"linked"`
	Language      string  `json:"language"`
	NowAllowed    bool    `json:"now_allowed"`
	BlockedReason *string `json:"blocked_reason"`
	Policy        Policy  `json:"policy"`
}

// Error is an error answer from policyd.
type Error struct {
	Status       int
	Code         string
	AttemptsLeft *int
	RetryAfter   int
}

func (e *Error) Error() string { return fmt.Sprintf("policyd: %d %s", e.Status, e.Code) }

// Client talks to policyd.
type Client struct {
	Base string // http://127.0.0.1:8731
	HTTP *http.Client
}

// New makes a client.
func New(base string) *Client {
	return &Client{Base: base, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// State reads GET /v1/state.
func (c *Client) State(ctx context.Context) (*State, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/v1/state", nil)
	if err != nil {
		return nil, err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, decodeError(res, b)
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, err
	}
	var raw struct {
		Policy json.RawMessage `json:"policy"`
	}
	if json.Unmarshal(b, &raw) == nil {
		st.Policy.Raw = raw.Policy
	}
	return &st, nil
}

// CheckPIN asks POST /v1/pin/check. nil means the PIN is right.
func (c *Client) CheckPIN(ctx context.Context, pin string) error {
	body, _ := json.Marshal(map[string]string{"guardian_pin": pin})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/v1/pin/check", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	// PBKDF2 with 600,000 iterations is slow on old PCs.
	hc := *c.HTTP
	hc.Timeout = 30 * time.Second
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode == http.StatusNoContent || res.StatusCode == http.StatusOK {
		return nil
	}
	return decodeError(res, b)
}

func decodeError(res *http.Response, b []byte) error {
	var e struct {
		Error        string `json:"error"`
		AttemptsLeft *int   `json:"attempts_left"`
		RetryAfter   int    `json:"retry_after"`
	}
	json.Unmarshal(b, &e)
	if e.Error == "" {
		e.Error = "policyd_error"
	}
	if e.RetryAfter == 0 {
		e.RetryAfter, _ = strconv.Atoi(res.Header.Get("Retry-After"))
	}
	return &Error{Status: res.StatusCode, Code: e.Error, AttemptsLeft: e.AttemptsLeft, RetryAfter: e.RetryAfter}
}
