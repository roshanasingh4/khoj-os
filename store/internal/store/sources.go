// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Source is somewhere apps can be installed from without the internet: a USB stick made with
// "flatpak create-usb" (or "khoj-store export-usb"), or a school hub serving such a folder.
type Source struct {
	Kind  string   `json:"kind"` // usb, hub
	Path  string   `json:"path,omitempty"`
	URL   string   `json:"url,omitempty"`
	Label string   `json:"label"`
	Apps  []string `json:"apps"` // catalog apps on it
}

// usbSources finds mounted folders with a create-usb repository (<mount>/.ostree/repo) and lists the
// catalog apps on each. Only the catalog's apps are offered; Flatpak checks every commit's signature
// against the Khoj Apps remote's key when it installs.
func (s *Server) usbSources() []Source {
	var out []Source
	seen := map[string]bool{}
	for _, pat := range s.cfg.MediaGlobs {
		dirs, _ := filepath.Glob(pat)
		for _, d := range dirs {
			repo := filepath.Join(d, ".ostree", "repo")
			if seen[repo] {
				continue
			}
			if st, err := os.Stat(filepath.Join(repo, "config")); err != nil || st.IsDir() {
				continue
			}
			seen[repo] = true
			apps := s.reposApps(repo)
			out = append(out, Source{Kind: "usb", Path: d, Label: filepath.Base(d), Apps: apps})
		}
	}
	return out
}

// reposApps lists catalog apps in a create-usb repository: refs/mirrors/<collection id>/app/<id>/...
func (s *Server) reposApps(repo string) []string {
	ids := map[string]bool{}
	bases := []string{filepath.Join(repo, "refs", "heads", "app")}
	for _, r := range s.catalog.Remotes {
		bases = append(bases, filepath.Join(repo, "refs", "mirrors", r.CollectionID, "app"))
	}
	for _, base := range bases {
		ents, _ := os.ReadDir(base)
		for _, e := range ents {
			if e.IsDir() && s.catalog.App(e.Name()) != nil {
				ids[e.Name()] = true
			}
		}
	}
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// usbRepo returns the repository for a USB source path the page sent, if it is one usbSources found.
func (s *Server) usbRepo(path string, app string) (string, bool) {
	for _, src := range s.usbSources() {
		if src.Path != path {
			continue
		}
		for _, a := range src.Apps {
			if a == app {
				return filepath.Join(src.Path, ".ostree", "repo"), true
			}
		}
	}
	return "", false
}

// hubURL checks a hub address: http(s), a host, no user info, a folder path.
func hubURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("bad_url")
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u.String(), nil
}

// hubApps reads the hub's list of apps (<hub>/khoj-apps.txt, one app id per line), keeping catalog apps.
func (s *Server) hubApps(ctx context.Context, hub string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, hub+"khoj-apps.txt", nil)
	if err != nil {
		return nil, err
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hub: %s", res.Status)
	}
	var out []string
	sc := bufio.NewScanner(io.LimitReader(res.Body, 64<<10))
	for sc.Scan() {
		id := strings.TrimSpace(sc.Text())
		if s.catalog.App(id) != nil {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (s *Server) hubDir() string { return filepath.Join(s.cfg.CacheDir, "hub") }

// mirrorHub copies the hub's create-usb repository into the cache with ostree (no signature check here: Flatpak
// checks every commit against the remote's key and filter when it installs from the copy). Returns the copy. The
// hub serves a folder made with "khoj-store export-usb", which leaves out the partial language packs, so the copy is
// whole.
func (s *Server) mirrorHub(ctx context.Context, hub, collectionID string) (string, error) {
	dir := s.hubDir()
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	repo := filepath.Join(dir, "repo")
	steps := [][]string{
		{"--repo=" + repo, "init", "--mode=archive"},
		{"--repo=" + repo, "remote", "add", "--no-gpg-verify", "--collection-id=" + collectionID, "hub", hub + ".ostree/repo"},
		{"--repo=" + repo, "pull", "--mirror", "hub"},
	}
	for _, args := range steps {
		out, err := exec.CommandContext(ctx, s.cfg.Ostree, args...).CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("ostree %s: %v: %s", args[1], err, lastLine(string(out)))
		}
	}
	return repo, nil
}
