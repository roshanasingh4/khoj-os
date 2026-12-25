// Package i18n is the Khoj OS message catalog helper for Go servers (dashboard, school, policyd messages).
//
// Catalogs are flat JSON files, one per locale: <component>/i18n/<locale>.json. Values are ICU MessageFormat
// (a subset: arguments, number, plural, selectordinal, select). See docs/i18n.md.
//
//	//go:embed i18n/*.json
//	var catalogs embed.FS
//	b, err := i18n.Load(catalogs, "i18n", i18n.Options{})
//	l := b.For(i18n.Negotiate(r.Header.Get("Accept-Language"), cookieValue))
//	l.T("items.count", i18n.Args{"count": 3})
package i18n

import "strings"

// Language is one of the eight languages Khoj OS ships.
type Language struct {
	Code    string // catalog file name: "mr"
	Name    string // in its own script: "मराठी"
	English string // "Marathi"
	Script  string // ISO 15924: "Deva"
	BCP47   string // "mr-IN"
	POSIX   string // "mr_IN.UTF-8"
	Font    string // Noto family that covers the script
}

// Languages lists every language in picker order. Keep in step with web/www/shared/i18n/i18n.js.
var Languages = []Language{
	{"en", "English", "English", "Latn", "en-IN", "en_IN.UTF-8", "Noto Sans"},
	{"hi", "हिन्दी", "Hindi", "Deva", "hi-IN", "hi_IN.UTF-8", "Noto Sans Devanagari"},
	{"mr", "मराठी", "Marathi", "Deva", "mr-IN", "mr_IN.UTF-8", "Noto Sans Devanagari"},
	{"bn", "বাংলা", "Bengali", "Beng", "bn-IN", "bn_IN.UTF-8", "Noto Sans Bengali"},
	{"ta", "தமிழ்", "Tamil", "Taml", "ta-IN", "ta_IN.UTF-8", "Noto Sans Tamil"},
	{"te", "తెలుగు", "Telugu", "Telu", "te-IN", "te_IN.UTF-8", "Noto Sans Telugu"},
	{"gu", "ગુજરાતી", "Gujarati", "Gujr", "gu-IN", "gu_IN.UTF-8", "Noto Sans Gujarati"},
	{"kn", "ಕನ್ನಡ", "Kannada", "Knda", "kn-IN", "kn_IN.UTF-8", "Noto Sans Kannada"},
}

// Required locales must be complete in every component; CI fails otherwise.
var Required = []string{"en", "hi"}

// DefaultFallback is the middle step of the chain locale -> fallback -> en.
var DefaultFallback = map[string]string{"mr": "hi", "gu": "hi", "bn": "en", "ta": "en", "te": "en", "kn": "en", "hi": "en", "en": "en"}

// Normalize turns "mr_IN.UTF-8", "mr-IN" or "MR" into "mr". Unknown tags give "".
func Normalize(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexAny(t, "-_.@"); i >= 0 {
		t = t[:i]
	}
	for _, l := range Languages {
		if l.Code == t {
			return t
		}
	}
	return ""
}

// Lookup returns the language for a tag, or English.
func Lookup(tag string) Language {
	c := Normalize(tag)
	for _, l := range Languages {
		if l.Code == c {
			return l
		}
	}
	return Languages[0]
}

// Chain returns the catalogs to try, most wanted first, always ending in "en". fallback overrides DefaultFallback
// per locale; the key "*" sets the middle step for every locale (e.g. {"*": "hi"} for a Hindi-belt school).
func Chain(locale string, fallback map[string]string) []string {
	l := Normalize(locale)
	if l == "" {
		l = "en"
	}
	mid := DefaultFallback[l]
	if f := Normalize(fallback["*"]); f != "" {
		mid = f
	}
	if f := Normalize(fallback[l]); f != "" {
		mid = f
	}
	out := []string{l}
	for _, c := range []string{mid, "en"} {
		if c != "" && c != out[len(out)-1] && !(len(out) > 1 && c == out[0]) {
			out = append(out, c)
		}
	}
	return out
}

// Negotiate picks a locale from a saved choice (cookie or setting) first, then an Accept-Language header. Default "en".
func Negotiate(acceptLanguage, saved string) string {
	if c := Normalize(saved); c != "" {
		return c
	}
	best, bestQ := "", -1.0
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag, q := strings.TrimSpace(part), 1.0
		if i := strings.Index(tag, ";"); i >= 0 {
			if v, ok := strings.CutPrefix(strings.TrimSpace(tag[i+1:]), "q="); ok {
				q = parseQ(v)
			}
			tag = tag[:i]
		}
		if c := Normalize(tag); c != "" && q > bestQ {
			best, bestQ = c, q
		}
	}
	if best == "" {
		return "en"
	}
	return best
}

func parseQ(s string) float64 {
	q, scale, frac := 0.0, 1.0, false
	for _, r := range s {
		switch {
		case r == '.':
			frac = true
		case r >= '0' && r <= '9':
			if frac {
				scale /= 10
				q += float64(r-'0') * scale
			} else {
				q = q*10 + float64(r-'0')
			}
		default:
			return 0
		}
	}
	return q
}
