package i18n

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestChain(t *testing.T) {
	cases := []struct {
		loc  string
		fb   map[string]string
		want []string
	}{
		{"mr", nil, []string{"mr", "hi", "en"}},
		{"ta_IN.UTF-8", nil, []string{"ta", "en"}},
		{"hi-IN", nil, []string{"hi", "en"}},
		{"en", nil, []string{"en"}},
		{"xx", nil, []string{"en"}},
		{"ta", map[string]string{"*": "hi"}, []string{"ta", "hi", "en"}},
		{"mr", map[string]string{"mr": "en"}, []string{"mr", "en"}},
		{"hi", map[string]string{"*": "hi"}, []string{"hi", "en"}},
	}
	for _, c := range cases {
		if got := Chain(c.loc, c.fb); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Chain(%q, %v) = %v, want %v", c.loc, c.fb, got, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	plural := "{count, plural, =0 {No books} one {# book} other {# books}}"
	cases := []struct {
		loc, msg string
		args     Args
		want     string
	}{
		{"en", "Hello, {name}!", Args{"name": "Asha"}, "Hello, Asha!"},
		{"en", plural, Args{"count": 0}, "No books"},
		{"en", plural, Args{"count": 1}, "1 book"},
		{"en", plural, Args{"count": 123456}, "1,23,456 books"},
		{"hi", "{n, plural, one {# किताब} other {# किताबें}}", Args{"n": 1}, "1 किताब"},
		{"hi", "{n, plural, one {# किताब} other {# किताबें}}", Args{"n": 2}, "2 किताबें"},
		{"en", "{g, select, female {She} male {He} other {They}} left", Args{"g": "female"}, "She left"},
		{"en", "{g, select, female {She} male {He} other {They}} left", nil, "They left"},
		{"en", "It''s '{literal}'", nil, "It's {literal}"},
		{"en", "don't", nil, "don't"},
		{"en", "{n, number, percent}", Args{"n": 0.25}, "25%"},
		{"en", "{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}", Args{"n": 22}, "22nd"},
		{"en", "{n, plural, other {{g, select, other {# x}}}}", Args{"n": 3}, "3 x"},
	}
	for _, c := range cases {
		if got := Format(c.loc, c.msg, c.args); got != c.want {
			t.Errorf("Format(%q, %q) = %q, want %q", c.loc, c.msg, got, c.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, m := range []string{"{", "}", "{n, plural, one {x}}", "{n, bogus}", "{n, select, other {x}"} {
		if _, err := Parse(m); err == nil {
			t.Errorf("Parse(%q) accepted bad syntax", m)
		}
	}
}

func TestPlaceholders(t *testing.T) {
	got, err := Placeholders("{name} has {count, plural, one {# book} other {# books}}")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"name": {"arg"}, "count": {"plural"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestBundle(t *testing.T) {
	fsys := fstest.MapFS{
		"i18n/en.json": {Data: []byte(`{"@meta": {"component": "test"}, "hi": "Hello", "only.en": "English only", "n": "{n} left"}`)},
		"i18n/hi.json": {Data: []byte(`{"hi": "नमस्ते", "n": "{n} बचे"}`)},
		"i18n/mr.json": {Data: []byte(`{"n": "{n} उरले"}`)},
	}
	b, err := Load(fsys, "i18n", Options{Fallback: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	l := b.For("mr_IN.UTF-8")
	if got := l.T("hi"); got != "नमस्ते" {
		t.Errorf("mr falls back to hi: got %q", got)
	}
	if got := l.T("n", Args{"n": 3}); got != "3 उरले" {
		t.Errorf("got %q", got)
	}
	if got := l.T("only.en"); got != "English only" {
		t.Errorf("got %q", got)
	}
	if got := l.T("missing"); got != "missing" {
		t.Errorf("got %q", got)
	}
	if got := b.For("ta").T("hi"); got != "Hello" {
		t.Errorf("ta falls back to en: got %q", got)
	}
	if !reflect.DeepEqual(b.Locales(), []string{"en", "hi", "mr"}) {
		t.Errorf("Locales = %v", b.Locales())
	}
	if _, err := Load(fstest.MapFS{"i18n/en.json": {Data: []byte(`{"x": "{n, plural, one {a}}"}`)}}, "i18n", Options{}); err == nil {
		t.Error("bad ICU accepted")
	}
}

func TestNegotiate(t *testing.T) {
	if got := Negotiate("fr;q=0.9, ta-IN;q=0.8, hi;q=0.5", ""); got != "ta" {
		t.Errorf("got %q", got)
	}
	if got := Negotiate("ta", "kn"); got != "kn" {
		t.Errorf("saved choice wins: got %q", got)
	}
	if got := Negotiate("", ""); got != "en" {
		t.Errorf("got %q", got)
	}
}

func TestPlural(t *testing.T) {
	for _, c := range []struct {
		loc  string
		n    float64
		want string
	}{{"en", 0, "other"}, {"hi", 0, "one"}, {"bn", 0, "one"}, {"mr", 0, "other"}, {"ta", 1, "one"}, {"kn", 2, "other"}} {
		if got := PluralCategory(c.loc, c.n); got != c.want {
			t.Errorf("PluralCategory(%s, %v) = %s, want %s", c.loc, c.n, got, c.want)
		}
	}
}
