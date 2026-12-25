// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package device

import (
	"encoding/json"
	"os"
	"slices"
	"sync"
	"time"
)

// LearningCategories are the store categories that make an app "learning"
// for auto-approve rules ("apps tagged Learning").
var LearningCategories = []string{"khoj", "maths", "science", "languages", "coding"}

// CatalogApp is an app a child may ask for.
type CatalogApp struct {
	ID   string
	Name string
	Tags []string
}

// Catalog is the Khoj store's catalog in the image (store/catalog.json):
// only apps in it can be asked for, and their tags come from it.
type Catalog struct {
	path string
	mu   sync.Mutex
	apps map[string]CatalogApp
	at   time.Time
}

// LoadCatalog reads the catalog at path (missing: no apps).
func LoadCatalog(path string) *Catalog {
	c := &Catalog{path: path}
	c.load()
	return c
}

func (c *Catalog) load() {
	c.apps = map[string]CatalogApp{}
	b, err := os.ReadFile(c.path)
	if err != nil {
		return
	}
	var raw struct {
		Builtin []catalogEntry `json:"builtin"`
		Apps    []catalogEntry `json:"apps"`
	}
	if json.Unmarshal(b, &raw) != nil {
		return
	}
	for _, e := range raw.Apps {
		tags := append([]string(nil), e.Categories...)
		for _, cat := range e.Categories {
			if slices.Contains(LearningCategories, cat) && !slices.Contains(tags, "learning") {
				tags = append(tags, "learning")
			}
		}
		name := e.Name.En
		if name == "" {
			name = e.ID
		}
		if len(tags) > 8 {
			tags = tags[:8]
		}
		c.apps[e.ID] = CatalogApp{ID: e.ID, Name: name, Tags: tags}
	}
	c.at = time.Now()
}

type catalogEntry struct {
	ID         string   `json:"id"`
	Categories []string `json:"categories"`
	Name       struct {
		En string `json:"en"`
	} `json:"name"`
}

// UnmarshalJSON lets name be a string or { "en", "hi" }.
func (e *catalogEntry) UnmarshalJSON(b []byte) error {
	var x struct {
		ID         string          `json:"id"`
		Categories []string        `json:"categories"`
		Name       json.RawMessage `json:"name"`
	}
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	e.ID, e.Categories = x.ID, x.Categories
	var s string
	if json.Unmarshal(x.Name, &s) == nil {
		e.Name.En = s
		return nil
	}
	_ = json.Unmarshal(x.Name, &e.Name)
	return nil
}

// App returns an app of the catalog.
func (c *Catalog) App(id string) (CatalogApp, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.at) > time.Hour {
		c.load()
	}
	a, ok := c.apps[id]
	return a, ok
}
