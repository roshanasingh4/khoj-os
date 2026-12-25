package main

import (
	"strings"
	"testing"
)

func heardOf(s string) []Heard {
	var out []Heard
	for i, w := range strings.Fields(s) {
		out = append(out, Heard{Word: w, Start: float64(i) * 0.5, End: float64(i)*0.5 + 0.4})
	}
	return out
}

func marks(t *testing.T, page, said string, final bool) Alignment {
	t.Helper()
	return Align(Tokenize(page), heardOf(said), final)
}

func TestAlignReadingCases(t *testing.T) {
	page := "The cat sat on the mat."
	cases := []struct {
		name, said    string
		final         bool
		want          string
		current, read int
	}{
		{"all right", "the cat sat on the mat", true, "cccccc", 6, 6},
		{"skip", "the cat on the mat", true, "ccsccc", 6, 6},
		{"misread", "the cat sat on the hat", true, "cccccm", 6, 6},
		{"misread with unknown", "the [unk] sat on the mat", true, "cmcccc", 6, 6},
		{"self-correction is not a mistake", "the cot the cat sat on the mat", true, "cccccc", 6, 6},
		{"repeating a line is not a mistake", "the cat sat the cat sat on the mat", true, "cccccc", 6, 6},
		{"stopping early leaves the rest pending", "the cat sat", true, "cccppp", 3, 3},
		{"noise at the start", "[unk] [unk] the cat sat on the mat", true, "cccccc", 6, 6},
		{"live: the word being read is not wrong yet", "the cat [unk]", false, "ccpppp", 2, 2},
		{"live: a skip shows once a later word is heard", "the cat on", false, "ccscpp", 4, 4},
		{"nothing heard", "", true, "pppppp", 0, 0},
		{"a later word is a skip ahead, not a misreading", "the cat mat", true, "ccsssc", 6, 6},
		{"a later word is a skip ahead, not the end", "cat on the mat", true, "scsccc", 6, 6},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := marks(t, page, c.said, c.final)
			if string(a.Marks) != c.want || a.Current != c.current || a.Read != c.read {
				t.Errorf("heard %q: marks %s current %d read %d, want %s %d %d", c.said, a.Marks, a.Current, a.Read, c.want, c.current, c.read)
			}
		})
	}
}

func TestAlignOOVWordsAreNeverWrong(t *testing.T) {
	tokens := Tokenize("Ravi saw a zebu today")
	tokens[3].OOV = true // the model has no "zebu"
	a := Align(tokens, heardOf("ravi saw a today"), true)
	if string(a.Marks) != "cccuc" {
		t.Errorf("marks %s, want cccuc", a.Marks)
	}
	a = Align(tokens, heardOf("ravi saw a [unk] today"), true)
	if string(a.Marks) != "cccuc" {
		t.Errorf("with unk: marks %s, want cccuc", a.Marks)
	}
}

func TestAlignHindi(t *testing.T) {
	page := "राजू ने आम खाया। आम मीठा था।"
	a := marks(t, page, "राजू ने आम खाया आम खट्टा था", true)
	if string(a.Marks) != "cccccmc" {
		t.Errorf("marks %s, want cccccmc", a.Marks)
	}
	// Nukta and candrabindu spellings match.
	a = marks(t, "ज़रूर आँख", "जरूर आंख", true)
	if string(a.Marks) != "cc" {
		t.Errorf("nukta: marks %s, want cc", a.Marks)
	}
}

func TestSummary(t *testing.T) {
	tokens := Tokenize("The cat sat on the mat.")
	heard := heardOf("the cat on the hat") // 5 words, 0.5 s apart: 0.0 to 2.4 s
	a := Align(tokens, heard, true)
	s := Summarise(tokens, heard, a, 3)
	if s.Words != 6 || s.Read != 6 || s.Correct != 4 || s.Misread != 1 || s.Skipped != 1 {
		t.Fatalf("summary %+v", s)
	}
	if len(s.Practice) != 2 || s.Practice[0] != 2 || s.Practice[1] != 5 {
		t.Errorf("practice %v, want [2 5]", s.Practice)
	}
	if s.Seconds != 2.4 || s.WCPM != 100 || s.Accuracy != 0.667 {
		t.Errorf("seconds %v wcpm %v accuracy %v, want 2.4 100 0.667", s.Seconds, s.WCPM, s.Accuracy)
	}
}

func TestSummaryWithoutTimesUsesAudioLength(t *testing.T) {
	tokens := Tokenize("one two three")
	heard := []Heard{{Word: "one"}, {Word: "two"}, {Word: "three"}}
	s := Summarise(tokens, heard, Align(tokens, heard, true), 6)
	if s.Seconds != 6 || s.WCPM != 30 {
		t.Errorf("seconds %v wcpm %v, want 6 30", s.Seconds, s.WCPM)
	}
}

func TestAlignLongPageIsFast(t *testing.T) {
	var page, said []string
	for i := 0; i < 300; i++ {
		page = append(page, "word")
		said = append(said, "word")
	}
	tokens := Tokenize(strings.Join(page, " "))
	heard := heardOf(strings.Join(said, " "))
	for i := 0; i < 20; i++ {
		Align(tokens, heard, false)
	}
}
