// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// Guardian notifications and the installable dashboard (PWA): the
// notifications page, the web app manifest, the service worker, the
// offline page and the install icons.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/roshanasingh4/khoj-os/dashboard/internal/notify"
	"github.com/roshanasingh4/khoj-os/dashboard/internal/store"
)

//go:embed pwa/sw.js
var swSource string

// Notify serves the notification pages and the PWA files.
type Notify struct {
	*Web
	Svc *notify.Service

	iconsOnce sync.Once
	icons     map[string][]byte
	swOnce    sync.Once
	sw        []byte
}

// NewNotify returns the notification pages for w.
func NewNotify(w *Web, svc *notify.Service) *Notify { return &Notify{Web: w, Svc: svc} }

// Register adds the routes to mux.
func (n *Notify) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /notifications", n.withUser(n.page))
	mux.HandleFunc("POST /notifications", n.withUser(n.save))
	mux.HandleFunc("GET /manifest.webmanifest", n.manifest)
	mux.HandleFunc("GET /sw.js", n.serviceWorker)
	mux.HandleFunc("GET /offline", n.offline)
	mux.HandleFunc("GET /icons/{name}", n.icon)
}

// iconSizes are the files under /icons/.
var iconSizes = map[string]struct {
	kind iconKind
	px   int
}{
	"icon-192.png":         {iconTile, 192},
	"icon-512.png":         {iconTile, 512},
	"maskable-512.png":     {iconMaskable, 512},
	"apple-touch-icon.png": {iconMaskable, 180},
	"badge-96.png":         {iconBadge, 96},
}

func (n *Notify) icon(rw http.ResponseWriter, r *http.Request) {
	n.iconsOnce.Do(func() {
		n.icons = map[string][]byte{}
		for name, s := range iconSizes {
			n.icons[name] = drawIcon(s.kind, s.px)
		}
	})
	b, ok := n.icons[r.PathValue("name")]
	if !ok {
		http.NotFound(rw, r)
		return
	}
	rw.Header().Set("Content-Type", "image/png")
	rw.Header().Set("Cache-Control", "public, max-age=604800")
	_, _ = rw.Write(b)
}

// shell is what the service worker keeps for offline use: the static
// files every page loads and the icons. Never a page with family data.
func (n *Notify) shell() []string {
	var out []string
	for _, name := range []string{"tokens.css", "style.css", "app.js", "pwa.js", "favicon.svg"} {
		out = append(out, "/static/"+name+"?v="+n.assetVersion[name])
	}
	return append(out, "/icons/icon-192.png", "/icons/badge-96.png")
}

func (n *Notify) serviceWorker(rw http.ResponseWriter, r *http.Request) {
	n.swOnce.Do(func() {
		list, _ := json.Marshal(n.shell())
		sum := sha256.Sum256(append(list, swSource...))
		s := strings.ReplaceAll(swSource, "__SHELL__", string(list))
		n.sw = []byte(strings.ReplaceAll(s, "__VERSION__", hex.EncodeToString(sum[:6])))
	})
	h := rw.Header()
	h.Set("Content-Type", "text/javascript; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Service-Worker-Allowed", "/")
	_, _ = rw.Write(n.sw)
}

func (n *Notify) manifest(rw http.ResponseWriter, r *http.Request) {
	name := store.DefaultSettings.ServerName
	if s, err := n.st.Settings(r.Context()); err == nil && s.ServerName != "" {
		name = s.ServerName
	}
	lang := n.lang(r)
	m := map[string]any{
		"id":               "/",
		"name":             name,
		"short_name":       "Khoj",
		"lang":             lang,
		"description":      T(lang, "nt.intro"),
		"start_url":        "/computers",
		"scope":            "/",
		"display":          "standalone",
		"orientation":      "portrait",
		"background_color": "#F7F8FA",
		"theme_color":      "#FFFFFF",
		"icons": []map[string]string{
			{"src": "/icons/icon-192.png", "sizes": "192x192", "type": "image/png", "purpose": "any"},
			{"src": "/icons/icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "any"},
			{"src": "/icons/maskable-512.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable"},
		},
	}
	rw.Header().Set("Content-Type", "application/manifest+json")
	rw.Header().Set("Cache-Control", "public, max-age=3600")
	_ = json.NewEncoder(rw).Encode(m)
}

func (n *Notify) offline(rw http.ResponseWriter, r *http.Request) {
	n.render(rw, r, http.StatusOK, "offline", &Page{Title: "off.title"})
}

// --- the notifications page ---

type kindRow struct {
	Key  string
	On   bool
	Hint bool // has a hint message
}

type notifyData struct {
	Enabled    bool
	PublicKey  string
	Kinds      []kindRow
	Quiet      bool
	QuietStart string
	QuietEnd   string
	Error      string
}

func clockOf(m int) string {
	if m < 0 {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func minutesOf(s string) (int, bool) {
	var h, m int
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	if _, err := fmt.Sscanf(s, "%02d:%02d", &h, &m); err != nil || h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func (n *Notify) data(p store.NotifyPrefs) notifyData {
	d := notifyData{Enabled: n.Svc.Enabled(), PublicKey: n.Svc.PublicKey(), Quiet: p.QuietStart >= 0,
		QuietStart: clockOf(p.QuietStart), QuietEnd: clockOf(p.QuietEnd)}
	if !d.Quiet {
		d.QuietStart, d.QuietEnd = "22:00", "07:00"
	}
	for _, k := range notify.Prefs {
		d.Kinds = append(d.Kinds, kindRow{Key: k, On: !slices.Contains(p.Off, k), Hint: hasKey("nt.k." + k + ".hint")})
	}
	return d
}

func (n *Notify) page(rw http.ResponseWriter, r *http.Request, st *reqState) {
	p, err := n.st.NotifyPrefs(r.Context(), st.user.ID)
	if err != nil {
		n.internal(rw, r, "notify prefs", err)
		return
	}
	n.render(rw, r, http.StatusOK, "notifications", &Page{Title: "nt.title", Nav: "notifications", Data: n.data(p)})
}

func (n *Notify) save(rw http.ResponseWriter, r *http.Request, st *reqState) {
	p := store.NotifyPrefs{UserID: st.user.ID, QuietStart: -1, QuietEnd: -1}
	for _, k := range notify.Prefs {
		if r.PostFormValue("k_"+k) == "" {
			p.Off = append(p.Off, k)
		}
	}
	if r.PostFormValue("quiet") != "" {
		a, okA := minutesOf(r.PostFormValue("quiet_start"))
		b, okB := minutesOf(r.PostFormValue("quiet_end"))
		if !okA || !okB || a == b {
			d := n.data(p)
			d.Quiet, d.QuietStart, d.QuietEnd, d.Error = true, r.PostFormValue("quiet_start"), r.PostFormValue("quiet_end"), "nt.err.quiet"
			n.render(rw, r, http.StatusBadRequest, "notifications", &Page{Title: "nt.title", Nav: "notifications", Data: d})
			return
		}
		p.QuietStart, p.QuietEnd = a, b
	}
	if err := n.st.SaveNotifyPrefs(r.Context(), p); err != nil {
		n.internal(rw, r, "save notify prefs", err)
		return
	}
	redirect(rw, r, "/notifications", "notify_saved")
}
