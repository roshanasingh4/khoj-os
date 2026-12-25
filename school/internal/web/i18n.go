// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	_ "embed"
	"fmt"
	"strings"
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
