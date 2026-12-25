// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/roshanasingh4/khoj-os/school/internal/store"
)

// messages.txt holds every string the dashboard shows, in English and
// Hindi, one "key|en|hi" line each.
//
//go:embed messages.txt
var messagesTxt string

var messages = parseMessages(messagesTxt)

func parseMessages(s string) map[string][2]string {
	out := map[string][2]string{}
	for _, line := range strings.Split(s, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			panic("messages.txt: bad line: " + line)
		}
		un := func(v string) string { return strings.ReplaceAll(v, `\n`, "\n") }
		out[parts[0]] = [2]string{un(parts[1]), un(parts[2])}
	}
	return out
}

// tr translates a key, formatting any arguments. A missing key shows as
// itself (the tests check that none is missing).
func tr(lang, key string, args ...any) string {
	m, ok := messages[key]
	if !ok {
		return key
	}
	s := m[0]
	if lang == "hi" && m[1] != "" {
		s = m[1]
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// isFlash reports whether ?ok= names a known confirmation.
func isFlash(f string) bool {
	_, ok := messages["ok."+f]
	return ok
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
	if _, ok := messages[key]; !ok {
		return strings.TrimSpace(e.Action + " " + strings.Join(args, ", "))
	}
	return tr(lang, key, vals...)
}
