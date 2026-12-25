// Command khoj-update-serve serves a Khoj OS update mirror (an OSTree archive repository) over plain HTTP on
// the local network, for example from a school hub. It answers only GET and HEAD for regular files inside the
// mirror: no folder listings, and no way out of the mirror folder. Devices check every update's signature
// themselves, so the mirror needs no TLS and no trust.
//
// It also serves the hub's on-demand voices (written by `khoj-tts export-voices`, with SHA256SUMS that khoj-tts
// checks) at /khoj-voices/, for schools without internet (docs/contracts.md, "Indian languages").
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
	voices := flag.String("voices", "/var/lib/khoj-update/voices", "folder holding khoj-voices/, served at /khoj-voices/")
	flag.Parse()
	if !strings.HasPrefix(*prefix, "/") || !strings.HasSuffix(*prefix, "/") {
		log.Fatal("-prefix must start and end with /")
	}
	mux := http.NewServeMux()
	served := 0
	if dir, err := os.OpenRoot(*root); err == nil {
		mux.Handle(*prefix, http.StripPrefix(*prefix, handler(dir, repoNoCache)))
		log.Printf("serving %s at %s%s", *root, *addr, *prefix)
		served++
	} else {
		log.Printf("no update mirror to serve (%v)", err)
	}
	// The parent folder, not khoj-voices/ itself: khoj-update replaces khoj-voices/ as a whole when it refreshes it.
	if vdir, err := os.OpenRoot(*voices); err == nil {
		mux.Handle("/khoj-voices/", handler(vdir, voicesNoCache))
		log.Printf("serving voices %s/khoj-voices at %s/khoj-voices/", *voices, *addr)
		served++
	} else {
		log.Printf("no voices to serve (%v)", err)
	}
	if served == 0 {
		log.Fatal("nothing to serve")
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}

// The summary and refs change with every update; objects and deltas never change.
func repoNoCache(name string) bool {
	return name == "summary" || name == "summary.sig" || name == "config" || strings.HasPrefix(name, "refs/")
}

// The list of voices changes when the hub gets new ones; the voice files themselves do not.
func voicesNoCache(name string) bool {
	return path.Base(name) == "SHA256SUMS"
}

func handler(dir *os.Root, noCache func(string) bool) http.Handler {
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
		if noCache(name) {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, path.Base(name), st.ModTime(), f)
	})
}
