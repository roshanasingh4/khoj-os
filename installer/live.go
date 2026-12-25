package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
)

// checkLiveStick: the system must be running from the partition labelled khoj-live (the stick's root).
func checkLiveStick() error {
	if _, err := os.Stat("/run/ostree-booted"); err != nil {
		return errors.New("not an OSTree boot")
	}
	out, err := exec.Command("findmnt", "-n", "-o", "SOURCE", "/sysroot").Output()
	if err != nil {
		return fmt.Errorf("no /sysroot: %v", err)
	}
	src := strings.TrimSpace(string(out))
	if i := strings.IndexByte(src, '['); i > 0 {
		src = src[:i]
	}
	lb, err := exec.Command("lsblk", "-n", "-d", "-o", "LABEL", src).Output()
	if err != nil {
		return fmt.Errorf("label of %s: %v", src, err)
	}
	if l := strings.TrimSpace(string(lb)); l != disk.LiveLabel {
		return fmt.Errorf("/sysroot is %s (label %q), not the %s stick", src, l, disk.LiveLabel)
	}
	return nil
}

func hasArg(cmdline, key string) bool {
	for _, a := range strings.Fields(cmdline) {
		if a == key || strings.HasPrefix(a, key+"=") {
			return true
		}
	}
	return false
}

// answer is the signed part of an answer file: which disk the unattended test may erase, the language, and until
// when the answer is valid.
type answer struct {
	Serial   string    `json:"serial"`
	Lang     string    `json:"lang"`
	NotAfter time.Time `json:"not_after"`
}

// readAnswer reads {"answer": base64(JSON answer), "sig": base64(ed25519 signature of those bytes)} and checks it
// against the built-in key.
func readAnswer(path, pubB64 string, now time.Time) (*testConfig, error) {
	if pubB64 == "" {
		return nil, errors.New("this build has no test key")
	}
	pub, err := base64.StdEncoding.DecodeString(pubB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("bad test key")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("no answer file: %v", err)
	}
	var f struct {
		Answer string `json:"answer"`
		Sig    string `json:"sig"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, errors.New("answer file is not JSON")
	}
	payload, err1 := base64.StdEncoding.DecodeString(f.Answer)
	sig, err2 := base64.StdEncoding.DecodeString(f.Sig)
	if err1 != nil || err2 != nil || !ed25519.Verify(ed25519.PublicKey(pub), payload, sig) {
		return nil, errors.New("answer file signature is wrong")
	}
	var a answer
	if err := json.Unmarshal(payload, &a); err != nil || a.Serial == "" {
		return nil, errors.New("answer is incomplete")
	}
	if a.NotAfter.IsZero() || now.After(a.NotAfter) {
		return nil, errors.New("answer file has expired")
	}
	if a.Lang != "hi" {
		a.Lang = "en"
	}
	return &testConfig{Serial: a.Serial, Lang: a.Lang}, nil
}
