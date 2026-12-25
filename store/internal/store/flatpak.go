// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package store

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Installed is what khoj-store-flatpak list reports.
type Installed struct {
	Apps []struct {
		ID            string `json:"id"`
		Version       string `json:"version"`
		Origin        string `json:"origin"`
		InstalledSize int64  `json:"installed_size"`
		Runtime       string `json:"runtime"`
	} `json:"apps"`
	Runtimes []struct {
		Ref           string `json:"ref"`
		InstalledSize int64  `json:"installed_size"`
	} `json:"runtimes"`
}

// helperEvent is one line of khoj-store-flatpak's output during install or uninstall.
type helperEvent struct {
	Type       string  `json:"type"` // progress, done, error
	Phase      string  `json:"phase"`
	Percent    float64 `json:"percent"`
	BytesDone  int64   `json:"bytes_done"`
	BytesTotal int64   `json:"bytes_total"`
	Code       string  `json:"code"`
	Message    string  `json:"message"`
}

func (s *Server) helperCmd(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, s.cfg.Helper, args...)
	cmd.Env = append(os.Environ(), "KHOJ_STORE_RUNTIME_REMOTE="+Flathub, "LC_ALL=C.UTF-8")
	// A cancelled job gets SIGTERM first, so the worker can cancel the Flatpak transaction cleanly.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 20 * time.Second
	return cmd
}

// listInstalled asks the worker what is installed in the system installation.
func (s *Server) listInstalled(ctx context.Context) (*Installed, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := s.helperCmd(ctx, "list").Output()
	if err != nil {
		return nil, fmt.Errorf("khoj-store-flatpak list: %w", err)
	}
	var in Installed
	if err := json.Unmarshal(out, &in); err != nil {
		return nil, fmt.Errorf("khoj-store-flatpak list: %w", err)
	}
	return &in, nil
}

// runHelper runs install or uninstall and reports progress. It returns the worker's error code, or "".
func (s *Server) runHelper(ctx context.Context, progress func(helperEvent), args ...string) (string, string) {
	cmd := s.helperCmd(ctx, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "failed", err.Error()
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 16 << 10}
	if err := cmd.Start(); err != nil {
		return "unavailable", err.Error()
	}
	code, msg := "", ""
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		var ev helperEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "progress":
			progress(ev)
		case "error":
			code, msg = ev.Code, ev.Message
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return "cancelled", ""
	}
	if code != "" {
		return code, msg
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "failed", strings.TrimSpace(lastLine(stderr.String()))
		}
		return "failed", err.Error()
	}
	return "", ""
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		return s[i+1:]
	}
	return s
}

type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.n <= 0 {
		return len(p), nil
	}
	q := p
	if len(q) > l.n {
		q = q[:l.n]
	}
	l.n -= len(q)
	_, err := l.w.Write(q)
	return len(p), err
}

// Setup makes sure the system installation has each catalog remote, configured exactly as the image says: its
// URL and signing keys, its collection id (so apps can be copied to and installed from USB sticks), and the filter
// that allows only catalog apps (filterDir/<remote>.filter). It runs as root (khoj-store-setup.service, once per boot).
// A remote whose keys are missing (Made by Khoj before the signing key is published) is skipped, not added
// unsigned. Errors are collected so one remote's failure does not stop the others.
func Setup(c *Catalog, filterDir string, run func(args ...string) error) error {
	var errs []error
	for _, r := range c.Remotes {
		filter := filepath.Join(filterDir, r.Name+".filter")
		if _, err := os.Stat(filter); err != nil {
			errs = append(errs, fmt.Errorf("%s: filter: %w", r.Name, err))
			continue
		}
		var keys []string
		for _, g := range r.Keys {
			m, _ := filepath.Glob(g)
			keys = append(keys, m...)
		}
		if len(keys) == 0 {
			errs = append(errs, fmt.Errorf("%s: no signing key at %s; not added", r.Name, strings.Join(r.Keys, ", ")))
			continue
		}
		common := []string{"--system", "--title=" + r.Title, "--collection-id=" + r.CollectionID, "--filter=" + filter}
		for _, k := range keys {
			common = append(common, "--gpg-import="+k)
		}
		add := append(append([]string{"remote-add", "--if-not-exists"}, common...), r.Name, r.URL)
		if err := run(add...); err != nil {
			errs = append(errs, err)
			continue
		}
		// remote-add --if-not-exists leaves an existing remote alone; set every field again.
		mod := append(append([]string{"remote-modify", "--url=" + r.URL}, common...), r.Name)
		if err := run(mod...); err != nil {
			errs = append(errs, err)
		}
	}
	// Download Hindi and English translations of apps (the locale extensions), nothing else.
	if err := run("config", "--system", "--set", "languages", "en;hi"); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
