package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoad(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "state.json")
	var v struct{ N int }
	if err := Load(p, &v); err != nil || v.N != 0 {
		t.Fatal(err)
	}
	v.N = 5
	if err := Save(p, v); err != nil {
		t.Fatal(err)
	}
	v.N = 0
	if err := Load(p, &v); err != nil || v.N != 5 {
		t.Fatal(err, v)
	}
	st, _ := os.Stat(p)
	if st.Mode().Perm() != 0o600 {
		t.Fatal(st.Mode())
	}
	ents, _ := os.ReadDir(filepath.Dir(p))
	if len(ents) != 1 {
		t.Fatalf("left temp files: %v", ents)
	}
}
