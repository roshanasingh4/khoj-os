package apps

import (
	"net"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// An export-usb folder, as khoj-store writes it.
func share(t *testing.T) string {
	dir := t.TempDir()
	write(t, dir, Marker, "org.example.App\n")
	write(t, dir, ".ostree/repo/config", "[core]\nmode=archive-z2\n")
	write(t, dir, ".ostree/repo/summary", "summary")
	write(t, dir, ".ostree/repo/objects/ab/cdef.filez", "object")
	write(t, dir, ".ostree/repo/.lock", "")
	write(t, dir, "notes.txt", "private")
	return dir
}

func get(s *Server, method, target, client string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.RemoteAddr = net.JoinHostPort(client, "40000")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestServesTheFolderReadOnly(t *testing.T) {
	dir := share(t)
	outside := t.TempDir()
	write(t, outside, "secret", "secret")
	_ = os.Symlink(filepath.Join(outside, "secret"), filepath.Join(dir, ".ostree", "repo", "escape"))
	s := New(Config{Dirs: []string{dir}, Phones: []netip.Prefix{netip.MustParsePrefix("10.42.0.0/24")}})
	cases := []struct {
		method, target string
		want           int
		body           string
	}{
		{"GET", "/apps/khoj-apps.txt", 200, "org.example.App"},
		{"GET", "/apps/", 200, "org.example.App"},
		{"GET", "/apps", 301, ""},
		{"GET", "/apps/.ostree/repo/config", 200, "archive-z2"},
		{"HEAD", "/apps/.ostree/repo/summary", 200, ""},
		{"GET", "/apps/.ostree/repo/objects/ab/cdef.filez", 200, "object"},
		{"GET", "/apps/.ostree/repo/", 404, ""},
		{"GET", "/apps/.ostree/repo/objects/", 404, ""},
		{"GET", "/apps/.ostree/repo/.lock", 404, ""},
		{"GET", "/apps/notes.txt", 404, ""},
		{"GET", "/apps/.ostree/repo/escape", 404, ""},
		{"GET", "/apps/.ostree/repo/../../notes.txt", 404, ""},
		{"GET", "/other", 404, ""},
		{"POST", "/apps/khoj-apps.txt", 405, ""},
		{"PUT", "/apps/.ostree/repo/config", 405, ""},
		{"DELETE", "/apps/khoj-apps.txt", 405, ""},
	}
	for _, c := range cases {
		w := get(s, c.method, c.target, "192.168.1.20")
		if w.Code != c.want || !strings.Contains(w.Body.String(), c.body) {
			t.Errorf("%s %s = %d %q, want %d with %q", c.method, c.target, w.Code, w.Body.String(), c.want, c.body)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, Marker)); string(b) != "org.example.App\n" {
		t.Fatal("the folder changed")
	}
}

// Lab computers on the school LAN only: never phones on the hotspot, never public addresses.
func TestLANOnly(t *testing.T) {
	s := New(Config{Dirs: []string{share(t)}, Phones: []netip.Prefix{netip.MustParsePrefix("10.42.0.0/24")}})
	for client, want := range map[string]int{
		"192.168.1.20": 200, "10.0.5.7": 200, "172.16.3.4": 200, "169.254.10.2": 200, "127.0.0.1": 200, "fd00::5": 200,
		"10.42.0.50": 403, "10.42.0.1": 403, "8.8.8.8": 403, "2001:4860::8888": 403, "::ffff:10.42.0.9": 403,
	} {
		if w := get(s, "GET", "/apps/khoj-apps.txt", client); w.Code != want {
			t.Errorf("client %s = %d, want %d", client, w.Code, want)
		}
	}
}

// Without a configured folder, a mounted USB stick made with export-usb is shared; a stick without the marker is not.
func TestUSBStick(t *testing.T) {
	media := t.TempDir()
	write(t, media, "teacher/PHOTOS/a.jpg", "x")
	stick := filepath.Join(media, "teacher", "APPS")
	if err := os.MkdirAll(stick, 0o755); err != nil {
		t.Fatal(err)
	}
	s := New(Config{Dirs: []string{filepath.Join(media, "none")}, Mounts: []string{filepath.Join(media, "*", "*")}})
	if w := get(s, "GET", "/apps/khoj-apps.txt", "192.168.1.20"); w.Code != 404 {
		t.Fatalf("no apps folder yet: %d", w.Code)
	}
	write(t, stick, Marker, "org.example.Stick\n")
	write(t, stick, ".ostree/repo/config", "[core]\n")
	s.at = s.at.AddDate(-1, 0, 0) // look again now
	if w := get(s, "GET", "/apps/khoj-apps.txt", "192.168.1.20"); w.Code != 200 || !strings.Contains(w.Body.String(), "Stick") {
		t.Fatalf("stick: %d %q", w.Code, w.Body.String())
	}
	if got := s.Folder(); got != stick {
		t.Fatalf("Folder() = %q", got)
	}
}
