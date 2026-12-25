// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"strings"
	"testing"
)

// App ids follow the dashboard's rule (docs/review-notes.md): Flatpak ids
// are case-sensitive, up to 128 characters.
func TestAppIDsMatchTheDashboard(t *testing.T) {
	for _, ok := range []string{"khoj-books", "org.gnome.Calculator", "org.libreoffice.LibreOffice", "A", strings.Repeat("a", MaxAppIDLen)} {
		if !ValidApp(ok) {
			t.Errorf("%q refused", ok)
		}
	}
	for _, bad := range []string{"", "-x", ".x", "Khoj Browser", "a/b", "ä", strings.Repeat("a", MaxAppIDLen+1)} {
		if ValidApp(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
	p, err := Parse([]byte(`{"version":1,"allowed_apps":["khoj-browser","org.gnome.Calculator"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if ok, _ := p.AppAllowed("org.gnome.Calculator"); !ok {
		t.Error("Flatpak id not allowed")
	}
	if ok, _ := p.AppAllowed("org.gnome.calculator"); ok {
		t.Error("app ids must be case-sensitive")
	}
}
