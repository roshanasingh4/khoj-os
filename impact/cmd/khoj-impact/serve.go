// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/aggregate"
	"github.com/roshanasingh4/khoj-os/impact/internal/period"
)

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// listItem is one report in GET /api/impact/v1/reports.
type listItem struct {
	ID     string `json:"id"`
	Year   string `json:"year"`
	Term   int    `json:"term"`
	Start  string `json:"start"`
	End    string `json:"end"`
	MadeAt string `json:"made_at"`
	Test   bool   `json:"test"`
	School string `json:"school"`
}

func newHandler(store aggregate.Store, www, shared string, hosts map[string]bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/impact/v1/reports", func(w http.ResponseWriter, r *http.Request) {
		entries, errs := store.List()
		for _, e := range errs {
			log.Printf("skipping a report: %v", e)
		}
		out := []listItem{}
		for _, e := range entries {
			p := e.Report.Period
			out = append(out, listItem{p.ID, p.Year, p.Term, p.Start, p.End, e.Report.MadeAt.Format(time.RFC3339), e.Report.Test, e.Report.School.Name})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /api/impact/v1/reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, err := period.Parse(id); err != nil {
			http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
			return
		}
		entries, _ := store.List()
		for _, e := range entries {
			if e.ID == id {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Query().Get("download") == "1" {
					w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"khoj-impact-%s.json\"", id))
				}
				_, _ = w.Write(e.Data)
				return
			}
		}
		http.Error(w, `{"error":"not_found"}`, http.StatusNotFound)
	})
	mux.Handle("GET /impact/", http.StripPrefix("/impact/", noList(www, http.FileServer(http.Dir(www)))))
	if shared != "" {
		mux.Handle("GET /shared/", http.StripPrefix("/shared/", noList(shared, http.FileServer(http.Dir(shared)))))
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/impact/", http.StatusFound)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[strings.ToLower(r.Host)] {
			http.Error(w, "wrong host", http.StatusMisdirectedRequest)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "read only", http.StatusMethodNotAllowed)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

// noList answers 404 for folders without an index.html.
func noList(root string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(root, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			if _, err := os.Stat(filepath.Join(p, "index.html")); err != nil {
				http.NotFound(w, r)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8752", "address to listen on (loopback only)")
	state := fs.String("state", "/var/lib/khoj-impact/reports", "folder of released reports")
	www := fs.String("www", "/usr/share/khoj-os/impact/www", "the impact page")
	shared := fs.String("shared", "/usr/share/khoj-os/www/shared", "the Khoj design system (empty: not served)")
	var extra multi
	fs.Var(&extra, "allow-host", "another Host to answer (the school dashboard's proxy); repeatable")
	_ = fs.Parse(args)
	host, port, err := net.SplitHostPort(*addr)
	if err != nil {
		return fail("-addr: %v", err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return fail("-addr must be a loopback address")
	}
	hosts := map[string]bool{"127.0.0.1:" + port: true, "localhost:" + port: true}
	for _, h := range extra {
		hosts[strings.ToLower(h)] = true
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(aggregate.Store{Dir: *state}, *www, *shared, hosts),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("khoj-impact: serving %s on http://%s/impact/", *state, *addr)
	if err := srv.ListenAndServe(); err != nil {
		return fail("%v", err)
	}
	return 0
}
