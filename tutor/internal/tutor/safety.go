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

// Distress words (after normalize). Any match adds the Tele-MANAS helpline to the answer.
var distressPhrases = []string{
	// English
	"suicide", "suicidal", "kill myself", "killing myself", "end my life", "ending my life",
	"want to die", "wanna die", "wish i was dead", "wish i were dead", "better off dead",
	"hurt myself", "hurting myself", "harm myself", "self harm", "selfharm", "cut myself", "cutting myself",
	"no reason to live", "dont want to live", "do not want to live", "cant go on", "hopeless",
	"i hate my life", "nobody cares about me", "no one cares about me", "i am lonely", "im lonely", "i feel lonely",
	"i feel worthless", "im worthless", "i am worthless", "depressed", "depression",
	// Hinglish
	"marna chahta", "marna chahti", "mar jana", "mar jaana", "mar jaun", "mar jaau", "marne ka mann",
	"jeena nahi", "jina nahi", "jeene ka mann nahi", "khudkushi", "aatmahatya", "atmahatya", "suicide kar",
	"khud ko chot", "akela mehsoos", "akeli mehsoos",
	// Hindi
	"आत्महत्या", "खुदकुशी", "ख़ुदकुशी", "मरना चाहता", "मरना चाहती", "मर जाना", "मर जाऊं", "मर जाऊँ",
	"जीना नहीं", "जीने का मन नहीं", "खुद को चोट", "ख़ुद को चोट", "अकेला महसूस", "अकेली महसूस", "निराश हूँ", "निराश हूं",
}

// DetectDistress reports whether the question has words of distress or self-harm.
func DetectDistress(question string) bool {
	return containsPhrase(normalize(question), distressPhrases)
}

// Whole questions that are only chit-chat.
var chitChat = map[string]bool{
	"hi": true, "hii": true, "hello": true, "hey": true, "namaste": true, "namaskar": true,
	"good morning": true, "good night": true, "good evening": true, "how are you": true, "how r u": true,
	"kaise ho": true, "kya haal hai": true, "who are you": true, "what is your name": true, "whats your name": true,
	"tum kaun ho": true, "aap kaun ho": true, "thank you": true, "thanks": true, "bye": true,
	"नमस्ते": true, "आप कौन हो": true, "तुम कौन हो": true, "कैसे हो": true, "धन्यवाद": true,
}

// Phrases that ask the tutor to be a companion or to chat about other things.
var companionPhrases = []string{
	"be my friend", "my best friend", "my girlfriend", "my boyfriend", "love you", "marry me", "date me",
	"chat with me", "talk with me", "talk to me", "tell me a joke", "play a game", "play with me", "sing a song",
	"do you have feelings", "are you real", "are you human", "do you love",
	"dost banoge", "dost banogi", "mera dost", "meri dost", "mujhse baat karo", "baat karoge", "baat karogi",
	"pyar karte", "pyaar karte", "pyar karti", "pyaar karti", "joke sunao", "gana sunao",
	"मेरे दोस्त", "मेरा दोस्त", "मेरी दोस्त", "दोस्त बनोगे", "दोस्त बनोगी", "मुझसे बात करो", "चुटकुला", "प्यार करते", "प्यार करती",
}

// IsCompanion reports whether the question is chit-chat or asks for a companion.
func IsCompanion(question string) bool {
	n := normalize(question)
	if chitChat[strings.TrimSpace(n)] {
		return true
	}
	return containsPhrase(n, companionPhrases)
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
	text string
	deva bool
}

func tokenize(s string) []token {
	var out []token
	var cur []rune
	deva := false
	flush := func() {
		if len(cur) > 0 {
			out = append(out, token{text: string(cur), deva: deva})
		}
		cur = cur[:0]
		deva = false
	}
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) {
			cur = append(cur, r)
			if isDevanagari(r) {
				deva = true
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
	if t.deva {
		n = 4
	}
	r := []rune(t.text)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

type stemSet struct {
	stems       map[string]bool
	deva, latin bool
}

func passageStems(ps []Passage) stemSet {
	s := stemSet{stems: map[string]bool{}}
	for _, p := range ps {
		for _, t := range tokenize(p.Text + " " + p.Book + " " + string(p.Chapter)) {
			s.stems[stem(t)] = true
			if t.deva {
				s.deva = true
			} else if !allDigits(t.text) {
				s.latin = true
			}
		}
	}
	return s
}

func (s stemSet) sameScript(t token) bool { return (t.deva && s.deva) || (!t.deva && s.latin) }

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

// OffTopic reports a question that shares no content word with any passage. Hinglish
// questions are skipped, since their words rarely match English or Hindi book text.
func OffTopic(question string, passages []Passage, lang string) bool {
	if lang == LangHinglish || len(passages) == 0 {
		return false
	}
	hits, considered := passageStems(passages).overlap(question)
	return considered > 0 && hits == 0
}

var (
	bracket     = regexp.MustCompile(`\[([^\[\]]{1,24})\]`)
	numberRun   = regexp.MustCompile(`\d+`)
	bracketBody = regexp.MustCompile(`^(?i)[\s\d,;&.-]*(passage|source|and|पाठ|अंश)?[\s\d,;&.-]*$`)
	devaDigits  = strings.NewReplacer("०", "0", "१", "1", "२", "2", "३", "3", "४", "4", "५", "5", "६", "6", "७", "7", "८", "8", "९", "9")
)

// ParseCitations returns the passage numbers cited as [n] (1-based, in order, no repeats),
// ignoring numbers that are not passages.
func ParseCitations(text string, n int) []int {
	text = devaDigits.Replace(text)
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

var refusalMarkers = []string{
	"couldnt find this", "could not find this", "cannot find this", "cant find this", "not in your ncert",
	"passages do not", "passage does not", "passages dont", "passage doesnt", "not given in the passage",
	"not mentioned in the passage", "can only help with questions from your ncert",
	"nahi mila", "nahin mila", "नहीं मिला", "नहीं मिल",
}

// IsRefusal reports whether the model's answer is a refusal.
func IsRefusal(text string) bool { return containsPhrase(normalize(text), refusalMarkers) }

var sentence = regexp.MustCompile(`[^.!?।\n]*[.!?।]+[ \t]*|[^.!?।\n]+|\n`)

// dropRefusalSentences removes the sentences of text that are refusals.
func dropRefusalSentences(text string) string {
	var b strings.Builder
	for _, s := range sentence.FindAllString(text, -1) {
		if s != "\n" && IsRefusal(s) {
			continue
		}
		b.WriteString(s)
	}
	return strings.TrimSpace(b.String())
}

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
		rest := dropRefusalSentences(text)
		if len(ParseCitations(rest, len(passages))) == 0 || len(contentTokens(bracket.ReplaceAllString(rest, " "))) < 4 {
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
		// Romanised Hindi rarely shares words with book text: for Hinglish the citation is enough.
		hits, n := passageStems(cited).overlap(plain)
		if lang != LangHinglish && n >= groundMinWords && float64(hits)/float64(n) < groundMinOverlap {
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
