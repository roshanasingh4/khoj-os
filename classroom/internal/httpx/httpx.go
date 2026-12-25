// Package httpx holds the small HTTP helpers both classroom services share.
package httpx

import (
	"encoding/json"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// CSP matches khoj-web's rules (docs/contracts.md): no inline scripts and no remote resources.
const CSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

// Secure sets the headers every response carries.
func Secure(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", CSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
}

// JSON writes v with status.
func JSON(w http.ResponseWriter, status int, v any) {
	Secure(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Error writes {"error": code}.
func Error(w http.ResponseWriter, status int, code string) {
	JSON(w, status, map[string]string{"error": code})
}

// ReadBody reads at most max bytes.
func ReadBody(r *http.Request, max int64) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(nil, r.Body, max))
}

// Decode reads a JSON body of at most max bytes into v.
func Decode(r *http.Request, max int64, v any) error {
	b, err := ReadBody(r, max)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// IsJSON says whether the request says its body is JSON.
func IsJSON(r *http.Request) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return mt == "application/json"
}

// Static serves files under root at prefix, with the security headers, and no directory listings.
// A path that names a directory serves its index.html.
func Static(prefix, root string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			Error(w, http.StatusMethodNotAllowed, "method")
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, prefix)
		rel = path.Clean("/" + rel)
		p := filepath.Join(root, filepath.FromSlash(rel))
		st, err := os.Stat(p)
		if err == nil && st.IsDir() {
			if !strings.HasSuffix(r.URL.Path, "/") {
				http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
				return
			}
			p = filepath.Join(p, "index.html")
			st, err = os.Stat(p)
		}
		if err != nil || st.IsDir() || strings.Contains(rel, "/.") {
			Error(w, http.StatusNotFound, "not_found")
			return
		}
		Secure(w)
		w.Header().Set("Cache-Control", "no-cache")
		switch strings.ToLower(filepath.Ext(p)) {
		case ".js", ".mjs":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case ".json":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
		http.ServeFile(w, r, p)
	})
}

// IsLoopbackHost says whether a Host header names this computer.
func IsLoopbackHost(host string) bool {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.Trim(h, "[]")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// RemoteIP is the request's source address without the port.
func RemoteIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// HubClientHeader carries a phone's address when the classroom hub's proxy (on this computer) forwards its request.
const HubClientHeader = "X-Khoj-Hub-Client"

// ClientIP is the address to count a client by: the phone's address for requests the hub proxy forwards from loopback
// (every phone on the hub otherwise shares 127.0.0.1), else the source address. The header is only believed from loopback.
func ClientIP(r *http.Request) string {
	ip := RemoteIP(r)
	if a := net.ParseIP(ip); a != nil && a.IsLoopback() {
		if h := net.ParseIP(strings.TrimSpace(r.Header.Get(HubClientHeader))); h != nil {
			return h.String()
		}
	}
	return ip
}

// LANAddr picks the first IPv4 address of an interface that is up and not loopback.
func LANAddr() string {
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if v4 := n.IP.To4(); v4 != nil && !v4.IsLinkLocalUnicast() {
					return v4.String()
				}
			}
		}
	}
	return "127.0.0.1"
}
