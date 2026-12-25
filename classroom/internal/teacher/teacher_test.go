package teacher

import (
	"strings"
	"testing"
)

func TestBankIsValid(t *testing.T) {
	for _, q := range Bank() {
		cp := q
		if msg := validateQuiz(&cp); msg != "" {
			t.Fatalf("%s: %s", q.ID, msg)
		}
		for _, x := range q.Questions {
			if x.TextHi == "" {
				t.Errorf("%s %s has no Hindi text", q.ID, x.ID)
			}
		}
	}
}

func TestValidateQuiz(t *testing.T) {
	bad := []Quiz{
		{Title: "", Questions: []Question{{Answer: "0"}}},
		{Title: "x"},
		{Title: "x", Questions: []Question{{Answer: "5"}}},
	}
	bad[2].Questions[0].Kind = "mcq"
	bad[2].Questions[0].Text = "q"
	for i := range bad {
		if validateQuiz(&bad[i]) == "" {
			t.Fatalf("quiz %d accepted", i)
		}
	}
	q := Quiz{Title: " Numbers ", Questions: []Question{{Answer: "१२"}}}
	q.Questions[0].Kind = "num"
	q.Questions[0].Text = "6 + 6"
	if msg := validateQuiz(&q); msg != "" || q.Title != "Numbers" {
		t.Fatal(msg, q.Title)
	}
	if !correct(q.Questions[0], "12") || !correct(q.Questions[0], " 12.0 ") || correct(q.Questions[0], "13") {
		t.Fatal("numeric compare")
	}
}

func TestNaturalLess(t *testing.T) {
	if !naturalLess("Lab PC 2", "Lab PC 10") || naturalLess("Lab PC 10", "Lab PC 2") {
		t.Fatal("natural order")
	}
}

func TestCSVInjection(t *testing.T) {
	out := string(csvBytes([][]string{{"=HYPERLINK(1)", "ok"}}))
	if !strings.Contains(out, "'=HYPERLINK") {
		t.Fatal(out)
	}
}

func TestSeqSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	s, err := New(Config{StateDir: dir, NoMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	var last uint64
	for i := 0; i < 1500; i++ {
		last = s.nextSeqLocked()
	}
	s.mu.Unlock()
	id := s.ClassID()
	s2, err := New(Config{StateDir: dir, NoMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	if s2.ClassID() != id {
		t.Fatal("class key changed")
	}
	s2.mu.Lock()
	defer s2.mu.Unlock()
	if n := s2.nextSeqLocked(); n <= last {
		t.Fatalf("sequence went back: %d after %d", n, last)
	}
}

func TestShowURL(t *testing.T) {
	for _, u := range []string{"/books/page?f=abc&p=1", "/coding/", "https://example.org/x"} {
		k := "url"
		if strings.HasPrefix(u, "/books/") {
			k = "book"
		}
		if !validShowURL(k, u) {
			t.Fatal(u)
		}
	}
	for _, u := range []string{"//evil.example/", "javascript:alert(1)", "file:///etc/passwd", ""} {
		if validShowURL("url", u) {
			t.Fatal(u)
		}
	}
}
