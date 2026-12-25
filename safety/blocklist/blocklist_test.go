package blocklist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Example.COM.":   "example.com",
		"*.bet.example":  "bet.example",
		".casino.test":   "casino.test",
		"localhost":      "",
		"0.0.0.0":        "",
		"10.1.2.3":       "",
		"bad_-.com":      "",
		"-lead.com":      "",
		"हिंदी.भारत":     "",
		"xn--h2brj9c.in": "xn--h2brj9c.in",
		"a..b":           "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCompact(t *testing.T) {
	got := Compact([]string{"b.example.com", "example.com", "z.test", "example.com", "a.z.test", "other.org"})
	want := []string{"example.com", "other.org", "z.test"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Compact = %v, want %v", got, want)
	}
}

func writeSet(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	m := Manifest{Schema: Schema, Version: "2026.12.25", Categories: map[string]FileInfo{}}
	add := func(cat string, ds ...string) {
		fi, err := WriteList(dir, cat+".txt", []string{"test " + cat}, Compact(ds))
		if err != nil {
			t.Fatal(err)
		}
		m.Categories[cat] = fi
	}
	add("gambling", "bet.example", "casino.test", "1xbet.example")
	add("adult", "adult.example", "casino.test")
	add("phishing", "scholarship-gov.example")
	fi, err := WriteList(dir, "allow.txt", nil, []string{"gov.in", "ok.adult.example"})
	if err != nil {
		t.Fatal(err)
	}
	m.Allow = &fi
	b, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLookup(t *testing.T) {
	s, err := Load(writeSet(t))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"bet.example":                   "gambling",
		"www.BET.example.":              "gambling",
		"notbet.example":                "",
		"casino.test":                   "gambling", // gambling is checked before adult
		"m.adult.example":               "adult",
		"ok.adult.example":              "", // allow wins
		"x.ok.adult.example":            "",
		"scholarship-gov.example":       "phishing",
		"scholarships.gov.in":           "",
		"example":                       "",
		"":                              "",
		"1.2.3.4":                       "",
		"deep.sub.domain.1xbet.example": "gambling",
	}
	for in, want := range cases {
		if got := s.Lookup(in); got != want {
			t.Errorf("Lookup(%q) = %q, want %q", in, got, want)
		}
	}
	if s.Len("gambling") != 3 || s.Len("adult") != 2 || s.Len("malware") != 0 {
		t.Errorf("Len: gambling %d adult %d", s.Len("gambling"), s.Len("adult"))
	}
}

func TestLoadRefusesTampering(t *testing.T) {
	dir := writeSet(t)
	f := filepath.Join(dir, "gambling.txt")
	b, _ := os.ReadFile(f)
	if err := os.WriteFile(f, append(b, "zzz.example\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("Load accepted a list that does not match its manifest")
	}
}

func TestParseListRules(t *testing.T) {
	if _, err := parseList([]byte("# c\nb.com\na.com\n")); err == nil {
		t.Error("unsorted list accepted")
	}
	if _, err := parseList([]byte("a.com\na.com\n")); err == nil {
		t.Error("repeated entry accepted")
	}
	if _, err := parseList([]byte("A.com\n")); err == nil {
		t.Error("upper case accepted")
	}
	l, err := parseList([]byte("# header\na.com\nb.com"))
	if err != nil || len(l.offs) != 2 || l.at(1) != "b.com" {
		t.Errorf("parse without final newline: %v %v", err, l)
	}
}

func BenchmarkLookup(b *testing.B) {
	ds := make([]string, 0, 300000)
	for i := 0; i < 300000; i++ {
		ds = append(ds, "host"+itoa(i)+".example")
	}
	dir := b.TempDir()
	fi, err := WriteList(dir, "adult.txt", nil, Compact(ds))
	if err != nil {
		b.Fatal(err)
	}
	m := Manifest{Schema: Schema, Categories: map[string]FileInfo{"adult": fi}}
	j, _ := json.Marshal(m)
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), j, 0o644)
	s, err := Load(dir)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Lookup("www.sub.host123456.example")
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}
