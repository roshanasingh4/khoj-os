// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package i18n

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/fleet/internal/status"
)

func TestEveryKeyHasHindi(t *testing.T) {
	if m := MissingHindi(); len(m) > 0 {
		sort.Strings(m)
		t.Fatalf("no Hindi for: %s", strings.Join(m, ", "))
	}
	for k := range hi {
		if _, ok := en[k]; !ok {
			t.Errorf("Hindi key %q has no English", k)
		}
	}
}

var verb = regexp.MustCompile(`%(\[\d\])?[a-z%]`)

// The same placeholders in both languages, so arguments mean the same.
func TestPlaceholdersMatch(t *testing.T) {
	count := func(s string) map[string]int {
		m := map[string]int{}
		for _, v := range verb.FindAllString(s, -1) {
			if v == "%%" {
				continue
			}
			m[v[len(v)-1:]]++
		}
		for _, p := range []string{"{n}", "{of}", "{detail}"} {
			m[p] = strings.Count(s, p)
		}
		return m
	}
	for k, e := range en {
		h, ok := hi[k]
		if !ok {
			continue
		}
		if fmt.Sprint(count(e)) != fmt.Sprint(count(h)) {
			t.Errorf("%s: %q and %q use different placeholders", k, e, h)
		}
	}
}

func TestReasonsAndLevelsHaveWords(t *testing.T) {
	for _, l := range []status.Level{status.Green, status.Amber, status.Red} {
		for _, lang := range Langs {
			if s := Level(lang, l); strings.HasPrefix(s, "level.") {
				t.Errorf("%s: no word for %v", lang, l)
			}
		}
	}
	codes := []string{status.NotReporting, status.Late, status.DiskFailing, status.DiskFull, status.LowUse, status.LabUnused,
		status.BatchMade, status.NoData}
	for _, c := range codes {
		for _, lang := range Langs {
			if s := Reason(lang, status.Reason{Code: c, N: 3, Of: 5}); strings.HasPrefix(s, "reason.") || strings.Contains(s, "{") {
				t.Errorf("%s %s: %q", lang, c, s)
			}
		}
	}
}

func TestFormatting(t *testing.T) {
	if got := T("hi", "pc.free", "10 GB", "100 GB"); got != "100 GB में से 10 GB खाली" {
		t.Errorf("Hindi argument order: %q", got)
	}
	if got := T("en", "no.such.key"); got != "no.such.key" {
		t.Errorf("missing key: %q", got)
	}
}
