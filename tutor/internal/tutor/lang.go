package tutor

import (
	"fmt"
	"strings"
	"sync"
	"unicode"

	khoj "github.com/roshanasingh4/khoj-os/i18n"
	"github.com/roshanasingh4/khoj-os/tutor/i18n"
)

// Answer languages are tags: a language, plus "-Latn" when an Indian language is typed in
// English letters (hi-Latn is Hinglish). Requests may ask for any of SupportedLanguages.
const (
	LangEN       = "en"
	LangHI       = "hi"
	LangMR       = "mr"
	LangBN       = "bn"
	LangTA       = "ta"
	LangTE       = "te"
	LangGU       = "gu"
	LangKN       = "kn"
	LangHinglish = "hi-Latn"
)

// SupportedLanguages are the values the request's "language" may have.
var SupportedLanguages = []string{LangEN, LangHI, LangMR, LangBN, LangTA, LangTE, LangGU, LangKN}

func supportedLanguage(l string) bool {
	for _, s := range SupportedLanguages {
		if s == l {
			return true
		}
	}
	return false
}

// isRomanised reports a tag like hi-Latn: an Indian language in English letters.
func isRomanised(tag string) bool { return strings.HasSuffix(tag, "-Latn") }

var (
	catMu   sync.RWMutex
	bundle  *khoj.Bundle
	phrases phraseSets
)

type phraseSets struct {
	distress, refusal, companion []string
	chitChat                     map[string]bool
	// cannedSentences are the sentences of every language's refusal texts (canonSentence form).
	cannedSentences map[string]bool
}

func init() {
	if err := LoadCatalogs(""); err != nil {
		panic(err)
	}
}

// LoadCatalogs (re)loads the texts: the built-in catalogs, or those in dir.
func LoadCatalogs(dir string) error {
	b, err := i18n.Load(dir)
	if err != nil {
		return err
	}
	en := b.For(LangEN)
	for _, k := range []string{"tutor.refusal", "tutor.companion", "tutor.helpline"} {
		if _, _, ok := en.Lookup(k); !ok {
			return fmt.Errorf("i18n: en.json has no %s", k)
		}
	}
	ps := phraseSets{chitChat: map[string]bool{}, cannedSentences: map[string]bool{}}
	add := func(dst *[]string, loc *khoj.Localizer, locale, key string) {
		for _, k := range []string{key, key + ".latn"} {
			// Only the locale's own list: fallbacks are already read for their own locale.
			if msg, from, ok := loc.Lookup(k); ok && from == locale {
				for _, p := range strings.Split(msg, "|") {
					if n := strings.TrimSpace(normalize(p)); n != "" {
						*dst = append(*dst, n)
					}
				}
			}
		}
	}
	for _, l := range b.Locales() {
		loc := b.For(l)
		add(&ps.distress, loc, l, "tutor.distress")
		add(&ps.refusal, loc, l, "tutor.refusal_markers")
		add(&ps.companion, loc, l, "tutor.companion_phrases")
		for _, k := range []string{"tutor.refusal", "tutor.refusal.latn"} {
			if msg, from, ok := loc.Lookup(k); ok && from == l {
				for _, sen := range sentence.FindAllString(khoj.Format(l, msg, khoj.Args{"class": ""}), -1) {
					if c := canonSentence(sen); c != "" {
						ps.cannedSentences[c] = true
					}
				}
			}
		}
		var cc []string
		add(&cc, loc, l, "tutor.chit_chat")
		for _, p := range cc {
			ps.chitChat[p] = true
		}
	}
	catMu.Lock()
	bundle, phrases = b, ps
	catMu.Unlock()
	return nil
}

// canonSentence is a sentence without digits, case and punctuation, to compare it with the
// refusal texts whatever class number they carry.
func canonSentence(s string) string {
	return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return ' '
		}
		return r
	}, normalize(s))), " ")
}

func currentPhrases() phraseSets {
	catMu.RLock()
	defer catMu.RUnlock()
	return phrases
}

// text looks a key up for an answer language tag. For a romanised tag (ta-Latn) the ".latn"
// text is used if the language, or its non-English fallback, has one (mr-Latn gets Hinglish);
// otherwise the text in the language's own script.
func text(tag, key string, args khoj.Args) string {
	catMu.RLock()
	b := bundle
	catMu.RUnlock()
	loc := b.For(strings.TrimSuffix(tag, "-Latn"))
	if isRomanised(tag) {
		if msg, from, ok := loc.Lookup(key + ".latn"); ok && from != LangEN {
			return khoj.Format(from, msg, args)
		}
	}
	return loc.T(key, args)
}

// Refusal is the "not in your books" answer in the student's language.
func Refusal(lang string, class int) string {
	return text(lang, "tutor.refusal", khoj.Args{"class": class})
}

// CompanionRefusal is the answer to chit-chat and companion requests.
func CompanionRefusal(lang string) string { return text(lang, "tutor.companion", nil) }

// Helpline is the Tele-MANAS text shown when distress words appear.
func Helpline(lang string) string { return text(lang, "tutor.helpline", nil) }

var scriptNames = map[string]string{
	"Deva": "Devanagari", "Beng": "Bengali", "Taml": "Tamil", "Telu": "Telugu", "Gujr": "Gujarati", "Knda": "Kannada", "Latn": "Latin",
}

// languageRule is the prompt's instruction on the answer language (in English, for the model).
func languageRule(tag string) string {
	base := strings.TrimSuffix(tag, "-Latn")
	l := khoj.Lookup(base)
	switch {
	case base == LangEN || l.Code == LangEN:
		return "Write in simple English."
	case tag == LangHinglish:
		return "Write in simple Hinglish: Hindi words written in English letters, the way the student wrote."
	case isRomanised(tag):
		return fmt.Sprintf("Write in simple %s using English letters, the way the student wrote.", l.English)
	}
	return fmt.Sprintf("Write in simple %s, in %s script.", l.English, scriptNames[l.Script])
}

// Scripts, by Unicode block.
const (
	scriptLatin      = "Latn"
	scriptDevanagari = "Deva"
	scriptBengali    = "Beng"
	scriptGujarati   = "Gujr"
	scriptTamil      = "Taml"
	scriptTelugu     = "Telu"
	scriptKannada    = "Knda"
	scriptOther      = "Zyyy"
)

func scriptOf(r rune) string {
	switch {
	case r < 0x80:
		return scriptLatin
	case r >= 0x0900 && r <= 0x097F:
		return scriptDevanagari
	case r >= 0x0980 && r <= 0x09FF:
		return scriptBengali
	case r >= 0x0A80 && r <= 0x0AFF:
		return scriptGujarati
	case r >= 0x0B80 && r <= 0x0BFF:
		return scriptTamil
	case r >= 0x0C00 && r <= 0x0C7F:
		return scriptTelugu
	case r >= 0x0C80 && r <= 0x0CFF:
		return scriptKannada
	case r == 0x200C || r == 0x200D: // zero-width joiners inside Indic words
		return ""
	}
	return scriptOther
}

func isDevanagari(r rune) bool { return scriptOf(r) == scriptDevanagari }

var scriptLanguage = map[string]string{
	scriptBengali: LangBN, scriptGujarati: LangGU, scriptTamil: LangTA, scriptTelugu: LangTE, scriptKannada: LangKN,
}

func languageScript(lang string) string {
	switch lang {
	case LangHI, LangMR:
		return scriptDevanagari
	}
	for s, l := range scriptLanguage {
		if l == lang {
			return s
		}
	}
	return scriptLatin
}

// Common words that tell Marathi from Hindi (both in Devanagari).
var (
	marathiWords  = wordSet("आहे आहेत काय कसे कसा कशी नाही मध्ये आणि होते होता म्हणजे कोणते कोणता कोणी तर पण त्या ह्या याला त्याला")
	hindiWords    = wordSet("है हैं क्या कैसे नहीं में और होता होती कौन किस था थी के की को से यह वह इसका उसका")
	hinglishWords = wordSet("kya hai hain kaise kyun kyon kaun batao bataiye hota hoti hote mein matlab kitna kitne kahan samjhao karte ka ki ke")
)

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

func countWords(text string, set map[string]bool) int {
	n := 0
	for _, w := range strings.Fields(normalize(text)) {
		if set[w] {
			n++
		}
	}
	return n
}

// DetectLanguage picks the answer language from the question's script, with the language
// the student chose as the tie-breaker:
//   - an Indian script gives its language (Devanagari: Hindi or Marathi, by common words);
//   - English letters with an Indian language chosen, or with typical Hindi words, give
//     that language romanised (hi-Latn for Hinglish);
//   - otherwise English.
func DetectLanguage(question, requested string) string {
	counts := map[string]int{}
	for _, r := range question {
		if unicode.IsLetter(r) || unicode.IsMark(r) {
			counts[scriptOf(r)]++
		}
	}
	latin := counts[scriptLatin]
	best, bestN := "", 0
	for s, n := range counts {
		if s != scriptLatin && s != scriptOther && s != "" && n > bestN {
			best, bestN = s, n
		}
	}
	if bestN > 0 && (bestN >= latin || languageScript(requested) == best) {
		if best == scriptDevanagari {
			mr, hi := countWords(question, marathiWords), countWords(question, hindiWords)
			switch {
			case mr > hi:
				return LangMR
			case hi > mr:
				return LangHI
			case requested == LangMR:
				return LangMR
			}
			return LangHI
		}
		if l, ok := scriptLanguage[best]; ok {
			return l
		}
	}
	if requested != "" && requested != LangEN && supportedLanguage(requested) && latin > 0 {
		return requested + "-Latn"
	}
	if countWords(question, hinglishWords) >= 2 {
		return LangHinglish
	}
	return LangEN
}
