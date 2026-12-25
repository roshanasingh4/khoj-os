// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func init() { auth.Fast() }

const testPassword = "correct horse battery"

// clock is a settable test clock.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}
func (c *clock) Set(t time.Time) { c.mu.Lock(); c.t = t; c.mu.Unlock() }

// ist is the schools' zone in tests.
var ist = func() *time.Location {
	l, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		panic(err)
	}
	return l
}()

// A Wednesday, 09:30 in India: inside "Period 3" (09:20 to 10:00).
var wed0930 = time.Date(2026, 12, 23, 9, 30, 0, 0, ist)

type env struct {
	t     *testing.T
	srv   *Server
	st    *store.Store
	ts    *httptest.Server
	clock *clock
	mail  string
}

func newEnv(t *testing.T, opts ...func(*Config)) *env {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "school.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	key := auth.KeyFromSeed(bytes.Repeat([]byte{7}, 32))
	cfg := Config{Version: "test", Hub: true}
	for _, o := range opts {
		o(&cfg)
	}
	s, err := New(cfg, st, key)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{t: t, srv: s, st: st, clock: &clock{t: wed0930}, mail: t.TempDir()}
	s.SetClock(e.clock.Now)
	s.Mail = Dir{Path: e.mail}
	e.ts = httptest.NewServer(s.Handler())
	t.Cleanup(e.ts.Close)
	return e
}

// browser is one person's browser: a cookie jar and the last CSRF token.
type browser struct {
	e    *env
	c    *http.Client
	csrf string
	last string // last page body
}

func (e *env) browser() *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{e: e, c: &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([^"]+)"`)

func (b *browser) do(req *http.Request) (int, string, http.Header) {
	b.e.t.Helper()
	resp, err := b.c.Do(req)
	if err != nil {
		b.e.t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if m := csrfRe.FindSubmatch(body); m != nil {
		b.csrf = string(m[1])
	}
	b.last = string(body)
	return resp.StatusCode, string(body), resp.Header
}

// get fetches a page, following redirects within the site.
func (b *browser) get(path string) (int, string) {
	b.e.t.Helper()
	for i := 0; i < 5; i++ {
		req, _ := http.NewRequest(http.MethodGet, b.e.ts.URL+path, nil)
		code, body, h := b.do(req)
		if code == http.StatusSeeOther || code == http.StatusFound {
			path = h.Get("Location")
			continue
		}
		return code, body
	}
	b.e.t.Fatalf("redirect loop at %s", path)
	return 0, ""
}

// post submits a form with the session's CSRF token; it returns the
// status and, for a redirect, where to.
func (b *browser) post(path string, form url.Values) (int, string) {
	b.e.t.Helper()
	if form == nil {
		form = url.Values{}
	}
	if form.Get("csrf") == "" && b.csrf != "" {
		form.Set("csrf", b.csrf)
	}
	req, _ := http.NewRequest(http.MethodPost, b.e.ts.URL+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	code, body, h := b.do(req)
	if loc := h.Get("Location"); loc != "" {
		return code, loc
	}
	return code, body
}

func (b *browser) login(email string) {
	b.e.t.Helper()
	code, loc := b.post("/login", url.Values{"email": {email}, "password": {testPassword}})
	if code != http.StatusSeeOther {
		b.e.t.Fatalf("login %s: %d %s", email, code, loc)
	}
	b.get("/") // picks up the CSRF token
}

// school makes a school with one member of each role; it returns the org
// id and the members' emails by role.
func (e *env) school(name string) (int64, map[string]string) {
	e.t.Helper()
	org, err := e.st.CreateOrg(store.Org{Name: name})
	if err != nil {
		e.t.Fatal(err)
	}
	hash, _ := auth.HashPassword(testPassword)
	emails := map[string]string{}
	for _, role := range []string{store.RoleAdmin, store.RoleHead, store.RoleTeacher, store.RoleLab} {
		em := role + "@" + strings.ToLower(strings.ReplaceAll(name, " ", "")) + ".example"
		uid, err := e.st.CreateUser(em, strings.ToUpper(role[:1])+role[1:]+" of "+name, hash)
		if err != nil {
			e.t.Fatal(err)
		}
		if err := e.st.AddMember(org, uid, role); err != nil {
			e.t.Fatal(err)
		}
		emails[role] = em
	}
	return org, emails
}

func (e *env) userID(email string) int64 {
	u, err := e.st.UserByEmail(email)
	if err != nil {
		e.t.Fatal(err)
	}
	return u.ID
}

// api calls the device API.
func (e *env) api(method, path, token string, body any) (int, map[string]any, http.Header) {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.ts.URL+"/api/school/v1/devices/"+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out, resp.Header
}

// code makes an enrolment code for a lab directly in the store.
func (e *env) code(org, lab int64, uses int, ttl time.Duration) string {
	e.t.Helper()
	c := auth.Code(8)
	if _, err := e.st.CreateEnrolCode(store.EnrolCode{OrgID: org, LabID: lab, Kind: store.KindCode, Hint: c[6:], Ownership: store.OwnLab,
		MaxUses: uses, ExpiresAt: e.clock.Now().Add(ttl)}, codeHash(c), 0); err != nil {
		e.t.Fatal(err)
	}
	return auth.GroupCode(c)
}

// enrol enrols a computer with a code and returns its token.
func (e *env) enrol(code, hw string) string {
	e.t.Helper()
	status, out, _ := e.api("POST", "enrol", "", map[string]string{"code": code, "device_id": hw, "device_name": "PC " + hw[len(hw)-2:]})
	if status != http.StatusCreated {
		e.t.Fatalf("enrol %s: %d %v", hw, status, out)
	}
	return out["device_token"].(string)
}

func (e *env) deviceByHW(org int64, hw string) store.Device {
	e.t.Helper()
	ds, _ := e.st.Devices(org, store.DeviceFilter{})
	for _, d := range ds {
		if d.HWID == hw {
			return d
		}
	}
	e.t.Fatalf("no device %s", hw)
	return store.Device{}
}

func readMail(t *testing.T, dir string) string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, "*.eml"))
	if len(files) == 0 {
		t.Fatal("no mail")
	}
	b, _ := os.ReadFile(files[len(files)-1])
	return string(b)
}
