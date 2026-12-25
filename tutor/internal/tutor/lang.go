package tutor

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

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
	catMu    sync.RWMutex
	catalogs map[string]*i18n.Catalog
	phrases  phraseSets
)

type phraseSets struct {
	distress, refusal, companion []string
	chitChat                     map[string]bool
}

func init() {
	if err := LoadCatalogs(""); err != nil {
		panic(err)
	}
}

// LoadCatalogs (re)loads the texts, with optional overrides from dir.
func LoadCatalogs(dir string) error {
	cs, err := i18n.Load(dir)
	if err != nil {
		return err
	}
	for tag, c := range cs {
		if c.Refusal == "" || c.Companion == "" || c.Helpline == "" {
			return fmt.Errorf("i18n %s: missing refusal, companion or helpline text", tag)
		}
	}
	ps := phraseSets{chitChat: map[string]bool{}}
	norm := func(list []string) []string {
		var out []string
		for _, p := range list {
			if n := strings.TrimSpace(normalize(p)); n != "" {
				out = append(out, n)
			}
		}
		return out
	}
	for _, c := range cs {
		ps.distress = append(ps.distress, norm(c.Distress)...)
		ps.refusal = append(ps.refusal, norm(c.RefusalMarkers)...)
		ps.companion = append(ps.companion, norm(c.CompanionPhrases)...)
		for _, p := range norm(c.ChitChat) {
			ps.chitChat[p] = true
		}
	}
	catMu.Lock()
	catalogs, phrases = cs, ps
	catMu.Unlock()
	return nil
}

// catalog returns the texts for a tag, falling back from mr-Latn to mr and then to English.
func catalog(tag string) *i18n.Catalog {
	catMu.RLock()
	defer catMu.RUnlock()
	if c, ok := catalogs[tag]; ok {
		return c
	}
	if c, ok := catalogs[strings.TrimSuffix(tag, "-Latn")]; ok {
		return c
	}
	return catalogs[LangEN]
}

func currentPhrases() phraseSets {
	catMu.RLock()
	defer catMu.RUnlock()
	return phrases
}

// Refusal is the "not in your books" answer in the student's language.
func Refusal(lang string, class int) string {
	return strings.ReplaceAll(catalog(lang).Refusal, "{class}", strconv.Itoa(class))
}

// CompanionRefusal is the answer to chit-chat and companion requests.
func CompanionRefusal(lang string) string { return catalog(lang).Companion }

// Helpline is the Tele-MANAS text shown when distress words appear.
func Helpline(lang string) string { return catalog(lang).Helpline }

func languageRule(tag string) string {
	catMu.RLock()
	exact := catalogs[tag]
	catMu.RUnlock()
	if exact != nil && exact.LanguageRule != "" {
		return exact.LanguageRule
	}
	c := catalog(tag)
	if isRomanised(tag) {
		return fmt.Sprintf("Write in simple %s using English letters, the way the student wrote.", c.Language)
	}
	if c.LanguageRule != "" {
		return c.LanguageRule
	}
	return fmt.Sprintf("Write in simple %s, in %s script.", c.Language, c.Script)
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
