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
	"runtime"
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

// mirrorHub copies one app and its runtime from the hub's create-usb repository into the cache with ostree (no
// signature check here: Flatpak checks every commit against the remote's key and filter when it installs from the
// copy). Returns the copy. Only those two refs are copied: language packs (.Locale) are partial on a create-usb
// stick (only the languages its computer uses), and Flatpak treats them and other extensions as optional.
func (s *Server) mirrorHub(ctx context.Context, hub, collectionID, app string) (string, error) {
	dir := s.hubDir()
	_ = os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	repo := filepath.Join(dir, "repo")
	ostree := func(args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, s.cfg.Ostree, append([]string{"--repo=" + repo}, args...)...).CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("ostree %s: %v: %s", args[0], err, lastLine(string(out)))
		}
		return string(out), nil
	}
	if _, err := ostree("init", "--mode=archive"); err != nil {
		return "", err
	}
	if _, err := ostree("remote", "add", "--no-gpg-verify", "--collection-id="+collectionID, "hub", hub+".ostree/repo"); err != nil {
		return "", err
	}
	appRef := "app/" + app + "/" + flatpakArch() + "/stable"
	// A create-usb repository lists its refs only by collection, so plain "ostree pull hub <ref>" can't find them;
	// find-remotes resolves (collection, ref) through the configured remote and pulls it.
	pull := func(ref string) error {
		_, err := ostree("find-remotes", "--finders=config", "--pull", "--mirror", collectionID, ref)
		return err
	}
	if err := pull(appRef); err != nil {
		return "", err
	}
	meta, err := ostree("cat", appRef, "/metadata")
	if err != nil {
		return "", err
	}
	rt := runtimeOf(meta)
	if rt == "" {
		return "", errors.New("the app's metadata names no runtime")
	}
	if err := pull("runtime/" + rt); err != nil {
		return "", err
	}
	return repo, nil
}

// runtimeOf reads runtime=<id>/<arch>/<branch> from the [Application] group of a Flatpak metadata file.
func runtimeOf(meta string) string {
	group := ""
	for _, line := range strings.Split(meta, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			group = line
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && group == "[Application]" && strings.TrimSpace(k) == "runtime" {
			v = strings.TrimSpace(v)
			if strings.Count(v, "/") == 2 {
				return v
			}
		}
	}
	return ""
}

func flatpakArch() string {
	switch runtime.GOARCH {
	case "arm64":
		return "aarch64"
	default:
		return "x86_64"
	}
}
