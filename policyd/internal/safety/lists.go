// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package safety holds the child online safety blocklists khoj-policyd
// filters DNS with (docs/contracts.md, "Child online safety"). The lists
// are read with safety/'s own reader, checked against their manifest, and
// read again when the manifest changes; a set that fails its checks is
// logged and the last good set is kept.
package safety

import (
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/roshanasingh4/khoj-os/safety/blocklist"
)

// DefaultDir is where safety/ installs the lists.
const DefaultDir = "/usr/share/khoj/safety/blocklists"

// CheckEvery is how often the manifest is looked at for a new set. The
// lists change only with an OS update, so this is rarely more than a stat.
const CheckEvery = time.Minute

// Lists is the current blocklist set. The zero value has no lists.
type Lists struct {
	Dir string
	Log *slog.Logger
	// Now is the clock for CheckEvery (default time.Now).
	Now func() time.Time

	set      atomic.Pointer[blocklist.Set]
	loadMu   sync.Mutex
	stamp    string // manifest size and mtime of the set in use, or of the last failed one
	checked  atomic.Int64
	checking atomic.Bool
}

// Open returns Lists for dir and loads them once. Missing or bad lists are
// logged; lookups then block nothing until a good set appears.
func Open(dir string, log *slog.Logger) *Lists {
	l := &Lists{Dir: dir, Log: log}
	l.Refresh()
	return l
}

func (l *Lists) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Lists) log() *slog.Logger {
	if l.Log != nil {
		return l.Log
	}
	return slog.Default()
}

// Refresh loads the lists again if the manifest changed since the last
// load. A set that does not load is logged and the one in use is kept.
func (l *Lists) Refresh() {
	if l == nil {
		return
	}
	l.loadMu.Lock()
	defer l.loadMu.Unlock()
	l.checked.Store(l.now().UnixNano())
	fi, err := os.Stat(filepath.Join(l.Dir, "manifest.json"))
	stamp := ""
	if err == nil {
		stamp = fi.ModTime().UTC().Format(time.RFC3339Nano) + "/" + strconv.FormatInt(fi.Size(), 10)
	}
	if stamp == l.stamp {
		return
	}
	l.stamp = stamp
	if err != nil {
		if l.set.Load() != nil {
			l.log().Warn("safety blocklists gone; keeping the last good set", "dir", l.Dir, "err", err)
		} else {
			l.log().Warn("no safety blocklists; DNS is not filtered by them", "dir", l.Dir, "err", err)
		}
		return
	}
	s, err := blocklist.Load(l.Dir)
	if err != nil {
		l.log().Error("safety blocklists failed their checks; keeping the last good set", "dir", l.Dir, "err", err)
		return
	}
	l.set.Store(s)
	l.log().Info("safety blocklists loaded", "version", s.Manifest.Version,
		"phishing", s.Len("phishing"), "malware", s.Len("malware"), "gambling", s.Len("gambling"), "adult", s.Len("adult"))
}

// maybeRefresh starts a refresh in the background when CheckEvery has
// passed, so lookups never wait for a load.
func (l *Lists) maybeRefresh() {
	if l.now().UnixNano()-l.checked.Load() < int64(CheckEvery) || !l.checking.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer l.checking.Store(false)
		l.Refresh()
	}()
}

// Lookup returns the category that lists name ("phishing", "malware",
// "gambling" or "adult"), or "" when it is not listed or the allow-list
// covers it.
func (l *Lists) Lookup(name string) string {
	if l == nil {
		return ""
	}
	l.maybeRefresh()
	s := l.set.Load()
	if s == nil || AlwaysAllowed(name) {
		return ""
	}
	return s.Lookup(name)
}

// AlwaysAllowedSites are names the safety filter never blocks, whatever the
// lists say: the NCERT books download and its manual fallback, and the
// read-aloud voice download from Hugging Face (pinned files, checked by
// sha256). They and their subdomains are covered.
var AlwaysAllowedSites = []string{"ncert.nic.in", "huggingface.co", "hf.co"}

// AlwaysAllowed reports whether name is, or is under, an AlwaysAllowedSites
// entry (case and a trailing dot ignored).
func AlwaysAllowed(name string) bool {
	name = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), ".")
	for _, s := range AlwaysAllowedSites {
		if name == s || strings.HasSuffix(name, "."+s) {
			return true
		}
	}
	return false
}

// Version is the version of the set in use, or "" without lists.
func (l *Lists) Version() string {
	if l == nil {
		return ""
	}
	if s := l.set.Load(); s != nil {
		return s.Manifest.Version
	}
	return ""
}
