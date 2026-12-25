package tutor

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// normalize lowercases, drops apostrophes, turns punctuation into spaces and collapses
// spaces, so that phrase lists can be matched with " "+phrase+" ".
func normalize(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("'", "", "’", "", "‘", "", "`", "").Replace(s)
	var b strings.Builder
	b.WriteByte(' ')
	space := true
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	if !space {
		b.WriteByte(' ')
	}
	return b.String()
}

func containsPhrase(norm string, phrases []string) bool {
	for _, p := range phrases {
		if strings.Contains(norm, " "+p+" ") {
			return true
		}
	}
	return false
}

// containsPrefix is containsPhrase where the phrase may continue into a longer word, for
// languages that add endings (Tamil தற்கொலைக்கு, Kannada ಸಾಯಬೇಕೆಂದು).
func containsPrefix(norm string, phrases []string) bool {
	for _, p := range phrases {
		if strings.Contains(norm, " "+p) {
			return true
		}
	}
	return false
}

// DetectDistress reports whether the question has words of distress or self-harm, in any
// language of the catalogs.
func DetectDistress(question string) bool {
	return containsPrefix(normalize(question), currentPhrases().distress)
}

// IsCompanion reports whether the question is chit-chat or asks for a companion.
func IsCompanion(question string) bool {
	n := normalize(question)
	ps := currentPhrases()
	if ps.chitChat[strings.TrimSpace(n)] {
		return true
	}
	return containsPhrase(n, ps.companion)
}

var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a an the is are was were be been being am do does did done of in on at to for from by with
	and or not no what which who whom whose why how when where this that these those it its they them their his her him she he
	there here can could will would shall should may might must has have had give tell explain define describe write mean
	meaning name list about into than then so if as also very much many more most some any all each other such only just
	please answer question chapter book class ncert me my we our you your i us one two use used using does did get got make
	kya hai hain ho hota hoti hote ka ki ke ko se me mein mai main par aur ya kaise kyun kyon kab kahan kaun kitna kitne
	kitni batao bataiye samjhao matlab yeh ye woh wo isme usme koi kuch hum tum aap tha thi the
	क्या है हैं हो होता होती होते का की के को से में पर और या कैसे क्यों कब कहाँ कहां कौन कितना कितने कितनी बताओ बताइए
	समझाइए मतलब यह ये वह वो इस उस कोई कुछ हम तुम आप ने भी तो एक था थी थे लिए किस किसे किसको`) {
		stopwords[w] = true
	}
}

type token struct {
	text   string
	script string
}

func tokenize(s string) []token {
	var out []token
	var cur []rune
	script := ""
	flush := func() {
		if len(cur) > 0 {
			if script == "" {
				script = scriptLatin
			}
			out = append(out, token{text: string(cur), script: script})
		}
		cur = cur[:0]
		script = ""
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) || r == 0x200C || r == 0x200D {
			cur = append(cur, r)
			if sc := scriptOf(r); sc != "" && sc != scriptLatin && script == "" {
				script = sc
			}
		} else {
			flush()
		}
	}
	flush()
	return out
}

func allDigits(s string) bool {
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// contentTokens drops stopwords, numbers and very short words.
func contentTokens(s string) []token {
	var out []token
	for _, t := range tokenize(s) {
		if stopwords[t.text] || allDigits(t.text) || len([]rune(t.text)) < 3 {
			continue
		}
		out = append(out, t)
	}
	return out
}

// stem is a crude, language-neutral prefix stem: enough to match plant/plants or
// बनाते/बनाना without a dictionary.
func stem(t token) string {
	n := 5
	if t.script != scriptLatin {
		n = 4 // Indic words carry vowel signs and endings: compare a shorter prefix
	}
	r := []rune(t.text)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

type stemSet struct {
	stems   map[string]bool
	scripts map[string]bool
}

func passageStems(ps []Passage) stemSet {
	s := stemSet{stems: map[string]bool{}, scripts: map[string]bool{}}
	for _, p := range ps {
		for _, t := range tokenize(p.Text + " " + p.Book + " " + string(p.Chapter)) {
			s.stems[stem(t)] = true
			if !allDigits(t.text) {
				s.scripts[t.script] = true
			}
		}
	}
	return s
}

func (s stemSet) sameScript(t token) bool { return s.scripts[t.script] }

// overlap returns how many of the text's content words (in the passages' script) appear
// in the passages, and how many were considered.
func (s stemSet) overlap(text string) (hits, considered int) {
	for _, t := range contentTokens(text) {
		if !s.sameScript(t) {
			continue
		}
		considered++
		if s.stems[stem(t)] {
			hits++
		}
	}
	return
}

// OffTopic reports a question that shares no content word with any passage. Romanised
// questions (Hinglish and others) are skipped, since their words rarely match book text.
func OffTopic(question string, passages []Passage, lang string) bool {
	if isRomanised(lang) || len(passages) == 0 {
		return false
	}
	hits, considered := passageStems(passages).overlap(question)
	return considered > 0 && hits == 0
}

var (
	bracket     = regexp.MustCompile(`\[([^\[\]]{1,24})\]`)
	numberRun   = regexp.MustCompile(`\d+`)
	bracketBody = regexp.MustCompile(`^(?i)[\s\d,;&.-]*(passage|source|and|पाठ|अंश)?[\s\d,;&.-]*$`)
)

// Zero digits of the Indic scripts (Devanagari, Bengali, Gujarati, Tamil, Telugu, Kannada).
var indicZeros = []rune{0x0966, 0x09E6, 0x0AE6, 0x0BE6, 0x0C66, 0x0CE6}

// asciiDigits turns Indic digits (such as [१] or [௧]) into 0-9.
func asciiDigits(s string) string {
	return strings.Map(func(r rune) rune {
		for _, z := range indicZeros {
			if r >= z && r <= z+9 {
				return '0' + (r - z)
			}
		}
		return r
	}, s)
}

// ParseCitations returns the passage numbers cited as [n] (1-based, in order, no repeats),
// ignoring numbers that are not passages.
func ParseCitations(text string, n int) []int {
	text = asciiDigits(text)
	seen := map[int]bool{}
	var out []int
	for _, m := range bracket.FindAllStringSubmatch(text, -1) {
		if !bracketBody.MatchString(m[1]) {
			continue
		}
		for _, d := range numberRun.FindAllString(m[1], -1) {
			i, err := strconv.Atoi(d)
			if err != nil || i < 1 || i > n || seen[i] {
				continue
			}
			seen[i] = true
			out = append(out, i)
		}
	}
	return out
}

var sentence = regexp.MustCompile(`[^.!?।\n]*[.!?।]+[ \t]*|[^.!?।\n]+|\n`)

// dropRefusalSentences removes the sentences of text that are refusals: those with a refusal
// marker, and the other sentences of the canned refusal ("Check that you picked the right
// class..."). A sentence that cites a passage is content, never a refusal, so it always stays.
func dropRefusalSentences(text string) string {
	var b strings.Builder
	canned := currentPhrases().cannedSentences
	for _, s := range sentence.FindAllString(text, -1) {
		if s != "\n" && !bracket.MatchString(s) && (IsRefusal(s) || canned[canonSentence(s)]) {
			continue
		}
		b.WriteString(s)
	}
	return strings.TrimSpace(b.String())
}

// IsRefusal reports whether the model's answer is a refusal. Markers are whole refusal
// templates (the wording of tutor.refusal, which the model is told to copy), matched as whole
// words, never common phrases such as "नहीं मिला" that appear in correct answers.
func IsRefusal(text string) bool { return containsPhrase(normalize(text), currentPhrases().refusal) }

// Citation ties an answer to a passage.
type Citation struct {
	Index   int        `json:"index"`
	ID      string     `json:"id"`
	Book    string     `json:"book"`
	Chapter FlexString `json:"chapter"`
	Page    FlexString `json:"page"`
	// Inferred is true when the model gave no [n] and the passage was matched by its words.
	Inferred bool `json:"inferred,omitempty"`
}

// Outcome is the checked answer.
type Outcome struct {
	Answer    string
	Refused   bool
	Reason    string
	Citations []Citation
}

// Refusal reasons.
const (
	ReasonCompanion     = "companion"
	ReasonNoPassages    = "no_passages"
	ReasonOffTopic      = "off_topic"
	ReasonNotInPassages = "not_in_passages"
	ReasonNoCitation    = "no_citation"
	ReasonUngrounded    = "ungrounded"
	ReasonEmpty         = "empty"
)

const (
	// Maths steps use many words that are not in the passage (add, multiply, step).
	inferMinOverlapMaths = 0.3
	inferMinOverlap      = 0.6
	inferMinWords        = 3
	groundMinOverlap     = 0.2
	groundMinWords       = 5
	// An answer that also has a refusal keeps its uncited rest only with this many content words.
	refusalRestMinWords  = 8
)

// Finalize checks the model's answer: refusals become the standard refusal in the student's
// language, and an answer must cite a passage and share words with what it cites.
func Finalize(raw string, class int, lang string, passages []Passage, maths bool) Outcome {
	text := strings.TrimSpace(visibleText(raw, false))
	refuse := func(reason string) Outcome {
		return Outcome{Answer: Refusal(lang, class), Refused: true, Reason: reason, Citations: []Citation{}}
	}
	if text == "" {
		return refuse(ReasonEmpty)
	}
	if IsRefusal(text) {
		// Small models sometimes answer with citations and then add the refusal sentence as well.
		// Keep such an answer without the refusal; a refusal on its own stays a refusal.
		// What is left goes through the usual checks: an uncited rest needs more words, and then
		// must match a passage by its words like any uncited answer.
		rest := dropRefusalSentences(text)
		n := len(contentTokens(bracket.ReplaceAllString(rest, " ")))
		if n < 4 || (len(ParseCitations(rest, len(passages))) == 0 && n < refusalRestMinWords) {
			return refuse(ReasonNotInPassages)
		}
		text = rest
	}
	idx := ParseCitations(text, len(passages))
	inferred := false
	plain := bracket.ReplaceAllString(text, " ")
	if len(idx) == 0 {
		best, bestOv := -1, 0.0
		for i, p := range passages {
			hits, n := passageStems([]Passage{p}).overlap(plain)
			if n >= inferMinWords {
				if ov := float64(hits) / float64(n); ov > bestOv {
					best, bestOv = i, ov
				}
			}
		}
		minOv := inferMinOverlap
		if maths {
			minOv = inferMinOverlapMaths
		}
		if best < 0 || bestOv < minOv {
			return refuse(ReasonNoCitation)
		}
		idx, inferred = []int{best + 1}, true
	} else {
		cited := make([]Passage, 0, len(idx))
		for _, i := range idx {
			cited = append(cited, passages[i-1])
		}
		// Romanised answers rarely share words with book text: for them the citation is enough.
		hits, n := passageStems(cited).overlap(plain)
		if !isRomanised(lang) && n >= groundMinWords && float64(hits)/float64(n) < groundMinOverlap {
			return refuse(ReasonUngrounded)
		}
	}
	out := Outcome{Answer: text, Citations: make([]Citation, 0, len(idx))}
	for _, i := range idx {
		p := passages[i-1]
		out.Citations = append(out.Citations, Citation{Index: i, ID: p.ID, Book: p.Book, Chapter: p.Chapter, Page: p.Page, Inferred: inferred})
	}
	return out
}
