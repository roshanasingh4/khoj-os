package model

import "testing"

func TestProfileValidate(t *testing.T) {
	p := DefaultProfile()
	p.ID, p.Name = "t", Text{En: "T"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*Profile){
		"bad app":       func(p *Profile) { p.Apps = []string{"khoj-tutor"} },
		"bad site":      func(p *Profile) { p.Internet = Internet{Mode: "allowlist", Sites: []string{"http://x.org/a"}} },
		"bad layout":    func(p *Profile) { p.Nav.Layout = "scroll" },
		"no duration":   func(p *Profile) { p.Timing.DurationMinutes = 0 },
		"bad autosave":  func(p *Profile) { p.AutosaveSeconds = 600 },
		"bad results":   func(p *Profile) { p.Results = "sometimes" },
		"bad calc":      func(p *Profile) { p.Calculator = "graphing" },
		"bad id":        func(p *Profile) { p.ID = "../x" },
		"bad on_disc":   func(p *Profile) { p.OnDisconnect = "stop" },
		"bad language":  func(p *Profile) { p.Language = "fr" },
		"too long exam": func(p *Profile) { p.Timing.DurationMinutes = 100000 },
	}
	for name, f := range cases {
		q := DefaultProfile()
		q.ID, q.Name = "t", Text{En: "T"}
		f(&q)
		if q.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	q := DefaultProfile()
	q.ID, q.Name = "t", Text{En: "T"}
	q.Internet = Internet{Mode: "allowlist", Sites: []string{"*.wikipedia.org", "ncert.nic.in"}}
	if err := q.Validate(); err != nil {
		t.Errorf("allowlist: %v", err)
	}
}

func TestQuestionValidate(t *testing.T) {
	one := 1
	ok := Question{ID: "a", Type: MCQ, Text: Text{En: "x"}, Options: []Text{{En: "a"}, {En: "b"}}, Correct: &one, Marks: 1}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := ok
	five := 5
	bad.Correct = &five
	if bad.Validate() == nil {
		t.Error("correct out of range")
	}
	bad = ok
	bad.Image = "../../etc/passwd"
	if bad.Validate() == nil {
		t.Error("image path accepted")
	}
}

func TestRoll(t *testing.T) {
	for _, r := range []string{"1001", "10A/23", "KL-2027-0042"} {
		if !ValidRoll(r) {
			t.Errorf("%q refused", r)
		}
	}
	for _, r := range []string{"", "a b", "<script>", "1234567890123456789012345"} {
		if ValidRoll(r) {
			t.Errorf("%q accepted", r)
		}
	}
}
