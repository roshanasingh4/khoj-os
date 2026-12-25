// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

func (s *Server) routesPublic(m *http.ServeMux) {
	m.HandleFunc("GET /login", s.loginPage)
	m.HandleFunc("POST /login", s.loginPost)
	m.HandleFunc("POST /login/email", s.loginEmailPost)
	m.HandleFunc("GET /login/code", s.loginCodePage)
	m.HandleFunc("POST /login/code", s.loginCodePost)
	m.HandleFunc("GET /login/link", s.loginLinkPage)
	m.HandleFunc("POST /login/link", s.loginLinkPost)
	m.HandleFunc("GET /setup", s.setupPage)
	m.HandleFunc("POST /setup", s.setupPost)
	m.HandleFunc("GET /signup", s.setupPage)
	m.HandleFunc("POST /signup", s.setupPost)
	m.HandleFunc("GET /join", s.joinPage)
	m.HandleFunc("POST /join", s.joinPost)
	m.HandleFunc("POST /logout", s.signedIn(s.logout))
	m.HandleFunc("GET /lang/{lang}", s.setLang)
	m.HandleFunc("GET /theme/{theme}", s.setTheme)
	m.HandleFunc("GET /enrol", s.enrolInfo)
	m.HandleFunc("GET /pair", s.staff(PermLabs, s.pairPage))
	m.HandleFunc("POST /pair", s.staff(PermLabs, s.pairPost))
	m.HandleFunc("GET /parent/{token}", s.parentPage)
	m.HandleFunc("GET /switch", s.signedIn(s.switchPage))
	m.HandleFunc("POST /switch", s.signedIn(s.switchPost))
}

// safeNext keeps redirects on this site.
func safeNext(n string) string {
	if !strings.HasPrefix(n, "/") || strings.HasPrefix(n, "//") || strings.HasPrefix(n, "/\\") || strings.ContainsAny(n, "\r\n") {
		return "/"
	}
	return n
}

type loginData struct {
	Next  string
	Email string
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	if n, _ := s.St.CountUsers(); n == 0 {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	s.render(w, 200, "login", s.page(r, nil, "login.title", "", loginData{Next: safeNext(r.URL.Query().Get("next"))}))
}

func (s *Server) loginPost(w http.ResponseWriter, r *http.Request) {
	email := strings.ToLower(clean(r.FormValue("email"), 254))
	pw := r.FormValue("password")
	next := safeNext(r.FormValue("next"))
	bad := func(msg string, status int) {
		p := s.page(r, nil, "login.title", "", loginData{Next: next, Email: email})
		p.Error = msg
		s.render(w, status, "login", p)
	}
	if !s.loginIP.Allow(s.clientIP(r)) || s.loginEmail.Blocked(email) {
		bad("err.ratelimit", http.StatusTooManyRequests)
		return
	}
	u, err := s.St.UserByEmail(email)
	if err != nil || u.PassHash == "" {
		auth.BurnTime(pw)
		s.loginEmail.Add(email)
		bad("err.login", http.StatusUnauthorized)
		return
	}
	if !auth.Verify(u.PassHash, pw) {
		s.loginEmail.Add(email)
		bad("err.login", http.StatusUnauthorized)
		return
	}
	s.loginEmail.Reset(email)
	if err := s.startSession(w, u.ID); err != nil {
		bad("err.internal", 500)
		return
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// Email sign-in: a link and a 6-digit code, both good for 15 minutes and
// once. The code works only in the browser that asked (it holds the
// request in a cookie); the link works anywhere, after one more tap, so a
// mail scanner that opens links does not use it up.
const magicTTL = 15 * time.Minute

func otpHash(token, code string) string { return auth.HashToken("otp:" + token + ":" + code) }

func (s *Server) loginEmailPost(w http.ResponseWriter, r *http.Request) {
	if s.Mail == nil {
		s.fail(w, r, nil, http.StatusNotFound, "err.notfound")
		return
	}
	email := strings.ToLower(clean(r.FormValue("email"), 254))
	if !s.mailLim.Allow(s.clientIP(r)) || !s.mailLim.Allow("e:"+email) {
		p := s.page(r, nil, "login.title", "", loginData{Email: email})
		p.Error = "err.ratelimit"
		s.render(w, http.StatusTooManyRequests, "login", p)
		return
	}
	tok := auth.Token(32)
	if u, err := s.St.UserByEmail(email); err == nil {
		code := sixDigits()
		if err := s.St.CreateMagic(auth.HashToken(tok), otpHash(tok, code), u.ID, magicTTL); err == nil {
			lang := s.lang(r)
			body := tr(lang, "mail.body", code, s.baseURL(r)+"/login/link?t="+tok)
			if err := s.Mail.Send(u.Email, tr(lang, "mail.subject"), body); err != nil {
				log.Printf("mail: %v", err)
			}
		}
	}
	// The same answer whether or not the address has an account.
	s.setCookie(w, cookieMagic, tok, int(magicTTL.Seconds()), true)
	http.Redirect(w, r, "/login/code", http.StatusSeeOther)
}

func (s *Server) loginCodePage(w http.ResponseWriter, r *http.Request) {
	s.render(w, 200, "logincode", s.page(r, nil, "login.code.title", "", nil))
}

func (s *Server) loginCodePost(w http.ResponseWriter, r *http.Request) {
	ck, err := r.Cookie(cookieMagic)
	code := strings.TrimSpace(r.FormValue("code"))
	if !s.loginIP.Allow(s.clientIP(r)) {
		p := s.page(r, nil, "login.code.title", "", nil)
		p.Error = "err.ratelimit"
		s.render(w, http.StatusTooManyRequests, "logincode", p)
		return
	}
	var uid int64
	if err == nil && len(code) == 6 {
		uid, err = s.St.UseMagicCode(auth.HashToken(ck.Value), otpHash(ck.Value, code))
	} else if err == nil {
		err = store.ErrNotFound
	}
	if err != nil {
		p := s.page(r, nil, "login.code.title", "", nil)
		p.Error = "err.code"
		s.render(w, http.StatusUnauthorized, "logincode", p)
		return
	}
	s.setCookie(w, cookieMagic, "", -1, true)
	if err := s.startSession(w, uid); err != nil {
		s.fail(w, r, nil, 500, "err.internal")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) loginLinkPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, 200, "loginlink", s.page(r, nil, "login.link.title", "", r.URL.Query().Get("t")))
}

func (s *Server) loginLinkPost(w http.ResponseWriter, r *http.Request) {
	uid, err := s.St.UseMagicLink(auth.HashToken(r.FormValue("t")))
	if err != nil {
		s.fail(w, r, nil, http.StatusUnauthorized, "err.link")
		return
	}
	if err := s.startSession(w, uid); err != nil {
		s.fail(w, r, nil, 500, "err.internal")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type setupData struct {
	Signup bool
	Form   map[string]string
}

// setupPage is the first run (no accounts yet) and, online, the new
// school form.
func (s *Server) setupPage(w http.ResponseWriter, r *http.Request) {
	signup := r.URL.Path == "/signup"
	n, _ := s.St.CountUsers()
	if (signup && !s.Cfg.AllowSignup) || (!signup && n > 0) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	s.render(w, 200, "setup", s.page(r, nil, "setup.title", "", setupData{Signup: signup, Form: map[string]string{}}))
}

func (s *Server) setupPost(w http.ResponseWriter, r *http.Request) {
	signup := r.URL.Path == "/signup"
	n, _ := s.St.CountUsers()
	if (signup && !s.Cfg.AllowSignup) || (!signup && n > 0) {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	f := map[string]string{"school": clean(r.FormValue("school"), 120), "udise": clean(r.FormValue("udise"), 11),
		"name": clean(r.FormValue("name"), 80), "email": strings.ToLower(clean(r.FormValue("email"), 254))}
	bad := func(msg string) {
		p := s.page(r, nil, "setup.title", "", setupData{Signup: signup, Form: f})
		p.Error = msg
		s.render(w, http.StatusBadRequest, "setup", p)
	}
	if !s.joinLim.Allow(s.clientIP(r)) {
		bad("err.ratelimit")
		return
	}
	pw := r.FormValue("password")
	switch {
	case f["school"] == "" || f["name"] == "" || !strings.Contains(f["email"], "@"):
		bad("err.required")
		return
	case f["udise"] != "" && !validUDISE(f["udise"]):
		bad("err.udise")
		return
	case auth.CheckPassword(pw) != nil:
		bad("err.password")
		return
	case pw != r.FormValue("confirm"):
		bad("err.confirm")
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		bad("err.internal")
		return
	}
	uid, err := s.St.CreateUser(f["email"], f["name"], hash)
	if errors.Is(err, store.ErrConflict) {
		bad("err.emailtaken")
		return
	}
	if err != nil {
		bad("err.internal")
		return
	}
	org, err := s.St.CreateOrg(store.Org{Name: f["school"], UDISE: f["udise"]})
	if err == nil {
		err = s.St.AddMember(org, uid, store.RoleAdmin)
	}
	if err != nil {
		bad("err.internal")
		return
	}
	s.St.Audit(org, uid, "school.create", f["school"])
	s.startSession(w, uid)
	done(w, r, "/", "welcome")
}

// validUDISE: the 11-digit UDISE+ code.
func validUDISE(s string) bool {
	if len(s) != 11 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ---------- Invites ----------

func inviteHash(x string) string { return auth.HashToken("invite:" + auth.NormCode(x)) }

type joinData struct {
	Invite store.Invite
	School string
	Token  string
	Form   map[string]string
}

func (s *Server) findInvite(r *http.Request, v string) (store.Invite, error) {
	if v == "" {
		return store.Invite{}, store.ErrNotFound
	}
	return s.St.InviteByHash(inviteHash(v))
}

func (s *Server) joinPage(w http.ResponseWriter, r *http.Request) {
	c, _ := s.session(r)
	v := r.URL.Query().Get("t")
	if v == "" {
		v = r.URL.Query().Get("code")
	}
	d := joinData{Token: v, Form: map[string]string{}}
	if v != "" {
		inv, err := s.findInvite(r, v)
		if err != nil {
			p := s.page(r, c, "join.title", "", d)
			p.Error = "err.invite"
			s.render(w, http.StatusNotFound, "join", p)
			return
		}
		d.Invite = inv
		if o, err := s.St.Org(inv.OrgID); err == nil {
			d.School = o.Name
		}
	}
	s.render(w, 200, "join", s.page(r, c, "join.title", "", d))
}

func (s *Server) joinPost(w http.ResponseWriter, r *http.Request) {
	c, signed := s.session(r)
	v := clean(r.FormValue("t"), 100)
	d := joinData{Token: v, Form: map[string]string{"name": clean(r.FormValue("name"), 80), "email": strings.ToLower(clean(r.FormValue("email"), 254))}}
	bad := func(msg string, status int) {
		p := s.page(r, c, "join.title", "", d)
		p.Error = msg
		s.render(w, status, "join", p)
	}
	if !s.joinLim.Allow(s.clientIP(r)) {
		bad("err.ratelimit", http.StatusTooManyRequests)
		return
	}
	inv, err := s.findInvite(r, v)
	if err != nil {
		bad("err.invite", http.StatusNotFound)
		return
	}
	d.Invite = inv
	if o, err := s.St.Org(inv.OrgID); err == nil {
		d.School = o.Name
	}
	if r.FormValue("lookup") != "" { // the code form: show the invite
		s.render(w, 200, "join", s.page(r, c, "join.title", "", d))
		return
	}
	var uid int64
	if signed {
		if !auth.Equal(r.FormValue("csrf"), c.CSRF) {
			bad("err.csrf", http.StatusForbidden)
			return
		}
		uid = c.User.ID
	} else {
		pw := r.FormValue("password")
		switch {
		case d.Form["name"] == "" || !strings.Contains(d.Form["email"], "@"):
			bad("err.required", http.StatusBadRequest)
			return
		case auth.CheckPassword(pw) != nil:
			bad("err.password", http.StatusBadRequest)
			return
		case pw != r.FormValue("confirm"):
			bad("err.confirm", http.StatusBadRequest)
			return
		}
		hash, err := auth.HashPassword(pw)
		if err != nil {
			bad("err.internal", 500)
			return
		}
		uid, err = s.St.CreateUser(d.Form["email"], d.Form["name"], hash)
		if errors.Is(err, store.ErrConflict) {
			bad("err.emailtaken", http.StatusConflict)
			return
		}
		if err != nil {
			bad("err.internal", 500)
			return
		}
	}
	if err := s.St.UseInvite(inv.ID); err != nil {
		bad("err.invite", http.StatusNotFound)
		return
	}
	if _, err := s.St.Member(inv.OrgID, uid); err == nil {
		// Already a member: an invite never lowers or raises a role.
		done(w, r, "/", "")
		return
	}
	if err := s.St.AddMember(inv.OrgID, uid, inv.Role); err != nil {
		bad("err.internal", 500)
		return
	}
	s.St.Audit(inv.OrgID, uid, "member.join", "@role."+inv.Role)
	if signed {
		s.St.SetSessionOrg(c.tokenH, inv.OrgID)
	} else {
		s.startSession(w, uid)
	}
	done(w, r, "/", "joined")
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, c *Ctx) {
	s.St.DeleteSession(c.tokenH)
	s.setCookie(w, cookieSession, "", -1, true)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) setLang(w http.ResponseWriter, r *http.Request) {
	l := r.PathValue("lang")
	if l == "en" || l == "hi" {
		s.setCookie(w, cookieLang, l, 365*86400, false)
	}
	http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
}

func (s *Server) setTheme(w http.ResponseWriter, r *http.Request) {
	switch t := r.PathValue("theme"); t {
	case "light", "dark":
		s.setCookie(w, cookieTheme, t, 365*86400, false)
	default:
		s.setCookie(w, cookieTheme, "", -1, false)
	}
	http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
}

// enrolInfo is where a phone lands after scanning a lab's enrolment QR
// code: the code is typed (or the same QR code scanned) on the computer.
func (s *Server) enrolInfo(w http.ResponseWriter, r *http.Request) {
	code := auth.NormCode(r.URL.Query().Get("code"))
	if !validCode(code) {
		code = ""
	}
	s.render(w, 200, "enrolinfo", s.page(r, nil, "enrolinfo.title", "", code))
}

// ---------- QR pairing ----------

type pairData struct {
	Pair store.Pair
	Link string
	Labs []store.Lab
}

func (s *Server) pairPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	link := r.URL.Query().Get("c")
	p, err := s.St.PairByLink(auth.HashToken(link))
	if err != nil || (p.OrgID != 0 && p.OrgID != c.Org.ID) {
		s.fail(w, r, c, http.StatusNotFound, "err.pair")
		return
	}
	labs, _ := s.St.Labs(c.Org.ID)
	s.render(w, 200, "pair", s.page(r, c, "pair.title", "labs", pairData{Pair: p, Link: link, Labs: labs}))
}

func (s *Server) pairPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	p, err := s.St.PairByLink(auth.HashToken(r.FormValue("c")))
	if err != nil || (p.OrgID != 0 && p.OrgID != c.Org.ID) {
		s.fail(w, r, c, http.StatusNotFound, "err.pair")
		return
	}
	if err := s.St.ClaimPair(p.ID, c.Org.ID); err != nil {
		s.fail(w, r, c, http.StatusNotFound, "err.pair")
		return
	}
	if r.FormValue("action") == "deny" {
		s.St.DenyPair(c.Org.ID, p.ID)
		s.St.Audit(c.Org.ID, c.User.ID, "pair.deny", p.Name)
		done(w, r, "/labs", "denied")
		return
	}
	if !s.approve(w, r, c, p.ID, formID(r, "lab"), r.FormValue("ownership")) {
		return
	}
	done(w, r, "/labs", "approved")
}

// approve enrols a waiting computer.
func (s *Server) approve(w http.ResponseWriter, r *http.Request, c *Ctx, pairID, labID int64, ownership string) bool {
	if labID != 0 {
		if _, err := s.St.Lab(c.Org.ID, labID); s.notFound(w, r, c, err) {
			return false
		}
	}
	if ownership != "" && !validOwnership(ownership) {
		ownership = ""
	}
	tok := auth.Token(32)
	if _, err := s.St.ApprovePair(c.Org.ID, pairID, labID, ownership, tok, auth.HashToken(tok)); s.notFound(w, r, c, err) {
		return false
	}
	s.St.Audit(c.Org.ID, c.User.ID, "pair.approve", fmt.Sprint(pairID))
	return true
}

// ---------- Parent view ----------

func parentHash(t string) string { return auth.HashToken("parent:" + t) }

type parentData struct {
	School    string
	Device    string
	ParentURL string
	Eff       Effective
	Hours     any
}

func (s *Server) parentPage(w http.ResponseWriter, r *http.Request) {
	if !s.signinLim.Allow(s.clientIP(r)) {
		s.fail(w, r, nil, http.StatusTooManyRequests, "err.ratelimit")
		return
	}
	d, err := s.St.DeviceByParent(parentHash(r.PathValue("token")))
	if err != nil || d.Ownership != store.OwnIssued {
		s.fail(w, r, nil, http.StatusNotFound, "err.parentlink")
		return
	}
	e, err := s.effective(d)
	if err != nil {
		s.fail(w, r, nil, 500, "err.internal")
		return
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	s.render(w, 200, "parent", s.page(r, nil, "parent.title", "", parentData{School: e.Org.Name, Device: d.Name,
		ParentURL: e.Org.ParentURL, Eff: e}))
}

// ---------- Choosing a school ----------

func (s *Server) switchPage(w http.ResponseWriter, r *http.Request, c *Ctx) {
	if len(c.Schools) == 1 && c.Member.OrgID == 0 {
		s.St.SetSessionOrg(c.tokenH, c.Schools[0].OrgID)
		http.Redirect(w, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
		return
	}
	s.render(w, 200, "switch", s.page(r, c, "switch.title", "", safeNext(r.URL.Query().Get("next"))))
}

func (s *Server) switchPost(w http.ResponseWriter, r *http.Request, c *Ctx) {
	org := formID(r, "org")
	if _, err := s.St.Member(org, c.User.ID); err != nil {
		s.fail(w, r, c, http.StatusNotFound, "err.notfound")
		return
	}
	s.St.SetSessionOrg(c.tokenH, org)
	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}
