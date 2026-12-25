// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

import (
	"io/fs"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	catalog "github.com/roshanasingh4/khoj-os/dashboard/i18n"
	"github.com/roshanasingh4/khoj-os/i18n"
)

// catalogs reads every dashboard catalog, keyed by locale.
func catalogs(t *testing.T) map[string]map[string]string {
	t.Helper()
	out := map[string]map[string]string{}
	for _, l := range Languages {
		data, err := fs.ReadFile(catalog.FS, l.Code+".json")
		if err != nil {
			continue
		}
		m, err := i18n.Decode(data)
		if err != nil {
			t.Fatalf("%s.json: %v", l.Code, err)
		}
		out[l.Code] = m
	}
	return out
}

// TestMessageParity checks that en and hi are complete and that every
// catalog's messages use the same arguments as English.
func TestMessageParity(t *testing.T) {
	all := catalogs(t)
	en, hi := all["en"], all["hi"]
	for k := range en {
		if _, ok := hi[k]; !ok {
			t.Errorf("key %q has no Hindi message", k)
		}
	}
	for lang, m := range all {
		for k, v := range m {
			e, ok := en[k]
			if ok && lang != "hi" {
				continue // the other languages' arguments are the i18n workflow's check
			}
			if !ok {
				t.Errorf("%s key %q has no English message", lang, k)
				continue
			}
			pe, _ := i18n.Placeholders(e)
			pv, _ := i18n.Placeholders(v)
			if !reflect.DeepEqual(slices.Sorted(maps.Keys(pe)), slices.Sorted(maps.Keys(pv))) {
				t.Errorf("%s %q: arguments differ from English", lang, k)
			}
		}
	}
}

func TestMessageStyle(t *testing.T) {
	all := catalogs(t)
	for lang, m := range all {
		for k, v := range m {
			if strings.ContainsRune(v, '—') {
				t.Errorf("%s %q contains an em dash", lang, k)
			}
			if strings.TrimSpace(v) == "" {
				t.Errorf("%s %q is empty", lang, k)
			}
		}
	}
	// The dashboard is a parent-facing screen: Hindi says माता-पिता
	// ("Parent or teacher PIN" is "माता-पिता या टीचर का पिन"), never the
	// formal अभिभावक. A legal guardian is कानूनी संरक्षक.
	for k, v := range all["hi"] {
		if strings.Contains(v, "अभिभावक") {
			t.Errorf("hi %q uses अभिभावक; use माता-पिता", k)
		}
	}
}

// TestPlurals checks the counts that are plural messages.
func TestPlurals(t *testing.T) {
	for _, c := range []struct {
		lang, key string
		args      []any
		want      string
	}{
		{"en", "ago.days", []any{1}, "1 day ago"},
		{"en", "ago.days", []any{3}, "3 days ago"},
		{"en", "groups.members", []any{1}, "1 member"},
		{"en", "os.use.total", []any{"2 h", 7}, "2 h in total over 7 days"},
		{"en", "fmt.hm", []any{1, "05"}, "1 h 05 min"},
		{"hi", "ago.days", []any{2}, "2 दिन पहले"},
	} {
		if got := T(c.lang, c.key, c.args...); got != c.want {
			t.Errorf("T(%s, %s, %v) = %q, want %q", c.lang, c.key, c.args, got, c.want)
		}
	}
	if got := TN("en", "help.search.count", "n", 1); got != "1 guide found" {
		t.Errorf("one guide: %q", got)
	}
	if got := countTemplate("en", "help.search.count"); got != "{n} guides found" {
		t.Errorf("count template: %q", got)
	}
	if got := TN("en", "help.search.none", "q", "{q}"); got != "No guides match “{q}”." {
		t.Errorf("literal placeholder: %q", got)
	}
	if got := T("en", "no.such.key"); got != "no.such.key" {
		t.Errorf("missing key: %q", got)
	}
	// Marathi falls back to Hindi, Tamil to English, key by key.
	if bundle.For("mr").Chain()[1] != "hi" || bundle.For("ta").Chain()[1] != "en" {
		t.Errorf("fallback chains %v %v", bundle.For("mr").Chain(), bundle.For("ta").Chain())
	}
}

// TestTemplateKeysExist checks every literal key the templates translate.
func TestTemplateKeysExist(t *testing.T) {
	re := regexp.MustCompile(`\.(?:T|TN|CountTemplate) "([a-z0-9_.]+)"`)
	err := fs.WalkDir(templateFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templateFS.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !hasKey(m[1]) {
				t.Errorf("%s uses unknown message key %q", p, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAcceptLanguage(t *testing.T) {
	for h, want := range map[string]string{
		"":                        "en",
		"hi-IN,hi;q=0.9,en;q=0.8": "hi",
		"en-IN,en;q=0.9,hi;q=0.8": "en",
		"fr,hi;q=0.5":             "hi",
		"ta-IN":                   "ta",
		"fr, mr;q=0.4":            "mr",
		"en;q=0.2, hi;q=0.7":      "hi",
	} {
		if got := fromAcceptLanguage(h); got != want {
			t.Errorf("fromAcceptLanguage(%q) = %q, want %q", h, got, want)
		}
	}
}

func TestFormatMinutes(t *testing.T) {
	for _, tc := range []struct {
		lang string
		m    int
		want string
	}{
		{"en", 0, "0 min"}, {"en", 59, "59 min"}, {"en", 61, "1 h 01 min"}, {"hi", 125, "2 घंटे 05 मिनट"},
	} {
		if got := formatMinutes(tc.lang, tc.m); got != tc.want {
			t.Errorf("formatMinutes(%s, %d) = %q, want %q", tc.lang, tc.m, got, tc.want)
		}
	}
	if got := T("hi", "tile.days.value", 3, 7); got != "7 में से 3" {
		t.Errorf("Hindi argument order: %q", got)
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/groups/1": "/groups/1", "": "/", "//evil.example": "/", "https://evil.example": "/",
		"/\\evil.example": "/", "groups": "/",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}
