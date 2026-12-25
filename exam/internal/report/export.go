package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

// Meta names the exam on every export.
type Meta struct {
	School  string `json:"school"`
	Title   string `json:"title"`
	Class   string `json:"class"`
	Subject string `json:"subject"`
	Date    string `json:"date"`
	Exam    string `json:"exam"`
}

func csvBytes(rows [][]string) []byte {
	var b bytes.Buffer
	b.WriteString("\xef\xbb\xbf") // so spreadsheet programs read Hindi as UTF-8
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	for _, r := range rows {
		for i, c := range r {
			// A cell starting with = + - @ would run as a formula in a spreadsheet.
			if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) && !isNumber(c) {
				r[i] = "'" + c
			}
		}
		_ = w.Write(r)
	}
	w.Flush()
	return b.Bytes()
}

func isNumber(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func scoreCell(s Student, id string) string {
	if v, ok := s.Scores[id]; ok {
		return Num(v)
	}
	return "unmarked"
}

// ResultsCSV has one row per student and one column per question.
func ResultsCSV(r Report, qs []model.Question) []byte {
	head := []string{"roll", "name", "seat", "state", "submitted", "reason"}
	for _, q := range qs {
		head = append(head, q.ID)
	}
	head = append(head, "total", "max", "percent", "grade", "unmarked", "signature", "focus_lost", "events")
	rows := [][]string{head}
	for _, s := range r.Students {
		row := []string{s.Roll, s.Name, s.Seat, s.State, s.Submitted, s.Reason}
		for _, q := range qs {
			row = append(row, scoreCell(s, q.ID))
		}
		row = append(row, Num(s.Total), Num(s.Max), Num(s.Percent), s.Grade, fmt.Sprint(s.Unmarked), s.Signature,
			fmt.Sprint(s.FocusLost), fmt.Sprint(s.Events))
		rows = append(rows, row)
	}
	return csvBytes(rows)
}

// ItemsCSV is the item analysis.
func ItemsCSV(r Report) []byte {
	rows := [][]string{{"question", "type", "marks", "attempted", "mean", "difficulty", "discrimination", "flag", "option_counts", "text"}}
	for _, it := range r.Items {
		oc := make([]string, len(it.OptionCounts))
		for i, c := range it.OptionCounts {
			oc[i] = fmt.Sprintf("%c:%d", 'A'+i, c)
		}
		rows = append(rows, []string{it.ID, it.Type, Num(it.Marks), fmt.Sprint(it.Attempted), Num(it.Mean),
			Num(it.Difficulty), Num(it.Discrimination), it.Flag, strings.Join(oc, " "), it.Text})
	}
	return csvBytes(rows)
}

// Sections in mark sheet order.
var Sections = []struct{ Type, Label string }{
	{model.MCQ, "Objective (MCQ)"}, {model.Numeric, "Numeric"}, {model.Short, "Short answer"}, {model.Practical, "Practical"},
}

func usedSections(qs []model.Question) []int {
	var out []int
	for i, s := range Sections {
		for _, q := range qs {
			if q.Type == s.Type {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// MarksheetCSV is the mark sheet in the layout of a school marks register:
// serial number, roll number, name, marks by section, total, maximum,
// percentage, grade, pass or fail, and a column for the teacher's initials.
func MarksheetCSV(r Report, qs []model.Question, m Meta) []byte {
	secs := usedSections(qs)
	secMax := map[string]float64{}
	for _, q := range qs {
		secMax[q.Type] += q.Marks
	}
	rows := [][]string{
		{"School", m.School}, {"Examination", m.Title}, {"Class", m.Class}, {"Subject", m.Subject}, {"Date", m.Date}, {},
	}
	head := []string{"S. No.", "Roll No.", "Name of the student"}
	for _, i := range secs {
		head = append(head, fmt.Sprintf("%s (%s)", Sections[i].Label, Num(secMax[Sections[i].Type])))
	}
	head = append(head, "Total", "Max. marks", "Percentage", "Grade", "Result", "Remarks", "Teacher's initials")
	rows = append(rows, head)
	for n, s := range r.Students {
		row := []string{fmt.Sprint(n + 1), s.Roll, s.Name}
		for _, i := range secs {
			row = append(row, Num(s.Sections[Sections[i].Type]))
		}
		row = append(row, Num(s.Total), Num(s.Max), Num(s.Percent), s.Grade, result(s), remarks(s), "")
		rows = append(rows, row)
	}
	rows = append(rows, []string{}, []string{"Students", fmt.Sprint(r.Class.Students), "Sat", fmt.Sprint(r.Class.Sat),
		"Passed", fmt.Sprint(r.Class.Passed), "Mean %", Num(r.Class.Mean)})
	rows = append(rows, []string{}, []string{"Signature of the examiner", "", "", "Signature of the principal"})
	return csvBytes(rows)
}

func result(s Student) string {
	switch {
	case s.State == "waiting":
		return "Absent"
	case s.Unmarked > 0:
		return "Pending"
	case s.Percent >= PassPercent:
		return "Pass"
	default:
		return "Fail"
	}
}

func remarks(s Student) string {
	var r []string
	if s.Unmarked > 0 {
		r = append(r, fmt.Sprintf("%d answers to mark", s.Unmarked))
	}
	if s.Signature != "ok" && s.State != "waiting" {
		r = append(r, "signature "+s.Signature)
	}
	return strings.Join(r, "; ")
}

func metaHead(m Meta, what string) func(*PDF) {
	return func(p *PDF) {
		y := p.H - Margin
		p.Text(Margin, y-4, 15, true, m.Title)
		p.Text(p.W-Margin-200, y-4, 9, false, Fit(m.School, 200, 9))
		p.Text(Margin, y-22, 9.5, false, fmt.Sprintf("%s   Class: %s   Subject: %s   Date: %s   Exam: %s", what, m.Class, m.Subject, m.Date, m.Exam))
		p.Line(Margin, y-30, p.W-Margin, y-30, 0.8, 0.2)
		p.Text(Margin, Margin-14, 7.5, false, fmt.Sprintf("Khoj OS exam server. Page %d.", len(p.pages)))
		p.SetY(y - 50)
	}
}

// ResultsPDF is the class result list with the summary.
func ResultsPDF(r Report, m Meta) []byte {
	p := NewPDF(metaHead(m, "Results"))
	c := r.Class
	p.Text(Margin, p.Y(), 10, false, fmt.Sprintf("Students %d   Sat %d   Passed %d   Mean %s%%   Median %s%%   Highest %s%%   Lowest %s%%   Answers to mark %d",
		c.Students, c.Sat, c.Passed, Num(c.Mean), Num(c.Median), Num(c.High), Num(c.Low), c.Unmarked))
	p.SetY(p.Y() - 22)
	rows := [][]string{}
	for _, s := range r.Students {
		rows = append(rows, []string{s.Roll, s.Name, s.Seat, s.State, Num(s.Total), Num(s.Max), Num(s.Percent), s.Grade,
			fmt.Sprint(s.Unmarked), s.Signature, fmt.Sprint(s.FocusLost)})
	}
	p.Table([]string{"Roll", "Name", "Seat", "State", "Total", "Max", "%", "Grade", "To mark", "Signature", "Focus lost"},
		[]float64{70, 200, 50, 80, 50, 45, 45, 45, 55, 70, 60}, "lllrrrrlrlr", rows, 9)
	p.SetY(p.Y() - 18)
	p.Need(80)
	p.Text(Margin, p.Y(), 11, true, "Question analysis")
	p.SetY(p.Y() - 18)
	rows = rows[:0]
	for _, it := range r.Items {
		rows = append(rows, []string{it.ID, it.Type, Num(it.Marks), fmt.Sprint(it.Attempted), Num(it.Difficulty), Num(it.Discrimination), it.Flag, it.Text})
	}
	p.Table([]string{"Question", "Type", "Marks", "Attempted", "Difficulty", "Discrimination", "Flag", "Text"},
		[]float64{70, 60, 40, 55, 55, 75, 95, 320}, "llrrrrll", rows, 8.5)
	return p.Bytes()
}

// MarksheetPDF is the register mark sheet.
func MarksheetPDF(r Report, qs []model.Question, m Meta) []byte {
	p := NewPDF(metaHead(m, "Mark sheet"))
	secs := usedSections(qs)
	cols := []string{"S. No.", "Roll No.", "Name of the student"}
	widths := []float64{40, 65, 190}
	align := "lll"
	for _, i := range secs {
		cols = append(cols, Sections[i].Label)
		widths = append(widths, 70)
		align += "r"
	}
	cols = append(cols, "Total", "Max", "%", "Grade", "Result", "Initials")
	widths = append(widths, 45, 40, 40, 40, 55, 60)
	align += "rrrrll"
	rows := [][]string{}
	for n, s := range r.Students {
		row := []string{fmt.Sprint(n + 1), s.Roll, s.Name}
		for _, i := range secs {
			row = append(row, Num(s.Sections[Sections[i].Type]))
		}
		row = append(row, Num(s.Total), Num(s.Max), Num(s.Percent), s.Grade, result(s), "")
		rows = append(rows, row)
	}
	p.Table(cols, widths, align, rows, 9.5)
	p.Need(70)
	y := p.Y() - 50
	p.Line(Margin, y, Margin+180, y, 0.6, 0)
	p.Line(p.W-Margin-180, y, p.W-Margin, y, 0.6, 0)
	p.Text(Margin, y-12, 9, false, "Signature of the examiner")
	p.Text(p.W-Margin-180, y-12, 9, false, "Signature of the principal")
	return p.Bytes()
}
