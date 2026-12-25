// Package apps shares a teacher's Khoj Apps folder with the lab computers: the output of
// `khoj-store export-usb` (khoj-apps.txt and .ostree/repo), read-only at /apps/ on the school LAN, so the lab
// computers' Khoj Apps can install those apps without internet (docs/contracts.md, "Khoj Apps", Offline).
//
// It answers private, link-local and loopback addresses only, and never the phone network (hub mode's
// 10.42.0.0/24); the hub firewall also keeps its port closed to phones. GET and HEAD only, no folder listings,
// nothing outside the folder (the folder is opened as an os.Root, so links cannot lead out of it).
package apps

import (
	"net"
	"net/http"
	"net/netip"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Marker is the file export-usb writes at the top of the folder.
const Marker = "khoj-apps.txt"

// Config says where the apps are and who may fetch them.
type Config struct {
	Dirs   []string       // folders to share, first one with khoj-apps.txt and .ostree/repo wins
	Mounts []string       // globs for mounted USB sticks, tried after Dirs (e.g. /run/media/*/*)
	Phones []netip.Prefix // the phone network(s), always refused
}

// Server is the /apps/ handler.
type Server struct {
	cfg Config
	mu  sync.Mutex
	dir string
	at  time.Time
}

// New makes the handler.
func New(cfg Config) *Server { return &Server{cfg: cfg} }

func isShare(dir string) bool {
	if st, err := os.Stat(filepath.Join(dir, Marker)); err != nil || !st.Mode().IsRegular() {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, ".ostree", "repo", "config"))
	return err == nil && st.Mode().IsRegular()
}

// Folder is the folder being shared now ("" for none). Looked up again at most every 5 seconds, so a stick
// plugged in or taken out is noticed.
func (s *Server) Folder() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.at) < 5*time.Second && !s.at.IsZero() {
		return s.dir
	}
	s.at, s.dir = time.Now(), ""
	cands := append([]string{}, s.cfg.Dirs...)
	for _, g := range s.cfg.Mounts {
		m, _ := filepath.Glob(g)
		sort.Strings(m)
		cands = append(cands, m...)
	}
	for _, d := range cands {
		if d != "" && isShare(d) {
			s.dir = d
			break
		}
	}
	return s.dir
}

// allowed: private, link-local or loopback, and not the phone network.
func (s *Server) allowed(remote string) bool {
	h, _, err := net.SplitHostPort(remote)
	if err != nil {
		h = remote
	}
	a, err := netip.ParseAddr(h)
	if err != nil {
		return false
	}
	a = a.Unmap()
	for _, p := range s.cfg.Phones {
		if p.Contains(a) {
			return false
		}
	}
	return a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLoopback()
}

// clean returns the path inside the folder, or "" if it is not one this server hands out.
func clean(p string) string {
	if !strings.HasPrefix(p, "/apps/") || strings.Contains(p, "\x00") || strings.Contains(p, "\\") {
		return ""
	}
	rel := strings.TrimPrefix(p, "/apps/")
	if rel == "" || path.Clean("/"+rel) != "/"+rel {
		return ""
	}
	for i, part := range strings.Split(rel, "/") {
		// Hidden names only for the repository itself: .ostree at the top.
		if strings.HasPrefix(part, ".") && !(i == 0 && part == ".ostree") {
			return ""
		}
	}
	if rel != Marker && !strings.HasPrefix(rel, ".ostree/repo/") {
		return ""
	}
	return rel
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if !s.allowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path == "/apps" {
		http.Redirect(w, r, "/apps/", http.StatusMovedPermanently)
		return
	}
	if r.URL.Path == "/apps/" {
		r.URL.Path = "/apps/" + Marker
	}
	rel := clean(r.URL.Path)
	dir := s.Folder()
	if rel == "" || dir == "" {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	if rel == Marker {
		h.Set("Content-Type", "text/plain; charset=utf-8")
	} else {
		h.Set("Content-Type", "application/octet-stream")
	}
	// ostree asks for summary and refs again on every pull; objects never change.
	if strings.HasPrefix(rel, ".ostree/repo/objects/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, "", st.ModTime(), f)
}
