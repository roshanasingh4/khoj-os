// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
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

// HubAppsPort is where a school hub serves its apps folder (LAN only; port 80 there is the phone proxy).
const HubAppsPort = "8765"

// hubFor is a hub's apps folder from its address: http://<host>:8765/apps/.
func hubFor(host string) string {
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if host == "" {
		return ""
	}
	return "http://" + net.JoinHostPort(host, HubAppsPort) + "/apps/"
}

// hubURL checks a hub address: http(s), a host, no user info, a folder path. A bare host or IP address
// ("192.168.1.10") means that hub's apps folder.
func hubURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" && !strings.Contains(raw, "://") && !strings.ContainsAny(raw, "/?#@ ") {
		h := raw
		if hh, _, err := net.SplitHostPort(raw); err == nil {
			h = hh
		}
		raw = hubFor(h)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("bad_url")
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u.String(), nil
}

// hubDefault is the school hub's apps folder for this computer: the -hub setting if one was given, else the
// hub the computer enrolled with (khoj-policyd's school.host), else a hub found on the network by mDNS
// (khoj-policyd's /v1/school/discover, the pinned school first). Empty when there is none. With find false
// it does not wait for mDNS and answers from the last search.
func (s *Server) hubDefault(ctx context.Context, find bool) string {
	if s.cfg.Hub != "" {
		return s.cfg.Hub
	}
	st, _ := s.policyGet(ctx)
	return s.hubFrom(ctx, st, find)
}

// hubFrom is hubDefault with khoj-policyd's state already read (nil if it could not be).
func (s *Server) hubFrom(ctx context.Context, st *PolicyState, find bool) string {
	if s.cfg.Hub != "" {
		return s.cfg.Hub
	}
	if st != nil && st.School != nil && st.School.Host != "" {
		h := st.School.Host
		if hh, _, err := net.SplitHostPort(h); err == nil {
			h = hh
		}
		return hubFor(h)
	}
	s.mu.Lock()
	found, at := s.hubFound, s.hubFoundAt
	s.mu.Unlock()
	if !find || time.Since(at) < time.Minute {
		return found
	}
	found = s.discoverHub(ctx)
	s.mu.Lock()
	s.hubFound, s.hubFoundAt = found, time.Now()
	s.mu.Unlock()
	return found
}

// discoverHub asks khoj-policyd for school hubs on the network (mDNS, _khoj-school._tcp).
func (s *Server) discoverHub(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.Policyd+"/v1/school/discover", nil)
	if err != nil {
		return ""
	}
	res, err := s.client.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	var out struct {
		Hubs []struct {
			URL    string `json:"url"`
			Pinned bool   `json:"pinned"`
		} `json:"hubs"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out) != nil {
		return ""
	}
	best := ""
	for _, h := range out.Hubs {
		u, err := url.Parse(h.URL)
		if err != nil || u.Hostname() == "" {
			continue
		}
		if h.Pinned {
			return hubFor(u.Hostname())
		}
		if best == "" {
			best = hubFor(u.Hostname())
		}
	}
	return best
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
