// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dashboard talks to a self-hosted Khoj dashboard: the QR claim
// flow and device-policy endpoints in docs/contracts.md, and enrolment
// with a pairing code from the browser's dashboard protocol
// (docs/dashboard-protocol.md in khoj-browser).
package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// MaxBodyBytes is the largest reply read from a dashboard.
const MaxBodyBytes = 64 << 10

// Errors with a meaning for the caller.
var (
	ErrUnauthorized = errors.New("dashboard: device token unknown or revoked")
	ErrCodeInvalid  = errors.New("dashboard: pairing code unknown, expired or used")
	ErrRateLimited  = errors.New("dashboard: rate limited")
	ErrNotFound     = errors.New("dashboard: endpoint or claim not found")
	ErrBadURL       = errors.New("dashboard URL must be https:// (http:// only for localhost)")
	ErrBadCode      = errors.New("pairing code must be 8 characters")
)

// HTTPError is any other unexpected reply.
type HTTPError struct {
	Status int
	Code   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("dashboard: HTTP %d %s", e.Status, e.Code)
}

// Client calls a dashboard. The zero value is not usable; use New.
type Client struct {
	HTTP *http.Client
	// Version is sent as khoj_version when enrolling.
	Version string
	// OnTime, if set, is given the time from the Date header of every
	// reply that came over verified TLS (khoj-policyd's second time
	// source, after NTP). Set it before the client is used.
	OnTime func(time.Time)
}

// New returns a client with timeouts that does not follow redirects, so a
// device token is never sent anywhere but the dashboard the guardian chose.
func New(version string) *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout:   20 * time.Second,
			Transport: markedTransport(),
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		Version: version,
	}
}

// NormalizeURL checks a dashboard base URL typed by a guardian and returns
// it without a trailing slash. As in the browser, it must be https://, or
// http:// for loopback hosts (for testing). A path prefix is kept.
func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 2048 {
		return "", ErrBadURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", ErrBadURL
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	switch u.Scheme {
	case "https":
	case "http":
		if !IsLoopback(u.Hostname()) {
			return "", ErrBadURL
		}
	default:
		return "", ErrBadURL
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawPath = ""
	return u.String(), nil
}

// IsLoopback reports whether host is localhost or a loopback address.
func IsLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

const codeAlphabet = "ABCDEFGHJKMNPQRSTVWXYZ23456789"

// NormalizeCode reads a pairing code as the dashboard does: case does not
// matter, "-" and spaces are ignored.
func NormalizeCode(code string) (string, error) {
	var b strings.Builder
	for _, r := range strings.ToUpper(code) {
		if r == '-' || r == ' ' {
			continue
		}
		if !strings.ContainsRune(codeAlphabet, r) {
			return "", ErrBadCode
		}
		b.WriteRune(r)
	}
	if b.Len() != 8 {
		return "", ErrBadCode
	}
	return b.String(), nil
}

// Claim is the answer to POST /api/devices/claim/start.
type Claim struct {
	ClaimToken string    `json:"claim_token"`
	QRURL      string    `json:"qr_url"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// ErrBadQRURL is returned when the dashboard's qr_url is not on the
// dashboard the guardian chose.
var ErrBadQRURL = errors.New("dashboard: qr_url is not on this dashboard")

// ClaimStart starts the QR flow. The claim token stays on the device: the
// QR code carries the dashboard's separate link code (qr_url), so someone
// who photographs the screen cannot collect the device token.
func (c *Client) ClaimStart(ctx context.Context, base, deviceID, deviceName string) (*Claim, error) {
	var out Claim
	body := map[string]string{"device_id": deviceID, "device_name": deviceName}
	if _, err := c.do(ctx, http.MethodPost, base+"/api/devices/claim/start", "", "", body, &out); err != nil {
		return nil, err
	}
	if out.ClaimToken == "" || len(out.ClaimToken) > 512 {
		return nil, errors.New("dashboard: no claim token in reply")
	}
	if out.ExpiresAt.IsZero() {
		out.ExpiresAt = time.Now().Add(10 * time.Minute)
	}
	// The QR code must open the dashboard the guardian chose.
	b, _ := url.Parse(base)
	q, err := url.Parse(out.QRURL)
	if err != nil || q.Host != b.Host || (q.Scheme != "https" && q.Scheme != "http") {
		return nil, ErrBadQRURL
	}
	return &out, nil
}

// ClaimStatus is the answer to GET /api/devices/claim/status.
type ClaimStatus struct {
	State       string `json:"state"`
	DeviceToken string `json:"device_token"`
	DeviceID    string `json:"device_id"`
}

// ClaimState asks whether the parent has approved the device.
func (c *Client) ClaimState(ctx context.Context, base string, claim *Claim) (*ClaimStatus, error) {
	var out ClaimStatus
	u := base + "/api/devices/claim/status?c=" + url.QueryEscape(claim.ClaimToken)
	if _, err := c.do(ctx, http.MethodGet, u, "", "", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Enrollment is the answer to POST /api/v1/enroll.
type Enrollment struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
	ServerName  string `json:"server_name"`
}

// Enroll links the device with a pairing code (dashboard protocol v1).
func (c *Client) Enroll(ctx context.Context, base, code, deviceName string) (*Enrollment, error) {
	code, err := NormalizeCode(code)
	if err != nil {
		return nil, err
	}
	body := map[string]string{
		"pairing_code": code,
		"device_name":  deviceName,
		"platform":     "linux",
		"khoj_version": c.Version,
	}
	var out Enrollment
	if _, err := c.do(ctx, http.MethodPost, base+"/api/v1/enroll", "", "", body, &out); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrCodeInvalid
		}
		return nil, err
	}
	if out.DeviceToken == "" {
		return nil, errors.New("dashboard: no device token in reply")
	}
	return &out, nil
}

// Unenroll tells the dashboard to forget the device.
func (c *Client) Unenroll(ctx context.Context, base, token string) error {
	_, err := c.do(ctx, http.MethodPost, base+"/api/v1/unenroll", token, "", struct{}{}, nil)
	return err
}

// EraseDevice asks the dashboard to delete this computer and everything it
// holds about it (docs/contracts.md, "Guardian consent and erasure").
// ErrNotFound means the dashboard predates the endpoint.
func (c *Client) EraseDevice(ctx context.Context, base, token string) error {
	_, err := c.do(ctx, http.MethodPost, base+"/api/devices/erase", token, "", nil, nil)
	return err
}

// PolicyReply is the answer to GET /api/devices/policy.
type PolicyReply struct {
	NotModified bool
	Policy      policy.Policy
	ETag        string
	// GuardianPINHash, when the reply has one, replaces the computer's
	// guardian PIN: the parent reset it on the dashboard.
	GuardianPINHash string
}

// FetchPolicy gets the device policy, sending etag as If-None-Match.
func (c *Client) FetchPolicy(ctx context.Context, base, token, etag string) (*PolicyReply, error) {
	var raw json.RawMessage
	resp, err := c.do(ctx, http.MethodGet, base+"/api/devices/policy", token, etag, nil, &raw)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotModified {
		return &PolicyReply{NotModified: true, ETag: etag}, nil
	}
	p, err := policy.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("dashboard: %w", err)
	}
	var extra struct {
		GuardianPINHash string `json:"guardian_pin_hash"`
	}
	_ = json.Unmarshal(raw, &extra)
	h := extra.GuardianPINHash
	if !strings.HasPrefix(h, "pbkdf2-sha256$") || strings.Count(h, "$") != 3 || len(h) > 256 {
		h = ""
	}
	return &PolicyReply{Policy: p, ETag: resp.Header.Get("ETag"), GuardianPINHash: h}, nil
}

func redact(u string) string {
	if i := strings.IndexByte(u, '?'); i >= 0 {
		return u[:i] + "?..."
	}
	return u
}

// UsageDay is one day's total.
type UsageDay struct {
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
	// Apps is minutes per app id that day (optional; see commands.go).
	Apps map[string]int `json:"apps,omitempty"`
	// ClockChanges is how many times the clock was changed that day.
	ClockChanges int `json:"clock_changes,omitempty"`
	// SafetyAlerts: times the child asked for help (0 is left out, which
	// means 0). safety_events never leave the computer (finding C13).
	SafetyAlerts int `json:"safety_alerts,omitempty"`
	// TimeOver: a child reached the day's limit that day (no time of day).
	TimeOver bool `json:"time_over,omitempty"`
	// Practice is the day's maths practice totals (optional).
	Practice *Practice `json:"practice,omitempty"`
	// Reading is the day's reading coach totals, summed over everyone
	// (optional).
	Reading *Reading `json:"reading,omitempty"`
}

// Reading is a day's reading coach totals: nothing but these three
// numbers (no speed or accuracy; compliance C15).
type Reading struct {
	Sessions int `json:"sessions"`
	Minutes  int `json:"minutes"`
	Words    int `json:"words"`
}

// Practice is a day's maths practice totals, summed over everyone on the
// computer: nothing but these two numbers.
type Practice struct {
	Minutes        int `json:"minutes"`
	SkillsMastered int `json:"skills_mastered"`
}

// UpdateStatus is POST /api/devices/update-status (docs/contracts.md,
// "Update status on the dashboard"); the school's device endpoint takes the
// same body. CheckedAt is status.json's checked_at, left out when unknown.
type UpdateStatus struct {
	Schema        int     `json:"schema"`
	Channel       string  `json:"channel"`
	Version       *string `json:"version"`
	Commit        string  `json:"commit"`
	State         string  `json:"state"`
	StagedVersion *string `json:"staged_version"`
	UpdatedAt     string  `json:"updated_at"`
	CheckedAt     *string `json:"checked_at,omitempty"`
}

// ReportUpdateStatus sends the computer's OS version and update state.
func (c *Client) ReportUpdateStatus(ctx context.Context, base, token string, u UpdateStatus) error {
	_, err := c.do(ctx, http.MethodPost, base+"/api/devices/update-status", token, "", u, nil)
	return err
}

// ProfileUsage is one family profile's minutes per day (optional in the
// report; docs/contracts.md, "Family profiles").
type ProfileUsage struct {
	ID   string       `json:"id"`
	Name string       `json:"name"`
	Kind string       `json:"kind"`
	Days []ProfileDay `json:"days"`
}

// ProfileDay is a profile's minutes on one date.
type ProfileDay struct {
	Date    string `json:"date"`
	Minutes int    `json:"minutes"`
	// Reading is that profile's reading coach totals (optional).
	Reading *Reading `json:"reading,omitempty"`
}

// ReportUsage sends daily minute totals, and nothing else; profiles, when
// there are any, are each family profile's minutes per day.
func (c *Client) ReportUsage(ctx context.Context, base, token string, days []UsageDay, profiles []ProfileUsage) error {
	body := map[string]any{"schema": 1, "days": days}
	if len(profiles) > 0 {
		body["profiles"] = profiles
	}
	_, err := c.do(ctx, http.MethodPost, base+"/api/devices/usage", token, "", body, nil)
	return err
}

func (c *Client) do(ctx context.Context, method, u, token, etag string, in, out any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		// Drop the query (it can hold the claim token) from the error,
		// which ends up in the journal.
		var ue *url.Error
		if errors.As(err, &ue) {
			return nil, fmt.Errorf("dashboard: %s %s: %w", method, redact(u), ue.Err)
		}
		return nil, err
	}
	defer resp.Body.Close()
	c.noteTime(resp)
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxBodyBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxBodyBytes {
		return nil, errors.New("dashboard: reply too large")
	}
	switch {
	case resp.StatusCode == http.StatusNotModified:
		return resp, nil
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		if out != nil && resp.StatusCode != http.StatusNoContent {
			if err := json.Unmarshal(data, out); err != nil {
				return nil, fmt.Errorf("dashboard: bad reply: %w", err)
			}
		}
		return resp, nil
	}
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(data, &e)
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return nil, ErrUnauthorized
	case http.StatusTooManyRequests:
		return nil, ErrRateLimited
	case http.StatusNotFound, http.StatusGone:
		if e.Error == "code_invalid" {
			return nil, ErrCodeInvalid
		}
		return nil, ErrNotFound
	}
	return nil, &HTTPError{Status: resp.StatusCode, Code: e.Error}
}

// noteTime passes the Date of a reply that came over verified TLS to OnTime.
// Date has whole seconds, so half a second is added.
func (c *Client) noteTime(resp *http.Response) {
	if c.OnTime == nil || resp.TLS == nil || len(resp.TLS.VerifiedChains) == 0 {
		return
	}
	t, err := http.ParseTime(resp.Header.Get("Date"))
	if err != nil {
		return
	}
	c.OnTime(t.Add(500 * time.Millisecond))
}
