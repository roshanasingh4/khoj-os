// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package safety

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/safety/safetytest"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestLookupCategoriesAndAllowList(t *testing.T) {
	dir := t.TempDir()
	safetytest.Write(t, dir, "2026.12.20")
	l := Open(dir, quiet)
	for name, want := range map[string]string{
		"casino.example":     "gambling",
		"www.casino.example": "gambling",
		"Phish.Example.":     "phishing",
		"malware.example":    "malware",
		"adult.example":      "adult",
		"ok.adult.example":   "", // allow-list wins
		"x.ok.adult.example": "",
		"gov.in":             "",
		"ncert.nic.in":       "", // always allowed, though on a list
		"WWW.NCERT.NIC.IN.":  "",
		"wikipedia.org":      "",
		"notcasino.example":  "",
		"127.0.0.1":          "",
		"":                   "",
	} {
		if got := l.Lookup(name); got != want {
			t.Errorf("Lookup(%q) = %q, want %q", name, got, want)
		}
	}
	if l.Version() != "2026.12.20" {
		t.Errorf("version %q", l.Version())
	}
}

func TestMissingListsBlockNothing(t *testing.T) {
	l := Open(filepath.Join(t.TempDir(), "none"), quiet)
	if l.Lookup("casino.example") != "" || l.Version() != "" {
		t.Error("lists without a folder")
	}
	var nilLists *Lists
	if nilLists.Lookup("casino.example") != "" || nilLists.Version() != "" {
		t.Error("nil lists")
	}
}

func TestBadSetKeepsTheLastGoodOne(t *testing.T) {
	dir := t.TempDir()
	safetytest.Write(t, dir, "2026.12.20")
	l := Open(dir, quiet)
	// A tampered list: its SHA-256 no longer matches the manifest.
	if err := os.WriteFile(filepath.Join(dir, "gambling.txt"), []byte("other.example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	touch(t, dir)
	l.Refresh()
	if l.Lookup("casino.example") != "gambling" || l.Version() != "2026.12.20" {
		t.Error("last good set not kept")
	}
	// A new good set replaces it.
	safetytest.Write(t, dir, "2027.01.05")
	touch(t, dir)
	l.Refresh()
	if l.Version() != "2027.01.05" || l.Lookup("casino.example") != "gambling" {
		t.Errorf("new set not loaded: %q", l.Version())
	}
}

func TestLookupChecksForANewSet(t *testing.T) {
	dir := t.TempDir()
	safetytest.Write(t, dir, "2026.12.20")
	now := time.Now()
	l := &Lists{Dir: dir, Log: quiet, Now: func() time.Time { return now }}
	l.Refresh()
	safetytest.Write(t, dir, "2027.01.05")
	touch(t, dir)
	l.Lookup("x.example")
	if l.Version() != "2026.12.20" {
		t.Error("checked again before CheckEvery")
	}
	now = now.Add(CheckEvery + time.Second)
	l.Lookup("x.example")
	deadline := time.Now().Add(5 * time.Second)
	for l.Version() != "2027.01.05" {
		if time.Now().After(deadline) {
			t.Fatal("new set not picked up")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// touch moves the manifest's mtime on, so the change is seen even on file
// systems with coarse timestamps.
func touch(t *testing.T, dir string) {
	t.Helper()
	p := filepath.Join(dir, "manifest.json")
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	next := fi.ModTime().Add(time.Duration(1+len(t.Name())) * time.Second)
	if err := os.Chtimes(p, next, next); err != nil {
		t.Fatal(err)
	}
}

func TestAlwaysAllowed(t *testing.T) {
	for name, want := range map[string]bool{
		"ncert.nic.in": true, "www.ncert.nic.in": true, "NCERT.nic.in.": true, " ncert.nic.in ": true,
		"notncert.nic.in": false, "ncert.nic.in.evil.example": false, "nic.in": false, "": false,
	} {
		if got := AlwaysAllowed(name); got != want {
			t.Errorf("AlwaysAllowed(%q) = %v", name, got)
		}
	}
}
