// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/auth"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

// normalizeEmail validates an address and returns it trimmed and lower-cased.
func normalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 254 {
		return "", false
	}
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || a.Name != "" {
		return "", false
	}
	return s, true
}

// passwordError returns the i18n key for a rejected new password, or "".
func passwordError(pw, confirm string) string {
	switch err := auth.CheckPasswordPolicy(pw); {
	case errors.Is(err, auth.ErrPasswordTooShort):
		return "err.pwshort"
	case err != nil:
		return "err.pwlong"
	case pw != confirm:
		return "err.pwmatch"
	}
	return ""
}

// cleanName trims s and checks it is 1 to max printable characters.
func cleanName(s string, max int) (string, bool) {
	s = strings.TrimSpace(s)
	n := 0
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return "", false
		}
		n++
	}
	return s, n >= 1 && n <= max
}

func (w *Web) home(rw http.ResponseWriter, r *http.Request, st *reqState) {
	http.Redirect(rw, r, "/computers", http.StatusSeeOther)
}

type loginData struct {
	Email string
	Next  string
}

func (w *Web) loginPage(rw http.ResponseWriter, r *http.Request) {
	if _, _, _, ok := w.loadSession(r); ok {
		http.Redirect(rw, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
		return
	}
	if n, err := w.st.CountAdmins(r.Context()); err == nil && n == 0 {
		w.render(rw, r, http.StatusOK, "error", &Page{Title: "setup.title", Data: "setup.pending"})
		return
	}
	w.render(rw, r, http.StatusOK, "login", &Page{Title: "login.title", CSRF: w.anonCSRF(rw, r),
		Data: loginData{Next: safeNext(r.URL.Query().Get("next"))}})
}

func (w *Web) loginSubmit(rw http.ResponseWriter, r *http.Request) {
	if !w.checkAnonCSRF(rw, r) {
		w.errorPage(rw, r, http.StatusForbidden, "err.csrf")
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.PostFormValue("email")))
	pw := r.PostFormValue("password")
	next := safeNext(r.PostFormValue("next"))
	fail := func(status int, key string) {
		w.render(rw, r, status, "login", &Page{Title: "login.title", CSRF: w.anonCSRF(rw, r), Error: key,
			Data: loginData{Email: email, Next: next}})
	}
	if len(email) > 254 {
		fail(http.StatusUnauthorized, "err.login")
		return
	}
	ip := w.opt.ClientIP(r)
	if w.loginIP.Blocked(ip) || w.loginUser.Blocked(email) {
		w.log.Warn("login rate limited")
		fail(http.StatusTooManyRequests, "err.toomany")
		return
	}
	u, err := w.st.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		w.internal(rw, r, "login lookup", err)
		return
	}
	if err != nil {
		auth.BurnTime(pw)
	}
	if err != nil || !auth.VerifyPassword(u.PasswordHash, pw) {
		w.loginIP.Add(ip)
		w.loginUser.Add(email)
		w.log.Info("login failed")
		fail(http.StatusUnauthorized, "err.login")
		return
	}
	w.loginUser.Reset(email)
	if auth.NeedsRehash(u.PasswordHash) {
		if h, err := auth.HashPassword(pw); err == nil {
			_ = w.st.SetPassword(r.Context(), u.ID, h)
		}
	}
	if err := w.startSession(rw, r, u); err != nil {
		w.internal(rw, r, "start session", err)
		return
	}
	w.log.Info("login", "user", u.ID)
	http.Redirect(rw, r, next, http.StatusSeeOther)
}

func (w *Web) logout(rw http.ResponseWriter, r *http.Request, st *reqState) {
	if err := w.st.DeleteSession(r.Context(), st.tokenHash); err != nil {
		w.internal(rw, r, "logout", err)
		return
	}
	w.setCookie(rw, r, "khoj_session", "", -1)
	redirect(rw, r, "/login", "signed_out")
}
