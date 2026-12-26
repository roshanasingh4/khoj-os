package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) (*server, string) {
	t.Helper()
	root, shared := t.TempDir(), t.TempDir()
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(root, "index.html"), []byte("<!doctype html>home"), 0o644))
	must(os.MkdirAll(filepath.Join(root, "js"), 0o755))
	must(os.WriteFile(filepath.Join(root, "js", "app.js"), []byte("export {}"), 0o644))
	must(os.WriteFile(filepath.Join(shared, "khoj-os.css"), []byte(":root{}"), 0o644))
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("proxy sent %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `"}`))
	}))
	t.Cleanup(up.Close)
	s := &server{root: root, shared: shared, khojWeb: up.URL,
		files: http.FileServer(http.Dir(root)), sharedFiles: http.FileServer(http.Dir(shared)),
		client: up.Client(), uidOf: peerUID}
	return s, up.URL
}

func get(t *testing.T, s http.Handler, method, url, host string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, url, nil)
	r.Host = host
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

// khoj-web down: the lab notices are an empty list, not an error, so the page stays quiet.
func TestNoticesWithoutKhojWeb(t *testing.T) {
	s, _ := newTestServer(t)
	s.khojWeb = "http://127.0.0.1:1"
	w := get(t, s, "GET", "/api/system/notifications", "127.0.0.1:8741")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"notifications":[]}` {
		t.Errorf("got %d %s", w.Code, w.Body)
	}
}

func TestRoutes(t *testing.T) {
	s, _ := newTestServer(t)
	cases := []struct {
		method, url, host string
		code              int
	}{
		{"GET", "/", "127.0.0.1:8741", 200},
		{"GET", "/js/app.js", "127.0.0.1:8741", 200},
		{"GET", "/js/", "127.0.0.1:8741", 404}, // no listings
		{"GET", "/shared/khoj-os.css", "localhost:8741", 200},
		{"GET", "/shared/", "127.0.0.1:8741", 404},
		{"GET", "/classroom/hook.js", "127.0.0.1:8741", 200}, // an empty module for the shared runtime
		{"GET", "/../etc/passwd", "127.0.0.1:8741", 404},
		{"GET", "/", "evil.example:8741", 421},
		{"POST", "/api/system/status", "127.0.0.1:8741", 405},
		{"GET", "/api/system/wifi", "127.0.0.1:8741", 404}, // only the allowlisted GETs are proxied
		{"GET", "/api/policyd/v1/state", "127.0.0.1:8741", 200},
		{"GET", "/api/system/status", "127.0.0.1:8741", 200},
		{"GET", "/api/system/notifications", "127.0.0.1:8741", 200},
		{"POST", "/api/system/notifications", "127.0.0.1:8741", 405},
	}
	for _, c := range cases {
		w := get(t, s, c.method, c.url, c.host)
		if w.Code != c.code {
			t.Errorf("%s %s (Host %s): got %d, want %d", c.method, c.url, c.host, w.Code, c.code)
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s %s: no CSP", c.method, c.url)
		}
	}
	if w := get(t, s, "GET", "/classroom/hook.js", "127.0.0.1:8741"); w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Errorf("classroom hook content type %q", w.Header().Get("Content-Type"))
	}
	w := get(t, s, "GET", "/api/policyd/v1/state", "127.0.0.1:8741")
	if w.Body.String() != `{"path":"/api/policyd/v1/state"}` {
		t.Errorf("proxy body %q", w.Body.String())
	}
}

// The shared runtime imports /reader-mode/theme.js on every page: an empty module without the reading layer, its
// own files from reader-mode/ beside -shared with it.
func TestReaderMode(t *testing.T) {
	s, _ := newTestServer(t)
	w := get(t, s, "GET", "/reader-mode/theme.js", "127.0.0.1:8741")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "export {}") ||
		w.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("without the reading layer: %d %q", w.Code, w.Body.String())
	}
	if w := get(t, s, "GET", "/reader-mode/styles.css", "127.0.0.1:8741"); w.Code != 404 {
		t.Errorf("other files without the reading layer: %d", w.Code)
	}
	rm := filepath.Join(filepath.Dir(filepath.Clean(s.shared)), "reader-mode")
	if err := os.MkdirAll(rm, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rm, "theme.js"), []byte("export const on = 1;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if w := get(t, s, "GET", "/reader-mode/theme.js", "127.0.0.1:8741"); w.Code != 200 || !strings.Contains(w.Body.String(), "on = 1") {
		t.Fatalf("with the reading layer: %d %q", w.Code, w.Body.String())
	}
	if w := get(t, s, "GET", "/reader-mode/", "127.0.0.1:8741"); w.Code != 404 {
		t.Errorf("reader-mode folder listing: %d", w.Code)
	}
}

func TestWhoAmIOverRealLoopback(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc/net/tcp")
	}
	s, _ := newTestServer(t)
	ts := httptest.NewServer(s) // listens on 127.0.0.1
	defer ts.Close()
	res, err := http.Get(ts.URL + "/api/whoami")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body struct {
		User string `json:"user"`
		UID  int    `json:"uid"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil || res.StatusCode != 200 {
		t.Fatalf("status %d, err %v", res.StatusCode, err)
	}
	if body.UID != os.Getuid() {
		t.Errorf("uid %d, want %d", body.UID, os.Getuid())
	}
	if body.User == "" {
		t.Error("empty user name")
	}
	t.Logf("whoami: %+v", body)
}
