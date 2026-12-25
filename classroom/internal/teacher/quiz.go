package teacher

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/classroom/internal/proto"
	"github.com/roshanasingh4/khoj-os/classroom/internal/store"
)

// Quiz is a set of questions, written by the teacher or picked from the sample bank.
type Quiz struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	TitleHi   string     `json:"title_hi,omitempty"`
	Chapter   string     `json:"chapter,omitempty"`
	Questions []Question `json:"questions"`
	Bank      bool       `json:"bank,omitempty"`
}

// Question adds the answer to what students see. Answer is the option index ("0", "1", ...) or the number.
type Question struct {
	proto.QuizQuestion
	Answer string `json:"answer"`
}

// Active is the quiz that is open now.
type Active struct {
	RunID     string               `json:"run_id"`
	Quiz      Quiz                 `json:"quiz"`
	JoinCode  string               `json:"join_code"`
	Started   time.Time            `json:"started"`
	Responses map[string]*Response `json:"responses"`
}

// Response is one seat's (a lab PC, maybe shared by a few students) or one phone's answers.
type Response struct {
	Key      string            `json:"key"`
	Kind     string            `json:"kind"` // "seat" or "phone"
	Name     string            `json:"name"`
	Students []string          `json:"students"`
	Answers  map[string]string `json:"answers"`
}

// Run is a finished quiz.
type Run struct {
	ID          string         `json:"id"`
	QuizID      string         `json:"quiz_id"`
	Title       string         `json:"title"`
	Date        string         `json:"date"`
	Started     time.Time      `json:"started"`
	Ended       time.Time      `json:"ended"`
	Questions   int            `json:"questions"`
	Key         []string       `json:"key"`
	AvgPct      float64        `json:"avg_pct"`
	Respondents int            `json:"respondents"`
	PerQuestion []QStat        `json:"per_question"`
	Scores      []Score        `json:"scores"`
	Seats       map[string]int `json:"seats"`
}

type QStat struct {
	ID       string         `json:"id"`
	Text     string         `json:"text"`
	TextHi   string         `json:"text_hi,omitempty"`
	Kind     string         `json:"kind"`
	Options  []proto.Option `json:"options,omitempty"`
	Answer   string         `json:"answer"`
	Answered int            `json:"answered"`
	Correct  int            `json:"correct"`
	Counts   map[string]int `json:"counts"`
}

type Score struct {
	Key      string   `json:"key"`
	Kind     string   `json:"kind"`
	Name     string   `json:"name"`
	Students []string `json:"students"`
	Answered int      `json:"answered"`
	Correct  int      `json:"correct"`
}

//go:embed bank.json
var bankJSON []byte

// Bank is the sample question bank that ships with the OS (written for Khoj OS, not taken from a textbook).
func Bank() []Quiz {
	var b []Quiz
	if err := json.Unmarshal(bankJSON, &b); err != nil {
		panic("bank.json: " + err.Error())
	}
	for i := range b {
		b[i].Bank = true
		for j := range b[i].Questions {
			q := &b[i].Questions[j]
			if q.ID == "" {
				q.ID = fmt.Sprintf("q%d", j+1)
			}
			if q.Kind == "tf" {
				q.Options = tfOptions()
			}
		}
	}
	return b
}

func tfOptions() []proto.Option {
	return []proto.Option{{Text: "True", TextHi: "सही"}, {Text: "False", TextHi: "गलत"}}
}

func storeSave(s *Server) error { return store.Save(s.path, s.st) }

// validateQuiz cleans a teacher's quiz, or says what is wrong with it.
func validateQuiz(q *Quiz) string {
	q.Title = cleanName(q.Title, 120)
	if q.Title == "" {
		return "title"
	}
	if len(q.Questions) == 0 || len(q.Questions) > 30 {
		return "questions"
	}
	for i := range q.Questions {
		x := &q.Questions[i]
		x.ID = fmt.Sprintf("q%d", i+1)
		x.Text = cleanName(x.Text, 500)
		x.TextHi = cleanName(x.TextHi, 500)
		if x.Text == "" && x.TextHi == "" {
			return fmt.Sprintf("question_%d", i+1)
		}
		switch x.Kind {
		case "mcq":
			if len(x.Options) < 2 || len(x.Options) > 6 {
				return fmt.Sprintf("options_%d", i+1)
			}
			for j := range x.Options {
				x.Options[j].Text = cleanName(x.Options[j].Text, 200)
				x.Options[j].TextHi = cleanName(x.Options[j].TextHi, 200)
				if x.Options[j].Text == "" && x.Options[j].TextHi == "" {
					return fmt.Sprintf("options_%d", i+1)
				}
			}
			n, err := strconv.Atoi(x.Answer)
			if err != nil || n < 0 || n >= len(x.Options) {
				return fmt.Sprintf("answer_%d", i+1)
			}
		case "tf":
			x.Options = tfOptions()
			if x.Answer != "0" && x.Answer != "1" {
				return fmt.Sprintf("answer_%d", i+1)
			}
		case "num":
			x.Options = nil
			if _, ok := parseNum(x.Answer); !ok {
				return fmt.Sprintf("answer_%d", i+1)
			}
		default:
			return fmt.Sprintf("kind_%d", i+1)
		}
	}
	return ""
}

func parseNum(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	// Devanagari digits are accepted too.
	s = strings.Map(func(r rune) rune {
		if r >= '०' && r <= '९' {
			return '0' + (r - '०')
		}
		return r
	}, s)
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func correct(q Question, choice string) bool {
	if q.Kind == "num" {
		a, ok1 := parseNum(q.Answer)
		b, ok2 := parseNum(choice)
		return ok1 && ok2 && math.Abs(a-b) < 1e-6
	}
	return choice == q.Answer
}

func (s *Server) findQuizLocked(id string) (Quiz, bool) {
	for _, q := range s.st.Quizzes {
		if q.ID == id {
			return q, true
		}
	}
	for _, q := range Bank() {
		if q.ID == id {
			return q, true
		}
	}
	return Quiz{}, false
}

func (s *Server) startQuizLocked(id string) string {
	q, ok := s.findQuizLocked(id)
	if !ok {
		return "not_found"
	}
	if s.st.Active != nil {
		s.endQuizLocked()
	}
	code := proto.RandomDigits(4)
	s.st.Active = &Active{RunID: "run-" + proto.RandomHex(6), Quiz: q, JoinCode: code, Started: s.now(), Responses: map[string]*Response{}}
	s.dayLocked(s.today()).Active = true
	return ""
}

// recordAnswerLocked stores one answer; a later answer to the same question replaces the earlier one.
func (s *Server) recordAnswerLocked(key, kind, name string, students []string, quiz, qid, choice string) string {
	a := s.st.Active
	if a == nil || a.RunID != quiz {
		return "quiz_closed"
	}
	found := false
	for _, q := range a.Quiz.Questions {
		if q.ID == qid {
			found = true
		}
	}
	if !found || len(choice) > 40 {
		return "bad_answer"
	}
	r := a.Responses[key]
	if r == nil {
		if len(a.Responses) >= 400 {
			return "full"
		}
		r = &Response{Key: key, Kind: kind, Answers: map[string]string{}}
		a.Responses[key] = r
	}
	r.Name = name
	if students != nil {
		r.Students = students
	}
	r.Answers[qid] = choice
	return ""
}

// liveLocked is the quiz results as they come in.
func (s *Server) liveLocked() map[string]any {
	a := s.st.Active
	if a == nil {
		return nil
	}
	stats, scores := tally(a, s.rosterName)
	online := 0
	for id := range s.st.Agents {
		if o := s.online[id]; o != nil && s.now().Sub(o.LastSeen) < onlineWithin {
			online++
		}
	}
	return map[string]any{"run_id": a.RunID, "quiz_id": a.Quiz.ID, "title": a.Quiz.Title, "title_hi": a.Quiz.TitleHi,
		"join_code": a.JoinCode, "join_url": s.BaseURL() + "/classroom/join/", "started": a.Started,
		"questions": stats, "respondents": scores, "seats_online": online}
}

func tally(a *Active, name func(string) string) ([]QStat, []Score) {
	var stats []QStat
	for _, q := range a.Quiz.Questions {
		st := QStat{ID: q.ID, Text: q.Text, TextHi: q.TextHi, Kind: q.Kind, Options: q.Options, Answer: q.Answer, Counts: map[string]int{}}
		for _, r := range a.Responses {
			if c, ok := r.Answers[q.ID]; ok {
				st.Answered++
				if correct(q, c) {
					st.Correct++
				}
				if q.Kind == "num" {
					if correct(q, c) {
						st.Counts["right"]++
					} else {
						st.Counts["wrong"]++
					}
				} else {
					st.Counts[c]++
				}
			}
		}
		stats = append(stats, st)
	}
	scores := []Score{}
	for _, r := range a.Responses {
		sc := Score{Key: r.Key, Kind: r.Kind, Name: r.Name, Students: []string{}}
		for _, id := range r.Students {
			if n := name(id); n != "" {
				sc.Students = append(sc.Students, n)
			}
		}
		for _, q := range a.Quiz.Questions {
			if c, ok := r.Answers[q.ID]; ok {
				sc.Answered++
				if correct(q, c) {
					sc.Correct++
				}
			}
		}
		scores = append(scores, sc)
	}
	sort.Slice(scores, func(i, j int) bool {
		if scores[i].Kind != scores[j].Kind {
			return scores[i].Kind > scores[j].Kind // seats first
		}
		return scores[i].Name < scores[j].Name
	})
	return stats, scores
}

func (s *Server) endQuizLocked() *Run {
	a := s.st.Active
	if a == nil {
		return nil
	}
	stats, scores := tally(a, s.rosterName)
	run := Run{ID: a.RunID, QuizID: a.Quiz.ID, Title: a.Quiz.Title, Date: s.today(), Started: a.Started, Ended: s.now(),
		Questions: len(a.Quiz.Questions), PerQuestion: stats, Scores: scores, Respondents: len(scores), Seats: map[string]int{}}
	for _, q := range a.Quiz.Questions {
		run.Key = append(run.Key, q.Answer)
	}
	sum := 0.0
	for _, sc := range scores {
		sum += float64(sc.Correct) / float64(max(1, run.Questions))
		if sc.Kind == "seat" {
			run.Seats[strings.TrimPrefix(sc.Key, "seat:")] = sc.Correct
		}
	}
	if len(scores) > 0 {
		run.AvgPct = math.Round(1000*sum/float64(len(scores))) / 10
		d := s.dayLocked(run.Date)
		d.ScorePctSum += run.AvgPct
		d.ScoreN++
	}
	s.dayLocked(run.Date).Quizzes++
	s.st.Runs = append(s.st.Runs, run)
	if len(s.st.Runs) > maxRuns {
		s.st.Runs = s.st.Runs[len(s.st.Runs)-maxRuns:]
	}
	s.st.LastRun = &s.st.Runs[len(s.st.Runs)-1]
	cp := run
	s.st.LastRun = &cp
	s.st.Active = nil
	return &cp
}
