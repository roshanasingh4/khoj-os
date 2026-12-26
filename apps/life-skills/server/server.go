package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Config is the server's setup.
type Config struct {
	Root     string // app files
	Shared   string // the OS design system; may be missing (the app then falls back to its own copy, if any)
	Docs     string // My Documents
	Upstream string // khoj-web base URL
	Quota    int64  // bytes
	// Location is how GET /api/docs/v1/files names Docs (default "Documents/My Documents"); Temporary says it is
	// cleared on every restart (lab mode without My work).
	Location  string
	Temporary bool
}

// Server is the khoj-lifeskills HTTP handler.
type Server struct {
	cfg    Config
	www    *os.Root
	shared *os.Root
	docs   *os.Root
	client *http.Client
}

// Folders in My Documents. The UI shows them as Marksheets, Certificates, Photos and signatures, Other.
var Folders = []string{"marksheets", "certificates", "photos", "other"}

const maxUpload = 10 << 20

// Deleted documents go to a hidden trash folder first, so the page can offer "Undo". The trash is never listed or
// served, is emptied when the service starts, and keeps nothing longer than trashKeep.
const (
	trashDir  = ".trash"
	trashKeep = 24 * time.Hour
)

// Pages may be framed only by the khoj-web shell. Images are drawn into canvases from blob: URLs.
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"font-src 'self'; connect-src 'self' blob:; media-src 'self' blob:; frame-src 'self' blob:; object-src 'self' blob:; " +
	"worker-src 'self'; base-uri 'none'; form-action 'none'; " +
	"frame-ancestors 'self' http://127.0.0.1:8730 http://localhost:8730"

// New opens the folders and returns a handler.
func New(cfg Config) (*Server, error) {
	www, err := os.OpenRoot(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("app files: %w", err)
	}
	s := &Server{cfg: cfg, www: www, client: &http.Client{Timeout: 12 * time.Second}}
	if cfg.Shared != "" {
		if r, err := os.OpenRoot(cfg.Shared); err == nil {
			s.shared = r
		}
	}
	if err := os.MkdirAll(cfg.Docs, 0o700); err != nil {
		return nil, fmt.Errorf("documents folder: %w", err)
	}
	if s.docs, err = os.OpenRoot(cfg.Docs); err != nil {
		return nil, fmt.Errorf("documents folder: %w", err)
	}
	for _, f := range Folders {
		if err := s.docs.Mkdir(f, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, fmt.Errorf("documents folder %s: %w", f, err)
		}
	}
	// Undo is offered for a few seconds only; what is left from before a restart is gone for good.
	_ = s.docs.RemoveAll(trashDir)
	return s, nil
}

func securityHeaders(h http.Header) {
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	// The shell on 127.0.0.1:8730 is the same site (ports do not count), so it can frame and isolate us.
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Embedder-Policy", "require-corp")
	h.Set("Cross-Origin-Resource-Policy", "same-site")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), serial=()")
}

// localHost reports whether a Host header names this machine (blocks DNS rebinding).
func localHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.TrimSuffix(strings.Trim(h, "[]"), ".")
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// writeAllowed reports whether a state-changing request comes from our own pages, or from the khoj-web shell
// (which may proxy this app under its own origin). Local tools such as curl send no Origin and are allowed.
func writeAllowed(r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" {
		u, err := url.Parse(o)
		if err != nil || u.Scheme != "http" || u.Path != "" {
			return false
		}
		if u.Host == r.Host {
			return true
		}
		return u.Host == "127.0.0.1:8730" || u.Host == "localhost:8730"
	}
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs != "" {
		return sfs == "same-origin" || sfs == "none"
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"error": code})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w.Header())
	if !localHost(r.Host) {
		http.Error(w, "Misdirected request", http.StatusMisdirectedRequest)
		return
	}
	get := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !get && !writeAllowed(r) {
		fail(w, http.StatusForbidden, "cross_origin")
		return
	}
	p := r.URL.Path
	switch {
	case p == "/healthz":
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok\n")
	case strings.HasPrefix(p, "/api/docs/v1/"):
		s.serveDocs(w, r, strings.TrimPrefix(p, "/api/docs/v1/"))
	case p == "/api/system/notifications":
		if !get {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.proxyNotices(w, r)
	case p == "/api/policyd/v1/state" || p == "/api/system/status" || p == "/api/system/wifi":
		if !get {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.proxyGet(w, r, p)
	case strings.HasPrefix(p, "/api/"):
		fail(w, http.StatusNotFound, "not_found")
	case !get:
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	case strings.HasPrefix(p, "/shared/") && s.shared != nil:
		s.serveStatic(w, r, s.shared, strings.TrimPrefix(p, "/shared"), true)
	default:
		s.serveStatic(w, r, s.www, p, strings.HasPrefix(p, "/shared/"))
	}
}

// serveStatic serves one file from a root. Folders are served only through their index.html.
func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, root *os.Root, p string, cache bool) {
	name := strings.TrimPrefix(path.Clean("/"+p), "/")
	if name == "" || strings.HasSuffix(p, "/") {
		name = path.Join(name, "index.html")
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") {
			http.NotFound(w, r)
			return
		}
	}
	f, err := root.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		if err == nil && !strings.HasSuffix(p, "/") {
			http.Redirect(w, r, path.Clean("/"+r.URL.Path)+"/", http.StatusMovedPermanently)
			return
		}
		http.NotFound(w, r)
		return
	}
	if cache {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if ct := contentType(name); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, name, fi.ModTime(), f)
}

func contentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".pdf":
		return "application/pdf"
	case ".woff2":
		return "font/woff2"
	}
	return ""
}

// proxyGet copies one read-only khoj-web answer, so the system bar shows the real clock, Wi-Fi and time left.
// No request headers are forwarded. Writes are never proxied.
func (s *Server) proxyGet(w http.ResponseWriter, r *http.Request, p string) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Upstream, "/")+p, nil)
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	res, err := s.client.Do(req)
	if err != nil {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || !json.Valid(body) {
		fail(w, http.StatusBadGateway, "unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(body)
}

// proxyNotices passes khoj-web's lab notices through for the shared runtime's toasts (docs/contracts.md). When
// khoj-web does not answer, the list is empty: the notices are best effort, and the page stays quiet.
func (s *Server) proxyNotices(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	body := []byte(`{"notifications":[]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(s.cfg.Upstream, "/")+"/api/system/notifications", nil)
	if err == nil {
		if res, err := s.client.Do(req); err == nil {
			b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
			res.Body.Close()
			if err == nil && res.StatusCode == http.StatusOK && json.Valid(b) {
				body = b
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

// ---------- My Documents ----------

// FileInfo is one document as the API reports it.
type FileInfo struct {
	Folder   string `json:"folder"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
	Type     string `json:"type"`
}

var (
	nameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _.()-]{0,78}\.(jpg|jpeg|png|pdf)$`)
	// Nine or more digits (spaces, dots, dashes or underscores may separate them) look like an Aadhaar, account or
	// phone number. A year range such as 2025-2026 has eight and is fine.
	longDigits = regexp.MustCompile(`\d(?:[ ._-]?\d){8,}`)
	// The PAN card number layout.
	panRe = regexp.MustCompile(`(?i)(^|[^a-z])[a-z]{5}[0-9]{4}[a-z]($|[^a-z])`)
)

// CheckName returns "" for a good document name, or the API error code.
func CheckName(name string) string {
	if !nameRe.MatchString(name) || strings.Contains(name, "..") {
		return "bad_name"
	}
	if LooksLikeID(name) {
		return "id_number"
	}
	return ""
}

// LooksLikeID reports whether text holds something shaped like an ID or account number.
func LooksLikeID(s string) bool {
	return longDigits.MatchString(s) || panRe.MatchString(s)
}

func folderOK(f string) bool {
	for _, x := range Folders {
		if x == f {
			return true
		}
	}
	return false
}

func typeOf(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	default:
		return "image/jpeg"
	}
}

// magicOK checks that the bytes really are the type the name says.
func magicOK(name string, head []byte) bool {
	switch typeOf(name) {
	case "application/pdf":
		return bytes.HasPrefix(head, []byte("%PDF-"))
	case "image/png":
		return bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n"))
	default:
		return bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF})
	}
}

func (s *Server) list() ([]FileInfo, int64) {
	files := []FileInfo{}
	var used int64
	for _, folder := range Folders {
		d, err := s.docs.Open(folder)
		if err != nil {
			continue
		}
		ents, _ := d.ReadDir(-1)
		d.Close()
		for _, e := range ents {
			if !e.Type().IsRegular() || CheckName(e.Name()) != "" {
				continue
			}
			fi, err := e.Info()
			if err != nil {
				continue
			}
			used += fi.Size()
			files = append(files, FileInfo{Folder: folder, Name: e.Name(), Size: fi.Size(),
				Modified: fi.ModTime().UTC().Format(time.RFC3339), Type: typeOf(e.Name())})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Modified > files[j].Modified })
	return files, used
}

func (s *Server) info(folder, name string) (FileInfo, error) {
	fi, err := s.docs.Stat(folder + "/" + name)
	if err != nil {
		return FileInfo{}, err
	}
	return FileInfo{Folder: folder, Name: name, Size: fi.Size(), Modified: fi.ModTime().UTC().Format(time.RFC3339), Type: typeOf(name)}, nil
}

func (s *Server) serveDocs(w http.ResponseWriter, r *http.Request, rest string) {
	if rest == "files" {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		files, used := s.list()
		loc := s.cfg.Location
		if loc == "" {
			loc = homeLocation
		}
		writeJSON(w, http.StatusOK, map[string]any{"location": loc, "temporary": s.cfg.Temporary, "folders": Folders,
			"files": files, "used": used, "quota": s.cfg.Quota})
		return
	}
	if rest == "restore" {
		if r.Method != http.MethodPost {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.restore(w, r)
		return
	}
	if rest == "rename" {
		if r.Method != http.MethodPost {
			fail(w, http.StatusMethodNotAllowed, "invalid")
			return
		}
		s.rename(w, r)
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || parts[0] != "files" {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	folder, name := parts[1], parts[2]
	if !folderOK(folder) {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if code := CheckName(name); code != "" {
		fail(w, http.StatusBadRequest, code)
		return
	}
	rel := folder + "/" + name
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		f, err := s.docs.Open(rel)
		if err != nil {
			fail(w, http.StatusNotFound, "not_found")
			return
		}
		defer f.Close()
		fi, err := f.Stat()
		if err != nil || !fi.Mode().IsRegular() {
			fail(w, http.StatusNotFound, "not_found")
			return
		}
		head := make([]byte, 8)
		n, _ := io.ReadFull(f, head)
		if !magicOK(name, head[:n]) {
			fail(w, http.StatusUnsupportedMediaType, "bad_type")
			return
		}
		w.Header().Set("Content-Type", typeOf(name))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Disposition", "inline; filename=\""+name+"\"")
		http.ServeContent(w, r, name, fi.ModTime(), f)
	case http.MethodPut:
		s.put(w, r, folder, name)
	case http.MethodDelete:
		s.remove(w, folder, name)
	default:
		fail(w, http.StatusMethodNotAllowed, "invalid")
	}
}

func (s *Server) put(w http.ResponseWriter, r *http.Request, folder, name string) {
	if r.ContentLength > maxUpload {
		fail(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxUpload+1))
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if len(body) > maxUpload {
		fail(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	}
	if len(body) == 0 || !magicOK(name, body) {
		fail(w, http.StatusUnsupportedMediaType, "bad_type")
		return
	}
	rel := folder + "/" + name
	replace := r.URL.Query().Get("replace") == "1"
	var old int64
	if fi, err := s.docs.Stat(rel); err == nil {
		if !replace {
			fail(w, http.StatusConflict, "exists")
			return
		}
		old = fi.Size()
	}
	_, used := s.list()
	if used+s.trashSize()-old+int64(len(body)) > s.cfg.Quota {
		// Deleted documents waiting for "Undo" never stop a save: the oldest go first.
		s.purgeTrash(time.Minute)
	}
	if used-old+int64(len(body)) > s.cfg.Quota {
		fail(w, http.StatusInsufficientStorage, "quota")
		return
	}
	tmp := folder + "/.upload-" + fmt.Sprint(time.Now().UnixNano())
	if err := s.docs.WriteFile(tmp, body, 0o600); err != nil {
		_ = s.docs.Remove(tmp)
		fail(w, http.StatusInsufficientStorage, "failed")
		return
	}
	if err := s.docs.Rename(tmp, rel); err != nil {
		_ = s.docs.Remove(tmp)
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	fi, _ := s.info(folder, name)
	writeJSON(w, http.StatusCreated, fi)
}

func (s *Server) rename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Folder   string `json:"folder"`
		Name     string `json:"name"`
		ToFolder string `json:"to_folder"`
		ToName   string `json:"to_name"`
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, http.StatusUnsupportedMediaType, "bad_request")
		return
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if req.ToFolder == "" {
		req.ToFolder = req.Folder
	}
	if !folderOK(req.Folder) || !folderOK(req.ToFolder) {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	for _, n := range []string{req.Name, req.ToName} {
		if code := CheckName(n); code != "" {
			fail(w, http.StatusBadRequest, code)
			return
		}
	}
	if typeOf(req.Name) != typeOf(req.ToName) {
		fail(w, http.StatusBadRequest, "bad_type")
		return
	}
	from, to := req.Folder+"/"+req.Name, req.ToFolder+"/"+req.ToName
	if _, err := s.docs.Stat(from); err != nil {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if from != to {
		if _, err := s.docs.Stat(to); err == nil {
			fail(w, http.StatusConflict, "exists")
			return
		}
		if err := s.docs.Rename(from, to); err != nil {
			fail(w, http.StatusInternalServerError, "failed")
			return
		}
	}
	fi, _ := s.info(req.ToFolder, req.ToName)
	writeJSON(w, http.StatusOK, fi)
}

// remove moves a document to the trash, so POST restore can bring it back.
func (s *Server) remove(w http.ResponseWriter, folder, name string) {
	rel := folder + "/" + name
	fi, err := s.docs.Lstat(rel)
	if err != nil || !fi.Mode().IsRegular() {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	s.purgeTrash(trashKeep)
	bin := trashDir + "/" + rel
	if err := s.docs.MkdirAll(trashDir+"/"+folder, 0o700); err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	if err := s.docs.Rename(rel, bin); err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	// The trash keeps a document for trashKeep from when it was deleted, not from when it was saved.
	now := time.Now()
	_ = s.docs.Chtimes(bin, now, now)
	w.WriteHeader(http.StatusNoContent)
}

// restore brings a deleted document back from the trash: POST {"folder", "name"}.
func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Folder string `json:"folder"`
		Name   string `json:"name"`
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, http.StatusUnsupportedMediaType, "bad_request")
		return
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if !folderOK(req.Folder) {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if code := CheckName(req.Name); code != "" {
		fail(w, http.StatusBadRequest, code)
		return
	}
	rel := req.Folder + "/" + req.Name
	bin := trashDir + "/" + rel
	fi, err := s.docs.Lstat(bin)
	if err != nil || !fi.Mode().IsRegular() {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	if _, err := s.docs.Lstat(rel); err == nil {
		fail(w, http.StatusConflict, "exists")
		return
	}
	if _, used := s.list(); used+fi.Size() > s.cfg.Quota {
		fail(w, http.StatusInsufficientStorage, "quota")
		return
	}
	if err := s.docs.Rename(bin, rel); err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	info, _ := s.info(req.Folder, req.Name)
	writeJSON(w, http.StatusOK, info)
}

// trashFiles calls fn for each document in the trash.
func (s *Server) trashFiles(fn func(rel string, fi fs.FileInfo)) {
	for _, folder := range Folders {
		d, err := s.docs.Open(trashDir + "/" + folder)
		if err != nil {
			continue
		}
		ents, _ := d.ReadDir(-1)
		d.Close()
		for _, e := range ents {
			if fi, err := e.Info(); err == nil {
				fn(trashDir+"/"+folder+"/"+e.Name(), fi)
			}
		}
	}
}

func (s *Server) trashSize() int64 {
	var n int64
	s.trashFiles(func(_ string, fi fs.FileInfo) { n += fi.Size() })
	return n
}

// purgeTrash deletes for good what was deleted more than age ago.
func (s *Server) purgeTrash(age time.Duration) {
	cut := time.Now().Add(-age)
	s.trashFiles(func(rel string, fi fs.FileInfo) {
		if fi.ModTime().Before(cut) {
			_ = s.docs.RemoveAll(rel)
		}
	})
}
