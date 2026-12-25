// Command khoj-update-serve serves a Khoj OS update mirror (an OSTree archive repository) over plain HTTP on
// the local network, for example from a school hub. It answers only GET and HEAD for regular files inside the
// mirror: no folder listings, and no way out of the mirror folder. Devices check every update's signature
// themselves, so the mirror needs no TLS and no trust.
package main

import (
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", ":8750", "listen address")
	root := flag.String("root", "/var/lib/khoj-update/mirror", "OSTree archive repository to serve")
	prefix := flag.String("prefix", "/khoj-update/repo/", "URL path the repository is served under")
	flag.Parse()
	if !strings.HasPrefix(*prefix, "/") || !strings.HasSuffix(*prefix, "/") {
		log.Fatal("-prefix must start and end with /")
	}
	dir, err := os.OpenRoot(*root)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(*prefix, http.StripPrefix(*prefix, handler(dir)))
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("serving %s at %s%s", *root, *addr, *prefix)
	log.Fatal(srv.ListenAndServe())
}

func handler(dir *os.Root) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || !fs.ValidPath(name) {
			http.NotFound(w, r)
			return
		}
		f, err := dir.Open(name)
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
		// The summary and refs change with every update; objects and deltas never change.
		if name == "summary" || name == "summary.sig" || name == "config" || strings.HasPrefix(name, "refs/") {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, path.Base(name), st.ModTime(), f)
	})
}
