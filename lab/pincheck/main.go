// Command khoj-lab-pincheck checks the guardian PIN, or the school admin PIN, against the hashes in
// khoj-policyd's state file, without khoj-policyd running. Khoj recovery uses it when khoj-policyd cannot answer,
// so a slow or broken daemon never means "no PIN needed".
//
// The PIN is read from standard input (one line). The hashes are in khoj-policyd's format,
// "pbkdf2-sha256$<iterations>$<salt>$<key>" with base64url salt and key (docs/contracts.md): "pin_hash" (the
// guardian) and "admin_pin_hash" (the school admin, when the computer is linked to a school). Wrong PINs are
// limited as in khoj-policyd: 5 free tries, then a wait of 30 seconds that doubles up to an hour. The count is
// kept in its own file, and khoj-policyd's own "pin_lockout" in the state file is honoured too.
//
// Exit status: 0 right PIN, 1 wrong PIN, 3 locked (the seconds to wait are printed), 4 no readable hash,
// 2 usage or other errors. With -probe no PIN is read: 0 when a hash can be read, else 4. With -admin only the
// school admin PIN is accepted (factory reset of a school computer).
package main

import (
	"bufio"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	prefix        = "pbkdf2-sha256"
	minIterations = 1000
	maxIterations = 10000000
	keyLen        = 32
	freeTries     = 5
	firstWait     = 30 * time.Second
	maxWait       = time.Hour
)

// Exit statuses.
const (
	exitOK      = 0
	exitWrong   = 1
	exitUsage   = 2
	exitLocked  = 3
	exitNoHash  = 4
	maxPINBytes = 256
)

type lockout struct {
	Failures int       `json:"failures"`
	Until    time.Time `json:"until"`
}

type state struct {
	PINHash      string  `json:"pin_hash"`
	AdminPINHash string  `json:"admin_pin_hash"`
	PINLockout   lockout `json:"pin_lockout"`
}

// verify reports whether pin matches encoded, comparing in constant time. It accepts exactly what
// khoj-policyd's pin.Verify accepts.
func verify(pin, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != prefix {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < minIterations || iter > maxIterations {
		return false
	}
	enc := base64.RawURLEncoding
	salt, err1 := enc.DecodeString(parts[2])
	want, err2 := enc.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(salt) < 8 || len(want) != keyLen {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pin, salt, iter, keyLen)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, want) == 1
}

// wellFormed reports whether encoded looks like a hash verify can check.
func wellFormed(encoded string) bool {
	parts := strings.Split(encoded, "$")
	return len(parts) == 4 && parts[0] == prefix
}

func (l *lockout) wait(now time.Time) time.Duration {
	if now.Before(l.Until) {
		return l.Until.Sub(now)
	}
	return 0
}

func (l *lockout) fail(now time.Time) {
	l.Failures++
	if l.Failures < freeTries {
		return
	}
	w := maxWait
	if n := l.Failures - freeTries; n < 8 {
		w = min(firstWait<<n, maxWait)
	}
	l.Until = now.Add(w)
}

func readLockout(path string) lockout {
	var l lockout
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	return l
}

func writeLockout(path string, l lockout) error {
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// readHashes returns the well-formed PIN hashes in the state file, and the state.
func readHashes(statePath string, adminOnly bool) ([]string, state, string) {
	var st state
	b, err := os.ReadFile(statePath)
	if err != nil {
		return nil, st, "the state file cannot be read"
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return nil, st, "the state file is damaged"
	}
	var hashes []string
	candidates := []string{st.PINHash, st.AdminPINHash}
	if adminOnly {
		candidates = []string{st.AdminPINHash}
	}
	for _, h := range candidates {
		if wellFormed(h) {
			hashes = append(hashes, h)
		}
	}
	if len(hashes) == 0 {
		return nil, st, "no PIN hash in the state file"
	}
	return hashes, st, ""
}

// check runs one PIN check and returns the exit status and a message.
func check(statePath, lockPath, pin string, adminOnly bool, now time.Time) (int, string) {
	hashes, st, why := readHashes(statePath, adminOnly)
	if len(hashes) == 0 {
		return exitNoHash, why
	}
	own := readLockout(lockPath)
	w := max(own.wait(now), st.PINLockout.wait(now))
	if w > 0 {
		return exitLocked, strconv.Itoa(int(w.Round(time.Second) / time.Second))
	}
	for _, h := range hashes {
		if verify(pin, h) {
			if err := writeLockout(lockPath, lockout{}); err != nil {
				return exitUsage, "could not reset the wrong-PIN count: " + err.Error()
			}
			return exitOK, "ok"
		}
	}
	own.fail(now)
	if err := writeLockout(lockPath, own); err != nil {
		// Without a place to count wrong PINs, refuse rather than allow unlimited tries.
		return exitUsage, "could not count the wrong PIN: " + err.Error()
	}
	return exitWrong, "wrong PIN"
}

func readPIN(r io.Reader) (string, error) {
	line, err := bufio.NewReader(io.LimitReader(r, maxPINBytes)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	pin := strings.TrimRight(line, "\r\n")
	if pin == "" {
		return "", errors.New("empty PIN")
	}
	return pin, nil
}

func main() {
	statePath := flag.String("state", "/var/lib/khoj-policyd/state.json", "khoj-policyd state file")
	lockPath := flag.String("lockout", "/var/lib/khoj-lab/pin-lockout.json", "wrong-PIN count of this tool")
	probe := flag.Bool("probe", false, "only report whether a PIN hash can be read")
	adminOnly := flag.Bool("admin", false, "accept only the school admin PIN")
	flag.Parse()
	if *probe {
		if hashes, _, why := readHashes(*statePath, *adminOnly); len(hashes) == 0 {
			fmt.Fprintln(os.Stderr, "khoj-lab-pincheck:", why)
			os.Exit(exitNoHash)
		}
		os.Exit(exitOK)
	}
	pin, err := readPIN(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "khoj-lab-pincheck:", err)
		os.Exit(exitUsage)
	}
	code, msg := check(*statePath, *lockPath, pin, *adminOnly, time.Now())
	if code == exitLocked {
		fmt.Println(msg)
	} else if code != exitOK {
		fmt.Fprintln(os.Stderr, "khoj-lab-pincheck:", msg)
	}
	os.Exit(code)
}
