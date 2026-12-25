package main

import (
	"reflect"
	"testing"
)

func shows(ts []Token) []string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Show)
	}
	return out
}

func keys(ts []Token) []string {
	var out []string
	for _, t := range ts {
		out = append(out, t.Key)
	}
	return out
}

func TestTokenize(t *testing.T) {
	cases := []struct {
		text        string
		show, key   []string
		breakAfter0 bool
	}{
		{"\"Hello,\" said Ravi.", []string{"\"Hello,\"", "said", "Ravi."}, []string{"hello", "said", "ravi"}, false},
		{"आलू-मालू-कालू आए।", []string{"आलू-", "मालू-", "कालू", "आए।"}, []string{"आलू", "मालू", "कालू", "आए"}, false},
		{"Don’t go - wait!", []string{"Don’t", "go -", "wait!"}, []string{"don't", "go", "wait"}, false},
		{"one\ntwo", []string{"one", "two"}, []string{"one", "two"}, true},
		{"well-known 10", []string{"well-", "known", "10"}, []string{"well", "known", "10"}, false},
	}
	for _, c := range cases {
		ts := Tokenize(c.text)
		if !reflect.DeepEqual(shows(ts), c.show) || !reflect.DeepEqual(keys(ts), c.key) {
			t.Errorf("%q: show %q keys %q, want %q %q", c.text, shows(ts), keys(ts), c.show, c.key)
			continue
		}
		if ts[0].Break != c.breakAfter0 {
			t.Errorf("%q: break after the first word %v, want %v", c.text, ts[0].Break, c.breakAfter0)
		}
	}
	if ts := Tokenize(" ... ! "); ts != nil {
		t.Errorf("punctuation only: %+v", ts)
	}
}

func TestNormAndVariants(t *testing.T) {
	if Norm("ज़रूर") != Norm("जरूर") || Norm("आँख") != Norm("आंख") {
		t.Error("nukta and candrabindu should not matter")
	}
	if Norm("\u095Bरूर") != Norm("जरूर") {
		t.Error("precomposed nukta letters should match")
	}
	v := Variants("ज़रूर")
	if len(v) < 2 || v[1] != "जरूर" {
		t.Errorf("variants %q", v)
	}
}

func TestLetterAlts(t *testing.T) {
	if got := LetterAlts("en", "B"); !reflect.DeepEqual(got, []string{"b", "bee", "be"}) {
		t.Errorf("en B: %q", got)
	}
	if got := LetterAlts("hi", "क"); !reflect.DeepEqual(got, []string{"क", "का"}) {
		t.Errorf("hi क: %q", got)
	}
	if got := LetterAlts("hi", "अ"); !reflect.DeepEqual(got, []string{"अ"}) {
		t.Errorf("hi अ: %q", got)
	}
	if got := LetterAlts("ta", "க"); !reflect.DeepEqual(got, []string{"க", "கா"}) {
		t.Errorf("ta க: %q", got)
	}
}

func TestGrammarMarksUnknownWords(t *testing.T) {
	tokens := Tokenize("the zebu ran")
	g := grammarFor("en", tokens, false, func(w string) bool { return w != "zebu" })
	if !tokens[1].OOV || tokens[0].OOV || tokens[2].OOV {
		t.Errorf("OOV flags: %+v", tokens)
	}
	if !reflect.DeepEqual(g, []string{"the", "ran", UnknownWord}) {
		t.Errorf("grammar %q", g)
	}
	// Letters are heard by their names; only names the model has go into the grammar.
	letters := Tokenize("a b")
	g = grammarFor("en", letters, true, func(w string) bool { return w != "ay" })
	if !reflect.DeepEqual(g, []string{"a", "b", "bee", "be", UnknownWord}) {
		t.Errorf("letters grammar %q", g)
	}
	if !letters[1].matches("bee") || letters[0].matches("bee") {
		t.Error("b should match bee")
	}
}
