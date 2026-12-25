// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-store is the Khoj Apps backend.
//
//	khoj-store [serve]            the pages and API on 127.0.0.1:8747 (khoj-store.socket starts khoj-store.service,
//	                              user khoj-store, on the first request; it exits when idle)
//	khoj-store setup              add or repair the filtered remotes, Flathub's and Made by Khoj (root)
//	khoj-store filter             the Flatpak remote filters made from the catalog
//	khoj-store export-usb DIR ID… copy installed apps to a USB stick for other computers (root; flatpak create-usb)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/roshanasingh4/khoj-os/store/internal/store"
)

const share = "/usr/share/khoj-os/store"

func main() {
	args := os.Args[1:]
	cmd := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch cmd {
	case "serve":
		err = serveCmd(ctx, log, args)
	case "setup":
		err = setup(log, args)
	case "filter":
		err = filter(args)
	case "export-usb":
		err = exportUSB(args)
	default:
		err = fmt.Errorf("unknown command %q (serve, setup, filter, export-usb)", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-store:", err)
		os.Exit(1)
	}
}

// serveCmd runs the pages and the API. Started by khoj-store.socket, it exits after -idle-exit without a request,
// but not while an install or removal is queued or running, or a guardian request waits for its answer
// (Server.Busy): those go on without a page open.
func serveCmd(ctx context.Context, log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	var c store.Config
	media := fs.String("media", "/run/media/*/*,/media/*/*,/media/*,/mnt/*", "comma-separated globs where USB sticks are mounted")
	fs.StringVar(&c.Listen, "listen", "127.0.0.1:8747", "address (loopback only)")
	fs.StringVar(&c.Catalog, "catalog", share+"/catalog.json", "the catalog")
	fs.StringVar(&c.Meta, "meta", share+"/meta", "icons and screenshots")
	fs.StringVar(&c.WWW, "www", share+"/www", "the store pages")
	fs.StringVar(&c.Shared, "shared", "/usr/share/khoj-os/www/shared", "the Khoj OS design system")
	fs.StringVar(&c.Policyd, "policyd", "http://127.0.0.1:8731", "khoj-policyd")
	fs.StringVar(&c.Requests, "requests", "http://127.0.0.1:8748", "the requests service (requests/)")
	fs.StringVar(&c.Web, "web", "http://127.0.0.1:8730", "khoj-web (system bar API)")
	fs.StringVar(&c.StateDir, "state", "/var/lib/khoj-store", "state folder (requests)")
	fs.StringVar(&c.CacheDir, "cache", "/var/cache/khoj-store", "cache folder (copies from a school hub)")
	fs.StringVar(&c.Helper, "helper", "/usr/lib/khoj-os/store/khoj-store-flatpak", "the Flatpak worker")
	fs.StringVar(&c.Ostree, "ostree", "ostree", "ostree, for copying from a school hub")
	fs.StringVar(&c.Hub, "hub", "", "the school hub's apps folder (default: the hub this computer enrolled with, or one found by mDNS, at :8765/apps/)")
	fs.DurationVar(&c.Every, "every", 30*time.Second, "how often to sync guardian requests")
	idleExit := fs.Duration("idle-exit", 10*time.Minute, "with socket activation, exit after this long without a request (0: never)")
	_ = fs.Parse(args)
	for _, g := range strings.Split(*media, ",") {
		if g = strings.TrimSpace(g); g != "" {
			c.MediaGlobs = append(c.MediaGlobs, g)
		}
	}
	if err := store.CheckListen(c.Listen); err != nil {
		return err
	}
	srv, err := store.New(c, log)
	if err != nil {
		return err
	}
	ln, activated, err := listen(c.Listen)
	if err != nil {
		return err
	}
	go srv.Run(ctx)
	hs := &http.Server{Handler: srv, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx)
	}()
	idleBusy = srv.Busy
	log.Info("Khoj Apps on http://"+c.Listen+"/", "socket_activated", activated)
	if err := serve(hs, ln, activated, *idleExit); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// setup adds or repairs the remote (khoj-store-setup.service, once per boot, before the store's first start). A
// failure is logged, not fatal, so the pages still start and say why.
func setup(log *slog.Logger, args []string) error {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	cat := fs.String("catalog", share+"/catalog.json", "the catalog")
	filters := fs.String("filters", share+"/filters", "the remote filters (<remote>.filter)")
	url := fs.String("url", "", "use this URL for a remote, as name=url (CI tests)")
	key := fs.String("key", "", "use this signing key for a remote, as name=path (CI tests)")
	flatpak := fs.String("flatpak", "flatpak", "flatpak")
	strict := fs.Bool("strict", false, "fail when the remote can't be set up")
	_ = fs.Parse(args)
	c, err := store.LoadCatalog(*cat)
	if err != nil {
		return err
	}
	if name, u, ok := strings.Cut(*url, "="); ok {
		for i := range c.Remotes {
			if c.Remotes[i].Name == name {
				c.Remotes[i].URL = u
			}
		}
	}
	if name, k, ok := strings.Cut(*key, "="); ok {
		for i := range c.Remotes {
			if c.Remotes[i].Name == name {
				c.Remotes[i].Keys = []string{k}
			}
		}
	}
	run := func(a ...string) error {
		out, err := exec.Command(*flatpak, a...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("flatpak %s: %v: %s", a[0], err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := store.Setup(c, *filters, run); err != nil {
		if *strict {
			return err
		}
		log.Warn("setting up the Khoj Apps remote failed", "err", err)
		return nil
	}
	log.Info("Khoj Apps remotes ready")
	return nil
}

func filter(args []string) error {
	fs := flag.NewFlagSet("filter", flag.ExitOnError)
	cat := fs.String("catalog", share+"/catalog.json", "the catalog")
	dir := fs.String("out", "", "write <remote>.filter for every remote into this folder (else print -remote's)")
	remote := fs.String("remote", store.Flathub, "the remote to print")
	_ = fs.Parse(args)
	c, err := store.LoadCatalog(*cat)
	if err != nil {
		return err
	}
	if *dir == "" {
		_, err = fmt.Print(c.Filter(*remote))
		return err
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	for _, r := range c.Remotes {
		if err := os.WriteFile(filepath.Join(*dir, r.Name+".filter"), []byte(c.Filter(r.Name)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// exportUSB copies apps (with their runtimes) to a USB stick that any Khoj computer can install from offline,
// and lists them in khoj-apps.txt (which a school hub serves next to the copy).
func exportUSB(args []string) error {
	fs := flag.NewFlagSet("export-usb", flag.ExitOnError)
	cat := fs.String("catalog", share+"/catalog.json", "the catalog")
	flatpak := fs.String("flatpak", "flatpak", "flatpak")
	ostreeBin := fs.String("ostree", "ostree", "ostree")
	_ = fs.Parse(args)
	if fs.NArg() < 2 {
		return errors.New("usage: khoj-store export-usb DIR APP-ID...")
	}
	c, err := store.LoadCatalog(*cat)
	if err != nil {
		return err
	}
	dir, ids := fs.Arg(0), fs.Args()[1:]
	for _, id := range ids {
		if c.App(id) == nil {
			return fmt.Errorf("%s is not in the Khoj Apps catalog", id)
		}
	}
	cmd := exec.Command(*flatpak, append([]string{"create-usb", "--system", dir}, ids...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	if err := dropPartialRefs(filepath.Join(dir, ".ostree", "repo"), *ostreeBin); err != nil {
		return err
	}
	// Keep the apps already listed from earlier exports to the same stick.
	list := filepath.Join(dir, "khoj-apps.txt")
	have := map[string]bool{}
	if b, err := os.ReadFile(list); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); c.App(l) != nil {
				have[l] = true
			}
		}
	}
	for _, id := range ids {
		have[id] = true
	}
	var b strings.Builder
	for _, a := range c.Apps {
		if have[a.ID] {
			b.WriteString(a.ID + "\n")
		}
	}
	return os.WriteFile(list, []byte(b.String()), 0o644)
}

// dropPartialRefs removes the language packs (.Locale) from a create-usb copy and updates its summary. create-usb
// copies only the languages this computer uses, so they are partial, and a school hub that serves the stick could
// not be copied whole ("ostree pull --mirror" stops at the first missing object). Flatpak treats language packs as
// optional: it installs the app without them and fetches them later when it can.
func dropPartialRefs(repo, ostreeBin string) error {
	mirrors := filepath.Join(repo, "refs", "mirrors")
	n := 0
	err := filepath.WalkDir(mirrors, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(mirrors, p)
		parts := strings.Split(filepath.ToSlash(rel), "/")
		// <collection id>/runtime/<id>/<arch>/<branch>
		if len(parts) == 5 && parts[1] == "runtime" && strings.HasSuffix(parts[2], ".Locale") {
			n++
			return os.Remove(p)
		}
		return nil
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if n == 0 {
		return nil
	}
	out, err := exec.Command(ostreeBin, "--repo="+repo, "summary", "--update").CombinedOutput()
	if err != nil {
		return fmt.Errorf("ostree summary: %v: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Printf("Left out %d partial language packs; Flatpak fetches them later when it can.\n", n)
	return nil
}
