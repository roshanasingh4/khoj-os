package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// langStore remembers the language chosen on the welcome screen on the stick itself, so a teacher installing a lab
// chooses it once (docs/ux-review.md, installer 8). The live session's /var is in memory, so the browser's own
// setting is lost at every restart. The file lives on the stick's EFI partition, and only when that partition is on
// the same disk as /sysroot: never on a disk of the computer. Without a file (dry run, or the check fails) the
// choice is kept in memory only.
type langStore struct {
	mu   sync.Mutex
	path string // "" = memory only
	lang string
}

func newLangStore(path string) *langStore {
	s := &langStore{path: path}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			s.lang = testLangOrEmpty(strings.TrimSpace(string(b)))
		}
	}
	return s
}

func testLangOrEmpty(l string) string {
	if testLang(l) == l {
		return l
	}
	return ""
}

func (s *langStore) get() string {
	if s == nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lang
}

func (s *langStore) set(l string) error {
	if testLangOrEmpty(l) == "" {
		return errors.New("unknown language")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if l == s.lang {
		return nil
	}
	s.lang = l
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".new"
	if err := os.WriteFile(tmp, []byte(l+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// stickLangFile returns where to remember the language: <esp>/khoj/installer-lang when the ESP mounted at esp is a
// partition of the disk /sysroot is on (the stick), else "".
func stickLangFile(esp string) string {
	parent := func(target string) string {
		src, err := exec.Command("findmnt", "-n", "-o", "SOURCE", "--target", target).Output()
		if err != nil {
			return ""
		}
		dev := strings.TrimSpace(string(src))
		if i := strings.IndexByte(dev, '['); i > 0 {
			dev = dev[:i]
		}
		pk, err := exec.Command("lsblk", "-n", "-d", "-o", "PKNAME", dev).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(pk))
	}
	stick, efi := parent("/sysroot"), parent(esp)
	if stick == "" || efi != stick {
		log.Printf("language: not remembered (EFI partition on %q, stick %q)", efi, stick)
		return ""
	}
	return filepath.Join(esp, "khoj", "installer-lang")
}

func (s *server) setLang(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lang string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "bad_request")
		return
	}
	if err := s.lang.set(req.Lang); err != nil {
		if testLangOrEmpty(req.Lang) == "" {
			writeErr(w, 400, "bad_request")
			return
		}
		log.Printf("language: %v", err) // still used for this session
	}
	w.WriteHeader(204)
}
