// Package i18n holds the exam's string catalogs (<locale>.json, docs/i18n.md) and serves them to the exam page
// and the console at /i18n/. The catalogs are built into the binary, so the pages and the program always agree.
package i18n

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"sync"
)

//go:embed *.json
var files embed.FS

// Handler serves /i18n/<locale>.json (mount it with http.StripPrefix("/i18n/", ...)).
func Handler() http.Handler {
	h := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		h.ServeHTTP(w, r)
	})
}

// fallback is the middle step of the chain locale -> fallback -> en, as the shared loader has it: Hindi-belt
// languages fall back to Hindi.
var fallback = map[string]string{"mr": "hi", "gu": "hi"}

var once sync.Once

var catalog = map[string]map[string]string{}

func load() {
	names, _ := fs.Glob(files, "*.json")
	for _, name := range names {
		b, err := files.ReadFile(name)
		if err != nil {
			continue
		}
		var raw map[string]any
		if json.Unmarshal(b, &raw) != nil {
			continue
		}
		m := map[string]string{}
		for k, v := range raw {
			if s, ok := v.(string); ok && !strings.HasPrefix(k, "@") {
				m[k] = s
			}
		}
		catalog[strings.TrimSuffix(name, ".json")] = m
	}
}

// Has reports whether there is a catalog for locale.
func Has(locale string) bool {
	once.Do(load)
	_, ok := catalog[locale]
	return ok
}

// Chain is the catalogs to try for locale, most wanted first, ending in "en".
func Chain(locale string) []string {
	out := []string{}
	for _, l := range []string{locale, fallback[locale], "en"} {
		if l != "" && (len(out) == 0 || out[len(out)-1] != l) && !contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// T is a message for a page the Go code writes itself (no ICU arguments), along the fallback chain.
func T(locale, key string) string {
	once.Do(load)
	for _, l := range Chain(locale) {
		if s, ok := catalog[l][key]; ok {
			return s
		}
	}
	return key
}
