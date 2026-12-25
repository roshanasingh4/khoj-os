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
)

// Languages are the supported UI languages, in picker order (docs/i18n.md).
var Languages = []string{"en", "hi", "mr", "bn", "ta", "te", "gu", "kn"}

// fallback is the middle step of the chain lang -> fallback -> en.
var fallback = map[string]string{"mr": "hi", "gu": "hi"}

func supported(l string) bool {
	for _, x := range Languages {
		if x == l {
			return true
		}
	}
	return false
}

// T returns the message for key in lang, formatted with args. Missing keys
// fall back along lang -> hi (Marathi, Gujarati) -> English, then to the key itself.
func T(lang, key string, args ...any) string {
	msg, ok := messages[lang][key]
	if !ok && fallback[lang] != "" {
		msg, ok = messages[fallback[lang]][key]
	}
	if !ok {
		msg, ok = messages["en"][key]
		if !ok {
			return key
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

func hasKey(key string) bool {
	_, ok := messages["en"][key]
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

func fromAcceptLanguage(h string) string {
	best, bestQ := "en", -1.0
	for _, part := range strings.Split(h, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if v, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				q = f
			}
		}
		base, _, _ := strings.Cut(strings.ToLower(tag), "-")
		if supported(base) && q > bestQ {
			best, bestQ = base, q
		}
	}
	return best
}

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
	return T(lang, "fmt.hm", m/60, m%60)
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
