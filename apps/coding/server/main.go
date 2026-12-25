// khoj-coding serves the offline coding apps (Python playground and block coding) as static files.
// It binds to 127.0.0.1 only, never lists folders and sends strict headers. Everything it serves is in -root.
package main

import (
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
	flag.Parse()

	if !strings.HasPrefix(*addr, "127.0.0.1:") && !strings.HasPrefix(*addr, "[::1]:") && !strings.HasPrefix(*addr, "localhost:") {
		log.Fatalf("refusing to listen on %s: loopback only", *addr)
	}
	if st, err := os.Stat(*root); err != nil || !st.IsDir() {
		log.Fatalf("root %s is not a folder", *root)
	}
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	_ = mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	_ = mime.AddExtensionType(".zip", "application/zip")

	files := http.FileServer(http.Dir(*root))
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
			if st, err := os.Stat(*root + p); err == nil && st.IsDir() {
				http.Redirect(w, r, p+"/", http.StatusMovedPermanently)
				return
			}
		} else if _, err := os.Stat(*root + p + "/index.html"); err != nil {
			http.NotFound(w, r)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), usb=(), serial=()")
		if strings.HasPrefix(p, "/vendor/") {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("khoj-coding serving %s on http://%s/", *root, *addr)
	log.Fatal(srv.ListenAndServe())
}
