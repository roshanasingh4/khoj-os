// Package bank imports questions from CSV, JSON or a simple Markdown format.
//
// CSV (UTF-8, first row is the header; columns in any order, unknown columns ignored):
//
//	id,type,class,subject,chapter,marks,negative,text_en,text_hi,
//	option1_en,option1_hi,... option8_en,option8_hi,answer,tolerance,image,rubric,starter
//
// answer is the correct option's letter (A to H) or number (1 to 8) for mcq,
// and the number for numeric. rubric is "text | marks" lines joined with ";".
//
// JSON: {"questions": [Question, ...]} or a bare array.
//
// Markdown: one question per "## " heading (the heading is the id, or empty):
//
//	## py-01
//	type: mcq
//	class: 10
//	subject: IT
//	chapter: Python
//	marks: 1
//	en: Which keyword starts a loop?
//	hi: कौन-सा शब्द लूप शुरू करता है?
//	- [ ] if | अगर
//	- [x] for | for
//	answer: 42          (numeric)
//	tolerance: 0.5
//	rubric: Correct output | 2
//	image: <sha256>.png
//	starter: ```  ...lines...  ```
package bank

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/exam/internal/model"
)

// Problem is a line that could not be imported.
type Problem struct {
	Line int    `json:"line"`
	Msg  string `json:"msg"`
}

// MaxBytes is the largest import accepted.
const MaxBytes = 4 << 20

// Parse reads questions in the given format ("csv", "json" or "md").
// Questions with problems are left out and reported.
func Parse(format string, data []byte, mkID func(n int) string) ([]model.Question, []Problem) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !utf8.Valid(data) {
		return nil, []Problem{{0, "the file is not UTF-8 text"}}
	}
	var qs []model.Question
	var lines []int
	var probs []Problem
	switch format {
	case "csv":
		qs, lines, probs = parseCSV(data)
	case "json":
		qs, lines, probs = parseJSON(data)
	case "md", "markdown":
		qs, lines, probs = parseMD(data)
	default:
		return nil, []Problem{{0, `format is "csv", "json" or "md"`}}
	}
	var out []model.Question
	seen := map[string]bool{}
	for i := range qs {
		q := qs[i]
		if q.ID == "" {
			q.ID = mkID(len(out) + 1)
		}
		if err := q.Validate(); err != nil {
			probs = append(probs, Problem{lines[i], err.Error()})
			continue
		}
		if seen[q.ID] {
			probs = append(probs, Problem{lines[i], "id " + q.ID + " is used twice in this file"})
			continue
		}
		seen[q.ID] = true
		out = append(out, q)
	}
	return out, probs
}

func parseJSON(data []byte) ([]model.Question, []int, []Problem) {
	var wrap struct {
		Questions []model.Question `json:"questions"`
	}
	trim := bytes.TrimSpace(data)
	var err error
	if len(trim) > 0 && trim[0] == '[' {
		err = json.Unmarshal(trim, &wrap.Questions)
	} else {
		err = json.Unmarshal(trim, &wrap)
	}
	if err != nil {
		return nil, nil, []Problem{{0, "JSON: " + err.Error()}}
	}
	lines := make([]int, len(wrap.Questions))
	for i := range lines {
		lines[i] = i + 1 // the question's position
	}
	return wrap.Questions, lines, nil
}

func parseCSV(data []byte) ([]model.Question, []int, []Problem) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	head, err := r.Read()
	if err != nil {
		return nil, nil, []Problem{{1, "CSV: no header row"}}
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	var qs []model.Question
	var lines []int
	var probs []Problem
	for n := 2; ; n++ {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			probs = append(probs, Problem{n, "CSV: " + err.Error()})
			continue
		}
		get := func(k string) string {
			if i, ok := col[k]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		if strings.Join(rec, "") == "" {
			continue
		}
		q := model.Question{ID: get("id"), Type: strings.ToLower(get("type")), Text: model.Text{En: get("text_en"), Hi: get("text_hi")}, Image: get("image"), Starter: get("starter")}
		q.Tags = model.Tags{Subject: get("subject"), Chapter: get("chapter")}
		if q.Type == "" {
			q.Type = model.MCQ
		}
		var perr error
		if s := get("class"); s != "" {
			q.Tags.Class, perr = strconv.Atoi(s)
		}
		q.Marks, perr = num(get("marks"), 1, perr)
		q.Negative, perr = num(get("negative"), 0, perr)
		q.Tolerance, perr = num(get("tolerance"), 0, perr)
		for i := 1; i <= 8; i++ {
			o := model.Text{En: get(fmt.Sprintf("option%d_en", i)), Hi: get(fmt.Sprintf("option%d_hi", i))}
			if o.Empty() {
				if c := get(fmt.Sprintf("option%d", i)); c != "" {
					o.En = c
				}
			}
			if !o.Empty() {
				q.Options = append(q.Options, o)
			}
		}
		if perr == nil {
			perr = setAnswer(&q, get("answer"))
		}
		if rub := get("rubric"); rub != "" && perr == nil {
			q.Rubric, perr = parseRubric(strings.Split(rub, ";"))
		}
		if perr != nil {
			probs = append(probs, Problem{n, perr.Error()})
			continue
		}
		qs = append(qs, q)
		lines = append(lines, n)
	}
	return qs, lines, probs
}

func num(s string, def float64, prev error) (float64, error) {
	if prev != nil {
		return 0, prev
	}
	if s == "" {
		return def, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	return v, nil
}

// setAnswer reads "B", "2" (mcq) or "3.14" (numeric).
func setAnswer(q *model.Question, a string) error {
	a = strings.TrimSpace(a)
	if a == "" {
		return nil
	}
	switch q.Type {
	case model.MCQ:
		var idx int
		if len(a) == 1 && a[0] >= 'A' && a[0] <= 'H' {
			idx = int(a[0] - 'A')
		} else if len(a) == 1 && a[0] >= 'a' && a[0] <= 'h' {
			idx = int(a[0] - 'a')
		} else if n, err := strconv.Atoi(a); err == nil {
			idx = n - 1
		} else {
			return fmt.Errorf("answer %q: use the option's letter (A to H) or number", a)
		}
		q.Correct = &idx
	case model.Numeric:
		v, err := strconv.ParseFloat(a, 64)
		if err != nil {
			return fmt.Errorf("answer %q is not a number", a)
		}
		q.Value = &v
	}
	return nil
}

func parseRubric(parts []string) ([]model.RubricItem, error) {
	var out []model.RubricItem
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		i := strings.LastIndex(p, "|")
		if i < 0 {
			return nil, fmt.Errorf("rubric line %q: write it as \"text | marks\"", p)
		}
		m, err := strconv.ParseFloat(strings.TrimSpace(p[i+1:]), 64)
		if err != nil {
			return nil, fmt.Errorf("rubric line %q: the marks are not a number", p)
		}
		text := strings.TrimSpace(p[:i])
		t := model.Text{En: text}
		if en, hi, ok := strings.Cut(text, " / "); ok {
			t = model.Text{En: strings.TrimSpace(en), Hi: strings.TrimSpace(hi)}
		}
		out = append(out, model.RubricItem{Text: t, Marks: m})
	}
	return out, nil
}

func parseMD(data []byte) ([]model.Question, []int, []Problem) {
	var qs []model.Question
	var lines []int
	var probs []Problem
	var cur *model.Question
	var curErr error
	start := 0
	inCode := false
	var code []string
	flush := func() {
		if cur == nil {
			return
		}
		if curErr != nil {
			probs = append(probs, Problem{start, curErr.Error()})
		} else {
			if cur.Type == "" {
				cur.Type = model.MCQ
				if len(cur.Options) == 0 {
					cur.Type = model.Short
				}
			}
			qs = append(qs, *cur)
			lines = append(lines, start)
		}
		cur, curErr = nil, nil
	}
	var answer string
	for n, line := range strings.Split(string(data), "\n") {
		n++
		line = strings.TrimRight(line, "\r")
		if inCode {
			if strings.TrimSpace(line) == "```" {
				inCode = false
				if cur != nil {
					cur.Starter = strings.Join(code, "\n")
				}
				code = nil
				continue
			}
			code = append(code, line)
			continue
		}
		if h, ok := strings.CutPrefix(line, "## "); ok {
			if cur != nil && curErr == nil && answer != "" {
				curErr = setAnswer(cur, answer)
			}
			flush()
			answer = ""
			cur = &model.Question{ID: strings.TrimSpace(h), Marks: 1}
			start = n
			continue
		}
		if cur == nil || curErr != nil {
			continue
		}
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "<!--") {
			continue
		}
		if rest, ok := strings.CutPrefix(t, "- ["); ok && len(rest) >= 2 && rest[1] == ']' {
			opt := strings.TrimSpace(rest[2:])
			o := model.Text{En: opt}
			if en, hi, ok := strings.Cut(opt, " | "); ok {
				o = model.Text{En: strings.TrimSpace(en), Hi: strings.TrimSpace(hi)}
			}
			if rest[0] == 'x' || rest[0] == 'X' {
				if cur.Correct != nil {
					curErr = fmt.Errorf("line %d: only one option can be marked [x]", n)
					continue
				}
				idx := len(cur.Options)
				cur.Correct = &idx
			}
			cur.Options = append(cur.Options, o)
			continue
		}
		if strings.HasPrefix(t, "```") {
			inCode = true // the starter code, on the lines after "starter:"
			continue
		}
		k, v, ok := strings.Cut(t, ":")
		if !ok {
			curErr = fmt.Errorf("line %d: expected \"key: value\", an option \"- [ ] ...\", or a new \"## \" question", n)
			continue
		}
		v = strings.TrimSpace(v)
		var err error
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "type":
			cur.Type = strings.ToLower(v)
		case "class":
			cur.Tags.Class, err = strconv.Atoi(v)
		case "subject":
			cur.Tags.Subject = v
		case "chapter":
			cur.Tags.Chapter = v
		case "marks":
			cur.Marks, err = num(v, 1, nil)
		case "negative":
			cur.Negative, err = num(v, 0, nil)
		case "tolerance":
			cur.Tolerance, err = num(v, 0, nil)
		case "en":
			cur.Text.En = join(cur.Text.En, v)
		case "hi":
			cur.Text.Hi = join(cur.Text.Hi, v)
		case "image":
			cur.Image = v
		case "answer":
			answer = v
		case "rubric":
			var r []model.RubricItem
			r, err = parseRubric([]string{v})
			cur.Rubric = append(cur.Rubric, r...)
		case "starter":
			if v == "```" || strings.HasPrefix(v, "```") {
				inCode = true
			} else {
				cur.Starter = v
			}
		default:
			err = fmt.Errorf("line %d: unknown key %q", n, k)
		}
		if err != nil {
			curErr = fmt.Errorf("line %d: %v", n, err)
		}
	}
	if cur != nil && curErr == nil && answer != "" {
		curErr = setAnswer(cur, answer)
	}
	flush()
	return qs, lines, probs
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	return a + "\n" + b
}
