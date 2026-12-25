package report

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

func ip(i int) *int             { return &i }
func fp(f float64) *float64     { return &f }
func choice(i int) model.Answer { return model.Answer{Choice: &i} }

func paper() []model.Question {
	return []model.Question{
		{ID: "easy", Type: model.MCQ, Text: model.Text{En: "Easy"}, Options: []model.Text{{En: "a"}, {En: "b"}}, Correct: ip(0), Marks: 1, Negative: 0.25},
		{ID: "good", Type: model.MCQ, Text: model.Text{En: "Separates"}, Options: []model.Text{{En: "a"}, {En: "b"}}, Correct: ip(1), Marks: 1},
		{ID: "num", Type: model.Numeric, Text: model.Text{En: "pi"}, Value: fp(3.14), Tolerance: 0.01, Marks: 2},
		{ID: "prac", Type: model.Practical, Text: model.Text{En: "Program"}, Marks: 4},
	}
}

func TestScore(t *testing.T) {
	qs := paper()
	if s, ok := Score(qs[0], choice(1), nil, true); !ok || s != -0.25 {
		t.Errorf("negative: %v", s)
	}
	if s, _ := Score(qs[0], choice(1), nil, false); s != 0 {
		t.Errorf("no negative: %v", s)
	}
	if s, _ := Score(qs[2], model.Answer{Text: " 3.145 "}, nil, false); s != 2 {
		t.Errorf("tolerance: %v", s)
	}
	if _, ok := Score(qs[3], model.Answer{Text: "print(1)"}, nil, false); ok {
		t.Error("practical marked without a teacher")
	}
	if s, ok := Score(qs[3], model.Answer{Text: "x"}, &Mark{Score: 3}, false); !ok || s != 3 {
		t.Error("teacher mark")
	}
}

func TestItemAnalysis(t *testing.T) {
	qs := paper()
	var in []Input
	// Ten students: everyone gets "easy"; only the strong ones get "good" and "num".
	for i := 0; i < 10; i++ {
		a := map[string]model.Answer{"easy": choice(0), "good": choice(0), "num": {Text: "1"}, "prac": {Text: "code"}}
		m := map[string]*Mark{"prac": {Score: float64(i % 5)}}
		if i >= 6 {
			a["good"], a["num"] = choice(1), model.Answer{Text: "3.14"}
			m["prac"].Score = 4
		}
		in = append(in, Input{Roll: fmt.Sprint(100 + i), State: "submitted", Signature: "ok", Answers: a, Marks: m})
	}
	in = append(in, Input{Roll: "200", State: "waiting", Signature: "missing"})
	r := Build(qs, in, false, "cbse")
	if r.Class.Students != 11 || r.Class.Sat != 10 {
		t.Fatalf("class: %+v", r.Class)
	}
	items := map[string]Item{}
	for _, it := range r.Items {
		items[it.ID] = it
	}
	if items["easy"].Difficulty != 1 || items["easy"].Flag != "too_easy" {
		t.Errorf("easy: %+v", items["easy"])
	}
	if items["good"].Discrimination < 0.9 || items["good"].Flag != "" {
		t.Errorf("good: %+v", items["good"])
	}
	if c := items["good"].OptionCounts; c[0] != 6 || c[1] != 4 {
		t.Errorf("option counts %v", c)
	}
	top := r.Students[9]
	if top.Roll != "109" || top.Total != 8 || top.Percent != 100 || top.Grade != "A1" {
		t.Errorf("top: %+v", top)
	}
	for _, g := range []struct {
		s   string
		pct float64
		out string
	}{{"cbse", 32.9, "E"}, {"cbse", 91, "A1"}, {"kerala", 90, "A+"}, {"none", 50, ""}} {
		if got := Grade(g.s, g.pct); got != g.out {
			t.Errorf("Grade(%s, %v) = %q, want %q", g.s, g.pct, got, g.out)
		}
	}

	m := Meta{School: "GHSS", Title: "Unit test", Class: "10", Subject: "IT", Date: "01-03-2027", Exam: "e1"}
	csv := string(MarksheetCSV(r, qs, m))
	if !strings.HasPrefix(csv, "\ufeff") || !strings.Contains(csv, "Roll No.") || !strings.Contains(csv, "Absent") {
		t.Errorf("mark sheet: %s", csv)
	}
	for _, b := range [][]byte{ResultsPDF(r, m), MarksheetPDF(r, qs, m)} {
		if !bytes.HasPrefix(b, []byte("%PDF-1.4")) || !bytes.HasSuffix(bytes.TrimSpace(b), []byte("%%EOF")) {
			t.Error("not a PDF")
		}
	}
}

func TestCSVGuard(t *testing.T) {
	out := string(csvBytes([][]string{{"=HYPERLINK(\"x\")", "-3", "@a", "ok"}}))
	if !strings.Contains(out, "'=HYPERLINK") || !strings.Contains(out, ",-3,") || !strings.Contains(out, "'@a") {
		t.Errorf("guard: %q", out)
	}
}

func TestPDFString(t *testing.T) {
	if got := pdfString("a(b)\\c"); got != `a\(b\)\\c` {
		t.Errorf("%q", got)
	}
}
