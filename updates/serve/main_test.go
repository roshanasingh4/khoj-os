package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func serve(t *testing.T, files map[string]string, noCache func(string) bool) *httptest.Server {
	t.Helper()
	d := t.TempDir()
	for name, body := range files {
		p := filepath.Join(d, "khoj-voices", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(d)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	if err := os.WriteFile(filepath.Join(d, "secret"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/khoj-voices/", handler(root, noCache))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func get(t *testing.T, method, url string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

func TestVoices(t *testing.T) {
	srv := serve(t, map[string]string{
		"SHA256SUMS":                     "abc  hi_IN-example-medium.onnx\n",
		"hi_IN-example-medium.onnx":      "model",
		"hi_IN-example-medium.onnx.json": "{}",
		"sub/ta_IN-example-low.onnx":     "model",
	}, voicesNoCache)
	for _, c := range []struct {
		method, path string
		code         int
		noCache      bool
	}{
		{"GET", "/khoj-voices/SHA256SUMS", 200, true},
		{"GET", "/khoj-voices/hi_IN-example-medium.onnx", 200, false},
		{"HEAD", "/khoj-voices/hi_IN-example-medium.onnx.json", 200, false},
		{"GET", "/khoj-voices/sub/ta_IN-example-low.onnx", 200, false},
		{"GET", "/khoj-voices/", 404, false},
		{"GET", "/khoj-voices/sub/", 404, false},
		{"GET", "/khoj-voices/../etc/passwd", 404, false},
		{"GET", "/khoj-voices/../secret", 404, false},
		{"GET", "/secret", 404, false},
		{"GET", "/khoj-voices/missing.onnx", 404, false},
		{"POST", "/khoj-voices/SHA256SUMS", 405, false},
	} {
		res := get(t, c.method, srv.URL+c.path)
		if res.StatusCode != c.code {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, res.StatusCode, c.code)
		}
		if c.code == 200 && (res.Header.Get("Cache-Control") == "no-cache") != c.noCache {
			t.Errorf("%s %s: Cache-Control %q", c.method, c.path, res.Header.Get("Cache-Control"))
		}
	}
}

func TestRepoNoCache(t *testing.T) {
	for name, want := range map[string]bool{
		"summary": true, "summary.sig": true, "config": true, "refs/heads/khoj-os/amd64/stable": true,
		"objects/ab/cdef.commit": false, "deltas/ab/cd/0": false,
	} {
		if repoNoCache(name) != want {
			t.Errorf("repoNoCache(%q) = %v", name, !want)
		}
	}
}
