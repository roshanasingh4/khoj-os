// Package i18n holds the exam's string catalogs (<locale>.json, docs/i18n.md) and serves them to the exam page
// and the console at /i18n/. The catalogs are built into the binary, so the pages and the program always agree.
package i18n

import (
	"embed"
	"encoding/json"
	"net/http"
	"sync"
)

//go:embed *.json
var files embed.FS

// Handler serves /i18n/<locale>.json (mount it with http.StripPrefix("/i18n/", ...)).
func Handler() http.Handler {
	fs := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
}

var once sync.Once

var catalog = map[string]map[string]string{}

// T is a message for a page the Go code writes itself (no ICU arguments), falling back to English.
func T(locale, key string) string {
	once.Do(func() {
		for _, l := range []string{"en", "hi"} {
			m := map[string]string{}
			if b, err := files.ReadFile(l + ".json"); err == nil {
				var raw map[string]any
				if json.Unmarshal(b, &raw) == nil {
					for k, v := range raw {
						if s, ok := v.(string); ok {
							m[k] = s
						}
					}
				}
			}
			catalog[l] = m
		}
	})
	if s, ok := catalog[locale][key]; ok {
		return s
	}
	if s, ok := catalog["en"][key]; ok {
		return s
	}
	return key
}
