// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command requests-demo runs the shared Requests package as both kinds of
// dashboard at once, with made-up accounts, for CI's end-to-end test and
// screenshots only. It listens on loopback only and has no real sign-in:
// GET /demo/login?as=parent|teacher|admin|other sets a demo session.
//
//	requests-demo -listen 127.0.0.1:8090 -tokens tokens.json [-seed]
//
// tokens.json maps device tokens to devices:
// { "<token>": { "id": "home-pc", "name": "Asha", "ownership": "family" } }.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/requests"
)

type demoDevice struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Ownership string `json:"ownership"`
}

type account struct {
	actor   requests.Actor
	devices []string // devices this account may see
	scope   requests.Scope
}

// recorder keeps the notifications, so the test can press a push button.
type recorder struct {
	mu   sync.Mutex
	last []map[string]any
}

func (r *recorder) RequestCreated(_ context.Context, n requests.Notification) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range n.To {
		r.last = append(r.last, map[string]any{"key": n.Request.Key, "kind": n.Request.Kind, "to": t.Actor.ID, "approve": t.Approve, "deny": t.Deny})
	}
}

func (r *recorder) RequestDecided(context.Context, requests.Request) {}

func main() {
	listen := flag.String("listen", "127.0.0.1:8090", "loopback address")
	tokensFile := flag.String("tokens", "", "device tokens (JSON)")
	seed := flag.Bool("seed", false, "add made-up requests for screenshots")
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || (host != "127.0.0.1" && host != "localhost") {
		fmt.Fprintln(os.Stderr, "requests-demo: loopback only")
		os.Exit(2)
	}
	tokens := map[string]demoDevice{}
	if *tokensFile != "" {
		b, err := os.ReadFile(*tokensFile)
		if err != nil || json.Unmarshal(b, &tokens) != nil {
			fmt.Fprintln(os.Stderr, "requests-demo: bad -tokens file")
			os.Exit(2)
		}
	}
	devices := map[string]demoDevice{}
	var family, school []string
	for _, d := range tokens {
		devices[d.ID] = d
		if d.Ownership == requests.Family {
			family = append(family, d.ID)
		} else {
			school = append(school, d.ID)
		}
	}
	for _, d := range []demoDevice{{"ravi-pc", "Ravi", requests.Family}, {"lab2-pc07", "Lab 2, PC 7", requests.Lab}} {
		if _, ok := devices[d.ID]; !ok {
			devices[d.ID] = d
			if d.Ownership == requests.Family {
				family = append(family, d.ID)
			} else {
				school = append(school, d.ID)
			}
		}
	}
	accounts := map[string]account{
		"parent":  {requests.Actor{ID: "u1", Email: "parent@example.com", Roles: []requests.Role{requests.RoleParent}, Via: requests.ViaDashboard}, family, requests.Scope{ID: "family:home", Label: "Home"}},
		"teacher": {requests.Actor{ID: "u2", Email: "teacher@example.com", Roles: []requests.Role{requests.RoleTeacher}, Via: requests.ViaSchool}, school, requests.Scope{}},
		"admin":   {requests.Actor{ID: "u3", Email: "admin@example.com", Roles: []requests.Role{requests.RoleSchoolAdmin}, Via: requests.ViaSchool}, school, requests.Scope{ID: "school:demo", Label: "Demo school"}},
		// A parent of another family: sees nothing of the others (IDOR checks).
		"other": {requests.Actor{ID: "u4", Email: "other@example.com", Roles: []requests.Role{requests.RoleParent}, Via: requests.ViaDashboard}, nil, requests.Scope{ID: "family:other", Label: "Other home"}},
	}
	byID := map[string]account{}
	for _, a := range accounts {
		byID[a.actor.ID] = a
	}
	rec := &recorder{}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	svc := requests.New(requests.Options{
		Store: requests.NewMemStore(),
		Log:   log,
		Ownership: func(_ context.Context, id string) string {
			return devices[id].Ownership
		},
		RuleScopes: func(_ context.Context, id string) []string {
			if devices[id].Ownership == requests.Family {
				return []string{"family:home"}
			}
			return []string{"school:demo"}
		},
		CanSee: func(_ context.Context, a requests.Actor, id string) bool {
			return slices.Contains(byID[a.ID].devices, id)
		},
		Devices: func(_ context.Context, a requests.Actor) []string { return byID[a.ID].devices },
		CanEditScope: func(_ context.Context, a requests.Actor, scope string) bool {
			return byID[a.ID].scope.ID == scope && scope != ""
		},
		Approvers: func(_ context.Context, id string, role requests.Role) []requests.Actor {
			var out []requests.Actor
			for _, a := range accounts {
				if slices.Contains(a.devices, id) && a.actor.MayDecide(role) {
					out = append(out, a.actor)
				}
			}
			return out
		},
		ActorByID: func(_ context.Context, id string) (requests.Actor, bool) {
			a, ok := byID[id]
			return a.actor, ok
		},
		Notifier: rec,
	})
	deviceAuth := func(r *http.Request) (requests.Device, bool) {
		tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		d, found := tokens[tok]
		if !ok || !found {
			return requests.Device{}, false
		}
		return requests.Device{ID: d.ID, Name: d.Name}, true
	}
	csrfOf := func(name string) string {
		h := sha256.Sum256([]byte("demo-csrf:" + name))
		return hex.EncodeToString(h[:8])
	}
	session := func(r *http.Request) (requests.Actor, string, bool) {
		c, err := r.Cookie("rq_demo")
		if err != nil {
			return requests.Actor{}, "", false
		}
		a, ok := accounts[c.Value]
		return a.actor, csrfOf(c.Value), ok
	}

	mux := http.NewServeMux()
	(&requests.API{S: svc, DeviceAuth: deviceAuth, Session: session}).Register(mux)
	(&requests.API{S: svc, DevicePrefix: "/api/school/v1/devices/requests", DeviceAuth: deviceAuth, DeviceOnly: true}).Register(mux)
	ui := &requests.UI{S: svc, Session: session, Login: "/demo/login", Title: "Khoj dashboard (demo)", Home: "/requests",
		Scopes: func(_ context.Context, a requests.Actor) []requests.Scope {
			if s := byID[a.ID].scope; s.ID != "" {
				return []requests.Scope{s}
			}
			return nil
		},
		DeviceName: func(_ context.Context, id string) string { return devices[id].Name },
	}
	if err := ui.Register(mux); err != nil {
		fmt.Fprintln(os.Stderr, "requests-demo:", err)
		os.Exit(1)
	}
	mux.HandleFunc("GET /demo/login", func(w http.ResponseWriter, r *http.Request) {
		as := r.URL.Query().Get("as")
		if _, ok := accounts[as]; !ok {
			http.Error(w, "as=parent|teacher|admin|other", http.StatusBadRequest)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "rq_demo", Value: as, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		next := r.URL.Query().Get("next")
		if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
			next = "/requests"
		}
		http.Redirect(w, r, next, http.StatusSeeOther)
	})
	mux.HandleFunc("GET /demo/csrf", func(w http.ResponseWriter, r *http.Request) {
		_, csrf, ok := session(r)
		if !ok {
			http.Error(w, "sign in", http.StatusUnauthorized)
			return
		}
		requests.WriteJSON(w, http.StatusOK, map[string]string{"csrf": csrf})
	})
	mux.HandleFunc("GET /demo/notifications", func(w http.ResponseWriter, _ *http.Request) {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		requests.WriteJSON(w, http.StatusOK, map[string]any{"notifications": rec.last})
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	if *seed {
		seedDemo(svc, accounts, devices)
	}
	go func() {
		for range time.Tick(time.Minute) {
			svc.Sweep(context.Background())
		}
	}()
	srv := &http.Server{Addr: *listen, Handler: headers(mux), ReadHeaderTimeout: 5 * time.Second}
	log.Info("requests-demo listening", "addr", *listen)
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "requests-demo:", err)
		os.Exit(1)
	}
}

// headers sets the dashboard's CSP, so the screenshots prove the pages
// need no inline script or style.
func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// seedDemo adds requests in every state, for the screenshots.
func seedDemo(svc *requests.Service, accounts map[string]account, devices map[string]demoDevice) {
	ctx := context.Background()
	ravi := requests.Device{ID: "ravi-pc", Name: devices["ravi-pc"].Name}
	lab := requests.Device{ID: "lab2-pc07", Name: devices["lab2-pc07"].Name}
	fam := requests.Context{Ownership: requests.Family}
	labc := requests.Context{Ownership: requests.Lab}
	tomorrow := time.Now().In(svc.Location()).AddDate(0, 0, 1).Format(time.DateOnly)
	parent, admin := accounts["parent"].actor, accounts["admin"].actor
	_ = svc.SetApproverName(ctx, parent, "Mummy")
	add := func(d requests.Device, a requests.Ask) requests.Request {
		r, _, err := svc.Create(ctx, d, a)
		if err != nil {
			slog.Error("seed", "err", err)
		}
		return r
	}
	add(ravi, requests.Ask{ID: "seed00000001", Kind: requests.MoreTime, Minutes: 30, Context: fam})
	add(ravi, requests.Ask{ID: "seed00000002", Kind: requests.ExtraHours, Minutes: 60, Date: tomorrow, Reason: "Science project with Meera", Context: fam})
	add(ravi, requests.Ask{ID: "seed00000003", Kind: requests.Site, Domain: "en.wikipedia.org", Context: fam})
	r := add(ravi, requests.Ask{ID: "seed00000004", Kind: requests.AppInstall, App: "org.kde.kbruch", AppName: "KBruch", AppTags: []string{"maths", "learning"}, Context: fam})
	_, _ = svc.Decide(ctx, parent, r.Key, true, "")
	r = add(ravi, requests.Ask{ID: "seed00000005", Kind: requests.Site, Domain: "games.example.com", Context: fam})
	_, _ = svc.Decide(ctx, parent, r.Key, false, "")
	add(lab, requests.Ask{ID: "seed00000006", Kind: requests.AppInstall, App: "org.geogebra.GeoGebra", AppName: "GeoGebra", AppTags: []string{"maths", "learning"}, Context: labc})
	add(lab, requests.Ask{ID: "seed00000007", Kind: requests.MoreTime, Minutes: 15, Context: labc})
	// The seeded rules never answer the e2e's own asks (30 more minutes on
	// the time-over screen) on any day, so the walk-through does not depend
	// on the weekday or the date it runs: the weekend rule stops at 15
	// minutes, and the exam week is always two months ahead.
	examFrom := time.Now().In(svc.Location()).AddDate(0, 2, 0)
	_, _ = svc.SaveRules(ctx, parent, "family:home", []requests.Rule{
		{Effect: requests.EffectApprove, Kinds: []requests.Kind{requests.MoreTime, requests.ExtraHours}, MaxMinutes: 15, Days: []string{"sat", "sun"}, Label: "Weekends"},
		{Effect: requests.EffectApprove, Kinds: []requests.Kind{requests.AppInstall}, AppTags: []string{"learning"}, Label: "Learning apps"},
		{Effect: requests.EffectDeny, From: examFrom.Format(time.DateOnly), To: examFrom.AddDate(0, 0, 6).Format(time.DateOnly), Label: "Exam week"},
	})
	_ = admin
}
