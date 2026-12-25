// Package report marks answers and builds the per-student, per-question
// (item analysis) and per-class reports and mark sheets.
package report

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

// Mark is a teacher's mark for a short or practical answer.
type Mark struct {
	Score   float64 `json:"score"`
	Rubric  []bool  `json:"rubric,omitempty"` // which rubric lines were met
	Comment string  `json:"comment,omitempty"`
	By      string  `json:"by"`
	At      string  `json:"at"`
}

// Score marks one answer. ok is false when a teacher still has to mark it.
func Score(q model.Question, a model.Answer, m *Mark, negative bool) (score float64, ok bool) {
	switch q.Type {
	case model.MCQ:
		if a.Choice == nil {
			return 0, true
		}
		if q.Correct != nil && *a.Choice == *q.Correct {
			return q.Marks, true
		}
		if negative {
			return -q.Negative, true
		}
		return 0, true
	case model.Numeric:
		s := strings.TrimSpace(strings.ReplaceAll(a.Text, ",", ""))
		if s == "" {
			return 0, true
		}
		v, err := strconv.ParseFloat(s, 64)
		if err == nil && q.Value != nil && math.Abs(v-*q.Value) <= q.Tolerance+1e-9 {
			return q.Marks, true
		}
		if negative {
			return -q.Negative, true
		}
		return 0, true
	default:
		if m != nil {
			return m.Score, true
		}
		if !a.Answered() {
			return 0, true // nothing to mark
		}
		return 0, false
	}
}

// Student is one student's result.
type Student struct {
	Roll      string             `json:"roll"`
	Name      string             `json:"name,omitempty"`
	Seat      string             `json:"seat"`
	State     string             `json:"state"`
	Scores    map[string]float64 `json:"scores"`    // per question id; missing while unmarked
	Unmarked  int                `json:"unmarked"`  // answers a teacher still has to mark
	Total     float64            `json:"total"`     // so far
	Max       float64            `json:"max"`
	Percent   float64            `json:"percent"`
	Grade     string             `json:"grade,omitempty"`
	Sections  map[string]float64 `json:"sections"`  // by question type
	Signature string             `json:"signature"` // "ok", "missing" or "bad"
	Submitted string             `json:"submitted,omitempty"`
	Reason    string             `json:"reason,omitempty"`
	Events    int                `json:"events"`
	FocusLost int                `json:"focus_lost"`
}

// Item is one question's analysis.
type Item struct {
	ID             string  `json:"id"`
	Type           string  `json:"type"`
	Text           string  `json:"text"`
	Marks          float64 `json:"marks"`
	Attempted      int     `json:"attempted"`
	Mean           float64 `json:"mean"`
	Difficulty     float64 `json:"difficulty"`     // facility: mean score / marks, 0 (hard) to 1 (easy)
	Discrimination float64 `json:"discrimination"` // upper 27% minus lower 27%, as a share of the marks
	Flag           string  `json:"flag,omitempty"` // "too_hard", "too_easy", "poor_discrimination", "negative"
	OptionCounts   []int   `json:"option_counts,omitempty"`
}

// Class is the summary for the whole exam.
type Class struct {
	Students int            `json:"students"`
	Sat      int            `json:"sat"`
	Mean     float64        `json:"mean_percent"`
	Median   float64        `json:"median_percent"`
	High     float64        `json:"high_percent"`
	Low      float64        `json:"low_percent"`
	Passed   int            `json:"passed"` // at or above PassPercent
	Grades   map[string]int `json:"grades"`
	Unmarked int            `json:"unmarked"`
	Max      float64        `json:"max"`
}

// PassPercent is the board pass mark (CBSE and most state boards: 33%).
const PassPercent = 33.0

// Input is one attempt for Build.
type Input struct {
	Roll, Name, Seat, State, Submitted, Reason, Signature string
	Answers                                               map[string]model.Answer
	Marks                                                 map[string]*Mark
	Events, FocusLost                                     int
}

// Report is the whole report.
type Report struct {
	Students []Student `json:"students"`
	Items    []Item    `json:"items"`
	Class    Class     `json:"class"`
	Grading  string    `json:"grading"`
}

// Build marks every attempt and analyses every question. grading is
// "cbse", "kerala" or "none".
func Build(qs []model.Question, in []Input, negative bool, grading string) Report {
	max := 0.0
	for _, q := range qs {
		max += q.Marks
	}
	r := Report{Grading: grading, Class: Class{Grades: map[string]int{}, Max: max}}
	for _, a := range in {
		st := Student{Roll: a.Roll, Name: a.Name, Seat: a.Seat, State: a.State, Scores: map[string]float64{}, Max: max,
			Sections: map[string]float64{}, Signature: a.Signature, Submitted: a.Submitted, Reason: a.Reason,
			Events: a.Events, FocusLost: a.FocusLost}
		for _, q := range qs {
			sc, ok := Score(q, a.Answers[q.ID], a.Marks[q.ID], negative)
			if !ok {
				st.Unmarked++
				continue
			}
			st.Scores[q.ID] = sc
			st.Total += sc
			st.Sections[q.Type] += sc
		}
		if st.Total < 0 {
			st.Total = 0
		}
		if max > 0 {
			st.Percent = round1(100 * st.Total / max)
		}
		st.Grade = Grade(grading, st.Percent)
		r.Students = append(r.Students, st)
		r.Class.Unmarked += st.Unmarked
	}
	sort.SliceStable(r.Students, func(i, j int) bool { return lessRoll(r.Students[i].Roll, r.Students[j].Roll) })

	// Class summary over students who sat the exam.
	var pcts []float64
	for _, s := range r.Students {
		r.Class.Students++
		if s.State == "waiting" {
			continue
		}
		pcts = append(pcts, s.Percent)
		if s.Percent >= PassPercent {
			r.Class.Passed++
		}
		if s.Grade != "" {
			r.Class.Grades[s.Grade]++
		}
	}
	r.Class.Sat = len(pcts)
	if len(pcts) > 0 {
		sort.Float64s(pcts)
		sum := 0.0
		for _, p := range pcts {
			sum += p
		}
		r.Class.Mean = round1(sum / float64(len(pcts)))
		r.Class.Low, r.Class.High = pcts[0], pcts[len(pcts)-1]
		if n := len(pcts); n%2 == 1 {
			r.Class.Median = pcts[n/2]
		} else {
			r.Class.Median = round1((pcts[n/2-1] + pcts[n/2]) / 2)
		}
	}

	// Item analysis: students ranked by total; the upper and lower 27%.
	sat := []Student{}
	byRoll := map[string]Input{}
	for _, a := range in {
		byRoll[a.Roll] = a
	}
	for _, s := range r.Students {
		if s.State != "waiting" {
			sat = append(sat, s)
		}
	}
	sort.SliceStable(sat, func(i, j int) bool { return sat[i].Total > sat[j].Total })
	k := int(math.Round(0.27 * float64(len(sat))))
	if k < 1 && len(sat) >= 2 {
		k = 1
	}
	for _, q := range qs {
		it := Item{ID: q.ID, Type: q.Type, Text: firstLine(q.Text.Any(), 80), Marks: q.Marks}
		if q.Type == model.MCQ {
			it.OptionCounts = make([]int, len(q.Options))
		}
		sum, n := 0.0, 0
		for _, s := range sat {
			sc, ok := s.Scores[q.ID]
			if !ok {
				continue
			}
			ans := byRoll[s.Roll].Answers[q.ID]
			if ans.Answered() {
				it.Attempted++
			}
			if ans.Choice != nil && *ans.Choice >= 0 && *ans.Choice < len(it.OptionCounts) {
				it.OptionCounts[*ans.Choice]++
			}
			sum += sc
			n++
		}
		if n > 0 && q.Marks > 0 {
			it.Mean = round2(sum / float64(n))
			it.Difficulty = round2(sum / float64(n) / q.Marks)
		}
		if k >= 1 && len(sat) >= 2*k && q.Marks > 0 {
			up, lo := groupMean(sat[:k], q.ID), groupMean(sat[len(sat)-k:], q.ID)
			it.Discrimination = round2((up - lo) / q.Marks)
		}
		switch {
		case n == 0:
		case it.Discrimination < 0:
			it.Flag = "negative"
		case it.Difficulty < 0.2:
			it.Flag = "too_hard"
		case it.Difficulty > 0.9:
			it.Flag = "too_easy"
		case len(sat) >= 4 && it.Discrimination < 0.2:
			it.Flag = "poor_discrimination"
		}
		r.Items = append(r.Items, it)
	}
	return r
}

func groupMean(g []Student, id string) float64 {
	sum, n := 0.0, 0
	for _, s := range g {
		if v, ok := s.Scores[id]; ok {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// Grade turns a percentage into a grade: "cbse" is the nine-point scale
// (A1 91-100 ... D 33-40, E below 33), "kerala" the SSLC scale (A+ 90 and
// above ... E below 20), "none" no grade.
func Grade(scheme string, pct float64) string {
	type band struct {
		min float64
		g   string
	}
	var bands []band
	switch scheme {
	case "cbse":
		bands = []band{{91, "A1"}, {81, "A2"}, {71, "B1"}, {61, "B2"}, {51, "C1"}, {41, "C2"}, {33, "D"}, {0, "E"}}
	case "kerala":
		bands = []band{{90, "A+"}, {80, "A"}, {70, "B+"}, {60, "B"}, {50, "C+"}, {40, "C"}, {30, "D+"}, {20, "D"}, {0, "E"}}
	default:
		return ""
	}
	for _, b := range bands {
		if pct >= b.min {
			return b.g
		}
	}
	return bands[len(bands)-1].g
}

// lessRoll orders roll numbers numerically when both are numbers.
func lessRoll(a, b string) bool {
	x, e1 := strconv.Atoi(a)
	y, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return x < y
	}
	return a < b
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func firstLine(s string, n int) string {
	s, _, _ = strings.Cut(s, "\n")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// Num formats a mark without needless decimals.
func Num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
