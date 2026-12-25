// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package guides

import (
	"bufio"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Locales are the guide languages that may be partial: translators add guides one at a time, in <locale>/<slug>.md,
// next to <locale>/labels.tsv for the labels. A guide that is not in a locale yet is shown from its fallback
// language (see Chain), with a note that says so.
var Locales = []string{"mr", "gu", "bn", "ta", "te", "kn"}

// fallbacks are the languages to show when a guide is not in a locale, best first. Marathi and Gujarati readers get
// Hindi first (as on the dashboard, i18n.go), the others English.
var fallbacks = map[string][]string{
	"mr": {"hi", "en"},
	"gu": {"hi", "en"},
	"bn": {"en", "hi"},
	"ta": {"en", "hi"},
	"te": {"en", "hi"},
	"kn": {"en", "hi"},
	"hi": {"en"},
}

// names are each language's name, in English and in Hindi, for the fallback note.
var names = map[string]map[string]string{
	"en": {"en": "English", "hi": "Hindi", "mr": "Marathi", "gu": "Gujarati", "bn": "Bengali", "ta": "Tamil",
		"te": "Telugu", "kn": "Kannada"},
	"hi": {"en": "अंग्रेज़ी", "hi": "हिंदी", "mr": "मराठी", "gu": "गुजराती", "bn": "बांग्ला", "ta": "तमिल",
		"te": "तेलुगु", "kn": "कन्नड़"},
}

// All returns every guide language: the complete ones (Languages), then the locales.
func All() []string { return append(slices.Clone(Languages), Locales...) }

// Supported says whether lang is a guide language.
func Supported(lang string) bool { return slices.Contains(All(), lang) }

// Chain returns lang and then its fallbacks, best first. It always ends in English; an unknown lang is English.
func Chain(lang string) []string {
	if !Supported(lang) {
		return []string{"en"}
	}
	out := append([]string{lang}, fallbacks[lang]...)
	if !slices.Contains(out, "en") {
		out = append(out, "en")
	}
	return out
}

// Resolve returns the guide in lang, or else in the first fallback language that has it (g.Lang says which), or nil.
func (l *Library) Resolve(lang, slug string) *Guide {
	for _, c := range Chain(lang) {
		if g := l.guides[c][slug]; g != nil {
			return g
		}
	}
	return nil
}

// Translated says how many guides lang has of its own.
func (l *Library) Translated(lang string) int { return len(l.guides[lang]) }

// FallbackNote is the note above a guide shown in got because it is not in want yet. A locale's own note
// (key "fallback" in its labels.tsv) wins; otherwise it is written in got, the language of the text below it.
func FallbackNote(want, got string) string {
	if v, ok := ownLabel(want, "fallback"); ok {
		return strings.NewReplacer("{lang}", langName(want, want), "{shown}", langName(want, got)).Replace(v)
	}
	in := got
	if in != "hi" {
		in = "en"
	}
	return strings.NewReplacer("{lang}", langName(in, want), "{shown}", langName(in, got)).Replace(labels[in]["fallback"])
}

// langName is lang's name, in the language in (its own labels.tsv may name it with "lang.<code>").
func langName(in, lang string) string {
	if v, ok := ownLabel(in, "lang."+lang); ok {
		return v
	}
	if n, ok := names[in][lang]; ok {
		return n
	}
	if in == lang {
		return native[lang] // a locale names itself in its own script
	}
	return names["en"][lang]
}

// native is each language's name in its own script.
var native = map[string]string{"en": "English", "hi": "हिंदी", "mr": "मराठी", "gu": "ગુજરાતી", "bn": "বাংলা", "ta": "தமிழ்",
	"te": "తెలుగు", "kn": "ಕನ್ನಡ"}

func ownLabel(lang, key string) (string, bool) {
	v, ok := labels[lang][key]
	return v, ok && v != ""
}

// OwnLabel returns lang's own label for key, without falling back (for apps with labels of their own, such as the
// OS Help app's "os." keys).
func OwnLabel(lang, key string) (string, bool) { return ownLabel(lang, key) }

// The locales' labels.tsv files: key, a tab, the label. Lines starting with # are comments.
func init() {
	for _, lang := range Locales {
		if err := loadLabels(Files, lang); err != nil {
			panic(err)
		}
	}
}

func loadLabels(fsys fs.FS, lang string) error {
	f, err := fsys.Open(lang + "/labels.tsv")
	if err != nil {
		return nil // no labels yet
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "\t")
		if !ok || k == "" || strings.ContainsAny(v, "<>") {
			return fmt.Errorf("%s/labels.tsv:%d: want a key, a tab and the label (no < or >)", lang, n)
		}
		if labels[lang] == nil {
			labels[lang] = map[string]string{}
		}
		labels[lang][k] = strings.TrimSpace(v)
	}
	return sc.Err()
}

// checkLocales: a locale's guide must have an English one, with the same section, status, place, order,
// screenshots and steps, and links to guides that exist in English.
func (l *Library) checkLocales() []error {
	var errs []error
	for _, lang := range Locales {
		for slug, g := range l.guides[lang] {
			en := l.guides["en"][slug]
			if en == nil {
				errs = append(errs, fmt.Errorf("%s/%s.md has no English version (en/%s.md)", lang, slug, slug))
				continue
			}
			if g.Section != en.Section || g.Status != en.Status || g.Where != en.Where || g.Order != en.Order {
				errs = append(errs, fmt.Errorf("%s/%s.md: section, status, where and order must be as in en/%s.md", lang, slug, slug))
			}
			if !slices.Equal(g.shots, en.shots) {
				errs = append(errs, fmt.Errorf("%s/%s.md: must show the same screenshots as en/%s.md, in the same order", lang, slug, slug))
			}
			if g.Steps() != en.Steps() {
				errs = append(errs, fmt.Errorf("%s/%s.md has %d steps, en/%s.md has %d", lang, slug, g.Steps(), slug, en.Steps()))
			}
			for _, link := range g.links {
				if l.guides["en"][link] == nil {
					errs = append(errs, fmt.Errorf("%s/%s.md links to %q, which is not a guide", lang, slug, link))
				}
			}
		}
	}
	return errs
}
