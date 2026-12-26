// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/i18n"
	catalog "github.com/roshanasingh4/khoj-os/school/i18n"
	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// The dashboard's strings are in school/i18n/<locale>.json (docs/i18n.md):
// en and hi complete, the other six languages as translators fill them.
// A key a language lacks falls back to English.
var bundle = func() *i18n.Bundle {
	b, err := i18n.Load(catalog.FS, ".", i18n.Options{Fallback: map[string]string{"*": "en"}})
	if err != nil {
		panic(err)
	}
	return b
}()

// Languages are the UI languages, in picker order, each named in its own
// script (docs/i18n.md).
var Languages = i18n.Languages

// langOK reports whether l is one of the eight UI languages.
func langOK(l string) bool { return l != "" && i18n.Normalize(l) == l }

// hasMessage reports whether English has the key (every key starts there).
func hasMessage(key string) bool {
	_, _, ok := bundle.For("en").Lookup(key)
	return ok
}

// tr translates a key. Arguments fill the message's positional
// placeholders {0}, {1}, ...; a key no catalog has shows as itself (the
// tests check that none is missing).
func tr(lang, key string, args ...any) string {
	a := make(i18n.Args, len(args))
	for i, v := range args {
		a[strconv.Itoa(i)] = v
	}
	return bundle.For(lang).T(key, a)
}

// isFlash reports whether ?ok= names a known confirmation.
func isFlash(f string) bool {
	return hasMessage("ok." + f)
}

// codeKindKey names an enrolment code's kind as a message key, for the audit log.
func codeKindKey(c store.EnrolCode) string {
	switch {
	case c.Kind == store.KindCode:
		return "@codes.code"
	case c.Note == "usb":
		return "@enrol.file.usb"
	}
	return "@enrol.file.image"
}

// auditText is an audit line in the reader's language: the message
// "audit.<action>" with the stored arguments, "@key" arguments translated.
// Lines it cannot read are shown as stored.
func auditText(lang string, e store.AuditEntry) string {
	var args []string
	if json.Unmarshal([]byte(e.Detail), &args) != nil {
		return e.Action + " " + e.Detail
	}
	vals := make([]any, len(args))
	for i, a := range args {
		if k, ok := strings.CutPrefix(a, "@"); ok {
			a = tr(lang, k)
		}
		vals[i] = a
	}
	key := "audit." + e.Action
	if !hasMessage(key) {
		return strings.TrimSpace(e.Action + " " + strings.Join(args, ", "))
	}
	return tr(lang, key, vals...)
}
