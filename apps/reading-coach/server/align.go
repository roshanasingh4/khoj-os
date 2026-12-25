package main

import "math"

// Marks, one per token of the page.
const (
	MarkPending = 'p' // not read yet (or still being read)
	MarkCorrect = 'c' // heard as written
	MarkMisread = 'm' // another word was heard in its place
	MarkSkipped = 's' // the child read past it without saying it
	MarkUnheard = 'u' // read past, but the model cannot hear this word, so it is taken as read
)

// Heard is one word from the recogniser. Start and End are seconds from the start of the reading (0 when the
// recogniser has not timed it yet, as in a partial result).
type Heard struct {
	Word  string  `json:"w"`
	Start float64 `json:"s"`
	End   float64 `json:"e"`
	Conf  float64 `json:"c"`
}

// UnknownWord is what Vosk says for speech that is none of the grammar's words.
const UnknownWord = "[unk]"

// Costs of the alignment. A child who repeats a word or corrects herself must not be marked down. A skipped word
// is cheaper than a misread, so "the cat on" (for "the cat sat on") is a skip and "on" is read; a word added costs
// more than a misread, so "hat" for "mat" at the end of a page is a misread, not noise. A word the model cannot hear
// (OOV) costs almost nothing either way.
const (
	costSub      = 1.0
	costSkip     = 0.9
	costExtra    = 1.1
	costExtraUnk = 0.3
	costOOVMatch = 0.1
	costOOVSkip  = 0.2

	// A heard word that is one of the next lookAhead page words is not taken as a misreading of this one.
	costAhead  = 3.0
	lookAhead  = 4
	lookBehind = 8

	opNone        = 0
	opMatch       = 1
	opSub         = 2
	opSkip        = 3
	opOOV         = 4
	opExtra       = 5
	maxAlignWords = 600
)

// Alignment is where the child is on the page and how each word went.
type Alignment struct {
	Marks   []byte // one Mark per token
	Current int    // the next word to read
	Read    int    // words up to the last one the child reached
	// HeardAt[i] is the index in the heard list aligned to token i, or -1.
	HeardAt []int
}

func (t Token) matches(heard string) bool {
	h := Norm(heard)
	if h == "" {
		return false
	}
	if h == Norm(t.Key) {
		return true
	}
	for _, a := range t.Alts {
		if h == Norm(a) {
			return true
		}
	}
	return false
}

// Align lines the heard words up with the page. The child may stop anywhere, so words after the furthest point
// reached are free (pending), not skipped. With final false (the reading goes on), a word the child is on but that
// has not been heard right yet stays pending: only words before the last word heard right are judged.
func Align(tokens []Token, heard []Heard, final bool) Alignment {
	n, m := len(tokens), len(heard)
	if n > maxAlignWords {
		n = maxAlignWords
	}
	if m > 4*maxAlignWords {
		heard = heard[m-4*maxAlignWords:]
		m = len(heard)
	}
	mt := newMatcher(tokens[:n], heard)
	w := m + 1
	cost := make([]float64, (n+1)*w)
	op := make([]byte, (n+1)*w)
	at := func(i, j int) int { return i*w + j }
	for j := 1; j <= m; j++ {
		cost[at(0, j)] = cost[at(0, j-1)] + extraCost(heard[j-1])
		op[at(0, j)] = opExtra
	}
	for i := 1; i <= n; i++ {
		t := tokens[i-1]
		skip := costSkip
		if t.OOV {
			skip = costOOVSkip
		}
		cost[at(i, 0)] = cost[at(i-1, 0)] + skip
		op[at(i, 0)] = opSkip
		for j := 1; j <= m; j++ {
			best, bop := cost[at(i-1, j)]+skip, byte(opSkip)
			var diag float64
			var dop byte
			switch {
			case t.OOV:
				diag, dop = costOOVMatch, opOOV
				if mt.ahead(i, n, j-1) { // the next word, heard: this one went by unheard
					diag += costAhead
				}
			case t.matches(heard[j-1].Word):
				diag, dop = 0, opMatch
			case mt.ahead(i, n, j-1):
				// The child said a word that is a little further on: they read past this one; it is not a misreading.
				diag, dop = costSub+costAhead, opSub
			default:
				diag, dop = costSub, opSub
			}
			if c := cost[at(i-1, j-1)] + diag; c < best || (c == best && dop == opMatch) {
				best, bop = c, dop
			}
			if c := cost[at(i, j-1)] + extraCost(heard[j-1]) + mt.aheadExtra(i, n, j-1); c < best {
				best, bop = c, opExtra
			}
			cost[at(i, j)], op[at(i, j)] = best, bop
		}
	}
	// The furthest point reached: the cheapest end, preferring the later one on a tie.
	end, endCost := 0, math.Inf(1)
	for i := 0; i <= n; i++ {
		if c := cost[at(i, m)]; c < endCost-1e-9 || math.Abs(c-endCost) <= 1e-9 {
			end, endCost = i, c
		}
	}
	ops := make([]byte, n)
	heardAt := make([]int, len(tokens))
	for i := range heardAt {
		heardAt[i] = -1
	}
	for i, j := end, m; i > 0 || j > 0; {
		switch op[at(i, j)] {
		case opExtra:
			j--
		case opSkip:
			ops[i-1] = opSkip
			i--
		default:
			ops[i-1] = op[at(i, j)]
			heardAt[i-1] = j - 1
			i--
			j--
		}
	}
	a := Alignment{Marks: make([]byte, len(tokens)), HeardAt: heardAt}
	for i := range a.Marks {
		a.Marks[i] = MarkPending
	}
	// The last word heard right (or an OOV word aligned to speech).
	last := 0
	for i := end; i > 0; i-- {
		if ops[i-1] == opMatch || ops[i-1] == opOOV {
			last = i
			break
		}
	}
	judged := last
	if final {
		judged = end
	}
	for i := 0; i < judged; i++ {
		switch ops[i] {
		case opMatch:
			a.Marks[i] = MarkCorrect
		case opOOV:
			a.Marks[i] = MarkUnheard
		case opSub:
			a.Marks[i] = MarkMisread
		case opSkip:
			if tokens[i].OOV {
				a.Marks[i] = MarkUnheard
			} else {
				a.Marks[i] = MarkSkipped
			}
		}
	}
	// While reading, the word after the last one heard right is the one the child is on: it is not wrong yet.
	a.Current, a.Read = judged, judged
	return a
}

// matcher answers "is heard word j page word k?" from forms worked out once, as Align asks it many times.
type matcher struct {
	tokens []Token
	keys   [][]string // each page word's forms, normalised
	heard  []string   // each heard word, normalised
}

func newMatcher(tokens []Token, heard []Heard) *matcher {
	m := &matcher{tokens: tokens, keys: make([][]string, len(tokens)), heard: make([]string, len(heard))}
	for k, t := range tokens {
		m.keys[k] = append(m.keys[k], Norm(t.Key))
		for _, a := range t.Alts {
			m.keys[k] = append(m.keys[k], Norm(a))
		}
	}
	for j, h := range heard {
		if h.Word != UnknownWord {
			m.heard[j] = Norm(h.Word)
		}
	}
	return m
}

func (m *matcher) is(j, k int) bool {
	if m.heard[j] == "" || m.tokens[k].OOV {
		return false
	}
	for _, f := range m.keys[k] {
		if f == m.heard[j] {
			return true
		}
	}
	return false
}

// ahead says whether heard word j is one of the next few page words after the first i (i counts from 1, as in Align).
func (m *matcher) ahead(i, n, j int) bool {
	for k := i; k < n && k < i+lookAhead; k++ {
		if m.is(j, k) {
			return true
		}
	}
	return false
}

// aheadExtra is the added cost of passing over heard word j after page word i when that word is a little further
// on: then the child read ahead, and stopping here would leave the words they did read pending. A word that is also
// just behind is a repeat (going back over a line), which costs nothing more.
func (m *matcher) aheadExtra(i, n, j int) float64 {
	if !m.ahead(i, n, j) {
		return 0
	}
	for k := i - 1; k >= 0 && k >= i-lookBehind; k-- {
		if m.is(j, k) {
			return 0
		}
	}
	return costAhead
}

func extraCost(h Heard) float64 {
	if h.Word == UnknownWord || h.Word == "" {
		return costExtraUnk
	}
	return costExtra
}

// Summary is the end of one reading, in numbers only.
type Summary struct {
	Words    int     `json:"words"`    // words on the page
	Read     int     `json:"read"`     // words up to where the child stopped
	Correct  int     `json:"correct"`  // read right (including words the model cannot hear)
	Misread  int     `json:"misread"`  //
	Skipped  int     `json:"skipped"`  //
	Seconds  float64 `json:"seconds"`  // reading time, first word to last word
	WCPM     float64 `json:"wcpm"`     // words correct per minute
	Accuracy float64 `json:"accuracy"` // correct / read, 0..1
	Practice []int   `json:"practice"` // tokens to practise: misread or skipped
}

// Summarise turns an alignment into the numbers kept for progress. audioSeconds is used when the recogniser gave no
// word times.
func Summarise(tokens []Token, heard []Heard, a Alignment, audioSeconds float64) Summary {
	s := Summary{Words: len(tokens), Read: a.Read, Practice: []int{}}
	for i, mk := range a.Marks {
		switch mk {
		case MarkCorrect, MarkUnheard:
			s.Correct++
		case MarkMisread:
			s.Misread++
			s.Practice = append(s.Practice, i)
		case MarkSkipped:
			s.Skipped++
			s.Practice = append(s.Practice, i)
		}
	}
	first, lastEnd := -1.0, 0.0
	for _, h := range heard {
		if h.End > 0 && h.Word != UnknownWord {
			first = h.Start
			break
		}
	}
	for i := a.Read - 1; i >= 0; i-- {
		if j := a.HeardAt[i]; j >= 0 && j < len(heard) && heard[j].End > 0 {
			lastEnd = heard[j].End
			break
		}
	}
	if first >= 0 && lastEnd > first {
		s.Seconds = lastEnd - first
	} else {
		s.Seconds = audioSeconds
	}
	if s.Seconds < 1 {
		s.Seconds = 1
	}
	s.Seconds = math.Round(s.Seconds*10) / 10
	if s.Read > 0 {
		s.Accuracy = math.Round(float64(s.Correct)/float64(s.Read)*1000) / 1000
		s.WCPM = math.Round(float64(s.Correct)/s.Seconds*60*10) / 10
	}
	return s
}
