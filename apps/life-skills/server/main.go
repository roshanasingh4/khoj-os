// khoj-lifeskills serves the "Real-life digital skills" practice app and the My Documents folder API.
//
// It binds to 127.0.0.1 only. It serves:
//   - the app's static files (-root), never listing folders;
//   - the OS design system at /shared/ (-shared, the folder khoj-web installs), so the app looks like the rest of the OS;
//   - /api/docs/v1/*: the student's My Documents folder (-docs, or in lab mode My Documents inside -my-work), for
//     scans and photos only (JPEG, PNG, PDF);
//   - read-only copies of khoj-web's /api/policyd/v1/state and /api/system/{status,wifi} for the system bar, and
//     /api/system/notifications for the lab notices the shared runtime shows.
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
	labConf := flag.String("lab-conf", "/var/lib/khoj-lab/lab.conf", "lab mode setting (LAB_MODE, MY_WORK); missing: lab mode off")
	myWork := flag.String("my-work", "/var/home/student/My work", "the My work folder kept across restarts in lab mode")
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
	// In lab mode the home is cleared on every start: My Documents goes in My work instead (docs/contracts.md).
	place := choosePlace(*docs, *labConf, *myWork)
	cfg := Config{Root: *root, Shared: *shared, Docs: place.Dir, Upstream: *upstream, Quota: *quotaMB << 20,
		Location: place.Location, Temporary: place.Temporary}
	srv, err := New(cfg)
	if err != nil && place.Dir != *docs {
		log.Printf("lab mode: My work cannot be used (%v); documents are kept in the home folder until the next restart", err)
		cfg.Docs, cfg.Location, cfg.Temporary = *docs, homeLocation, true
		srv, err = New(cfg)
	}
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
	log.Printf("khoj-lifeskills on http://%s/ (documents in %s, temporary: %v, socket activated: %v)", ln.Addr(),
		cfg.Location, cfg.Temporary, activated)
	if err := serve(hs, ln, activated, *idleExit); err != nil {
		log.Fatal(err)
	}
}

func loopbackAddr(a string) bool {
	return strings.HasPrefix(a, "127.0.0.1:") || strings.HasPrefix(a, "[::1]:") || strings.HasPrefix(a, "localhost:")
}
