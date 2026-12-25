package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
)

// Options configure a Bundle.
type Options struct {
	// Fallback overrides DefaultFallback per locale; "*" sets it for all. Nil reads KHOJ_I18N_FALLBACK
	// ("hi", "en", or "mr=hi,bn=en"), then DefaultFallback.
	Fallback map[string]string
}

// Bundle holds one component's catalogs, keyed by locale code.
type Bundle struct {
	msgs     map[string]map[string]string
	fallback map[string]string
}

// Load reads <dir>/<locale>.json for every Khoj language found in fsys. en.json is required. Messages with bad
// ICU syntax are an error, so a broken catalog fails at start-up and in tests, not in front of a student.
func Load(fsys fs.FS, dir string, opts Options) (*Bundle, error) {
	b := &Bundle{msgs: map[string]map[string]string{}, fallback: opts.Fallback}
	if b.fallback == nil {
		b.fallback = ParseFallback(os.Getenv("KHOJ_I18N_FALLBACK"))
	}
	for _, l := range Languages {
		data, err := fs.ReadFile(fsys, path.Join(dir, l.Code+".json"))
		if err != nil {
			if l.Code == "en" {
				return nil, fmt.Errorf("i18n: %s/en.json: %w", dir, err)
			}
			continue
		}
		m, err := Decode(data)
		if err != nil {
			return nil, fmt.Errorf("i18n: %s/%s.json: %w", dir, l.Code, err)
		}
		b.msgs[l.Code] = m
	}
	return b, nil
}

// Decode reads one catalog file: a flat JSON object of key -> ICU message. Keys starting with "@" are metadata and
// are skipped. Every message must parse.
func Decode(data []byte) (map[string]string, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if strings.HasPrefix(k, "@") {
			continue
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil {
			return nil, fmt.Errorf("%s: value must be a string", k)
		}
		if _, err := Parse(s); err != nil {
			return nil, fmt.Errorf("%s: %w", k, err)
		}
		out[k] = s
	}
	return out, nil
}

// ParseFallback reads "hi" (every locale), "en", or "mr=hi,bn=en". Empty gives nil (the defaults).
func ParseFallback(s string) map[string]string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	out := map[string]string{}
	for _, item := range strings.Split(s, ",") {
		if k, v, ok := strings.Cut(item, "="); ok {
			out[Normalize(k)] = Normalize(v)
		} else {
			out["*"] = Normalize(item)
		}
	}
	return out
}

// Locales returns the locale codes this bundle has catalogs for, in picker order.
func (b *Bundle) Locales() []string {
	var out []string
	for _, l := range Languages {
		if _, ok := b.msgs[l.Code]; ok {
			out = append(out, l.Code)
		}
	}
	return out
}

// Localizer translates for one locale along its fallback chain.
type Localizer struct {
	b     *Bundle
	chain []string
}

// For returns a Localizer for a locale tag ("mr", "mr-IN", "mr_IN.UTF-8"); unknown tags get English.
func (b *Bundle) For(locale string) *Localizer {
	return &Localizer{b: b, chain: Chain(locale, b.fallback)}
}

// Locale is the locale asked for (the first link of the chain).
func (l *Localizer) Locale() string { return l.chain[0] }

// Chain is the full lookup order, ending in "en".
func (l *Localizer) Chain() []string { return append([]string(nil), l.chain...) }

// Lookup returns the raw message and the locale that had it.
func (l *Localizer) Lookup(key string) (msg, locale string, ok bool) {
	for _, c := range l.chain {
		if s, found := l.b.msgs[c][key]; found {
			return s, c, true
		}
	}
	return "", "", false
}

// T translates a key. A key no catalog has comes back as itself, so a gap is visible but never blank.
func (l *Localizer) T(key string, args ...Args) string {
	s, loc, ok := l.Lookup(key)
	if !ok {
		return key
	}
	var a Args
	if len(args) > 0 {
		a = args[0]
	}
	return Format(loc, s, a)
}
