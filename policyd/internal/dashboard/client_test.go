// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNormalizeURL(t *testing.T) {
	good := map[string]string{
		"https://dash.example.com":         "https://dash.example.com",
		"https://dash.example.com/":        "https://dash.example.com",
		" HTTPS://Dash.Example.com/khoj/ ": "https://dash.example.com/khoj",
		"http://127.0.0.1:8080":            "http://127.0.0.1:8080",
		"http://localhost:8080/":           "http://localhost:8080",
		"http://[::1]:9000":                "http://[::1]:9000",
		"https://192.168.1.10:8443":        "https://192.168.1.10:8443",
	}
	for in, want := range good {
		got, err := NormalizeURL(in)
		if err != nil || got != want {
			t.Errorf("NormalizeURL(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "dash.example.com", "http://dash.example.com", "ftp://dash.example.com",
		"https://user:pw@dash.example.com", "https://dash.example.com/?x=1", "https://dash.example.com/#f",
		"https://", "javascript:alert(1)", "http://192.168.1.10"} {
		if got, err := NormalizeURL(in); err == nil {
			t.Errorf("NormalizeURL(%q) = %q, accepted", in, got)
		}
	}
}

func TestNormalizeCode(t *testing.T) {
	for in, want := range map[string]string{"ABCD-EFGH": "ABCDEFGH", "abcd efgh": "ABCDEFGH", "23456789": "23456789"} {
		if got, err := NormalizeCode(in); err != nil || got != want {
			t.Errorf("NormalizeCode(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "ABCD-EFG", "ABCD-EFGHJ", "ABCD-EFG1", "ABCD-EFGO", "ABCD-EFGI", "ABCD_EFGH"} {
		if _, err := NormalizeCode(in); err == nil {
			t.Errorf("NormalizeCode(%q) accepted", in)
		}
	}
}

func readJSON(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	if ct := r.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s: Content-Type %q", r.URL.Path, ct)
	}
	var m map[string]any
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		t.Errorf("%s: body: %v", r.URL.Path, err)
	}
	return m
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func TestClaim(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/devices/claim/start":
			m := readJSON(t, r)
			if m["device_id"] != "dev-1" || m["device_name"] != "Lab PC" || len(m) != 2 {
				t.Errorf("claim start body %v", m)
			}
			reply(w, 201, map[string]any{"claim_token": "tok/1", "qr_url": srv.URL + "/link?c=tok%2F1",
				"expires_at": "2026-12-25T10:10:00Z"})
		case "/api/devices/claim/status":
			if got := r.URL.Query().Get("c"); got != "tok/1" {
				t.Errorf("status c=%q", got)
			}
			reply(w, 200, map[string]any{"state": "linked", "device_token": "DT"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New("test")
	ctx := context.Background()
	claim, err := c.ClaimStart(ctx, srv.URL, "dev-1", "Lab PC")
	if err != nil {
		t.Fatal(err)
	}
	if claim.ClaimToken != "tok/1" || claim.QRURL != srv.URL+"/link?c=tok%2F1" ||
		!claim.ExpiresAt.Equal(time.Date(2026, 12, 25, 10, 10, 0, 0, time.UTC)) {
		t.Errorf("claim %+v", claim)
	}
	st, err := c.ClaimState(ctx, srv.URL, claim)
	if err != nil || st.State != "linked" || st.DeviceToken != "DT" {
		t.Errorf("status %+v, %v", st, err)
	}
}

func TestClaimQRURLMustBeTheDashboard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"claim_token": "abc", "qr_url": "https://evil.example.com/link?c=abc"})
	}))
	defer srv.Close()
	if _, err := New("test").ClaimStart(context.Background(), srv.URL, "d", "n"); !errors.Is(err, ErrBadQRURL) {
		t.Errorf("foreign qr_url: %v", err)
	}
}

func TestEnroll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/khoj/api/v1/enroll" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		m := readJSON(t, r)
		if m["platform"] != "linux" || m["khoj_version"] != "1.2.3" || m["device_name"] != "Lab PC" {
			t.Errorf("enroll body %v", m)
		}
		if m["pairing_code"] != "ABCDEFGH" {
			reply(w, 404, map[string]string{"error": "code_invalid"})
			return
		}
		reply(w, 201, map[string]any{"device_id": "srv-id", "device_token": "DT", "server_name": "Sunrise School",
			"report_interval_hours": 6, "features": []string{"site_requests"}})
	}))
	defer srv.Close()
	c := New("1.2.3")
	ctx := context.Background()
	e, err := c.Enroll(ctx, srv.URL+"/khoj", "abcd-efgh", "Lab PC")
	if err != nil {
		t.Fatal(err)
	}
	if e.DeviceID != "srv-id" || e.DeviceToken != "DT" || e.ServerName != "Sunrise School" {
		t.Errorf("enrollment %+v", e)
	}
	if _, err := c.Enroll(ctx, srv.URL+"/khoj", "ZZZZ-ZZZZ", "Lab PC"); !errors.Is(err, ErrCodeInvalid) {
		t.Errorf("wrong code: %v", err)
	}
	if _, err := c.Enroll(ctx, srv.URL+"/khoj", "nope", "Lab PC"); !errors.Is(err, ErrBadCode) {
		t.Errorf("malformed code: %v", err)
	}
}

func TestFetchPolicyETag(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer DT" {
			reply(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		if r.Header.Get("If-None-Match") == `"v2"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v2"`)
		reply(w, 200, map[string]any{"version": 1, "exam_mode": true, "exam_sites": []string{"*.forms.example.com"}})
	}))
	defer srv.Close()
	c := New("test")
	ctx := context.Background()
	res, err := c.FetchPolicy(ctx, srv.URL, "DT", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.NotModified || res.ETag != `"v2"` || !res.Policy.ExamMode || len(res.Policy.ExamSites) != 1 {
		t.Errorf("first fetch %+v", res)
	}
	res, err = c.FetchPolicy(ctx, srv.URL, "DT", `"v2"`)
	if err != nil || !res.NotModified || res.ETag != `"v2"` {
		t.Errorf("second fetch %+v, %v", res, err)
	}
	if _, err := c.FetchPolicy(ctx, srv.URL, "other", ""); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("bad token: %v", err)
	}
}

func TestFetchPolicyRejectsInvalid(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"version": 9})
	}))
	defer srv.Close()
	if _, err := New("test").FetchPolicy(context.Background(), srv.URL, "DT", ""); err == nil {
		t.Error("invalid policy accepted")
	}
}

func TestReportUsageSendsOnlyTotals(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/devices/usage" || r.Header.Get("Authorization") != "Bearer DT" {
			http.NotFound(w, r)
			return
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	err := New("test").ReportUsage(context.Background(), srv.URL, "DT", []UsageDay{{Date: "2026-12-24", Minutes: 50}, {Date: "2026-12-25", Minutes: 12}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"days":[{"date":"2026-12-24","minutes":50},{"date":"2026-12-25","minutes":12}],"schema":1}`
	if strings.TrimSpace(body) != want {
		t.Errorf("body %s\nwant %s", body, want)
	}
}

func TestErrorsDoNotLogTheClaimToken(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	_, err := New("test").ClaimState(context.Background(), srv.URL, &Claim{ClaimToken: "secret-claim-token"})
	if err == nil || strings.Contains(err.Error(), "secret-claim-token") {
		t.Errorf("error %v", err)
	}
}

func TestErrorsAndLimits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/enroll":
			reply(w, 429, map[string]string{"error": "rate_limited"})
		case "/api/devices/claim/start":
			reply(w, 500, map[string]string{"error": "internal_error"})
		case "/api/devices/claim/status":
			http.Redirect(w, r, "https://elsewhere.example.com/", http.StatusFound)
		case "/api/devices/policy":
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"version":1,"blocked_sites":["` + strings.Repeat("a", MaxBodyBytes) + `"]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New("test")
	ctx := context.Background()
	if _, err := c.Enroll(ctx, srv.URL, "ABCD-EFGH", "n"); !errors.Is(err, ErrRateLimited) {
		t.Errorf("429: %v", err)
	}
	var he *HTTPError
	if _, err := c.ClaimStart(ctx, srv.URL, "d", "n"); !errors.As(err, &he) || he.Status != 500 || he.Code != "internal_error" {
		t.Errorf("500: %v", err)
	}
	if _, err := c.ClaimState(ctx, srv.URL, &Claim{ClaimToken: "x"}); err == nil {
		t.Error("redirect was followed or accepted")
	}
	if _, err := c.FetchPolicy(ctx, srv.URL, "DT", ""); err == nil {
		t.Error("reply over 64 KiB accepted")
	}
	if err := c.Unenroll(ctx, srv.URL, "DT"); !errors.Is(err, ErrNotFound) {
		t.Errorf("404: %v", err)
	}
}

func TestDateHeaderOnlyOverTLS(t *testing.T) {
	date := time.Date(2026, 12, 25, 4, 30, 0, 0, time.UTC)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Date", date.Format(http.TimeFormat))
		w.WriteHeader(http.StatusNoContent)
	})
	var got []time.Time
	tlsSrv := httptest.NewTLSServer(h)
	defer tlsSrv.Close()
	c := New("test")
	c.HTTP = tlsSrv.Client()
	c.OnTime = func(t time.Time) { got = append(got, t) }
	if err := c.ReportUsage(context.Background(), tlsSrv.URL, "tok", []UsageDay{{Date: "2026-12-25"}}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Equal(date.Add(500*time.Millisecond)) {
		t.Errorf("TLS Date: %v", got)
	}
	plain := httptest.NewServer(h)
	defer plain.Close()
	c.HTTP = plain.Client()
	if err := c.ReportEvents(context.Background(), plain.URL, "tok", []Event{{Kind: "clock_changed", At: "2026-12-25T04:30:00Z"}}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("Date over plain HTTP used: %v", got)
	}
}
