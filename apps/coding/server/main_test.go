package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, h http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func site(t *testing.T, versions string) string {
	root := t.TempDir()
	writeFile(t, root, "index.html", "<!doctype html>home")
	writeFile(t, root, "js/home.js", "// home")
	writeFile(t, root, "vendor/pyodide/pyodide.asm.wasm", "\x00asm")
	writeFile(t, root, "vendor/VERSIONS", versions)
	return root
}

// Vendor files must not be cached forever: their paths carry no version, so after an OS update the browser has to
// notice new Pyodide or Blockly files. They are revalidated with an ETag made from vendor/VERSIONS.
func TestVendorRevalidatesByVersion(t *testing.T) {
	h := newHandler(site(t, "pyodide 1\nblockly 1\n"))
	rec := get(t, h, "/vendor/pyodide/pyodide.asm.wasm", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", cc)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/wasm" {
		t.Errorf("Content-Type = %q", ct)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag on a vendor file")
	}
	if rec := get(t, h, "/vendor/pyodide/pyodide.asm.wasm", map[string]string{"If-None-Match": etag}); rec.Code != http.StatusNotModified {
		t.Errorf("same versions: status %d, want 304", rec.Code)
	}

	// An OS update with a new Pyodide: the old ETag no longer matches.
	h2 := newHandler(site(t, "pyodide 2\nblockly 1\n"))
	rec2 := get(t, h2, "/vendor/pyodide/pyodide.asm.wasm", map[string]string{"If-None-Match": etag})
	if rec2.Code != http.StatusOK {
		t.Errorf("new versions: status %d, want 200", rec2.Code)
	}
	if rec2.Header().Get("ETag") == etag {
		t.Error("ETag did not change with vendor/VERSIONS")
	}
}

func TestPagesAndListings(t *testing.T) {
	h := newHandler(site(t, "pyodide 1\n"))
	if rec := get(t, h, "/", nil); rec.Code != http.StatusOK || rec.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("/: status %d, CSP %q", rec.Code, rec.Header().Get("Content-Security-Policy"))
	}
	if rec := get(t, h, "/js/home.js", nil); rec.Header().Get("ETag") != "" {
		t.Error("ETag on a non-vendor file; those change without vendor/VERSIONS changing")
	}
	if rec := get(t, h, "/vendor/", nil); rec.Code != http.StatusNotFound {
		t.Errorf("/vendor/ listing: status %d, want 404", rec.Code)
	}
	if rec := get(t, h, "/vendor", nil); rec.Code != http.StatusMovedPermanently {
		t.Errorf("/vendor: status %d, want 301", rec.Code)
	}
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", rec.Code)
	}
}
