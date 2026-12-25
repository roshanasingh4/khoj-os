// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/policy"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store/sqlite"
)

func TestMain(m *testing.M) {
	// Cheap argon2 parameters keep the suite fast; production uses DefaultParams.
	auth.CurrentParams = auth.Params{MemoryKiB: 1024, Time: 1, Threads: 1}
	os.Exit(m.Run())
}

var start = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

const password = "correct horse battery staple"

type env struct {
	t   *testing.T
	app *App
	st  *sqlite.DB
	srv *httptest.Server
	dbp string

	mu  sync.Mutex
	now time.Time
}

// policyOf reads a computer's saved policy from the store.
func (e *env) policyOf(id string) policy.Policy {
	e.t.Helper()
	d, err := e.st.OSDevice(context.Background(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	p, err := policy.Parse(d.Policy)
	if err != nil {
		e.t.Fatal(err)
	}
	return p
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dbp := filepath.Join(t.TempDir(), "khoj.db")
	st, err := sqlite.Open(context.Background(), dbp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	app, err := New(Config{Listen: ":0", SecureCookies: "auto"}, st, log, "test")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, app: app, st: st, now: start, dbp: dbp}
	app.SetClock(e.clock)
	e.srv = httptest.NewServer(app.Handler)
	t.Cleanup(e.srv.Close)
	t.Cleanup(app.API.Shutdown) // runs first: ends open long-polls
	// The sign-in page needs an admin to exist (before that it points to
	// first-run setup). This admin is in no group.
	e.user("owner@example.com", store.RoleAdmin)
	return e
}

func (e *env) clock() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.now
}

func (e *env) advance(d time.Duration) {
	e.mu.Lock()
	e.now = e.now.Add(d)
	e.mu.Unlock()
}

// client returns a browser-like client with its own cookies that does not
// follow redirects.
func (e *env) client() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

type resp struct {
	code int
	body string
	h    http.Header
}

// do sends a request; hdr is name, value pairs.
func (e *env) do(c *http.Client, method, path, body string, hdr ...string) resp {
	e.t.Helper()
	if c == nil {
		c = e.client()
	}
	req, err := http.NewRequest(method, e.srv.URL+path, strings.NewReader(body))
	if err != nil {
		e.t.Fatal(err)
	}
	if body != "" && (method == http.MethodPost || method == http.MethodPut) && !strings.HasPrefix(body, "{") && !strings.HasPrefix(body, "[") {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{code: res.StatusCode, body: string(b), h: res.Header}
}

func (e *env) form(c *http.Client, path string, v url.Values) resp {
	e.t.Helper()
	return e.do(c, http.MethodPost, path, v.Encode())
}

func (e *env) want(r resp, code int, what string) {
	e.t.Helper()
	if r.code != code {
		e.t.Fatalf("%s: status %d, want %d; body: %.600s", what, r.code, code, r.body)
	}
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func csrfOf(t *testing.T, body string) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no csrf field in page: %.400s", body)
	}
	return html.UnescapeString(m[1])
}

func (e *env) user(email string, role store.Role) int64 {
	e.t.Helper()
	h, err := auth.HashPassword(password)
	if err != nil {
		e.t.Fatal(err)
	}
	id, err := e.st.CreateUser(context.Background(), email, h, role, e.clock())
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) group(name string, members ...int64) int64 {
	e.t.Helper()
	id, err := e.st.CreateGroup(context.Background(), name, e.clock())
	if err != nil {
		e.t.Fatal(err)
	}
	for _, m := range members {
		if err := e.st.AddMember(context.Background(), id, m); err != nil {
			e.t.Fatal(err)
		}
	}
	return id
}

// login signs c in through the sign-in page.
func (e *env) login(c *http.Client, email string) {
	e.t.Helper()
	page := e.do(c, http.MethodGet, "/login", "")
	e.want(page, 200, "login page")
	r := e.form(c, "/login", url.Values{"csrf": {csrfOf(e.t, page.body)}, "email": {email}, "password": {password}, "next": {"/computers"}})
	e.want(r, http.StatusSeeOther, "login")
}

type claimStart struct {
	ClaimToken string `json:"claim_token"`
	QRURL      string `json:"qr_url"`
	ExpiresAt  string `json:"expires_at"`
}

func (e *env) startClaim(deviceID, name string) (claim, link string) {
	e.t.Helper()
	r := e.do(nil, http.MethodPost, "/api/devices/claim/start", fmt.Sprintf(`{"device_id":%q,"device_name":%q}`, deviceID, name))
	e.want(r, http.StatusCreated, "claim start")
	var cs claimStart
	if err := json.Unmarshal([]byte(r.body), &cs); err != nil {
		e.t.Fatal(err)
	}
	u, err := url.Parse(cs.QRURL)
	if err != nil || u.Path != "/link" {
		e.t.Fatalf("qr_url %q", cs.QRURL)
	}
	return cs.ClaimToken, u.Query().Get("c")
}

type claimStatus struct {
	State       string `json:"state"`
	DeviceToken string `json:"device_token"`
	DeviceID    string `json:"device_id"`
}

func (e *env) status(claim string) claimStatus {
	e.t.Helper()
	r := e.do(nil, http.MethodGet, "/api/devices/claim/status?c="+url.QueryEscape(claim), "")
	e.want(r, 200, "claim status")
	var s claimStatus
	if err := json.Unmarshal([]byte(r.body), &s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// approve approves link as the signed-in c, into group gid.
func (e *env) approve(c *http.Client, link string, gid int64, nick string) resp {
	e.t.Helper()
	page := e.do(c, http.MethodGet, "/link?c="+url.QueryEscape(link), "")
	e.want(page, 200, "link page")
	return e.form(c, "/link/decide", url.Values{"csrf": {csrfOf(e.t, page.body)}, "c": {link}, "decision": {"approve"}, "consent": {"yes"},
		"group": {fmt.Sprint(gid)}, "nickname": {nick}})
}

// linkComputer runs the whole QR flow and returns the device id and token.
func (e *env) linkComputer(c *http.Client, osID string, gid int64) (string, string) {
	e.t.Helper()
	claim, link := e.startClaim(osID, "khoj-pc")
	e.want(e.approve(c, link, gid, "Study computer"), http.StatusSeeOther, "approve")
	s := e.status(claim)
	if s.State != "linked" || len(s.DeviceToken) != 43 || len(s.DeviceID) != 36 {
		e.t.Fatalf("status after approval: %+v", s)
	}
	return s.DeviceID, s.DeviceToken
}

func bearer(tok string) []string { return []string{"Authorization", "Bearer " + tok} }

// --- the claim flow ---

func TestClaimFlow(t *testing.T) {
	e := newEnv(t)
	uid := e.user("guardian@example.com", store.RoleViewer)
	gid := e.group("Home", uid)

	claim, link := e.startClaim("machine-0001", "khoj-pc-7f3a")
	if len(claim) != 43 || len(link) != 43 || claim == link {
		t.Fatalf("claim %q and link %q must be two different 43-character secrets", claim, link)
	}
	if s := e.status(claim); s.State != "waiting" || s.DeviceToken != "" {
		t.Fatalf("status before approval: %+v", s)
	}

	// The phone opens the QR link: it shows the computer's name and asks
	// to sign in.
	phone := e.client()
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	e.want(page, 200, "link page signed out")
	if !strings.Contains(page.body, "khoj-pc-7f3a") || !strings.Contains(page.body, `action="/link/signin"`) {
		t.Fatalf("link page does not show the device and sign-in form: %.800s", page.body)
	}
	if page.h.Get("Cache-Control") != "no-store" || page.h.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("link page headers: %v", page.h)
	}
	// Wrong password, then the right one, on the link page itself.
	bad := e.form(phone, "/link/signin", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "email": {"guardian@example.com"}, "password": {"wrong password here"}})
	e.want(bad, http.StatusUnauthorized, "wrong password")
	r := e.form(phone, "/link/signin", url.Values{"csrf": {csrfOf(t, bad.body)}, "c": {link}, "email": {"guardian@example.com"}, "password": {password}})
	e.want(r, http.StatusSeeOther, "link sign in")
	if loc := r.h.Get("Location"); loc != "/link?c="+link {
		t.Fatalf("sign in redirects to %q", loc)
	}
	page = e.do(phone, http.MethodGet, "/link?c="+link, "")
	if !strings.Contains(page.body, `action="/link/decide"`) || !strings.Contains(page.body, `value="approve"`) {
		t.Fatalf("approve form missing: %.800s", page.body)
	}

	// Approve. The computer collects its token exactly once.
	r = e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group": {fmt.Sprint(gid)}, "nickname": {"Asha's computer"}})
	e.want(r, http.StatusSeeOther, "approve")
	s := e.status(claim)
	if s.State != "linked" || len(s.DeviceToken) != 43 {
		t.Fatalf("status after approval: %+v", s)
	}
	if again := e.status(claim); again.State != "expired" || again.DeviceToken != "" {
		t.Fatalf("second status gave %+v; a claim must give out one token only", again)
	}

	// The token works for the policy, which starts as the default.
	pr := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(s.DeviceToken)...)
	e.want(pr, 200, "policy")
	if _, err := policy.Parse([]byte(pr.body)); err != nil {
		t.Fatalf("policy does not parse: %v\n%s", err, pr.body)
	}
	if strings.TrimSpace(pr.body) != string(policy.Default().JSON()) {
		t.Fatalf("first policy is not the default: %s", pr.body)
	}

	// The link page now says it is done, and links to the rules.
	page = e.do(phone, http.MethodGet, "/link?c="+link, "")
	if !strings.Contains(page.body, "/computers/"+s.DeviceID) {
		t.Fatalf("done page has no link to the rules: %.800s", page.body)
	}
	// The computer appears in the list under its nickname.
	list := e.do(phone, http.MethodGet, "/computers", "")
	e.want(list, 200, "computers")
	if !strings.Contains(list.body, "Asha&#39;s computer") {
		t.Fatalf("computer not listed: %.800s", list.body)
	}

	// Only hashes are stored: neither secret nor the device token appears
	// anywhere in the database file.
	if err := e.st.Close(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{e.dbp, e.dbp + "-wal"} {
		b, _ := os.ReadFile(f)
		for name, secret := range map[string]string{"claim token": claim, "link code": link, "device token": s.DeviceToken} {
			if bytes.Contains(b, []byte(secret)) {
				t.Errorf("%s is stored in plain text in %s", name, filepath.Base(f))
			}
		}
	}
}

func TestClaimDenied(t *testing.T) {
	e := newEnv(t)
	uid := e.user("guardian@example.com", store.RoleViewer)
	e.group("Home", uid)
	claim, link := e.startClaim("machine-0001", "someone-else")
	phone := e.client()
	e.login(phone, "guardian@example.com")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "decision": {"deny"}})
	e.want(r, http.StatusSeeOther, "deny")
	if s := e.status(claim); s.State != "denied" || s.DeviceToken != "" {
		t.Fatalf("status after deny: %+v", s)
	}
	// A denied claim cannot be approved afterwards.
	page = e.do(phone, http.MethodGet, "/link?c="+link, "")
	if strings.Contains(page.body, `value="approve"`) {
		t.Fatal("denied claim still offers approval")
	}
}

func TestClaimExpires(t *testing.T) {
	e := newEnv(t)
	uid := e.user("guardian@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	phone := e.client()
	e.login(phone, "guardian@example.com")

	claim, link := e.startClaim("machine-0001", "khoj-pc")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	csrf := csrfOf(t, page.body)
	e.advance(10*time.Minute + time.Second)
	if s := e.status(claim); s.State != "expired" {
		t.Fatalf("status after 10 minutes: %+v", s)
	}
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrf}, "c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group": {fmt.Sprint(gid)}, "nickname": {"x"}})
	e.want(r, http.StatusConflict, "approve after expiry")
	if s := e.status(claim); s.State != "expired" || s.DeviceToken != "" {
		t.Fatalf("expired claim was approved: %+v", s)
	}

	// An approved claim must be collected within the collection window.
	claim, link = e.startClaim("machine-0002", "khoj-pc")
	e.want(e.approve(phone, link, gid, "PC"), http.StatusSeeOther, "approve")
	e.advance(10*time.Minute + time.Second)
	if s := e.status(claim); s.State != "expired" || s.DeviceToken != "" {
		t.Fatalf("token collected after the window: %+v", s)
	}
}

func TestLinkPageUnknownCode(t *testing.T) {
	e := newEnv(t)
	for _, c := range []string{"", "short", strings.Repeat("A", 43), strings.Repeat("!", 43)} {
		r := e.do(nil, http.MethodGet, "/link?c="+url.QueryEscape(c), "")
		e.want(r, http.StatusNotFound, "unknown code "+c)
		if strings.Contains(r.body, "/link/signin") {
			t.Fatal("unknown code offers sign-in")
		}
	}
}

func TestApproveNeedsMembershipAndCSRF(t *testing.T) {
	e := newEnv(t)
	a := e.user("a@example.com", store.RoleViewer)
	b := e.user("b@example.com", store.RoleViewer)
	e.group("A home", a)
	gb := e.group("B home", b)

	claim, link := e.startClaim("machine-0001", "khoj-pc")
	phone := e.client()
	e.login(phone, "a@example.com")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	csrf := csrfOf(t, page.body)
	// Into someone else's group: refused.
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrf}, "c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group": {fmt.Sprint(gb)}, "nickname": {"PC"}})
	e.want(r, http.StatusBadRequest, "approve into another group")
	// Without the CSRF token: refused.
	r = e.form(phone, "/link/decide", url.Values{"c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group": {fmt.Sprint(gb)}, "nickname": {"PC"}})
	e.want(r, http.StatusForbidden, "approve without csrf")
	// Not signed in: sent to sign in.
	r = e.form(nil, "/link/decide", url.Values{"c": {link}, "decision": {"approve"}, "consent": {"yes"}})
	e.want(r, http.StatusSeeOther, "approve signed out")
	if s := e.status(claim); s.State != "waiting" {
		t.Fatalf("claim changed: %+v", s)
	}
}

func TestNewDashboardAdminCreatesFamily(t *testing.T) {
	e := newEnv(t)
	e.user("admin@example.com", store.RoleAdmin)
	claim, link := e.startClaim("machine-0001", "khoj-pc")
	phone := e.client()
	e.login(phone, "admin@example.com")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	if !strings.Contains(page.body, `name="group_name"`) {
		t.Fatalf("no family name field for an admin without groups: %.600s", page.body)
	}
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group_name": {"Our home"}, "nickname": {"PC"}})
	e.want(r, http.StatusSeeOther, "approve with new family")
	if s := e.status(claim); s.State != "linked" {
		t.Fatalf("status: %+v", s)
	}
	gs, _ := e.st.ListGroups(context.Background(), 0)
	if len(gs) != 1 || gs[0].Name != "Our home" {
		t.Fatalf("groups: %+v", gs)
	}
}

func TestViewerWithoutGroupCannotApprove(t *testing.T) {
	e := newEnv(t)
	e.user("v@example.com", store.RoleViewer)
	_, link := e.startClaim("machine-0001", "khoj-pc")
	phone := e.client()
	e.login(phone, "v@example.com")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	if strings.Contains(page.body, `value="approve"`) {
		t.Fatal("viewer with no group is offered approval")
	}
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "decision": {"approve"}, "consent": {"yes"}, "group_name": {"Mine"}, "nickname": {"PC"}})
	e.want(r, http.StatusBadRequest, "viewer creating a group")
}

func TestRelinkKeepsPolicy(t *testing.T) {
	e := newEnv(t)
	uid := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	phone := e.client()
	e.login(phone, "g@example.com")
	id1, tok1 := e.linkComputer(phone, "machine-0001", gid)
	p := policy.Default()
	p.ExamMode = true
	if _, err := e.st.SaveDevicePolicy(context.Background(), id1, p.JSON(), 0, "g@example.com", e.clock()); err != nil {
		t.Fatal(err)
	}
	// A second link with the same machine id is a new entry: it cannot take
	// over the first one (security review D1), whose token keeps working.
	id2, tok2 := e.linkComputer(phone, "machine-0001", gid)
	if id1 == id2 {
		t.Fatal("relinking took over the existing entry")
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok1)...), 200, "old token")
	r := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok2)...)
	e.want(r, 200, "new token")
	if !strings.Contains(r.body, `"exam_mode":true`) {
		t.Fatalf("the new entry did not start from the old rules: %s", r.body)
	}
	// Usage on the new entry does not reach the old one.
	e.want(e.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":5}]}`, bearer(tok2)...), 200, "usage")
	if u, _ := e.st.Usage(context.Background(), id1, "2026-12-01", "2026-12-31"); len(u) != 0 {
		t.Fatalf("usage went to the old entry: %+v", u)
	}
	// Another machine id is another computer, with the default rules.
	id3, tok3 := e.linkComputer(phone, "machine-0002", gid)
	if id3 == id1 || id3 == id2 {
		t.Fatal("different machine got the same device")
	}
	if r := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok3)...); strings.TrimSpace(r.body) != string(policy.Default().JSON()) {
		t.Fatalf("a new machine did not get the default rules: %s", r.body)
	}
}

func TestClaimStartValidation(t *testing.T) {
	e := newEnv(t)
	for name, body := range map[string]string{
		"empty":        `{}`,
		"short id":     `{"device_id":"abc","device_name":"pc"}`,
		"bad id":       `{"device_id":"machine 0001","device_name":"pc"}`,
		"no name":      `{"device_id":"machine-0001","device_name":""}`,
		"long name":    `{"device_id":"machine-0001","device_name":"` + strings.Repeat("x", 65) + `"}`,
		"control char": `{"device_id":"machine-0001","device_name":"pc\u0007"}`,
		"extra field":  `{"device_id":"machine-0001","device_name":"pc","serial":"123"}`,
		"not json":     `device_id=machine-0001`,
	} {
		r := e.do(nil, http.MethodPost, "/api/devices/claim/start", body, "Content-Type", "application/json")
		if r.code != http.StatusBadRequest || !strings.Contains(r.body, "bad_request") {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/claim/status", ""), http.StatusBadRequest, "status without c")
	if s := e.status(strings.Repeat("A", 43)); s.State != "expired" {
		t.Fatalf("unknown claim: %+v", s)
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/claim/start", ""), http.StatusMethodNotAllowed, "GET claim start")
	e.want(e.do(nil, http.MethodDelete, "/api/devices/policy", ""), http.StatusMethodNotAllowed, "DELETE policy")
}

// --- rate limits ---

func TestRateLimits(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 30; i++ {
		e.startClaim(fmt.Sprintf("machine-%04d", i), "pc")
	}
	r := e.do(nil, http.MethodPost, "/api/devices/claim/start", `{"device_id":"machine-9999","device_name":"pc"}`)
	e.want(r, http.StatusTooManyRequests, "31st claim start")
	if r.h.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
	e.advance(16 * time.Minute)
	e.startClaim("machine-9999", "pc")

	// Guessing claim tokens is cut off per address.
	for i := 0; i < 60; i++ {
		e.status(fmt.Sprintf("%043d", i))
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/claim/status?c="+strings.Repeat("B", 43), ""), http.StatusTooManyRequests, "61st unknown claim")
}

func TestPolicyFetchRateLimit(t *testing.T) {
	e := newEnv(t)
	uid := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	phone := e.client()
	e.login(phone, "g@example.com")
	_, tok := e.linkComputer(phone, "machine-0001", gid)
	for i := 0; i < 120; i++ {
		e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), 200, "policy fetch")
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), http.StatusTooManyRequests, "121st fetch")
	e.advance(time.Hour + time.Second)
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), 200, "fetch after an hour")
}

// --- ETag ---

func TestPolicyETag(t *testing.T) {
	e := newEnv(t)
	uid := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, tok := e.linkComputer(phone, "machine-0001", gid)

	r := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	e.want(r, 200, "policy")
	etag := r.h.Get("ETag")
	if !regexp.MustCompile(`^"1-[0-9a-f]{16}"$`).MatchString(etag) {
		t.Fatalf("ETag %q", etag)
	}
	if cc := r.h.Get("Cache-Control"); !strings.Contains(cc, "no-cache") || !strings.Contains(cc, "private") {
		t.Fatalf("Cache-Control %q", cc)
	}
	for _, inm := range []string{etag, "W/" + etag, `"other", ` + etag, "*"} {
		nm := e.do(nil, http.MethodGet, "/api/devices/policy", "", append(bearer(tok), "If-None-Match", inm)...)
		e.want(nm, http.StatusNotModified, "If-None-Match "+inm)
		if nm.body != "" || nm.h.Get("ETag") != etag {
			t.Fatalf("304 with body %q, ETag %q", nm.body, nm.h.Get("ETag"))
		}
	}
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", append(bearer(tok), "If-None-Match", `"0-0000000000000000"`)...), 200, "other ETag")
	head := e.do(nil, http.MethodHead, "/api/devices/policy", "", bearer(tok)...)
	e.want(head, 200, "HEAD")
	if head.h.Get("ETag") != etag {
		t.Fatal("HEAD has another ETag")
	}

	// A guardian changes the policy: the ETag changes and the old one no
	// longer gives 304.
	csrf := csrfOf(t, e.do(phone, http.MethodGet, "/computers/"+id, "").body)
	p := policy.Default()
	p.SafeSearch = false
	put := e.do(phone, http.MethodPut, "/api/devices/"+id+"/policy", string(p.JSON()), "X-CSRF-Token", csrf)
	e.want(put, 200, "PUT policy")
	etag2 := put.h.Get("ETag")
	if etag2 == "" || etag2 == etag || !strings.HasPrefix(etag2, `"2-`) {
		t.Fatalf("ETag after PUT %q (was %q)", etag2, etag)
	}
	r = e.do(nil, http.MethodGet, "/api/devices/policy", "", append(bearer(tok), "If-None-Match", etag)...)
	e.want(r, 200, "old ETag after change")
	if r.h.Get("ETag") != etag2 || !strings.Contains(r.body, `"safe_search":false`) {
		t.Fatalf("device sees %s %s", r.h.Get("ETag"), r.body)
	}

	// Saving the same rules again is a new revision, so a new ETag.
	put = e.do(phone, http.MethodPut, "/api/devices/"+id+"/policy", string(p.JSON()), "X-CSRF-Token", csrf, "If-Match", etag2)
	e.want(put, 200, "PUT with If-Match")
	if put.h.Get("ETag") == etag2 {
		t.Fatal("ETag did not change with the revision")
	}
	// A stale If-Match is refused.
	e.want(e.do(phone, http.MethodPut, "/api/devices/"+id+"/policy", string(p.JSON()), "X-CSRF-Token", csrf, "If-Match", etag2),
		http.StatusPreconditionFailed, "stale If-Match")
}

// --- PUT policy ---

func TestPutPolicyAuth(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	o := e.user("other@example.com", store.RoleViewer)
	e.user("admin@example.com", store.RoleAdmin)
	gid := e.group("Home", g)
	e.group("Other", o)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, _ := e.linkComputer(phone, "machine-0001", gid)
	body := string(policy.Default().JSON())
	csrf := csrfOf(t, e.do(phone, http.MethodGet, "/computers/"+id, "").body)
	path := "/api/devices/" + id + "/policy"

	e.want(e.do(nil, http.MethodPut, path, body), http.StatusUnauthorized, "no session")
	e.want(e.do(phone, http.MethodPut, path, body), http.StatusForbidden, "no CSRF header")
	e.want(e.do(phone, http.MethodPut, path, body, "X-CSRF-Token", "wrong"), http.StatusForbidden, "wrong CSRF")
	e.want(e.do(phone, http.MethodPut, path, body, "X-CSRF-Token", csrf, "Sec-Fetch-Site", "cross-site"), http.StatusForbidden, "cross-site")
	e.want(e.do(phone, http.MethodPut, path, body, "X-CSRF-Token", csrf), 200, "guardian")
	e.want(e.do(phone, http.MethodPut, "/api/devices/00000000-0000-4000-8000-000000000000/policy", body, "X-CSRF-Token", csrf), http.StatusNotFound, "unknown device")
	e.want(e.do(phone, http.MethodPut, "/api/devices/nope/policy", body, "X-CSRF-Token", csrf), http.StatusNotFound, "bad id")

	other := e.client()
	e.login(other, "other@example.com")
	list := e.do(other, http.MethodGet, "/computers", "")
	e.want(list, 200, "other list")
	if strings.Contains(list.body, id) {
		t.Fatal("another family sees the computer")
	}
	osess := csrfOf(t, list.body)
	e.want(e.do(other, http.MethodPut, path, body, "X-CSRF-Token", osess), http.StatusNotFound, "other family's guardian")
	e.want(e.do(other, http.MethodGet, "/computers/"+id, ""), http.StatusNotFound, "other family's page")

	admin := e.client()
	e.login(admin, "admin@example.com")
	acsrf := csrfOf(t, e.do(admin, http.MethodGet, "/computers/"+id, "").body)
	e.want(e.do(admin, http.MethodPut, path, body, "X-CSRF-Token", acsrf), 200, "admin")
}

func TestPutPolicyValidation(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, tok := e.linkComputer(phone, "machine-0001", gid)
	csrf := csrfOf(t, e.do(phone, http.MethodGet, "/computers/"+id, "").body)
	path := "/api/devices/" + id + "/policy"
	for name, tc := range map[string]struct{ body, field string }{
		"bad end":       {strings.Replace(string(policy.Default().JSON()), `"21:00"`, `"25:00"`, 1), "run_hours[0].end"},
		"missing field": {`{"version":1}`, "install_allowed"},
		"bad site":      {strings.Replace(string(policy.Default().JSON()), `"blocked_sites":[]`, `"blocked_sites":["http://x.com/"]`, 1), "blocked_sites[0]"},
		"no browser":    {strings.Replace(string(policy.Default().JSON()), `"khoj-browser",`, ``, 1), "allowed_apps"},
	} {
		r := e.do(phone, http.MethodPut, path, tc.body, "X-CSRF-Token", csrf)
		e.want(r, http.StatusBadRequest, name)
		var out map[string]string
		_ = json.Unmarshal([]byte(r.body), &out)
		if out["error"] != "invalid_policy" || out["field"] != tc.field {
			t.Errorf("%s: %s", name, r.body)
		}
	}
	e.want(e.do(phone, http.MethodPut, path, string(policy.Default().JSON()), "X-CSRF-Token", csrf, "Content-Type", "text/plain"), http.StatusBadRequest, "content type")
	// Nothing was saved.
	r := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	if !strings.HasPrefix(r.h.Get("ETag"), `"1-`) {
		t.Fatalf("an invalid PUT changed the policy: %s", r.h.Get("ETag"))
	}
}

// --- usage ---

func TestUsage(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, tok := e.linkComputer(phone, "machine-0001", gid)
	post := func(body string) resp { return e.do(nil, http.MethodPost, "/api/devices/usage", body, bearer(tok)...) }

	r := post(`{"schema":1,"days":[{"date":"2026-12-18","minutes":95},{"date":"2026-12-17","minutes":0}]}`)
	e.want(r, 200, "usage")
	if !strings.Contains(r.body, `"accepted_days":2`) {
		t.Fatal(r.body)
	}
	// Sending a day again replaces it.
	e.want(post(`{"days":[{"date":"2026-12-18","minutes":125}]}`), 200, "usage again, no schema")
	days, err := e.st.Usage(context.Background(), id, "2026-12-01", "2026-12-31")
	if err != nil || len(days) != 2 || days[1].Minutes != 125 {
		t.Fatalf("stored usage %+v %v", days, err)
	}
	page := e.do(phone, http.MethodGet, "/computers/"+id+"/report", "")
	if !strings.Contains(page.body, "2 h 05 min") {
		t.Fatalf("computer page does not show today's time: %.600s", page.body)
	}

	tooMany := make([]string, 32)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf(`{"date":"%s","minutes":1}`, start.AddDate(0, 0, -i).Format(time.DateOnly))
	}
	for name, body := range map[string]string{
		"minutes over a day": `{"days":[{"date":"2026-12-18","minutes":1441}]}`,
		"negative":           `{"days":[{"date":"2026-12-18","minutes":-1}]}`,
		"no minutes":         `{"days":[{"date":"2026-12-18"}]}`,
		"fraction":           `{"days":[{"date":"2026-12-18","minutes":1.5}]}`,
		"future":             `{"days":[{"date":"2026-12-20","minutes":1}]}`,
		"too old":            `{"days":[{"date":"2026-10-01","minutes":1}]}`,
		"bad date":           `{"days":[{"date":"2026-02-30","minutes":1}]}`,
		"duplicate":          `{"days":[{"date":"2026-12-18","minutes":1},{"date":"2026-12-18","minutes":2}]}`,
		"no days":            `{"days":[]}`,
		"32 days":            `{"days":[` + strings.Join(tooMany, ",") + `]}`,
		"schema 2":           `{"schema":2,"days":[{"date":"2026-12-18","minutes":1}]}`,
		"extra day field":    `{"days":[{"date":"2026-12-18","minutes":1,"titles":["x"]}]}`,
		"extra field":        `{"days":[{"date":"2026-12-18","minutes":1}],"history":["x.com"]}`,
		"trailing":           `{"days":[{"date":"2026-12-18","minutes":1}]} {}`,
	} {
		if r := post(body); r.code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	// One day of slack each side for time zones.
	e.want(post(`{"days":[{"date":"2026-12-19","minutes":1},{"date":"2026-10-18","minutes":1}]}`), 200, "slack")

	// 60 reports an hour per computer.
	e2 := newEnv(t)
	g2 := e2.user("g@example.com", store.RoleViewer)
	gid2 := e2.group("Home", g2)
	c2 := e2.client()
	e2.login(c2, "g@example.com")
	_, tok2 := e2.linkComputer(c2, "machine-0001", gid2)
	for i := 0; i < 60; i++ {
		e2.want(e2.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":1}]}`, bearer(tok2)...), 200, "usage")
	}
	r = e2.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":1}]}`, bearer(tok2)...)
	e2.want(r, http.StatusTooManyRequests, "61st report")
	e2.advance(time.Hour + time.Second)
	e2.want(e2.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":1}]}`, bearer(tok2)...), 200, "after an hour")
}

// --- auth on every endpoint ---

func TestDeviceEndpointsNeedToken(t *testing.T) {
	e := newEnv(t)
	usage := `{"days":[{"date":"2026-12-18","minutes":1}]}`
	for _, hdr := range [][]string{
		nil,
		{"Authorization", "Bearer"},
		{"Authorization", "Basic " + strings.Repeat("A", 43)},
		{"Authorization", "Bearer " + strings.Repeat("A", 43)},
		{"Authorization", "Bearer " + strings.Repeat("A", 42)},
	} {
		r := e.do(nil, http.MethodGet, "/api/devices/policy", "", hdr...)
		if r.code != http.StatusUnauthorized || r.h.Get("WWW-Authenticate") == "" {
			t.Errorf("policy with %v: %d", hdr, r.code)
		}
		if r := e.do(nil, http.MethodPost, "/api/devices/usage", usage, hdr...); r.code != http.StatusUnauthorized {
			t.Errorf("usage with %v: %d", hdr, r.code)
		}
	}
	// A claim token is not a device token.
	claim, _ := e.startClaim("machine-0001", "pc")
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(claim)...), http.StatusUnauthorized, "claim token as bearer")
}

func TestPagesNeedSignIn(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, _ := e.linkComputer(phone, "machine-0001", gid)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/computers"},
		{"GET", "/computers/" + id},
		{"POST", "/computers/" + id + "/policy"},
		{"POST", "/computers/" + id + "/unlink"},
		{"POST", "/link/decide"},
		{"POST", "/logout"},
		{"GET", "/"},
	} {
		r := e.do(nil, tc.method, tc.path, "x=1")
		if r.code != http.StatusSeeOther || !strings.HasPrefix(r.h.Get("Location"), "/login") {
			t.Errorf("%s %s signed out: %d %s", tc.method, tc.path, r.code, r.h.Get("Location"))
		}
	}
	// Signed in, but without the form's CSRF token.
	for _, p := range []string{"/computers/" + id + "/policy", "/computers/" + id + "/unlink", "/link/decide"} {
		e.want(e.form(phone, p, url.Values{"confirm": {"yes"}}), http.StatusForbidden, p+" without csrf")
	}
	// The sign-in form on the link page needs its own token too.
	e.want(e.form(nil, "/link/signin", url.Values{"email": {"g@example.com"}, "password": {password}}), http.StatusForbidden, "link sign in without csrf")
	// Cross-site form posts are refused before anything else.
	e.want(e.do(phone, http.MethodPost, "/computers/"+id+"/unlink", "confirm=yes", "Sec-Fetch-Site", "cross-site"), http.StatusForbidden, "cross-site post")
}

// --- the rules editor and unlinking ---

func TestPolicyForm(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, tok := e.linkComputer(phone, "machine-0001", gid)
	page := e.do(phone, http.MethodGet, "/computers/"+id, "")
	e.want(page, 200, "editor")
	csrf := csrfOf(t, page.body)

	v := url.Values{"csrf": {csrf}, "revision": {"1"}}
	for _, d := range []string{"mon", "tue", "wed", "thu", "fri"} {
		v.Set("day_"+d, "hours")
		v.Set("start_"+d, "07:00")
		v.Set("end_"+d, "20:30")
	}
	v.Set("day_sat", "all")
	v.Set("day_sun", "off")
	v.Set("start_sun", "garbage") // ignored when the day is off
	v.Set("limit", "custom")
	v.Set("limit_custom", "150")
	v.Set("app_khoj-books", "on")
	v.Set("app_khoj-browser", "") // cannot be turned off
	v.Set("other_apps", "org.gnome.Calculator\n")
	v.Set("blocked_sites", "https://www.YouTube.com/watch?v=1\ninstagram.com, games.example.org\n\n")
	v.Set("safe_search", "on")
	v.Set("exam_mode", "on")
	r := e.form(phone, "/computers/"+id+"/policy", v)
	e.want(r, http.StatusSeeOther, "save rules")

	pr := e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...)
	p, err := policy.Parse([]byte(pr.body))
	if err != nil {
		t.Fatal(err)
	}
	want := policy.Policy{
		Version: 1,
		RunHours: []policy.Range{
			{Days: []string{"mon", "tue", "wed", "thu", "fri"}, Start: "07:00", End: "20:30"},
			{Days: []string{"sat"}, Start: "00:00", End: "24:00"},
		},
		AllowedApps:  []string{"khoj-browser", "khoj-books", "org.gnome.Calculator"},
		BlockedSites: []string{"*.youtube.com", "*.instagram.com", "*.games.example.org"},
		SafeSearch:   true,
		ExamMode:     true,
	}
	limit, apps := 150, policy.AppsVersion
	want.DailyLimitMinutes = &limit
	want.AllowedAppsVersion = &apps
	if string(p.JSON()) != string(want.Normalize().JSON()) {
		t.Fatalf("saved policy\n%s\nwant\n%s", p.JSON(), want.Normalize().JSON())
	}

	// The editor shows the saved rules again.
	page = e.do(phone, http.MethodGet, "/computers/"+id+"/rules?ok=os_saved", "")
	for _, s := range []string{`value="07:00"`, `value="20:30"`, "youtube.com", "org.gnome.Calculator", `value="150"`, "Saved."} {
		if !strings.Contains(page.body, s) {
			t.Errorf("editor does not show %q", s)
		}
	}

	// Errors keep what was typed and name the problem.
	bad := url.Values{"csrf": {csrf}, "revision": {"2"}, "day_mon": {"hours"}, "start_mon": {"06:00"}, "end_mon": {"06:00"},
		"limit": {"custom"}, "limit_custom": {"2000"}, "blocked_sites": {"not a site\nok.example.com"}}
	r = e.form(phone, "/computers/"+id+"/policy", bad)
	e.want(r, http.StatusBadRequest, "bad rules")
	for _, s := range []string{"must be different times", "1 to 1440 minutes", "not a site", "ok.example.com", `aria-invalid="true"`} {
		if !strings.Contains(html.UnescapeString(r.body), s) {
			t.Errorf("error page does not show %q", s)
		}
	}

	// A range past midnight is saved as one range; one that runs into the
	// next day's time is refused.
	night := url.Values{}
	for k, vs := range v {
		night[k] = vs
	}
	night.Set("revision", "2")
	night.Set("day_fri", "hours")
	night.Set("start_fri", "20:00")
	night.Set("end_fri", "01:00")
	night.Set("day_sat", "hours")
	night.Set("start_sat", "02:00")
	night.Set("end_sat", "12:00")
	e.want(e.form(phone, "/computers/"+id+"/policy", night), http.StatusSeeOther, "overnight rules")
	got := e.policyOf(id)
	if !slices.ContainsFunc(got.RunHours, func(r policy.Range) bool {
		return slices.Equal(r.Days, []string{"fri"}) && r.Start == "20:00" && r.End == "01:00"
	}) {
		t.Errorf("overnight range not saved: %+v", got.RunHours)
	}
	night.Set("revision", "3")
	night.Set("start_sat", "00:30")
	r = e.form(phone, "/computers/"+id+"/policy", night)
	e.want(r, http.StatusBadRequest, "overlapping overnight rules")
	if !strings.Contains(html.UnescapeString(r.body), "runs into the next day") {
		t.Error("overlap error not shown")
	}
	// A save based on an old revision is refused, and the latest rules shown.
	v.Set("revision", "1")
	r = e.form(phone, "/computers/"+id+"/policy", v)
	e.want(r, http.StatusConflict, "stale revision")
}

func TestUnlink(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, tok := e.linkComputer(phone, "machine-0001", gid)
	e.want(e.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":30}]}`, bearer(tok)...), 200, "usage")
	csrf := csrfOf(t, e.do(phone, http.MethodGet, "/computers/"+id, "").body)

	e.want(e.form(phone, "/computers/"+id+"/unlink", url.Values{"csrf": {csrf}}), http.StatusBadRequest, "unlink without confirm")
	r := e.form(phone, "/computers/"+id+"/unlink", url.Values{"csrf": {csrf}, "confirm": {"yes"}})
	e.want(r, http.StatusSeeOther, "unlink")
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), http.StatusUnauthorized, "policy after unlink")
	e.want(e.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":30}]}`, bearer(tok)...), http.StatusUnauthorized, "usage after unlink")
	e.want(e.do(phone, http.MethodGet, "/computers/"+id, ""), http.StatusNotFound, "page after unlink")
	if days, _ := e.st.Usage(context.Background(), id, "2026-01-01", "2026-12-31"); len(days) != 0 {
		t.Fatalf("usage kept after unlink: %+v", days)
	}
}

// --- pages in both languages ---

func TestPagesRenderInBothLanguages(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	id, _ := e.linkComputer(phone, "machine-0001", gid)
	_, link := e.startClaim("machine-0002", "khoj-pc-2")
	rawKey := regexp.MustCompile(`>\s*(os|link)\.[a-z.]+\s*<`)
	for _, lang := range []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"} {
		for _, path := range []string{"/computers", "/computers/" + id, "/computers/" + id + "/rules", "/computers/" + id + "/report",
			"/computers/" + id + "/do/lock", "/rules", "/report", "/link?c=" + link} {
			for _, c := range []*http.Client{phone, e.client()} {
				r := e.do(c, http.MethodGet, path, "", "Cookie", "khoj_lang="+lang)
				if r.code != 200 && !(r.code == http.StatusSeeOther && !strings.HasPrefix(path, "/link")) {
					t.Errorf("%s %s: %d", lang, path, r.code)
					continue
				}
				if r.code != 200 {
					continue
				}
				if !strings.Contains(r.body, `<html lang="`+lang+`">`) {
					t.Errorf("%s %s: wrong html lang", lang, path)
				}
				if m := rawKey.FindString(r.body); m != "" {
					t.Errorf("%s %s shows an untranslated key %s", lang, path, m)
				}
				if lang == "hi" && !regexp.MustCompile(`[\x{0900}-\x{097F}]`).MatchString(r.body) {
					t.Errorf("%s: no Hindi text", path)
				}
				for _, l := range []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"} {
					if !strings.Contains(r.body, `href="/lang/`+l+`?next=`) {
						t.Errorf("%s %s: the language menu has no %s", lang, path, l)
					}
				}
				if !strings.Contains(r.body, `lang="`+lang+`" hreflang="`+lang+`" aria-current="true"`) {
					t.Errorf("%s %s: the language menu does not mark the page language", lang, path)
				}
			}
		}
	}
}

func TestHealthz(t *testing.T) {
	e := newEnv(t)
	e.want(e.do(nil, http.MethodGet, "/healthz", ""), 200, "healthz")
	e.want(e.do(nil, http.MethodGet, "/api/nothing", ""), http.StatusNotFound, "unknown api")
}

// --- guardian consent and erasure (compliance/CONSENT.md) ---

func TestApproveNeedsConsent(t *testing.T) {
	e := newEnv(t)
	uid := e.user("guardian@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	claim, link := e.startClaim("machine-0001", "khoj-pc")
	phone := e.client()
	e.login(phone, "guardian@example.com")
	page := e.do(phone, http.MethodGet, "/link?c="+link, "")
	for _, want := range []string{`name="consent"`, "daily totals only", "parent or legal guardian"} {
		if !strings.Contains(page.body, want) {
			t.Fatalf("link page has no %q: %.800s", want, page.body)
		}
	}
	r := e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, page.body)}, "c": {link}, "decision": {"approve"},
		"group": {fmt.Sprint(gid)}, "nickname": {"PC"}})
	e.want(r, http.StatusBadRequest, "approve without consent")
	if !strings.Contains(r.body, "Tick the box to agree") {
		t.Fatalf("no consent error: %.800s", r.body)
	}
	if s := e.status(claim); s.State != "waiting" {
		t.Fatalf("claim changed without consent: %+v", s)
	}
	// Saying it is not my computer needs no consent.
	r = e.form(phone, "/link/decide", url.Values{"csrf": {csrfOf(t, r.body)}, "c": {link}, "decision": {"deny"}})
	e.want(r, http.StatusSeeOther, "deny without consent")
}

func TestConsentRecorded(t *testing.T) {
	e := newEnv(t)
	uid := e.user("guardian@example.com", store.RoleViewer)
	gid := e.group("Home", uid)
	phone := e.client()
	e.login(phone, "guardian@example.com")
	id, _ := e.linkComputer(phone, "machine-0001", gid)
	d, err := e.st.OSDevice(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if d.ConsentBy != "guardian@example.com" || !d.ConsentAt.Equal(start.Truncate(time.Second)) || d.ConsentNotice != store.ConsentNotice {
		t.Fatalf("consent record: by %q at %v notice %q", d.ConsentBy, d.ConsentAt, d.ConsentNotice)
	}
	page := e.do(phone, http.MethodGet, "/computers/"+id+"/rules", "")
	if !strings.Contains(page.body, "Consent given by guardian@example.com") {
		t.Fatalf("computer page does not show the consent: %.600s", page.body)
	}
}

// assertErased checks that nothing names the computer any more: no claim,
// no audit entry, and not even a deleted row left in the database files.
func (e *env) assertErased(osID string, names ...string) {
	e.t.Helper()
	if err := e.st.Close(); err != nil {
		e.t.Fatal(err)
	}
	for _, f := range []string{e.dbp, e.dbp + "-wal"} {
		b, _ := os.ReadFile(f)
		for _, n := range append(names, osID) {
			if bytes.Contains(b, []byte(n)) {
				e.t.Errorf("%q is still in %s after erasing", n, filepath.Base(f))
			}
		}
	}
}

func TestDeleteChildDataOnDashboard(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	claim, link := e.startClaim("machine-asha-0001", "asha-laptop-77")
	e.want(e.approve(phone, link, gid, "Asha Study Computer"), http.StatusSeeOther, "approve")
	s := e.status(claim)
	id, tok := s.DeviceID, s.DeviceToken
	e.want(e.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":30}]}`, bearer(tok)...), 200, "usage")
	page := e.do(phone, http.MethodGet, "/computers/"+id+"/rules", "")
	if !strings.Contains(page.body, "Delete this child&#39;s data") {
		t.Fatalf("no delete control: %.600s", page.body)
	}
	r := e.form(phone, "/computers/"+id+"/unlink", url.Values{"csrf": {csrfOf(t, page.body)}, "confirm": {"yes"}})
	e.want(r, http.StatusSeeOther, "delete data")
	e.want(e.do(nil, http.MethodGet, "/api/devices/policy", "", bearer(tok)...), http.StatusUnauthorized, "policy after erase")
	e.assertErased("machine-asha-0001", "Asha Study Computer", "asha-laptop-77")
}

func TestDeviceErase(t *testing.T) {
	e := newEnv(t)
	g := e.user("g@example.com", store.RoleViewer)
	gid := e.group("Home", g)
	phone := e.client()
	e.login(phone, "g@example.com")
	claim, link := e.startClaim("machine-asha-0002", "asha-laptop-78")
	e.want(e.approve(phone, link, gid, "Asha Home PC"), http.StatusSeeOther, "approve")
	s := e.status(claim)
	id, tok := s.DeviceID, s.DeviceToken
	e.want(e.do(nil, http.MethodPost, "/api/devices/usage", `{"days":[{"date":"2026-12-18","minutes":30}]}`, bearer(tok)...), 200, "usage")
	// A second, unfinished claim from the same computer goes too.
	e.startClaim("machine-asha-0002", "asha-laptop-78")

	e.want(e.do(nil, http.MethodPost, "/api/devices/erase", ""), http.StatusUnauthorized, "erase without token")
	e.want(e.do(nil, http.MethodGet, "/api/devices/erase", ""), http.StatusMethodNotAllowed, "GET erase")
	e.want(e.do(nil, http.MethodPost, "/api/devices/erase", "", bearer(tok)...), http.StatusNoContent, "erase")
	// Done is done: a retry is 401, which the computer takes as final.
	e.want(e.do(nil, http.MethodPost, "/api/devices/erase", "", bearer(tok)...), http.StatusUnauthorized, "erase again")
	e.want(e.do(phone, http.MethodGet, "/computers/"+id, ""), http.StatusNotFound, "page after erase")
	if days, _ := e.st.Usage(context.Background(), id, "2026-01-01", "2026-12-31"); len(days) != 0 {
		t.Fatalf("usage kept after erase: %+v", days)
	}
	e.assertErased("machine-asha-0002", "Asha Home PC", "asha-laptop-78")
}
