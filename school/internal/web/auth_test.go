// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestFirstRunSetup(t *testing.T) {
	e := newEnv(t)
	b := e.browser()
	if code, body := b.get("/login"); code != 200 || !strings.Contains(body, `action="/setup"`) {
		t.Fatalf("an empty server should send /login to setup: %d", code)
	}
	form := url.Values{"school": {"Test School"}, "udise": {"0812030010"}, "name": {"Asha"}, "email": {"asha@example.org"},
		"password": {testPassword}, "confirm": {testPassword}}
	if code, _ := b.post("/setup", form); code != http.StatusBadRequest {
		t.Fatalf("a 10-digit UDISE code: %d", code)
	}
	form.Set("udise", "08120300101")
	if code, loc := b.post("/setup", form); code != http.StatusSeeOther || loc != "/?ok=welcome" {
		t.Fatalf("setup: %d %s", code, loc)
	}
	if code, body := b.get("/"); code != 200 || !strings.Contains(body, "Test School") {
		t.Fatalf("overview after setup: %d", code)
	}
	// Setup runs once.
	other := e.browser()
	form.Set("email", "mallory@example.org")
	if code, loc := other.post("/setup", form); code != http.StatusSeeOther || loc != "/login" {
		t.Fatalf("second setup: %d %s", code, loc)
	}
	if n, _ := e.st.CountUsers(); n != 1 {
		t.Fatalf("users: %d", n)
	}
	// Signup is off unless asked for.
	if code, loc := other.post("/signup", form); code != http.StatusSeeOther || loc != "/login" {
		t.Fatalf("signup while off: %d %s", code, loc)
	}
}

func TestLoginAndLimits(t *testing.T) {
	e := newEnv(t)
	_, em := e.school("North School")
	b := e.browser()
	if code, _ := b.post("/login", url.Values{"email": {em["admin"]}, "password": {"wrong password!"}}); code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d", code)
	}
	if code, _ := b.post("/login", url.Values{"email": {"nobody@example.org"}, "password": {testPassword}}); code != http.StatusUnauthorized {
		t.Fatalf("unknown email: %d", code)
	}
	// Ten failures lock the account for a while, even with the right password.
	for i := 0; i < 10; i++ {
		b.post("/login", url.Values{"email": {em["teacher"]}, "password": {"wrong password!"}})
	}
	if code, _ := b.post("/login", url.Values{"email": {em["teacher"]}, "password": {testPassword}}); code != http.StatusTooManyRequests {
		t.Fatalf("after 10 failures: %d", code)
	}
	e.clock.Add(16 * time.Minute)
	if code, _ := b.post("/login", url.Values{"email": {em["teacher"]}, "password": {testPassword}}); code != http.StatusSeeOther {
		t.Fatalf("after the window: %d", code)
	}
	// A next= off the site is ignored.
	c := e.browser()
	if _, loc := c.post("/login", url.Values{"email": {em["admin"]}, "password": {testPassword}, "next": {"//evil.example/"}}); loc != "/" {
		t.Fatalf("open redirect: %s", loc)
	}
}

func TestSessionCookieAndCSRF(t *testing.T) {
	e := newEnv(t)
	_, em := e.school("North School")
	b := e.browser()
	req, _ := http.NewRequest("POST", e.ts.URL+"/login", strings.NewReader(url.Values{"email": {em["admin"]}, "password": {testPassword}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := b.c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	var sc *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == cookieSession {
			sc = c
		}
	}
	if sc == nil || !sc.HttpOnly || sc.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie: %+v", sc)
	}
	b.get("/")
	// No token, a wrong token, and a cross-site request are all refused.
	if code, _ := b.post("/labs", url.Values{"name": {"Lab"}, "csrf": {"nope"}}); code != http.StatusForbidden {
		t.Fatalf("wrong CSRF token: %d", code)
	}
	tok := b.csrf
	b.csrf = ""
	if code, _ := b.post("/labs", url.Values{"name": {"Lab"}}); code != http.StatusForbidden {
		t.Fatalf("no CSRF token: %d", code)
	}
	b.csrf = tok
	r, _ := http.NewRequest("POST", e.ts.URL+"/labs", strings.NewReader(url.Values{"name": {"Lab"}, "csrf": {tok}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if code, _, _ := b.do(r); code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", code)
	}
	if code, _ := b.post("/labs", url.Values{"name": {"Lab"}}); code != http.StatusSeeOther {
		t.Fatalf("good request: %d", code)
	}
	// Headers.
	resp, _ = b.c.Get(e.ts.URL + "/login")
	resp.Body.Close()
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe") {
		t.Fatalf("CSP: %q", csp)
	}
	// Signing out ends the session on the server.
	b.post("/logout", nil)
	if code, _ := b.get("/labs"); code != 200 || !strings.Contains(b.last, `action="/login"`) {
		t.Fatalf("after sign out: %d", code)
	}
}

func TestEmailCode(t *testing.T) {
	e := newEnv(t)
	_, em := e.school("North School")
	b := e.browser()
	if code, loc := b.post("/login/email", url.Values{"email": {em["head"]}}); code != http.StatusSeeOther || loc != "/login/code" {
		t.Fatalf("email: %d %s", code, loc)
	}
	mail := readMail(t, e.mail)
	m := regexp.MustCompile(`\b(\d{6})\b`).FindStringSubmatch(mail)
	if m == nil {
		t.Fatalf("no code in %q", mail)
	}
	// A wrong code fails; the right one works once.
	if code, _ := b.post("/login/code", url.Values{"code": {"000000"}}); code != http.StatusUnauthorized && m[1] != "000000" {
		t.Fatalf("wrong code: %d", code)
	}
	if code, loc := b.post("/login/code", url.Values{"code": {m[1]}}); code != http.StatusSeeOther || loc != "/" {
		t.Fatalf("right code: %d %s", code, loc)
	}
	// The code only works in the browser that asked for it.
	c := e.browser()
	c.post("/login/email", url.Values{"email": {em["head"]}})
	mail = readMail(t, e.mail)
	m = regexp.MustCompile(`\b(\d{6})\b`).FindStringSubmatch(mail)
	link := regexp.MustCompile(`t=([A-Za-z0-9_-]+)`).FindStringSubmatch(mail)
	d := e.browser()
	if code, _ := d.post("/login/code", url.Values{"code": {m[1]}}); code != http.StatusUnauthorized {
		t.Fatalf("code in another browser: %d", code)
	}
	// The link works anywhere, once, after a tap (so mail scanners do not use it).
	if code, _ := d.get("/login/link?t=" + link[1]); code != 200 {
		t.Fatalf("link page: %d", code)
	}
	if code, loc := d.post("/login/link", url.Values{"t": {link[1]}}); code != http.StatusSeeOther || loc != "/" {
		t.Fatalf("link: %d %s", code, loc)
	}
	if code, _ := e.browser().post("/login/link", url.Values{"t": {link[1]}}); code != http.StatusUnauthorized {
		t.Fatalf("link twice: %d", code)
	}
	// An unknown address gets the same answer, and no mail.
	before := readMail(t, e.mail)
	if code, loc := e.browser().post("/login/email", url.Values{"email": {"nobody@example.org"}}); code != http.StatusSeeOther || loc != "/login/code" {
		t.Fatalf("unknown address: %d %s", code, loc)
	}
	if readMail(t, e.mail) != before {
		t.Fatal("mail sent to an unknown address")
	}
}

func TestInvites(t *testing.T) {
	e := newEnv(t)
	org, em := e.school("North School")
	admin := e.browser()
	admin.login(em["admin"])
	code, body := admin.post("/people/invite", url.Values{"role": {"teacher"}, "note": {"Maths"}})
	if code != 200 {
		t.Fatalf("invite: %d", code)
	}
	link := regexp.MustCompile(`value="(http[^"]+/join\?t=[^"]+)"`).FindStringSubmatch(body)
	inviteCode := regexp.MustCompile(`class="bigcode" translate="no">([A-Z0-9-]+)<`).FindStringSubmatch(body)
	if link == nil || inviteCode == nil {
		t.Fatal("no link or code on the invite page")
	}
	u, _ := url.Parse(link[1])
	// A new person joins with the code.
	n := e.browser()
	if code, _ := n.post("/join", url.Values{"t": {inviteCode[1]}, "lookup": {"1"}}); code != 200 || !strings.Contains(n.last, "North School") {
		t.Fatalf("code lookup: %d", code)
	}
	form := url.Values{"t": {inviteCode[1]}, "name": {"New Teacher"}, "email": {"new@example.org"}, "password": {testPassword}, "confirm": {testPassword}}
	if code, loc := n.post("/join", form); code != http.StatusSeeOther || loc != "/?ok=joined" {
		t.Fatalf("join: %d %s", code, loc)
	}
	m, err := e.st.Member(org, e.userID("new@example.org"))
	if err != nil || m.Role != "teacher" {
		t.Fatalf("member: %+v %v", m, err)
	}
	// The invite is used up: the link no longer works.
	if code, _ := e.browser().get("/join?" + u.RawQuery); code != http.StatusNotFound {
		t.Fatalf("used invite: %d", code)
	}
	// The last admin cannot be demoted or removed.
	if code, _ := admin.post("/people/"+itoa(e.userID(em["admin"]))+"/role", url.Values{"role": {"teacher"}}); code != http.StatusConflict {
		t.Fatalf("last admin demoted: %d", code)
	}
}
