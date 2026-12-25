// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package atomicfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "f.json")
	if err := Write(p, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Write(p, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(p)
	if err != nil || string(data) != "two" {
		t.Fatalf("read %q, %v", data, err)
	}
	fi, _ := os.Stat(p)
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", fi.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temporary files left: %v", entries)
	}
}

func TestWriteMissingDir(t *testing.T) {
	if err := Write(filepath.Join(t.TempDir(), "no", "f"), []byte("x"), 0o644); err == nil {
		t.Error("wrote into a missing directory")
	}
}

func TestWriteIfChanged(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	for i, c := range []struct {
		data  string
		perm  os.FileMode
		wrote bool
	}{
		{"a", 0o644, true},
		{"a", 0o644, false},
		{"b", 0o644, true},
		{"b", 0o600, true},
	} {
		wrote, err := WriteIfChanged(p, []byte(c.data), c.perm)
		if err != nil || wrote != c.wrote {
			t.Errorf("step %d: wrote=%v err=%v, want %v", i, wrote, err, c.wrote)
		}
	}
}

func TestRemove(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f")
	if removed, err := Remove(p); removed || err != nil {
		t.Errorf("missing file: %v %v", removed, err)
	}
	_ = Write(p, []byte("x"), 0o644)
	if removed, err := Remove(p); !removed || err != nil {
		t.Errorf("existing file: %v %v", removed, err)
	}
}
