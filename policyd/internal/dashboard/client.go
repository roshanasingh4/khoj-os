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
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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
}

// New returns a client with timeouts that does not follow redirects, so a
// device token is never sent anywhere but the dashboard the guardian chose.
func New(version string) *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout: 20 * time.Second,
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
	// Secret never leaves the device except in ClaimState's header. The
	// QR code (which anyone near the screen can photograph) carries only
	// the claim token.
	Secret string `json:"-"`
}

// ClaimSecretHeader carries the claim secret to claim/status.
const ClaimSecretHeader = "X-Khoj-Claim-Secret"

// ClaimStart starts the QR flow. It makes a random claim secret and sends
// only its SHA-256, so the device token can be collected only with the
// secret, not with the claim token shown in the QR code.
func (c *Client) ClaimStart(ctx context.Context, base, deviceID, deviceName string) (*Claim, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, err
	}
	secret := base64.RawURLEncoding.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(secret))
	var out Claim
	body := map[string]string{"device_id": deviceID, "device_name": deviceName, "claim_secret_sha256": hex.EncodeToString(sum[:])}
	if _, err := c.do(ctx, http.MethodPost, base+"/api/devices/claim/start", "", "", body, &out); err != nil {
		return nil, err
	}
	out.Secret = secret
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
		out.QRURL = base + "/link?c=" + url.QueryEscape(out.ClaimToken)
	}
	return &out, nil
}

// ClaimStatus is the answer to GET /api/devices/claim/status.
type ClaimStatus struct {
	State       string `json:"state"`
	DeviceToken string `json:"device_token"`
}

// ClaimState asks whether the parent has approved the device.
func (c *Client) ClaimState(ctx context.Context, base string, claim *Claim) (*ClaimStatus, error) {
	var out ClaimStatus
	u := base + "/api/devices/claim/status?c=" + url.QueryEscape(claim.ClaimToken)
	hdr := http.Header{ClaimSecretHeader: {claim.Secret}}
	if _, err := c.doHeader(ctx, http.MethodGet, u, "", "", hdr, nil, &out); err != nil {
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

// PolicyReply is the answer to GET /api/devices/policy.
type PolicyReply struct {
	NotModified bool
	Policy      policy.Policy
	ETag        string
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
	return &PolicyReply{Policy: p, ETag: resp.Header.Get("ETag")}, nil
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
}

// ReportUsage sends daily minute totals, and nothing else.
func (c *Client) ReportUsage(ctx context.Context, base, token string, days []UsageDay) error {
	body := map[string]any{"schema": 1, "days": days}
	_, err := c.do(ctx, http.MethodPost, base+"/api/devices/usage", token, "", body, nil)
	return err
}

func (c *Client) do(ctx context.Context, method, u, token, etag string, in, out any) (*http.Response, error) {
	return c.doHeader(ctx, method, u, token, etag, nil, in, out)
}

func (c *Client) doHeader(ctx context.Context, method, u, token, etag string, hdr http.Header, in, out any) (*http.Response, error) {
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
	for k, v := range hdr {
		req.Header[k] = v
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
