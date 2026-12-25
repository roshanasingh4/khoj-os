// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package store is the Khoj Apps backend: the curated catalog, the policy
// check before every install or removal, the install queue (run by the
// khoj-store-flatpak worker), guardian requests, USB and hub sideloading, and
// the HTTP API and pages on 127.0.0.1:8747.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Text is a string in English and Hindi.
type Text struct {
	En string `json:"en"`
	Hi string `json:"hi"`
}

// Block is one paragraph or list of an app's description (English, from Flathub).
type Block struct {
	P  string   `json:"p,omitempty"`
	UL []string `json:"ul,omitempty"`
}

// App is one allowlisted app. The curated fields come from store/catalog.json;
// the rest is added by ci-prebuild.sh from Flathub.
type App struct {
	ID          string   `json:"id"`
	Remote      string   `json:"remote,omitempty"` // khoj-apps (Flathub) when empty, or made-by-khoj
	Name        string   `json:"name,omitempty"`
	Developer   string   `json:"developer,omitempty"`
	Categories  []string `json:"categories"`
	Ages        int      `json:"ages"`
	Offline     string   `json:"offline"`
	OfflineNote *Text    `json:"offline_note,omitempty"`
	Summary     Text     `json:"summary"`
	Description []Block  `json:"description,omitempty"`
	Licence     string   `json:"licence"`
	LicenceFree *bool    `json:"licence_free,omitempty"`
	LicenceNote *Text    `json:"licence_note,omitempty"`
	// LicenceException is the reviewed reason a non-free app is listed (CI checks it is present).
	LicenceException string   `json:"licence_exception,omitempty"`
	DownloadSize     int64    `json:"download_size,omitempty"`
	InstalledSize    int64    `json:"installed_size,omitempty"`
	Runtime          string   `json:"runtime,omitempty"`
	Version          string   `json:"version,omitempty"`
	Icon             string   `json:"icon,omitempty"`
	Screenshots      []string `json:"screenshots,omitempty"`
	Homepage         string   `json:"homepage,omitempty"`
	Network          bool     `json:"network,omitempty"`
}

// Runtime is a shared platform (KDE, GNOME, freedesktop) that apps need.
type Runtime struct {
	Name          string `json:"name"`
	DownloadSize  int64  `json:"download_size"`
	InstalledSize int64  `json:"installed_size"`
}

// Remote is a Flatpak remote the store installs from.
type Remote struct {
	Name         string   `json:"name"`
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	CollectionID string   `json:"collection_id"`
	Keys         []string `json:"keys"`           // GPG public keys (globs), imported when the remote is set up
	Runtimes     []string `json:"runtime_filter"` // runtimes this remote may provide
}

// Builtin is one of Khoj's core apps, which are part of the image and never installed or removed here.
type Builtin struct {
	ID      string `json:"id"`
	Name    Text   `json:"name"`
	Summary Text   `json:"summary"`
}

// Catalog is the store's allowlist and what the pages show about each app.
type Catalog struct {
	Version    int                `json:"version"`
	Categories []string           `json:"categories"`
	Remotes    []Remote           `json:"remotes"`
	Builtin    []Builtin          `json:"builtin,omitempty"`
	Coming     *Text              `json:"coming,omitempty"`
	Apps       []App              `json:"apps"`
	Runtimes   map[string]Runtime `json:"runtimes,omitempty"`
	Generated  string             `json:"generated,omitempty"`

	byID     map[string]*App
	remoteBy map[string]*Remote
}

// Flathub is the remote for the curated Flathub subset; apps without a remote come from it.
const Flathub = "khoj-apps"

// Categories the pages know about, in their order.
var knownCategories = map[string]bool{"khoj": true, "maths": true, "science": true, "languages": true, "art": true, "coding": true, "tools": true}

var (
	appIDRe  = regexp.MustCompile(`^[A-Za-z0-9_-]+(\.[A-Za-z0-9_-]+){2,}$`)
	filterRe = regexp.MustCompile(`^runtime/[A-Za-z0-9_.*-]+$`)
	remoteRe = regexp.MustCompile(`^[a-z][a-z0-9-]{1,31}$`)
)

// ValidAppID reports whether id looks like a Flatpak app id.
func ValidAppID(id string) bool { return len(id) <= 255 && appIDRe.MatchString(id) }

// LoadCatalog reads and checks a catalog file.
func LoadCatalog(path string) (*Catalog, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseCatalog(b)
}

// ParseCatalog parses and checks a catalog.
func ParseCatalog(b []byte) (*Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	c.remoteBy = map[string]*Remote{}
	for i := range c.Remotes {
		r := &c.Remotes[i]
		if !remoteRe.MatchString(r.Name) || c.remoteBy[r.Name] != nil {
			return nil, fmt.Errorf("catalog: bad or repeated remote name %q", r.Name)
		}
		if !strings.HasPrefix(r.URL, "https://") || r.CollectionID == "" {
			return nil, fmt.Errorf("catalog: remote %s needs an https url and a collection id", r.Name)
		}
		for _, f := range r.Runtimes {
			if !filterRe.MatchString(f) {
				return nil, fmt.Errorf("catalog: bad runtime filter %q", f)
			}
		}
		c.remoteBy[r.Name] = r
	}
	if c.remoteBy[Flathub] == nil {
		return nil, fmt.Errorf("catalog: the %s remote is missing", Flathub)
	}
	c.byID = map[string]*App{}
	for i := range c.Apps {
		a := &c.Apps[i]
		if !ValidAppID(a.ID) {
			return nil, fmt.Errorf("catalog: bad app id %q", a.ID)
		}
		if c.byID[a.ID] != nil {
			return nil, fmt.Errorf("catalog: %s is listed twice", a.ID)
		}
		if len(a.Categories) == 0 {
			return nil, fmt.Errorf("catalog: %s has no category", a.ID)
		}
		for _, cat := range a.Categories {
			if !knownCategories[cat] {
				return nil, fmt.Errorf("catalog: %s: unknown category %q", a.ID, cat)
			}
		}
		if a.Summary.En == "" || a.Summary.Hi == "" {
			return nil, fmt.Errorf("catalog: %s needs an English and a Hindi summary", a.ID)
		}
		if a.Offline != "yes" && a.Offline != "partly" {
			return nil, fmt.Errorf("catalog: %s: offline must be yes or partly", a.ID)
		}
		if a.Remote == "" {
			a.Remote = Flathub
		}
		if c.remoteBy[a.Remote] == nil {
			return nil, fmt.Errorf("catalog: %s: unknown remote %q", a.ID, a.Remote)
		}
		if a.Name == "" {
			a.Name = a.ID[strings.LastIndex(a.ID, ".")+1:]
		}
		c.byID[a.ID] = a
	}
	return &c, nil
}

// App returns the allowlisted app with this id, or nil.
func (c *Catalog) App(id string) *App { return c.byID[id] }

// Remote returns the remote with this name, or nil.
func (c *Catalog) Remote(name string) *Remote { return c.remoteBy[name] }

// Filter is the Flatpak remote filter for one remote (flatpak-remote-add(1) --filter): it denies everything,
// then allows each catalog app from that remote with its own extensions (translations) and the remote's runtimes.
func (c *Catalog) Filter(remote string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: the refs this computer may install from this remote. Made by \"khoj-store filter\"\n", remote)
	b.WriteString("# from store/catalog.json; do not edit. Everything else is denied.\n")
	b.WriteString("deny *\n")
	var ids []string
	for _, a := range c.Apps {
		if a.Remote == remote {
			ids = append(ids, a.ID)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		fmt.Fprintf(&b, "allow app/%s\nallow runtime/%s.*\n", id, id)
	}
	if r := c.remoteBy[remote]; r != nil {
		for _, f := range r.Runtimes {
			fmt.Fprintf(&b, "allow %s\n", f)
		}
	}
	return b.String()
}
