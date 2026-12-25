package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	s, err := Load(p)
	if err != nil || len(s.Profiles) != 0 {
		t.Fatalf("empty load: %v %v", s, err)
	}
	s.Profiles = append(s.Profiles, Profile{ID: "asha", Name: "Asha", Kind: KindStudent, User: UserFor("asha")})
	s.AddUsage("asha", "2026-12-25", 60)
	if err := Save(p, s); err != nil {
		t.Fatal(err)
	}
	fi, _ := os.Stat(p)
	if fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	s2, err := Load(p)
	if err != nil || s2.Find("asha") == nil || s2.Usage["asha"]["2026-12-25"] != 60 {
		t.Fatalf("reload: %+v %v", s2, err)
	}
	s2.Remove("asha")
	if s2.Find("asha") != nil || s2.Usage["asha"] != nil {
		t.Fatal("remove")
	}
}

func TestLoadBroken(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	os.WriteFile(p, []byte("{"), 0o600)
	if _, err := Load(p); err == nil {
		t.Fatal("broken file must be an error")
	}
	os.WriteFile(p, []byte(`{"schema":9}`), 0o600)
	if _, err := Load(p); err == nil {
		t.Fatal("unknown schema must be an error")
	}
}

func TestIDs(t *testing.T) {
	for _, s := range []string{"asha", "a1", "student"} {
		if !ValidID(s) {
			t.Errorf("%q", s)
		}
	}
	for _, s := range []string{"", "1a", "Asha", "a-b", "root/../x", "abcdefghijklmnopq"} {
		if ValidID(s) {
			t.Errorf("%q should be invalid", s)
		}
	}
	if UserFor("student") != "student" || UserFor("asha") != "kp-asha" {
		t.Fatal("users")
	}
}

func TestPrune(t *testing.T) {
	s := New()
	s.AddUsage("a", "2026-01-01", 5)
	s.AddUsage("a", "2026-12-25", 5)
	s.Extra["a"] = map[string]int{"2026-12-24": 30, "2026-12-25": 30}
	s.Prune(time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC), 62)
	if len(s.Usage["a"]) != 1 || len(s.Extra["a"]) != 1 {
		t.Fatalf("%+v %+v", s.Usage, s.Extra)
	}
}
