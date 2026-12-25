// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package webassets holds the stylesheet, icons and scripts shared by the
// district server and the school hub's page.
package webassets

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
)

//go:embed static
var files embed.FS

// FS is the static files, at their root.
var FS, _ = fs.Sub(files, "static")

// Paths maps each file to its URL under prefix, with a content hash so it
// can be cached forever.
func Paths(prefix string) map[string]string {
	out := map[string]string{}
	_ = fs.WalkDir(FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(FS, p)
			h := sha256.Sum256(b)
			out[p] = prefix + p + "?v=" + hex.EncodeToString(h[:4])
		}
		return nil
	})
	return out
}

// Handler serves the files under prefix.
func Handler(prefix string) http.Handler {
	h := http.StripPrefix(prefix, http.FileServer(http.FS(FS)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		h.ServeHTTP(w, r)
	})
}
