// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package safetytest writes small blocklist folders for tests.
package safetytest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/roshanasingh4/khoj-os/safety/blocklist"
)

// Write writes a blocklist folder into dir with the given version:
// casino.example (gambling), phish.example and ncert.nic.in (phishing; the
// latter must still never be blocked), malware.example (malware),
// adult.example (adult), and an allow-list with gov.in and ok.adult.example.
func Write(t testing.TB, dir, version string) {
	t.Helper()
	m := blocklist.Manifest{Schema: blocklist.Schema, Version: version, Categories: map[string]blocklist.FileInfo{}}
	for cat, ds := range map[string][]string{
		"gambling": {"casino.example"},
		"phishing": {"phish.example", "ncert.nic.in"},
		"malware":  {"malware.example"},
		"adult":    {"adult.example"},
	} {
		fi, err := blocklist.WriteList(dir, cat+".txt", []string{"test " + cat}, blocklist.Compact(ds))
		if err != nil {
			t.Fatal(err)
		}
		m.Categories[cat] = fi
	}
	fi, err := blocklist.WriteList(dir, "allow.txt", nil, []string{"gov.in", "ok.adult.example"})
	if err != nil {
		t.Fatal(err)
	}
	m.Allow = &fi
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
