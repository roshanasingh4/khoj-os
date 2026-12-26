package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTest(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	www := filepath.Join(dir, "www")
	shared := filepath.Join(dir, "shared")
	for _, d := range []string{www, shared, filepath.Join(www, "js")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(www, "index.html"), []byte("<!doctype html>home"), 0o644)
	_ = os.WriteFile(filepath.Join(www, "js", "app.js"), []byte("export {}"), 0o644)
	_ = os.WriteFile(filepath.Join(shared, "khoj-os.css"), []byte(":root{}"), 0o644)
	docs := filepath.Join(dir, "home", "Documents", "My Documents")
	s, err := New(Config{Root: www, Shared: shared, Docs: docs, Upstream: "http://127.0.0.1:1", Quota: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	return s, docs
}

func do(s *Server, method, target string, body []byte, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, bytes.NewReader(body))
	r.Host = "127.0.0.1:8739"
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

var jpeg = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 100)...)

func TestCheckName(t *testing.T) {
	good := []string{"Marksheet_Class10_2026.jpg", "Photo.jpeg", "Income certificate 2025-2026.pdf", "Signature (1).png"}
	for _, n := range good {
		if c := CheckName(n); c != "" {
			t.Errorf("%q: got %s", n, c)
		}
	}
	idLike := []string{"Aadhaar 1234 5678 9012.pdf", "ABCDE1234F.pdf", "acct_123456789.jpg", "pan-abcde1234f.png"}
	for _, n := range idLike {
		if c := CheckName(n); c != "id_number" {
			t.Errorf("%q: got %q, want id_number", n, c)
		}
	}
	bad := []string{"../x.pdf", ".hidden.pdf", "a/b.pdf", "x.exe", "x.html", "", "a..pdf"}
	for _, n := range bad {
		if c := CheckName(n); c != "bad_name" {
			t.Errorf("%q: got %q, want bad_name", n, c)
		}
	}
}

func TestStaticAndShared(t *testing.T) {
	s, _ := newTest(t)
	if w := do(s, "GET", "/", nil, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "home") {
		t.Fatalf("/: %d %s", w.Code, w.Body)
	}
	w := do(s, "GET", "/shared/khoj-os.css", nil, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "text/css; charset=utf-8" {
		t.Fatalf("shared css: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	if w := do(s, "GET", "/js/", nil, nil); w.Code != 404 {
		t.Fatalf("folder listing: %d", w.Code)
	}
	if w := do(s, "GET", "/../../etc/passwd", nil, nil); w.Code != 404 {
		t.Fatalf("traversal: %d", w.Code)
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("no CSP")
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.Host = "evil.example:8739"
	rw := httptest.NewRecorder()
	s.ServeHTTP(rw, r)
	if rw.Code != http.StatusMisdirectedRequest {
		t.Fatalf("foreign host: %d", rw.Code)
	}
}

func TestDocsLifecycle(t *testing.T) {
	s, docs := newTest(t)
	same := map[string]string{"Origin": "http://127.0.0.1:8739"}
	if w := do(s, "PUT", "/api/docs/v1/files/marksheets/Marksheet_Class10_2026.jpg", jpeg, same); w.Code != 201 {
		t.Fatalf("put: %d %s", w.Code, w.Body)
	}
	if _, err := os.Stat(filepath.Join(docs, "marksheets", "Marksheet_Class10_2026.jpg")); err != nil {
		t.Fatal("file not on disk")
	}
	if w := do(s, "PUT", "/api/docs/v1/files/marksheets/Marksheet_Class10_2026.jpg", jpeg, same); w.Code != 409 {
		t.Fatalf("second put: %d", w.Code)
	}
	if w := do(s, "PUT", "/api/docs/v1/files/marksheets/Marksheet_Class10_2026.jpg?replace=1", jpeg, same); w.Code != 201 {
		t.Fatalf("replace: %d", w.Code)
	}
	w := do(s, "GET", "/api/docs/v1/files", nil, nil)
	var l struct {
		Files []FileInfo `json:"files"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &l)
	if len(l.Files) != 1 || l.Files[0].Folder != "marksheets" {
		t.Fatalf("list: %s", w.Body)
	}
	if w := do(s, "GET", "/api/docs/v1/files/marksheets/Marksheet_Class10_2026.jpg", nil, nil); w.Code != 200 ||
		w.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("get: %d", w.Code)
	}
	body, _ := json.Marshal(map[string]string{"folder": "marksheets", "name": "Marksheet_Class10_2026.jpg",
		"to_folder": "certificates", "to_name": "Certificate_2026.jpg"})
	if w := do(s, "POST", "/api/docs/v1/rename", body, map[string]string{"Origin": "http://127.0.0.1:8739",
		"Content-Type": "application/json"}); w.Code != 200 {
		t.Fatalf("rename: %d %s", w.Code, w.Body)
	}
	if w := do(s, "DELETE", "/api/docs/v1/files/certificates/Certificate_2026.jpg", nil, same); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if n := countFiles(t, s); n != 0 {
		t.Fatalf("deleted document still listed (%d files)", n)
	}
	if w := do(s, "GET", "/api/docs/v1/files/certificates/Certificate_2026.jpg", nil, nil); w.Code != 404 {
		t.Fatalf("deleted document still served: %d", w.Code)
	}
}

func countFiles(t *testing.T, s *Server) int {
	t.Helper()
	var l struct {
		Files []FileInfo `json:"files"`
	}
	if err := json.Unmarshal(do(s, "GET", "/api/docs/v1/files", nil, nil).Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return len(l.Files)
}

func TestDeleteAndUndo(t *testing.T) {
	s, docs := newTest(t)
	same := map[string]string{"Origin": "http://127.0.0.1:8739"}
	js := map[string]string{"Origin": "http://127.0.0.1:8739", "Content-Type": "application/json"}
	restore := []byte(`{"folder":"photos","name":"Photo.jpg"}`)
	if w := do(s, "PUT", "/api/docs/v1/files/photos/Photo.jpg", jpeg, same); w.Code != 201 {
		t.Fatalf("put: %d", w.Code)
	}
	if w := do(s, "POST", "/api/docs/v1/restore", restore, js); w.Code != 404 {
		t.Fatalf("restore before delete: %d", w.Code)
	}
	if w := do(s, "DELETE", "/api/docs/v1/files/photos/Photo.jpg", nil, same); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if _, err := os.Stat(filepath.Join(docs, "photos", "Photo.jpg")); err == nil {
		t.Fatal("deleted file still in its folder")
	}
	if countFiles(t, s) != 0 {
		t.Fatal("trash is listed")
	}
	// The trash cannot be reached as a folder.
	if w := do(s, "GET", "/api/docs/v1/files/.trash/Photo.jpg", nil, nil); w.Code != 404 {
		t.Fatalf("trash served: %d", w.Code)
	}
	if w := do(s, "POST", "/api/docs/v1/restore", restore, map[string]string{"Origin": "http://evil.example",
		"Content-Type": "application/json"}); w.Code != 403 {
		t.Fatalf("cross-origin restore: %d", w.Code)
	}
	if w := do(s, "POST", "/api/docs/v1/restore", []byte(`{"folder":"photos","name":"../x.jpg"}`), js); w.Code != 400 {
		t.Fatalf("bad name restore: %d", w.Code)
	}
	if w := do(s, "POST", "/api/docs/v1/restore", restore, js); w.Code != 200 {
		t.Fatalf("restore: %d %s", w.Code, w.Body)
	}
	if b, err := os.ReadFile(filepath.Join(docs, "photos", "Photo.jpg")); err != nil || !bytes.Equal(b, jpeg) {
		t.Fatal("restored file is not the same")
	}
	if countFiles(t, s) != 1 {
		t.Fatal("restored file not listed")
	}
	// A new document with the same name is not overwritten by an undo.
	_ = do(s, "DELETE", "/api/docs/v1/files/photos/Photo.jpg", nil, same)
	_ = do(s, "PUT", "/api/docs/v1/files/photos/Photo.jpg", jpeg, same)
	if w := do(s, "POST", "/api/docs/v1/restore", restore, js); w.Code != 409 {
		t.Fatalf("restore over a new file: %d", w.Code)
	}
	// Old trash is emptied: by age, and when the service starts again.
	_ = do(s, "DELETE", "/api/docs/v1/files/photos/Photo.jpg", nil, same)
	bin := filepath.Join(docs, ".trash", "photos", "Photo.jpg")
	if _, err := os.Stat(bin); err != nil {
		t.Fatal("not in the trash")
	}
	old := time.Now().Add(-2 * trashKeep)
	_ = os.Chtimes(bin, old, old)
	s.purgeTrash(trashKeep)
	if _, err := os.Stat(bin); err == nil {
		t.Fatal("old trash kept")
	}
	_ = do(s, "PUT", "/api/docs/v1/files/photos/Photo.jpg", jpeg, same)
	_ = do(s, "DELETE", "/api/docs/v1/files/photos/Photo.jpg", nil, same)
	if _, err := New(s.cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(docs, ".trash")); err == nil {
		t.Fatal("trash kept after a restart")
	}
}

func TestDocsRefusals(t *testing.T) {
	s, _ := newTest(t)
	same := map[string]string{"Origin": "http://127.0.0.1:8739"}
	cases := []struct {
		target string
		body   []byte
		hdr    map[string]string
		code   int
		err    string
	}{
		{"/api/docs/v1/files/other/Aadhaar_123412341234.jpg", jpeg, same, 400, "id_number"},
		{"/api/docs/v1/files/other/Card_ABCDE1234F.jpg", jpeg, same, 400, "id_number"},
		{"/api/docs/v1/files/other/fake.pdf", jpeg, same, 415, "bad_type"},
		{"/api/docs/v1/files/other/page.html", jpeg, same, 400, "bad_name"},
		{"/api/docs/v1/files/secret/a.jpg", jpeg, same, 404, "not_found"},
		{"/api/docs/v1/files/other/a.jpg", jpeg, map[string]string{"Origin": "http://evil.example"}, 403, "cross_origin"},
		{"/api/docs/v1/files/other/big.jpg", append([]byte{0xFF, 0xD8, 0xFF}, make([]byte, 2<<20)...), same, 507, "quota"},
	}
	for _, c := range cases {
		w := do(s, "PUT", c.target, c.body, c.hdr)
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &e)
		if w.Code != c.code || e.Error != c.err {
			t.Errorf("%s: got %d %q, want %d %q", c.target, w.Code, e.Error, c.code, c.err)
		}
	}
	// The khoj-web shell origin may write (it can proxy this app under /life-skills/).
	if w := do(s, "PUT", "/api/docs/v1/files/other/ok.jpg", jpeg, map[string]string{"Origin": "http://127.0.0.1:8730"}); w.Code != 201 {
		t.Errorf("shell origin: %d", w.Code)
	}
}

func TestProxyIsReadOnly(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
			t.Error("headers forwarded upstream")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"onboarded":true,"language":"hi"}`))
	}))
	defer up.Close()
	s, _ := newTest(t)
	s.cfg.Upstream = up.URL
	w := do(s, "GET", "/api/policyd/v1/state", nil, map[string]string{"Cookie": "x=1"})
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"hi"`) {
		t.Fatalf("state: %d %s", w.Code, w.Body)
	}
	if w := do(s, "POST", "/api/system/power", []byte(`{}`), map[string]string{"Origin": "http://127.0.0.1:8739"}); w.Code != 404 {
		t.Fatalf("power write: %d", w.Code)
	}
	if w := do(s, "POST", "/api/system/status", []byte(`{}`), map[string]string{"Origin": "http://127.0.0.1:8739"}); w.Code != 405 {
		t.Fatalf("status write: %d", w.Code)
	}
	// The lab notices, for the shared runtime's toasts: passed through, read only.
	if w := do(s, "GET", "/api/system/notifications", nil, nil); w.Code != 200 || w.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("notifications: %d %s", w.Code, w.Body)
	}
	if w := do(s, "DELETE", "/api/system/notifications", nil, map[string]string{"Origin": "http://127.0.0.1:8739"}); w.Code != 405 {
		t.Fatalf("notifications write: %d", w.Code)
	}
	// khoj-web down: an empty list, not an error, so the page stays quiet.
	up.Close()
	if w := do(s, "GET", "/api/system/notifications", nil, nil); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"notifications":[]}` {
		t.Fatalf("notifications without khoj-web: %d %s", w.Code, w.Body)
	}
}
