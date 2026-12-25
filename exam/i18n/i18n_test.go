package i18n

import (
	"encoding/json"
	"testing"
)

func TestCatalogsMatch(t *testing.T) {
	keys := map[string]map[string]bool{}
	for _, l := range []string{"en", "hi"} {
		b, err := files.ReadFile(l + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s.json: %v", l, err)
		}
		keys[l] = map[string]bool{}
		for k := range m {
			if k[0] != '@' {
				keys[l][k] = true
			}
		}
	}
	for k := range keys["en"] {
		if !keys["hi"][k] {
			t.Errorf("hi.json lacks %q", k)
		}
	}
	for k := range keys["hi"] {
		if !keys["en"][k] {
			t.Errorf("en.json lacks %q", k)
		}
	}
	if T("hi", "closed.title") == "closed.title" || T("hi", "closed.title") == T("en", "closed.title") {
		t.Error("closed page: no Hindi")
	}
	if T("xx", "closed.title") != T("en", "closed.title") || T("en", "no.such.key") != "no.such.key" {
		t.Error("fallback to English is wrong")
	}
	if got := Chain("mr"); len(got) != 3 || got[1] != "hi" || got[2] != "en" {
		t.Errorf("Chain(mr) = %v", got)
	}
	if got := Chain("en"); len(got) != 1 {
		t.Errorf("Chain(en) = %v", got)
	}
}
