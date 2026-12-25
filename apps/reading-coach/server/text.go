package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Token is one word of the page the child reads. Show is drawn on screen (with its punctuation); Key is what the
// recogniser must hear, in the form the model's vocabulary has it. Alts are other spoken forms that count as the same
// word (a letter's name, "क" said as "का"). OOV means the model cannot hear this word at all, so it is never marked
// wrong: it is taken as read when the child reads past it.
type Token struct {
	Show  string   `json:"t"`
	Break bool     `json:"br,omitempty"` // a line break follows
	Key   string   `json:"-"`
	Alts  []string `json:"-"`
	OOV   bool     `json:"oov,omitempty"`
}

// Indic script blocks: each has the same layout (ISCII order), so vowels and consonants sit at the same offsets.
var indicBlocks = map[string]rune{"hi": 0x0900, "mr": 0x0900, "bn": 0x0980, "gu": 0x0A80, "ta": 0x0B80, "te": 0x0C00, "kn": 0x0C80}

// Tokenize splits page text into words. Punctuation stays with the word it follows (or precedes) for display, and
// joined words ("आलू-मालू") become one token per part, since a child reads them as separate words.
func Tokenize(text string) []Token {
	var out []Token
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for li, line := range lines {
		fields := strings.Fields(line)
		for _, f := range fields {
			for _, part := range splitJoined(f) {
				key := keyOf(part)
				if key == "" {
					// Only punctuation ("-", "...", "।"): glue it to the previous word for display.
					if len(out) > 0 {
						out[len(out)-1].Show += " " + part
						continue
					}
				}
				out = append(out, Token{Show: part, Key: key})
			}
		}
		if li < len(lines)-1 && len(out) > 0 && len(fields) > 0 {
			out[len(out)-1].Break = true
		}
	}
	// A leading punctuation-only token (a quote mark on its own) has no key: join it to the next word.
	for len(out) > 1 && out[0].Key == "" {
		out[1].Show = out[0].Show + out[1].Show
		out = out[1:]
	}
	if len(out) == 1 && out[0].Key == "" {
		return nil
	}
	return out
}

// splitJoined splits "आलू-मालू-कालू" into "आलू-", "मालू-", "कालू"; a hyphen inside an English word ("well-known")
// splits too. The display keeps the hyphen on the left part.
func splitJoined(f string) []string {
	var parts []string
	start := 0
	for i, r := range f {
		if (r == '-' || r == '‐' || r == '–' || r == '—') && i > start {
			next := i + utf8.RuneLen(r)
			if next < len(f) && keyOf(f[next:]) != "" && keyOf(f[start:i]) != "" {
				parts = append(parts, f[start:next])
				start = next
			}
		}
	}
	return append(parts, f[start:])
}

// keyOf strips punctuation and symbols around a word and lowercases it. Apostrophes inside English words stay
// ("don't"); zero-width joiners are dropped.
func keyOf(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\u200c' || r == '\u200d' || r == '\ufeff' || r == '\u00ad' {
			return -1
		}
		if r == '’' || r == 'ʼ' {
			return '\''
		}
		return r
	}, s)
	s = strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r)
	})
	return strings.ToLower(s)
}

// Norm is the form two words are compared in: the key without nuktas and with candrabindu as anusvara, so a model
// whose vocabulary writes "जरूर" still matches a book that writes "ज़रूर".
func Norm(s string) string {
	var b strings.Builder
	for _, r := range keyOf(s) {
		switch {
		case r >= 0x0958 && r <= 0x095F: // precomposed Devanagari nukta letters
			b.WriteRune([]rune("कखगजडढफय")[r-0x0958])
		case r == 0x09DC || r == 0x09DD: // Bengali ড় ঢ়
			b.WriteRune([]rune("ডঢ")[r-0x09DC])
		case r == 0x09DF:
			b.WriteRune('য')
		case isNukta(r):
		case r == 0x0901:
			b.WriteRune(0x0902)
		case r == 0x0981:
			b.WriteRune(0x0982)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isNukta(r rune) bool {
	switch r {
	case 0x093C, 0x09BC, 0x0A3C, 0x0ABC, 0x0B3C, 0x0CBC:
		return true
	}
	return false
}

// Variants are spellings of a word to look up in a model's vocabulary, most exact first.
func Variants(word string) []string {
	k := keyOf(word)
	out := []string{k}
	add := func(v string) {
		for _, o := range out {
			if o == v {
				return
			}
		}
		out = append(out, v)
	}
	add(Norm(k))
	// Precomposed nukta letters, the other way round, for vocabularies that use them.
	var b strings.Builder
	rs := []rune(k)
	for i := 0; i < len(rs); i++ {
		if i+1 < len(rs) && rs[i+1] == 0x093C {
			if j := strings.IndexRune("कखगजडढफय", rs[i]); j >= 0 {
				b.WriteRune(rune(0x0958 + len([]rune("कखगजडढफय"[:j]))))
				i++
				continue
			}
		}
		b.WriteRune(rs[i])
	}
	add(b.String())
	return out
}

// englishLetterNames are the words a child says for each letter; the recogniser hears letters as these.
var englishLetterNames = map[rune][]string{
	'a': {"a", "ay"}, 'b': {"b", "bee", "be"}, 'c': {"c", "see", "sea"}, 'd': {"d", "dee"}, 'e': {"e"},
	'f': {"f", "ef", "eff"}, 'g': {"g", "gee", "jee"}, 'h': {"h", "aitch", "edge"}, 'i': {"i", "eye"}, 'j': {"j", "jay"},
	'k': {"k", "kay", "okay"}, 'l': {"l", "el", "ell"}, 'm': {"m", "em"}, 'n': {"n", "en"}, 'o': {"o", "oh"},
	'p': {"p", "pee", "pea"}, 'q': {"q", "queue", "cue"}, 'r': {"r", "are"}, 's': {"s", "es", "ess"},
	't': {"t", "tea", "tee"}, 'u': {"u", "you"}, 'v': {"v", "vee"}, 'w': {"w", "double"}, 'x': {"x", "ex"},
	'y': {"y", "why"}, 'z': {"z", "zed", "zee"},
}

// LetterAlts gives the spoken forms of one letter in lang: an English letter's name; for an Indic consonant the
// letter itself and the letter with the aa sign (children often say "का" for क); for a vowel the vowel.
func LetterAlts(lang, letter string) []string {
	k := keyOf(letter)
	rs := []rune(k)
	if lang == "en" {
		if len(rs) == 1 {
			if names, ok := englishLetterNames[unicode.ToLower(rs[0])]; ok {
				return names
			}
		}
		return []string{k}
	}
	base, ok := indicBlocks[lang]
	if !ok || len(rs) == 0 {
		return []string{k}
	}
	off := rs[0] - base
	out := []string{k}
	if len(rs) == 1 && off >= 0x15 && off <= 0x39 {
		out = append(out, k+string(base+0x3E)) // + the aa sign
	}
	return out
}
