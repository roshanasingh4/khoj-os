// khoj-lifeskills serves the "Real-life digital skills" practice app and the My Documents folder API.
//
// It binds to 127.0.0.1 only. It serves:
//   - the app's static files (-root), never listing folders;
//   - the OS design system at /shared/ (-shared, the folder khoj-web installs), so the app looks like the rest of the OS;
//   - /api/docs/v1/*: the student's My Documents folder (-docs), for scans and photos only (JPEG, PNG, PDF);
//   - read-only copies of khoj-web's /api/policyd/v1/state and /api/system/{status,wifi} for the system bar.
//
// File names that look like an ID number (Aadhaar, PAN, account numbers) are refused: the app never stores them.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8739", "listen address (loopback only)")
	root := flag.String("root", "/usr/share/khoj-os/apps/life-skills", "app files")
	shared := flag.String("shared", "/usr/share/khoj-os/www/shared", "the OS design system (served at /shared/)")
	docs := flag.String("docs", "", "the My Documents folder (default: $HOME/Documents/My Documents)")
	upstream := flag.String("upstream", "http://127.0.0.1:8730", "khoj-web, for the system bar's read-only state")
	quotaMB := flag.Int64("quota-mb", 500, "most space My Documents may use, in MiB")
	idleExit := flag.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	flag.Parse()

	if !loopbackAddr(*addr) {
		log.Fatalf("refusing to listen on %s: loopback only", *addr)
	}
	if *docs == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("no home folder: %v", err)
		}
		*docs = home + "/Documents/My Documents"
	}
	srv, err := New(Config{Root: *root, Shared: *shared, Docs: *docs, Upstream: *upstream, Quota: *quotaMB << 20})
	if err != nil {
		log.Fatal(err)
	}
	hs := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	ln, activated, err := listen(*addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("khoj-lifeskills on http://%s/ (documents in the home folder, socket activated: %v)", ln.Addr(), activated)
	if err := serve(hs, ln, activated, *idleExit); err != nil {
		log.Fatal(err)
	}
}

func loopbackAddr(a string) bool {
	return strings.HasPrefix(a, "127.0.0.1:") || strings.HasPrefix(a, "[::1]:") || strings.HasPrefix(a, "localhost:")
}
