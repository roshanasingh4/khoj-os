// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	catalog "github.com/roshanasingh4/khoj-os/dashboard/i18n"
	"github.com/roshanasingh4/khoj-os/i18n"
)

// bundle holds the catalogs in dashboard/i18n. A catalog that does not
// parse stops the server at start-up (and fails the tests), never a page.
var bundle = func() *i18n.Bundle {
	b, err := i18n.Load(catalog.FS, ".", i18n.Options{})
	if err != nil {
		panic(err)
	}
	return b
}()

// Languages are the supported UI languages, in picker order (docs/i18n.md).
var Languages = i18n.Languages

func supported(l string) bool { return l != "" && i18n.Normalize(l) == l }

// T returns the message for key in lang. args fill the message's
// positional arguments {0}, {1}, ...; a plural argument takes a number.
// Missing keys fall back along the chain (mr, gu -> hi -> en; the others
// -> en), then to the key itself.
func T(lang, key string, args ...any) string {
	a := make(i18n.Args, len(args))
	for i, v := range args {
		a[strconv.Itoa(i)] = v
	}
	return bundle.For(lang).T(key, a)
}

// TN is T with named arguments: TN(lang, "help.search.none", "q", query).
func TN(lang, key string, kv ...any) string {
	a := make(i18n.Args, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		a[fmt.Sprint(kv[i])] = kv[i+1]
	}
	return bundle.For(lang).T(key, a)
}

// countTemplate is the plural message key for counts above one, with the
// count left as the literal text {n}, for scripts that fill it in
// (docs/guides/assets/search.js). 7 is "other" in every Khoj language.
func countTemplate(lang, key string) string {
	return strings.ReplaceAll(TN(lang, key, "n", 7), "7", "{n}")
}

func hasKey(key string) bool {
	_, _, ok := bundle.For("en").Lookup(key)
	return ok
}

// lang picks the UI language: the khoj_lang cookie, else Accept-Language,
// else English.
func (w *Web) lang(r *http.Request) string {
	if c, err := r.Cookie("khoj_lang"); err == nil && supported(c.Value) {
		return c.Value
	}
	return fromAcceptLanguage(r.Header.Get("Accept-Language"))
}

func fromAcceptLanguage(h string) string { return i18n.Negotiate(h, "") }

func (w *Web) setLang(rw http.ResponseWriter, r *http.Request) {
	l := r.PathValue("lang")
	if !supported(l) {
		w.notFound(rw, r)
		return
	}
	http.SetCookie(rw, &http.Cookie{
		Name: "khoj_lang", Value: l, Path: "/", MaxAge: 365 * 24 * 3600,
		HttpOnly: true, Secure: w.secure(r), SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(rw, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
}

// themeOf is the colour theme the guardian chose, or "" to follow the
// system setting.
func themeOf(r *http.Request) string {
	if c, err := r.Cookie("khoj_theme"); err == nil && (c.Value == "light" || c.Value == "dark") {
		return c.Value
	}
	return ""
}

// setTheme remembers light, dark or system (which follows the device) in
// a cookie, so the page is drawn in the right colours from the first byte,
// with or without JavaScript.
func (w *Web) setTheme(rw http.ResponseWriter, r *http.Request) {
	t := r.PathValue("theme")
	if t != "light" && t != "dark" && t != "system" {
		w.notFound(rw, r)
		return
	}
	c := &http.Cookie{
		Name: "khoj_theme", Value: t, Path: "/", MaxAge: 365 * 24 * 3600,
		HttpOnly: true, Secure: w.secure(r), SameSite: http.SameSiteLaxMode,
	}
	if t == "system" {
		c.Value, c.MaxAge = "", -1
	}
	http.SetCookie(rw, c)
	http.Redirect(rw, r, safeNext(r.URL.Query().Get("next")), http.StatusSeeOther)
}

func formatDate(lang string, v any) string {
	var t time.Time
	switch x := v.(type) {
	case time.Time:
		if x.IsZero() {
			return ""
		}
		t = x.Local()
	case string:
		p, err := time.Parse(time.DateOnly, x)
		if err != nil {
			return x
		}
		t = p
	default:
		return fmt.Sprint(v)
	}
	return fmt.Sprintf("%d %s %d", t.Day(), T(lang, "month."+strconv.Itoa(int(t.Month()))), t.Year())
}

func formatShortDate(lang, date string) string {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d %s", t.Day(), T(lang, "month."+strconv.Itoa(int(t.Month()))))
}

func formatDateTime(lang string, t time.Time) string {
	if t.IsZero() {
		return ""
	}
	t = t.Local()
	return fmt.Sprintf("%s, %02d:%02d", formatDate(lang, t), t.Hour(), t.Minute())
}

func formatMinutes(lang string, m int) string {
	if m < 60 {
		return T(lang, "fmt.m", m)
	}
	// Minutes are zero-padded ("1 h 05 min"), so they go in as text.
	return T(lang, "fmt.hm", m/60, fmt.Sprintf("%02d", m%60))
}

func formatAgo(lang string, t, now time.Time) string {
	if t.IsZero() {
		return T(lang, "ago.never")
	}
	d := now.Sub(t)
	switch {
	case d < 2*time.Minute:
		return T(lang, "ago.now")
	case d < time.Hour:
		return T(lang, "ago.minutes", int(d.Minutes()))
	case d < 48*time.Hour:
		return T(lang, "ago.hours", int(d.Hours()))
	default:
		return T(lang, "ago.days", int(d.Hours()/24))
	}
}
