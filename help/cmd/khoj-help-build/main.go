// Command khoj-help-build renders the OS Help app: static pages, in every guide language, made from the guides in
// docs/guides that are marked for the OS (the student guides and the offline troubleshooting guides). khoj-web
// serves the result from /usr/share/khoj-os/www/help/, so Help works with no network.
//
//	khoj-help-build -out dist/www/help [-shots dir]
//
// -shots is a folder of <id>.<lang>.png screenshots (docs/guides/ci/pull-shots.sh); a step whose picture is not
// there is shown without it.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/roshanasingh4/khoj-os/docs/guides"
)

//go:embed templates/*.html
var templates embed.FS

// The app's own stylesheet and script.
//
//go:embed assets
var ownAssets embed.FS

// The OS shows the students' guides first, then the fixes.
var sections = []string{"students", "troubleshooting", "parents", "teachers", "admins", guides.Later}

var strs = map[string]map[string]string{
	"en": {
		"title":       "Help",
		"intro":       "Short guides for using this computer, and fixes for common problems. They work without internet.",
		"search":      "Search help",
		"placeholder": "Search, for example books or Wi-Fi",
		"none":        "No guides match \u201c{q}\u201d.",
		"hint":        "Try one word, like books, sound or PIN.",
		"count":       "{n} guides found",
		"count1":      "1 guide found",
		"results":     "Search results",
		"all":         "All help",
		"onpage":      "On this page",
		"more":        "More guides",
		"online":      "Parents and teachers can find more guides on their dashboard, under Help.",
	},
	"hi": {
		"title":       "मदद",
		"intro":       "इस कंप्यूटर को चलाने की छोटी गाइड, और आम दिक्कतों के हल। ये बिना इंटरनेट के चलती हैं।",
		"search":      "मदद में खोजें",
		"placeholder": "खोजें, जैसे किताबें या वाई-फ़ाई",
		"none":        "\u201c{q}\u201d से कोई गाइड नहीं मिली।",
		"hint":        "एक शब्द लिखकर देखें, जैसे किताबें, आवाज़ या पिन।",
		"count":       "{n} गाइड मिलीं",
		"count1":      "1 गाइड मिली",
		"results":     "खोज के नतीजे",
		"all":         "सारी मदद",
		"onpage":      "इस पेज पर",
		"more":        "और गाइड",
		"online":      "माता-पिता और टीचर अपने डैशबोर्ड पर \"मदद\" में और गाइड देख सकते हैं।",
	},
}

type item struct {
	URL         string
	Title       string
	Summary     string
	Status      string
	StatusLabel string
	Meta        string
	Lang        string
	Current     bool
}

type section struct {
	ID    string
	Title string
	Intro string
	Items []item
}

type page struct {
	Lang          string
	Page          string // this page's file name in every language folder ("" for the index)
	Langs         string // the language folders, for help.js
	Title         string
	S             map[string]string
	Sections      []section
	IndexURL      string
	StatusEarly   string
	StatusPlanned string

	// A guide page.
	Guide        *guides.Guide
	Body         template.HTML
	SectionTitle string
	StatusLabel  string
	StatusLong   string
	Steps        string
	Headings     []guides.Heading
	Siblings     []item
	GuideLang    string // the guide text's language: Lang, or its fallback (Fallback says so)
	Fallback     string
}

func main() {
	out := flag.String("out", "dist/www/help", "output folder, served at /help/")
	shots := flag.String("shots", "", "folder of <id>.<lang>.png screenshots (optional)")
	flag.Parse()
	if err := build(*out, *shots); err != nil {
		log.Fatal(err)
	}
}

func url(lang, slug string) string { return "/help/" + lang + "/" + slug + ".html" }

// chrome returns the app's own strings in lang: the locale's own "os." labels (docs/guides/<lang>/labels.tsv),
// else the first language in its fallback chain that has them here.
func chrome(lang string) map[string]string {
	base := strs["en"]
	for _, l := range guides.Chain(lang) {
		if m, ok := strs[l]; ok {
			base = m
			break
		}
	}
	out := map[string]string{}
	for k, v := range base {
		if own, ok := guides.OwnLabel(lang, "os."+k); ok {
			v = own
		}
		out[k] = v
	}
	return out
}

func build(out, shotsDir string) error {
	lib, err := guides.Default()
	if err != nil {
		return err
	}
	t, err := template.ParseFS(templates, "templates/*.html")
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for _, d := range append([]string{"assets", "shots"}, guides.All()...) {
		if err := os.MkdirAll(filepath.Join(out, d), 0o755); err != nil {
			return err
		}
	}
	// Shared assets from docs/guides, and this app's own.
	assets, _ := fs.Sub(guides.Files, "assets")
	for _, name := range []string{"guide.css", "search.js"} {
		if err := copyFS(assets, name, filepath.Join(out, "assets", name)); err != nil {
			return err
		}
	}
	own, _ := fs.Sub(ownAssets, "assets")
	for _, name := range []string{"help.css", "help.js", "lang.js"} {
		if err := copyFS(own, name, filepath.Join(out, "assets", name)); err != nil {
			return err
		}
	}
	usedShots := map[string]bool{}
	langs := strings.Join(guides.All(), " ")
	for _, lang := range guides.All() {
		list := lib.List(lang, (*guides.Guide).InOS)
		if len(list) == 0 {
			return errors.New("no guides are marked for the OS")
		}
		shotURL := func(id string) string {
			if shotsDir == "" {
				return ""
			}
			for _, l := range guides.Chain(lang) {
				name := id + "." + l + ".png"
				if _, err := os.Stat(filepath.Join(shotsDir, name)); err == nil {
					usedShots[name] = true
					return "/help/shots/" + name
				}
			}
			return ""
		}
		base := page{
			Lang:          lang,
			Langs:         langs,
			S:             chrome(lang),
			IndexURL:      "/help/assets/index-" + lang + ".json",
			StatusEarly:   guides.Label(lang, "status.early"),
			StatusPlanned: guides.Label(lang, "status.planned"),
		}
		var secs []section
		for _, id := range sections {
			s := section{ID: id, Title: guides.SectionTitle(lang, id)}
			if id == "students" || id == "troubleshooting" || id == guides.Later {
				s.Intro = guides.SectionIntro(lang, id)
			}
			for _, g := range list {
				if guides.IndexGroup(g) == id {
					s.Items = append(s.Items, item{
						URL:         url(lang, g.Slug),
						Title:       g.Title,
						Summary:     g.Summary,
						Status:      g.Status,
						StatusLabel: guides.Label(lang, "status."+g.Status),
						Meta:        guides.StepsLabel(lang, g.Steps()),
						Lang:        g.Lang,
					})
				}
			}
			if len(s.Items) > 0 {
				secs = append(secs, s)
			}
		}
		// The index page.
		p := base
		p.Title, p.Sections = base.S["title"], secs
		if err := write(t, "index.html", p, filepath.Join(out, lang, "index.html")); err != nil {
			return err
		}
		if lang == "en" {
			// /help/ itself: the English index; help.js moves to Hindi when that is the chosen language.
			if err := write(t, "index.html", p, filepath.Join(out, "index.html")); err != nil {
				return err
			}
		}
		// Each guide.
		for _, g := range list {
			p := base
			p.Title, p.Guide, p.Page, p.GuideLang = g.Title, g, g.Slug+".html", g.Lang
			if g.Lang != lang {
				p.Fallback = guides.FallbackNote(lang, g.Lang)
			}
			p.SectionTitle = guides.SectionTitle(lang, g.Section)
			p.StatusLabel = guides.Label(lang, "status."+g.Status)
			if g.Status != "ready" {
				p.StatusLong = guides.Label(lang, "status."+g.Status+".long")
			}
			p.Steps = guides.StepsLabel(lang, g.Steps())
			p.Headings = g.Headings()
			p.Body = g.HTML(guides.RenderOptions{
				// A guide that is only on the dashboard is not here: link to it there instead of to a missing page.
				GuideURL: func(slug string) string {
					if o := lib.Resolve(lang, slug); o != nil && o.InOS() {
						return url(lang, slug)
					}
					return "/help/" + lang + "/dashboard.html#" + slug
				},
				ShotURL: shotURL,
			})
			for _, o := range list {
				if o.Section == g.Section {
					p.Siblings = append(p.Siblings, item{URL: url(lang, o.Slug), Title: o.Title, Lang: o.Lang, Current: o.Slug == g.Slug})
				}
			}
			if err := write(t, "guide.html", p, filepath.Join(out, lang, g.Slug+".html")); err != nil {
				return err
			}
		}
		// Guides that are only on the dashboard, listed by name, for links from the offline guides.
		var online []item
		for _, g := range lib.List(lang, func(g *guides.Guide) bool { return !g.InOS() }) {
			online = append(online, item{URL: g.Slug, Title: g.Title, Summary: g.Summary, Lang: g.Lang})
		}
		p = base
		p.Title, p.Page = base.S["more"], "dashboard.html"
		p.Siblings = online
		if err := write(t, "dashboard.html", p, filepath.Join(out, lang, "dashboard.html")); err != nil {
			return err
		}
		idx := guides.Index(list, func(g *guides.Guide) string { return url(lang, g.Slug) })
		b, err := json.Marshal(idx)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "assets", "index-"+lang+".json"), b, 0o644); err != nil {
			return err
		}
	}
	names := make([]string, 0, len(usedShots))
	for n := range usedShots {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if err := copyFS(os.DirFS(shotsDir), n, filepath.Join(out, "shots", n)); err != nil {
			return err
		}
	}
	for _, lang := range guides.All() {
		log.Printf("help: %s: %d guides, %d translated", lang, len(lib.List(lang, (*guides.Guide).InOS)), lib.Translated(lang))
	}
	log.Printf("help: %d screenshots", len(names))
	return nil
}

func write(t *template.Template, name string, p page, dst string) error {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, p); err != nil {
		return fmt.Errorf("%s: %w", dst, err)
	}
	return os.WriteFile(dst, buf.Bytes(), 0o644)
}

func copyFS(fsys fs.FS, name, dst string) error {
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}
