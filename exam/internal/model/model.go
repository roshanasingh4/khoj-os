// Package model holds the types shared by the exam server and the lab PC
// agent: questions, papers, exam profiles and seat plans.
package model

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Text is a string in English and Hindi. Either may be empty.
type Text struct {
	En string `json:"en,omitempty"`
	Hi string `json:"hi,omitempty"`
}

// Empty reports whether both languages are empty.
func (t Text) Empty() bool { return strings.TrimSpace(t.En) == "" && strings.TrimSpace(t.Hi) == "" }

// Any returns English, or Hindi when there is no English.
func (t Text) Any() string {
	if strings.TrimSpace(t.En) != "" {
		return t.En
	}
	return t.Hi
}

// Question types.
const (
	MCQ       = "mcq"       // one correct option, auto-marked
	Numeric   = "numeric"   // a number within a tolerance, auto-marked
	Short     = "short"     // a short written answer, marked by a teacher
	Practical = "practical" // a typed practical task (a program, a formula), marked by a teacher
)

// RubricItem is one line of a marking rubric.
type RubricItem struct {
	Text  Text    `json:"text"`
	Marks float64 `json:"marks"`
}

// Tags place a question in the syllabus.
type Tags struct {
	Class   int    `json:"class,omitempty"`
	Subject string `json:"subject,omitempty"`
	Chapter string `json:"chapter,omitempty"`
}

// Question is one item in the question bank.
type Question struct {
	ID        string       `json:"id"`
	Type      string       `json:"type"`
	Text      Text         `json:"text"`
	Options   []Text       `json:"options,omitempty"`
	Correct   *int         `json:"correct,omitempty"` // MCQ: index into Options
	Value     *float64     `json:"value,omitempty"`   // Numeric
	Tolerance float64      `json:"tolerance,omitempty"`
	Marks     float64      `json:"marks"`
	Negative  float64      `json:"negative,omitempty"` // marks taken off for a wrong MCQ or numeric answer
	Rubric    []RubricItem `json:"rubric,omitempty"`
	Starter   string       `json:"starter,omitempty"` // practical: code shown in the answer box at the start
	Image     string       `json:"image,omitempty"`   // a media file name (sha256 + extension)
	Tags      Tags         `json:"tags"`
}

var idRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
var mediaRe = regexp.MustCompile(`^[0-9a-f]{64}\.(png|jpg|jpeg|gif|webp|svg)$`)

// ValidID reports whether s can name a question, paper, profile, seat or exam.
func ValidID(s string) bool { return idRe.MatchString(s) }

// ValidMedia reports whether s is a media file name made by the server.
func ValidMedia(s string) bool { return mediaRe.MatchString(s) }

// AutoMarked reports whether the question is marked without a teacher.
func (q Question) AutoMarked() bool { return q.Type == MCQ || q.Type == Numeric }

// Validate checks a question and fills in defaults.
func (q *Question) Validate() error {
	if !ValidID(q.ID) {
		return fmt.Errorf("question id %q: use 1 to 64 letters, digits, '.', '_' or '-'", q.ID)
	}
	if q.Text.Empty() {
		return fmt.Errorf("%s: the question has no text", q.ID)
	}
	if q.Image != "" && !ValidMedia(q.Image) {
		return fmt.Errorf("%s: unknown image %q", q.ID, q.Image)
	}
	if q.Marks < 0 || q.Marks > 100 || q.Negative < 0 || q.Negative > q.Marks {
		return fmt.Errorf("%s: marks must be 0 to 100, and negative marks at most the marks", q.ID)
	}
	switch q.Type {
	case MCQ:
		if len(q.Options) < 2 || len(q.Options) > 8 {
			return fmt.Errorf("%s: a multiple choice question needs 2 to 8 options", q.ID)
		}
		for i, o := range q.Options {
			if o.Empty() {
				return fmt.Errorf("%s: option %d is empty", q.ID, i+1)
			}
		}
		if q.Correct == nil || *q.Correct < 0 || *q.Correct >= len(q.Options) {
			return fmt.Errorf("%s: say which option is correct", q.ID)
		}
		q.Rubric = nil
	case Numeric:
		if q.Value == nil {
			return fmt.Errorf("%s: a numeric question needs its answer", q.ID)
		}
		if q.Tolerance < 0 {
			return fmt.Errorf("%s: the tolerance can't be negative", q.ID)
		}
		q.Options, q.Rubric = nil, nil
	case Short, Practical:
		q.Options, q.Correct, q.Value = nil, nil, nil
		sum := 0.0
		for _, r := range q.Rubric {
			if r.Marks < 0 || r.Text.Empty() {
				return fmt.Errorf("%s: every rubric line needs text and marks of 0 or more", q.ID)
			}
			sum += r.Marks
		}
		if len(q.Rubric) > 0 && sum > q.Marks+1e-9 {
			return fmt.Errorf("%s: the rubric adds up to %g, more than the question's %g marks", q.ID, sum, q.Marks)
		}
	default:
		return fmt.Errorf("%s: type must be mcq, numeric, short or practical", q.ID)
	}
	if q.Tags.Class < 0 || q.Tags.Class > 12 {
		return fmt.Errorf("%s: class must be 1 to 12", q.ID)
	}
	if len(q.Starter) > 8192 {
		return fmt.Errorf("%s: the starter code is too long", q.ID)
	}
	return nil
}

// Paper is a set of questions for one exam.
type Paper struct {
	ID           string   `json:"id"`
	Title        Text     `json:"title"`
	Instructions Text     `json:"instructions,omitempty"`
	ProfileID    string   `json:"profile_id"`
	QuestionIDs  []string `json:"question_ids"`
	Tags         Tags     `json:"tags"`
	CreatedBy    string   `json:"created_by,omitempty"`
}

// Validate checks a paper against the bank's question ids.
func (p *Paper) Validate(has func(id string) bool) error {
	if !ValidID(p.ID) {
		return fmt.Errorf("paper id %q: use 1 to 64 letters, digits, '.', '_' or '-'", p.ID)
	}
	if p.Title.Empty() {
		return errors.New("the paper needs a title")
	}
	if len(p.QuestionIDs) == 0 || len(p.QuestionIDs) > 300 {
		return errors.New("a paper has 1 to 300 questions")
	}
	seen := map[string]bool{}
	for _, id := range p.QuestionIDs {
		if seen[id] {
			return fmt.Errorf("question %s is in the paper twice", id)
		}
		seen[id] = true
		if !has(id) {
			return fmt.Errorf("question %s is not in the question bank", id)
		}
	}
	return nil
}

// Apps an exam profile may allow. The tutor and Ask are never allowed.
var ExamApps = []string{"khoj-books", "khoj-wiki", "khoj-coding", "libreoffice-writer", "libreoffice-calc"}

// AppPorts are the loopback ports of the apps that are local web services
// (docs/contracts.md). An app that is allowed has its port opened in the
// exam firewall; khoj-web (8730) serves the books.
var AppPorts = map[string]int{"khoj-books": 8730, "khoj-wiki": 8734, "khoj-coding": 8735}

// Profile is a reusable set of exam rules, made by the school admin.
type Profile struct {
	ID   string `json:"id"`
	Name Text   `json:"name"`

	Apps     []string `json:"apps"`     // from ExamApps; tutor, Ask and the open browser are always off
	Internet Internet `json:"internet"` // off, or a list of sites
	Devices  Devices  `json:"devices"`
	Timing   Timing   `json:"timing"`
	Order    Order    `json:"order"`
	Nav      Nav      `json:"navigation"`

	AutosaveSeconds int    `json:"autosave_seconds"` // 2 to 60
	OnDisconnect    string `json:"on_disconnect"`    // "pause": the clock runs only while the exam page runs; "run": it keeps running

	Access     Access  `json:"accessibility"`
	Language   string  `json:"language"`   // "en", "hi" or "both" (side by side)
	Calculator string  `json:"calculator"` // "none", "basic" or "scientific"
	RoughPad   bool    `json:"rough_pad"`
	Proctor    Proctor `json:"proctoring"`
	Results    string  `json:"results"` // "immediate", "release" or "never"
	Marking    Marking `json:"marking"`
}

// Internet says which sites open during the exam.
type Internet struct {
	Mode  string   `json:"mode"` // "off" or "allowlist"
	Sites []string `json:"sites,omitempty"`
}

// Devices turns USB storage, printing, screenshots and the clipboard on or off.
type Devices struct {
	USBStorage  bool `json:"usb_storage"`
	Printing    bool `json:"printing"`
	Screenshots bool `json:"screenshots"`
	Clipboard   bool `json:"clipboard"` // copy and paste between the exam and other apps
}

// Timing sets the duration, the start and breaks.
type Timing struct {
	DurationMinutes int     `json:"duration_minutes"`
	Start           string  `json:"start"`         // "fixed": every clock starts when the exam starts; "flexible": each when the student logs in
	GraceMinutes    int     `json:"grace_minutes"` // how long after the start a student may still log in
	Breaks          []Break `json:"breaks,omitempty"`
}

// Break pauses every clock after a student has used AfterMinutes.
type Break struct {
	AfterMinutes int `json:"after_minutes"`
	Minutes      int `json:"minutes"`
}

// Order says whether questions and options are shuffled per student.
type Order struct {
	ShuffleQuestions bool `json:"shuffle_questions"`
	ShuffleOptions   bool `json:"shuffle_options"`
}

// Nav is how the student moves through the paper.
type Nav struct {
	Layout string `json:"layout"` // "one" question per page or "all" on one page
	Back   bool   `json:"back"`   // may go back to earlier questions (layout "one")
	Review bool   `json:"review"` // a review list before submitting
}

// Access lists what the exam page offers for accessibility.
type Access struct {
	LargeText    bool `json:"large_text"`
	ScreenReader bool `json:"screen_reader"`
	ReadAloud    bool `json:"read_aloud"` // only for students with the read-aloud accommodation in the seat plan
}

// Proctor says which signals are logged. There is never a camera.
type Proctor struct {
	FocusLoss   bool `json:"focus_loss"`
	Idle        bool `json:"idle"`
	IdleSeconds int  `json:"idle_seconds"`
}

// Marking settings.
type Marking struct {
	Negative bool `json:"negative"` // apply questions' negative marks
}

// DefaultProfile is a strict board-exam profile.
func DefaultProfile() Profile {
	return Profile{
		Apps:            []string{},
		Internet:        Internet{Mode: "off"},
		Timing:          Timing{DurationMinutes: 60, Start: "fixed", GraceMinutes: 15},
		Nav:             Nav{Layout: "one", Back: true, Review: true},
		AutosaveSeconds: 5,
		OnDisconnect:    "pause",
		Language:        "both",
		Calculator:      "none",
		Proctor:         Proctor{FocusLoss: true, Idle: true, IdleSeconds: 180},
		Results:         "release",
	}
}

var siteRe = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9-]{2,63}$`)

// Validate checks a profile and fills in defaults for zero values.
func (p *Profile) Validate() error {
	if !ValidID(p.ID) {
		return fmt.Errorf("profile id %q: use 1 to 64 letters, digits, '.', '_' or '-'", p.ID)
	}
	if p.Name.Empty() {
		return errors.New("the profile needs a name")
	}
	if p.Apps == nil {
		p.Apps = []string{}
	}
	for _, a := range p.Apps {
		if !slices.Contains(ExamApps, a) {
			return fmt.Errorf("app %q can't be allowed in an exam (allowed: %s)", a, strings.Join(ExamApps, ", "))
		}
	}
	slices.Sort(p.Apps)
	p.Apps = slices.Compact(p.Apps)
	switch p.Internet.Mode {
	case "", "off":
		p.Internet = Internet{Mode: "off"}
	case "allowlist":
		if len(p.Internet.Sites) == 0 || len(p.Internet.Sites) > 100 {
			return errors.New("an internet allowlist has 1 to 100 sites")
		}
		for i, s := range p.Internet.Sites {
			s = strings.ToLower(strings.TrimSpace(s))
			if !siteRe.MatchString(s) {
				return fmt.Errorf("site %q: use a host name like example.org or *.example.org", s)
			}
			p.Internet.Sites[i] = s
		}
	default:
		return errors.New(`internet mode is "off" or "allowlist"`)
	}
	t := &p.Timing
	if t.DurationMinutes < 1 || t.DurationMinutes > 600 {
		return errors.New("the duration is 1 to 600 minutes")
	}
	if t.Start == "" {
		t.Start = "fixed"
	}
	if t.Start != "fixed" && t.Start != "flexible" {
		return errors.New(`start is "fixed" or "flexible"`)
	}
	if t.GraceMinutes < 0 || t.GraceMinutes > 600 {
		return errors.New("the grace period is 0 to 600 minutes")
	}
	last := 0
	for _, b := range t.Breaks {
		if b.AfterMinutes <= last || b.AfterMinutes >= t.DurationMinutes || b.Minutes < 1 || b.Minutes > 120 {
			return errors.New("breaks come in order, inside the duration, and last 1 to 120 minutes")
		}
		last = b.AfterMinutes
	}
	if p.Nav.Layout == "" {
		p.Nav.Layout = "one"
	}
	if p.Nav.Layout != "one" && p.Nav.Layout != "all" {
		return errors.New(`layout is "one" or "all"`)
	}
	if p.Nav.Layout == "all" {
		p.Nav.Back = true
	}
	if p.AutosaveSeconds == 0 {
		p.AutosaveSeconds = 5
	}
	if p.AutosaveSeconds < 2 || p.AutosaveSeconds > 60 {
		return errors.New("autosave is every 2 to 60 seconds")
	}
	if p.OnDisconnect == "" {
		p.OnDisconnect = "pause"
	}
	if p.OnDisconnect != "pause" && p.OnDisconnect != "run" {
		return errors.New(`on_disconnect is "pause" or "run"`)
	}
	if p.Language == "" {
		p.Language = "both"
	}
	if p.Language != "en" && p.Language != "hi" && p.Language != "both" {
		return errors.New(`language is "en", "hi" or "both"`)
	}
	if p.Calculator == "" {
		p.Calculator = "none"
	}
	if p.Calculator != "none" && p.Calculator != "basic" && p.Calculator != "scientific" {
		return errors.New(`calculator is "none", "basic" or "scientific"`)
	}
	if p.Proctor.IdleSeconds == 0 {
		p.Proctor.IdleSeconds = 180
	}
	if p.Proctor.IdleSeconds < 30 || p.Proctor.IdleSeconds > 3600 {
		return errors.New("idle time is 30 to 3600 seconds")
	}
	if p.Results == "" {
		p.Results = "release"
	}
	if p.Results != "immediate" && p.Results != "release" && p.Results != "never" {
		return errors.New(`results is "immediate", "release" or "never"`)
	}
	return nil
}

// Seat is one place in the lab.
type Seat struct {
	ID           string `json:"id"`               // "A1"
	Row          int    `json:"row"`              // 1-based, for the floor plan
	Col          int    `json:"col"`              // 1-based
	Device       string `json:"device,omitempty"` // the lab PC's device id or host name
	Roll         string `json:"roll,omitempty"`   // the expected roll number, if the plan names one
	Name         string `json:"name,omitempty"`
	ExtraMinutes int    `json:"extra_minutes,omitempty"` // accommodation
	ReadAloud    bool   `json:"read_aloud,omitempty"`
	LargeText    bool   `json:"large_text,omitempty"`
}

// SeatPlan is the lab's seats.
type SeatPlan struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Seats []Seat `json:"seats"`
}

var rollRe = regexp.MustCompile(`^[A-Za-z0-9/-]{1,24}$`)

// ValidRoll reports whether s looks like a roll number.
func ValidRoll(s string) bool { return rollRe.MatchString(s) }

// Validate checks a seat plan.
func (sp *SeatPlan) Validate() error {
	if !ValidID(sp.ID) {
		return fmt.Errorf("seat plan id %q: use 1 to 64 letters, digits, '.', '_' or '-'", sp.ID)
	}
	if strings.TrimSpace(sp.Name) == "" {
		sp.Name = sp.ID
	}
	if len(sp.Seats) == 0 || len(sp.Seats) > 200 {
		return errors.New("a seat plan has 1 to 200 seats")
	}
	ids, devs, rolls := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i := range sp.Seats {
		s := &sp.Seats[i]
		if !ValidID(s.ID) {
			return fmt.Errorf("seat %q: use letters and digits", s.ID)
		}
		if ids[s.ID] {
			return fmt.Errorf("seat %s is listed twice", s.ID)
		}
		ids[s.ID] = true
		if s.Device != "" {
			if !ValidID(s.Device) {
				return fmt.Errorf("seat %s: device %q is not a host name or device id", s.ID, s.Device)
			}
			if devs[s.Device] {
				return fmt.Errorf("device %s is on two seats", s.Device)
			}
			devs[s.Device] = true
		}
		if s.Roll != "" {
			if !ValidRoll(s.Roll) {
				return fmt.Errorf("seat %s: roll number %q", s.ID, s.Roll)
			}
			if rolls[s.Roll] {
				return fmt.Errorf("roll number %s is on two seats", s.Roll)
			}
			rolls[s.Roll] = true
		}
		if s.ExtraMinutes < 0 || s.ExtraMinutes > 300 {
			return fmt.Errorf("seat %s: extra time is 0 to 300 minutes", s.ID)
		}
		if s.Row < 1 {
			s.Row = 1 + i/8
		}
		if s.Col < 1 {
			s.Col = 1 + i%8
		}
		if len(s.Name) > 80 {
			return fmt.Errorf("seat %s: the name is too long", s.ID)
		}
	}
	return nil
}

// Answer is a student's answer to one question.
type Answer struct {
	Choice *int   `json:"choice,omitempty"` // MCQ: index into the question's own (unshuffled) options
	Text   string `json:"text,omitempty"`   // numeric, short and practical answers
	Flag   bool   `json:"flag,omitempty"`   // marked for review
}

// Answered reports whether the student gave an answer.
func (a Answer) Answered() bool { return a.Choice != nil || strings.TrimSpace(a.Text) != "" }

// MaxAnswerBytes is the longest answer the server and the agent keep.
const MaxAnswerBytes = 32 << 10
