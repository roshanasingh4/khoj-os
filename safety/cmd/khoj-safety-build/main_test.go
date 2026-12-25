package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/roshanasingh4/khoj-os/safety/blocklist"
)

func TestParseHosts(t *testing.T) {
	in := "# comment\n127.0.0.1 localhost\n0.0.0.0 0.0.0.0\n0.0.0.0 Bet.Example # trailing\n0.0.0.0 casino.test\n" +
		"1.2.3.4 other.test\nnot a line\n0.0.0.0 1.2.3.4\n"
	got, bad := parse([]byte(in), "hosts")
	if want := []string{"bet.example", "casino.test"}; !reflect.DeepEqual(got, want) {
		t.Errorf("hosts: %v", got)
	}
	if bad != 3 {
		t.Errorf("bad = %d, want 3", bad)
	}
}

func TestParseDomains(t *testing.T) {
	got, bad := parse([]byte("# x\n*.a.example\nb.example\n\n! adblock comment\nnot_valid-\n"), "domains")
	if want := []string{"a.example", "b.example"}; !reflect.DeepEqual(got, want) || bad != 1 {
		t.Errorf("domains: %v bad %d", got, bad)
	}
}

// The real curated files and sources.json must parse, so a typo fails CI before any download.
func TestRepoListsParse(t *testing.T) {
	b, err := os.ReadFile("../../lists/sources.json")
	if err != nil {
		t.Fatal(err)
	}
	var s Sources
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Curated {
		if _, err := readLocal(filepath.Join("../../lists", c.File)); err != nil {
			t.Error(err)
		}
	}
	allow, err := readLocal(filepath.Join("../../lists", s.Allow))
	if err != nil {
		t.Fatal(err)
	}
	set := map[string]struct{}{}
	for _, d := range allow {
		set[d] = struct{}{}
	}
	for _, d := range []string{"scholarships.gov.in", "ncert.nic.in", "cybercrime.gov.in"} {
		if !blocklist.Covered(d, set) {
			t.Errorf("%s is not on the allow list", d)
		}
	}
	for _, so := range s.Sources {
		if so.Licence == "" || so.LicenceURL == "" || so.Date == "" {
			t.Errorf("%s: licence, licence_url and date are required", so.Name)
		}
	}
}
