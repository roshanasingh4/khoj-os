// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package join

import (
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	c := Code{Server: "https://reports.example.org/", School: "09120100101", Name: "GSSS Rampur", Token: "kft_abc"}
	s := Make(c)
	// Pasted with a line break in the middle.
	got, err := Parse(s[:10] + "\n " + s[10:])
	if err != nil || got.Server != "https://reports.example.org" || got.School != c.School || got.Token != c.Token {
		t.Fatalf("%+v %v", got, err)
	}
	bad := []string{"", "kft_abc", Prefix + "!!", Make(Code{Server: "ftp://x", School: "a", Token: "kft_x"}),
		Make(Code{Server: "https://x", School: "a b", Token: "kft_x"}), Make(Code{Server: "https://x", School: "a", Token: "x"}),
		Make(Code{Server: "https://u:p@x", School: "a", Token: "kft_x"}), Prefix + strings.Repeat("A", 3000)}
	for _, b := range bad {
		if _, err := Parse(b); err == nil {
			t.Errorf("%q was taken", b)
		}
	}
}
