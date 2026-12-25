package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/docs/guides"
)

// The built site is complete: every page in both languages, and every link, script, stylesheet and picture in it
// points at a file that exists in the site or in khoj-web's /shared/ design system. No inline scripts (khoj-web's
// CSP refuses them).
func TestBuild(t *testing.T) {
	out := t.TempDir()
	if err := build(out, ""); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join("..", "..", "..", "web", "www")
	ref := regexp.MustCompile(`(?:href|src)="(/[^"#?]*)`)
	pages := 0
	err := filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		pages++
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		if regexp.MustCompile(`<script(?:\s[^>]*)?>[^<]`).MatchString(s) {
			t.Errorf("%s: inline script", p)
		}
		for _, m := range ref.FindAllStringSubmatch(s, -1) {
			u := m[1]
			var file string
			switch {
			case strings.HasPrefix(u, "/help/"):
				file = filepath.Join(out, strings.TrimPrefix(u, "/help/"))
				if strings.HasSuffix(u, "/") {
					file = filepath.Join(file, "index.html")
				}
			case strings.HasPrefix(u, "/shared/"):
				file = filepath.Join(shared, u)
			default:
				t.Errorf("%s: link outside Help: %s", p, u)
				continue
			}
			if _, err := os.Stat(file); err != nil {
				t.Errorf("%s: %s does not exist", p, u)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if pages < 30 {
		t.Fatalf("only %d pages", pages)
	}
	for _, f := range []string{"index.html", "en/index.html", "hi/index.html", "en/helplines.html", "hi/no-wifi.html", "assets/index-hi.json", "ta/no-wifi.html", "mr/index.html", "kn/dashboard.html", "assets/index-bn.json"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	// A guide not translated yet is there in every language, from its fallback, with a note.
	lib, err := guides.Default()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range guides.Locales {
		for _, g := range lib.List(lang, (*guides.Guide).InOS) {
			if g.Lang == lang {
				continue
			}
			b, err := os.ReadFile(filepath.Join(out, lang, g.Slug+".html"))
			if err != nil || !strings.Contains(string(b), "hp-fallback") || !strings.Contains(string(b), `data-page="`+g.Slug+`.html"`) {
				t.Errorf("%s/%s.html: no fallback note (%v)", lang, g.Slug, err)
			}
			break
		}
	}
}
