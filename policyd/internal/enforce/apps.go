// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// AppsDir holds the apps' launcher entries (docs/contracts.md, "Life
// skills": /usr/share/khoj-os/apps.d/<app id>.json). Every app installs
// one, so the app blocks follow new apps without a change here
// (security review P9).
const AppsDir = "/usr/share/khoj-os/apps.d"

// Pages no launcher entry may claim: Khoj's own pages and APIs, which
// must stay open whatever the policy says.
var (
	protectedPorts = []string{"8730", "8731", "8736", "8738", "8740", "8745", "8747", "8756", "8763", "8764"}
	protectedPaths = []string{"/", "/api", "/blocked", "/setup", "/guardian", "/shared", "/safety", "/reader-mode", "/classroom"}
)

type launcher struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	ShellPath string `json:"shell_path"`
}

// LoadApps reads the launcher entries in dir and returns each app's
// addresses, in AppPatterns' form. Entries that are malformed, name
// khoj-browser, point off this computer or at one of Khoj's own pages are
// skipped and logged. A missing dir gives none.
func LoadApps(dir string, log *slog.Logger) map[string][]string {
	if log == nil {
		log = slog.Default()
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(files)
	out := map[string][]string{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil || len(data) > 64<<10 {
			log.Warn("launcher entry not read", "file", f, "err", err)
			continue
		}
		var l launcher
		if err := json.Unmarshal(data, &l); err != nil {
			log.Warn("launcher entry not read", "file", f, "err", err)
			continue
		}
		pats, err := launcherPatterns(l)
		if err != nil {
			log.Warn("launcher entry skipped", "file", f, "err", err)
			continue
		}
		for _, p := range pats {
			if !slices.Contains(out[l.ID], p) {
				out[l.ID] = append(out[l.ID], p)
			}
		}
	}
	return out
}

func launcherPatterns(l launcher) ([]string, error) {
	if !policy.ValidApp(l.ID) || l.ID == "khoj-browser" {
		return nil, fmt.Errorf("bad app id %q", l.ID)
	}
	var out []string
	if l.URL != "" {
		u, err := url.Parse(l.URL)
		if err != nil || u.Scheme != "http" || u.User != nil {
			return nil, fmt.Errorf("%s: url must be http on this computer", l.ID)
		}
		switch u.Hostname() {
		case "127.0.0.1", "localhost", "::1":
		default:
			return nil, fmt.Errorf("%s: url must be http on this computer", l.ID)
		}
		port := u.Port()
		if port == "" {
			port = "80"
		}
		origin := "http://" + net.JoinHostPort("127.0.0.1", port)
		if port == "8730" {
			// A page khoj-web serves: block its path, never the shell.
			p, err := appPath(u.Path)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", l.ID, err)
			}
			out = append(out, LocalPages+p)
		} else {
			if slices.Contains(protectedPorts, port) {
				return nil, fmt.Errorf("%s: port %s is one of Khoj's own pages", l.ID, port)
			}
			out = append(out, origin)
		}
	}
	if l.ShellPath != "" {
		p, err := appPath(l.ShellPath)
		if err != nil {
			return nil, fmt.Errorf("%s: shell_path: %w", l.ID, err)
		}
		if !slices.Contains(out, LocalPages+p) {
			out = append(out, LocalPages+p)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no url", l.ID)
	}
	return out, nil
}

// appPath checks a path under khoj-web for an app: "/practice/" becomes
// "/practice". Chromium matches path prefixes as strings, so the path may
// neither cover one of Khoj's own pages nor be covered by one.
func appPath(p string) (string, error) {
	p = strings.TrimRight(p, "/")
	if p == "" || !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "*?#%\\ ") || strings.Contains(p, "..") {
		return "", fmt.Errorf("bad path %q", p)
	}
	for _, q := range protectedPaths {
		if q == "/" {
			continue
		}
		if strings.HasPrefix(q, p) || strings.HasPrefix(p, q+"/") || p == q {
			return "", fmt.Errorf("path %q overlaps Khoj's own %q", p, q)
		}
	}
	return p, nil
}

// MergeApps adds the launcher entries' addresses to the built-in ones.
func MergeApps(builtin, entries map[string][]string) map[string][]string {
	out := make(map[string][]string, len(builtin)+len(entries))
	for id, pats := range builtin {
		out[id] = slices.Clone(pats)
	}
	for id, pats := range entries {
		for _, p := range pats {
			if !slices.Contains(out[id], p) {
				out[id] = append(out[id], p)
			}
		}
	}
	return out
}
