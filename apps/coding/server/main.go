// khoj-coding serves the offline coding apps (Python playground and block coding) as static files.
// It binds to 127.0.0.1 only, never lists folders and sends strict headers. Everything it serves is in -root.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

// Pages may be shown inside the khoj-web shell on port 8730. Pyodide needs wasm compilation and eval.
const csp = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval' 'unsafe-eval'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; " +
	"worker-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; " +
	"frame-ancestors 'self' http://127.0.0.1:8730 http://localhost:8730"

func main() {
	addr := flag.String("addr", "127.0.0.1:8735", "listen address (loopback only)")
	root := flag.String("root", "/usr/share/khoj-os/apps/coding", "folder to serve")
	idleExit := flag.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	flag.Parse()

	if !strings.HasPrefix(*addr, "127.0.0.1:") && !strings.HasPrefix(*addr, "[::1]:") && !strings.HasPrefix(*addr, "localhost:") {
		log.Fatalf("refusing to listen on %s: loopback only", *addr)
	}
	if st, err := os.Stat(*root); err != nil || !st.IsDir() {
		log.Fatalf("root %s is not a folder", *root)
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(*root),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ln, activated, err := listen(*addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("khoj-coding serving %s on http://%s/ (socket activated: %v)", *root, ln.Addr(), activated)
	if err := serve(srv, ln, activated, *idleExit); err != nil {
		log.Fatal(err)
	}
}

// vendorETag is the validator for everything under /vendor/: a hash of vendor/VERSIONS, which the prebuild writes
// with the Pyodide and Blockly versions. The vendor paths carry no version and OSTree sets every mtime to 0 (so there is
// no Last-Modified), so a long max-age would keep old files after an OS update. With no-cache plus this ETag the
// browser revalidates and gets a cheap 304 until the versions change.
func vendorETag(root string) string {
	b, err := os.ReadFile(root + "/vendor/VERSIONS")
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return `"v-` + hex.EncodeToString(sum[:8]) + `"`
}

// newHandler serves root: static files only, no folder listings, strict headers.
func newHandler(root string) http.Handler {
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	_ = mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".zip", "application/zip")
	files := http.FileServer(http.Dir(root))
	etag := vendorETag(root)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := path.Clean("/" + r.URL.Path)
		if p != "/" && !strings.HasSuffix(r.URL.Path, "/") {
			// No folder listings: a folder is only served through its index.html.
			if st, err := os.Stat(root + p); err == nil && st.IsDir() {
				http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
				return
			}
		} else if _, err := os.Stat(root + p + "/index.html"); err != nil {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), serial=()")
		h.Set("Cache-Control", "no-cache")
		if etag != "" && strings.HasPrefix(p, "/vendor/") {
			// http.FileServer answers If-None-Match with 304 when the ETag header is already set.
			h.Set("ETag", etag)
		}
		files.ServeHTTP(w, r)
	})
	return mux
}
