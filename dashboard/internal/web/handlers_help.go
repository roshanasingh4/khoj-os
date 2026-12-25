// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// Help: the Khoj OS user guides at /help, for parents, teachers and lab
// admins, in English and Hindi. The guides are Markdown in docs/guides (one
// source, also used by the OS Help app), embedded in the binary. /help is
// open without signing in: a parent with a forgotten PIN, or one who is
// about to link a first computer, may have no account yet.
//
// Real screenshots: when KHOJ_HELP_SHOTS names a folder of <id>.<lang>.png
// files (docs/guides/ci/pull-shots.sh makes one from CI artifacts), the
// guides show them; otherwise each screenshot is a captioned placeholder.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/docs/guides"
)

type help struct {
	lib      *guides.Library
	shots    *os.Root // nil without KHOJ_HELP_SHOTS
	assets   fs.FS
	assetVer map[string]string
}

type helpItem struct {
	Slug        string
	URL         string
	Title       string
	Summary     string
	Status      string
	StatusLabel string
	Meta        string
	Lang        string // the guide's language (a guide not translated yet is in its fallback)
	Current     bool
}

type helpSection struct {
	ID    string
	Title string
	Intro string
	Items []helpItem
}

type helpIndexData struct {
	Query    string
	Searched bool
	Results  []helpItem
	Sections []helpSection
	IndexURL string
	GuideCSS string
	SearchJS string

	Count         string
	None          string
	StatusEarly   string
	StatusPlanned string
}

type helpGuideData struct {
	Title        string
	Summary      string
	Section      string
	SectionTitle string
	Status       string
	StatusLabel  string
	StatusLong   string
	Steps        string
	InOS         bool
	Body         template.HTML
	Headings     []guides.Heading
	Siblings     []helpItem
	Prev, Next   *helpItem
	GuideCSS     string
	Lang         string // the language of the text: lang, or its fallback (Fallback says so)
	Fallback     string
}

func (w *Web) registerHelp(mux *http.ServeMux) {
	lib, err := guides.Default()
	if err != nil {
		// The guides are checked in CI (docs/guides tests), so this means a broken build.
		w.log.Error("help guides", "err", err)
		mux.HandleFunc("GET /help", func(rw http.ResponseWriter, r *http.Request) { w.internal(rw, r, "help", err) })
		return
	}
	h := &help{lib: lib, assetVer: map[string]string{}}
	h.assets, _ = fs.Sub(guides.Files, "assets")
	for _, name := range []string{"guide.css", "search.js"} {
		b, _ := fs.ReadFile(h.assets, name)
		sum := sha256.Sum256(b)
		h.assetVer[name] = hex.EncodeToString(sum[:6])
	}
	if dir := os.Getenv("KHOJ_HELP_SHOTS"); dir != "" {
		if root, err := os.OpenRoot(dir); err == nil {
			h.shots = root
		} else {
			w.log.Warn("help screenshots folder", "err", err)
		}
	}
	mux.HandleFunc("GET /help", func(rw http.ResponseWriter, r *http.Request) { w.helpIndex(rw, w.optionalUser(r), h) })
	mux.HandleFunc("GET /help/{$}", func(rw http.ResponseWriter, r *http.Request) {
		http.Redirect(rw, r, "/help", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /help/{slug}", func(rw http.ResponseWriter, r *http.Request) { w.helpGuide(rw, w.optionalUser(r), h) })
	mux.HandleFunc("GET /help/index.json", func(rw http.ResponseWriter, r *http.Request) { w.helpJSON(rw, r, h) })
	mux.HandleFunc("GET /help/assets/{file}", h.asset)
	mux.HandleFunc("GET /help/shots/{file}", h.shot)
}

func (h *help) assetURL(name string) string {
	return "/help/assets/" + name + "?v=" + h.assetVer[name]
}

func (h *help) asset(rw http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if _, ok := h.assetVer[name]; !ok {
		http.NotFound(rw, r)
		return
	}
	if r.URL.Query().Get("v") == h.assetVer[name] {
		rw.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		rw.Header().Set("Cache-Control", "public, max-age=300")
	}
	http.ServeFileFS(rw, r, h.assets, name)
}

func (h *help) shot(rw http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	if h.shots == nil || !strings.HasSuffix(name, ".png") || strings.HasPrefix(name, ".") || path.Base(name) != name {
		http.NotFound(rw, r)
		return
	}
	f, err := h.shots.Open(name)
	if err != nil {
		http.NotFound(rw, r)
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		http.NotFound(rw, r)
		return
	}
	rw.Header().Set("Content-Type", "image/png")
	rw.Header().Set("Cache-Control", "public, max-age=3600")
	http.ServeContent(rw, r, name, fi.ModTime(), f)
}

// shotURL returns the screenshot for lang, else the English one, else "" (a placeholder).
func (h *help) shotURL(lang string) func(string) string {
	return func(id string) string {
		if h.shots == nil {
			return ""
		}
		for _, l := range guides.Chain(lang) {
			name := id + "." + l + ".png"
			if _, err := h.shots.Stat(name); err == nil {
				return "/help/shots/" + name
			}
		}
		return ""
	}
}

func (h *help) item(g *guides.Guide, meta string) helpItem {
	return helpItem{Slug: g.Slug, URL: "/help/" + g.Slug, Title: g.Title, Summary: g.Summary, Status: g.Status,
		StatusLabel: guides.Label(g.Lang, "status."+g.Status), Meta: meta, Lang: g.Lang}
}

func (h *help) list(lang string) []*guides.Guide {
	return h.lib.List(lang, (*guides.Guide).OnDashboard)
}

func (w *Web) helpIndex(rw http.ResponseWriter, r *http.Request, h *help) {
	lang := w.lang(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(q) > 100 {
		q = q[:100]
	}
	d := &helpIndexData{Query: q, Searched: q != "", IndexURL: "/help/index.json?lang=" + lang,
		GuideCSS: h.assetURL("guide.css"), SearchJS: h.assetURL("search.js")}
	list := h.list(lang)
	if d.Searched {
		for _, g := range guides.Search(list, q) {
			d.Results = append(d.Results, h.item(g, guides.SectionTitle(lang, g.Section)))
		}
	}
	for _, sec := range guides.Sections {
		s := helpSection{ID: sec, Title: guides.SectionTitle(lang, sec), Intro: guides.SectionIntro(lang, sec)}
		for _, g := range list {
			if g.Section == sec {
				s.Items = append(s.Items, h.item(g, guides.StepsLabel(lang, g.Steps())))
			}
		}
		if len(s.Items) > 0 {
			d.Sections = append(d.Sections, s)
		}
	}
	d.StatusEarly, d.StatusPlanned = guides.Label(lang, "status.early"), guides.Label(lang, "status.planned")
	if d.Searched {
		d.None = strings.ReplaceAll(T(lang, "help.search.none"), "{q}", q)
		switch n := len(d.Results); n {
		case 0:
		case 1:
			d.Count = T(lang, "help.search.count1")
		default:
			d.Count = strings.ReplaceAll(T(lang, "help.search.count"), "{n}", strconv.Itoa(n))
		}
	}
	rw.Header().Set("Vary", "Cookie, Accept-Language")
	w.render(rw, r, http.StatusOK, "help", &Page{Lang: lang, Title: "help.title", Nav: "help", Data: d})
}

func (w *Web) helpGuide(rw http.ResponseWriter, r *http.Request, h *help) {
	lang := w.lang(r)
	g := h.lib.Resolve(lang, r.PathValue("slug"))
	if g == nil || !g.OnDashboard() {
		w.notFound(rw, r)
		return
	}
	d := &helpGuideData{
		Title:        g.Title,
		Summary:      g.Summary,
		Section:      g.Section,
		SectionTitle: guides.SectionTitle(lang, g.Section),
		Status:       g.Status,
		StatusLabel:  guides.Label(lang, "status."+g.Status),
		StatusLong:   guides.Label(lang, "status."+g.Status+".long"),
		Steps:        guides.StepsLabel(lang, g.Steps()),
		InOS:         g.InOS(),
		Headings:     g.Headings(),
		GuideCSS:     h.assetURL("guide.css"),
		Lang:         g.Lang,
	}
	if g.Lang != lang {
		d.Fallback = guides.FallbackNote(lang, g.Lang)
	}
	d.Body = g.HTML(guides.RenderOptions{
		GuideURL: func(slug string) string { return "/help/" + slug },
		ShotURL:  h.shotURL(lang),
	})
	if g.Status == "ready" {
		d.StatusLong = ""
	}
	var section []*guides.Guide
	for _, o := range h.list(lang) {
		if o.Section == g.Section {
			section = append(section, o)
		}
	}
	for i, o := range section {
		it := h.item(o, "")
		it.Current = o.Slug == g.Slug
		d.Siblings = append(d.Siblings, it)
		if it.Current {
			if i > 0 {
				p := h.item(section[i-1], "")
				d.Prev = &p
			}
			if i+1 < len(section) {
				n := h.item(section[i+1], "")
				d.Next = &n
			}
		}
	}
	rw.Header().Set("Vary", "Cookie, Accept-Language")
	w.render(rw, r, http.StatusOK, "help_guide", &Page{Lang: lang, Title: "help.title", Nav: "help", Data: d})
}

func (w *Web) helpJSON(rw http.ResponseWriter, r *http.Request, h *help) {
	lang := r.URL.Query().Get("lang")
	if !guides.Supported(lang) {
		lang = w.lang(r)
	}
	idx := guides.Index(h.list(lang), func(g *guides.Guide) string { return "/help/" + g.Slug })
	rw.Header().Set("Content-Type", "application/json")
	rw.Header().Set("Cache-Control", "public, max-age=300")
	_ = json.NewEncoder(rw).Encode(idx)
}

// optionalUser adds the signed-in guardian to the request, if there is one,
// so the header keeps its tabs and sign-out button. Help never needs it.
func (w *Web) optionalUser(r *http.Request) *http.Request {
	se, u, th, ok := w.loadSession(r)
	if !ok {
		return r
	}
	return r.WithContext(withState(r.Context(), &reqState{user: &u, session: se, tokenHash: th, lang: w.lang(r)}))
}
