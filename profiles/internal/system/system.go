// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package system is everything khoj-profiles does to the computer: Linux
// users (useradd), the kiosk session's user (a runtime drop-in for
// khoj-kiosk.service), and per-user nftables rules for apps a profile may not
// use. Linux is the real one; Dry records what it would do.
package system

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Session is what the kiosk should run.
type Session struct {
	User    string // Linux user
	URL     string // first page
	Profile string // profile id, or "" for the picker
}

// System is the interface the daemon uses.
type System interface {
	// UserUID returns the uid of a Linux user, or false.
	UserUID(name string) (int, bool)
	// CreateUser adds a Linux user with a home in /var/home.
	CreateUser(ctx context.Context, name string) (int, error)
	// RemoveUser deletes the Linux user. The home is kept, moved aside.
	RemoveUser(ctx context.Context, name string) error
	// SetSession makes khoj-kiosk.service run s, restarting it if it changed
	// or if restart is set.
	SetSession(ctx context.Context, s Session, restart bool) error
	// KioskActive reports whether khoj-kiosk.service is running.
	KioskActive() bool
	// BlockApps loads per-uid rules: each uid may not connect to the listed
	// local ports.
	BlockApps(ctx context.Context, rules map[int][]int) error
}

// Groups every profile user (and the picker) is in, so Cage can use the
// screen, input and sound. Groups that do not exist are skipped.
var Groups = []string{"video", "render", "input", "audio"}

// HomeBase is where profile homes live (on OSTree /home is /var/home).
const HomeBase = "/var/home"

// Linux is the real system. Root is "/" on a device (a different root is for
// tests of the files it writes).
type Linux struct {
	Root    string
	Log     *slog.Logger
	mu      sync.Mutex
	lastNft string
}

// DropInPath is the runtime drop-in that sets the kiosk's user.
const DropInPath = "run/systemd/system/khoj-kiosk.service.d/60-khoj-profile.conf"

// KioskUnit is the kiosk unit (overlay/rootfs, docs/contracts.md).
const KioskUnit = "khoj-kiosk.service"

func (l *Linux) path(p string) string { return filepath.Join(l.Root, p) }

func (l *Linux) run(ctx context.Context, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(out.String()))
	}
	return nil
}

// UserUID implements System.
func (l *Linux) UserUID(name string) (int, bool) {
	u, err := user.Lookup(name)
	if err != nil {
		return 0, false
	}
	uid, err := strconv.Atoi(u.Uid)
	return uid, err == nil
}

// CreateUser implements System. useradd, not homectl: see profiles/README.md.
func (l *Linux) CreateUser(ctx context.Context, name string) (int, error) {
	if uid, ok := l.UserUID(name); ok {
		return uid, nil
	}
	var groups []string
	for _, g := range Groups {
		if _, err := user.LookupGroup(g); err == nil {
			groups = append(groups, g)
		}
	}
	home := filepath.Join(HomeBase, name)
	args := []string{"--create-home", "--home-dir", home, "--shell", "/bin/sh", "--comment", "Khoj profile", "--user-group"}
	if len(groups) > 0 {
		args = append(args, "--groups", strings.Join(groups, ","))
	}
	args = append(args, name)
	if err := l.run(ctx, "useradd", args...); err != nil {
		return 0, err
	}
	os.Chmod(home, 0o700)
	uid, ok := l.UserUID(name)
	if !ok {
		return 0, fmt.Errorf("user %s missing after useradd", name)
	}
	l.Log.Info("created user", "user", name, "uid", uid)
	return uid, nil
}

// RemoveUser implements System.
func (l *Linux) RemoveUser(ctx context.Context, name string) error {
	if _, ok := l.UserUID(name); !ok {
		return nil
	}
	l.run(ctx, "loginctl", "terminate-user", name)
	if err := l.run(ctx, "userdel", name); err != nil {
		return err
	}
	home := filepath.Join(HomeBase, name)
	if _, err := os.Stat(home); err == nil {
		dst := filepath.Join(HomeBase, ".removed-"+name+"-"+time.Now().Format("20060102-150405"))
		if err := os.Rename(home, dst); err != nil {
			l.Log.Warn("could not move removed home aside", "home", home, "err", err)
		}
	}
	l.Log.Info("removed user", "user", name)
	return nil
}

// DropIn is the drop-in text for a session.
func DropIn(s Session) string {
	var b strings.Builder
	b.WriteString("# Written by khoj-profiles: the profile the kiosk runs now.\n[Service]\n")
	fmt.Fprintf(&b, "User=%s\n", s.User)
	// khoj-session opens KHOJ_START_URL. khoj-policyd's EnvironmentFile (its
	// time-over page) is read after this and wins while the computer is blocked.
	fmt.Fprintf(&b, "Environment=KHOJ_START_URL=%s\n", s.URL)
	fmt.Fprintf(&b, "Environment=KHOJ_PROFILE=%s\n", s.Profile)
	return b.String()
}

// SetSession implements System.
func (l *Linux) SetSession(ctx context.Context, s Session, restart bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	conf := DropIn(s)
	p := l.path(DropInPath)
	old, _ := os.ReadFile(p)
	changed := string(old) != conf
	if changed {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p+".tmp", []byte(conf), 0o644); err != nil {
			return err
		}
		if err := os.Rename(p+".tmp", p); err != nil {
			return err
		}
		if err := l.run(ctx, "systemctl", "daemon-reload"); err != nil {
			return err
		}
	}
	if changed || restart {
		l.Log.Info("kiosk session", "user", s.User, "profile", s.Profile)
		return l.run(ctx, "systemctl", "--no-block", "restart", KioskUnit)
	}
	return nil
}

// KioskActive implements System. It reads systemd's runtime unit records, as
// khoj-policyd does, so a tick starts no process.
func (l *Linux) KioskActive() bool {
	_, err := os.Lstat(l.path("run/systemd/units/invocation:" + KioskUnit))
	return err == nil
}

// NftScript is the nftables script for rules.
func NftScript(rules map[int][]int) string {
	var b strings.Builder
	b.WriteString("table inet khoj_profiles\ndelete table inet khoj_profiles\ntable inet khoj_profiles {\n")
	b.WriteString("  chain output {\n    type filter hook output priority 0; policy accept;\n")
	uids := make([]int, 0, len(rules))
	for uid := range rules {
		uids = append(uids, uid)
	}
	sort.Ints(uids)
	for _, uid := range uids {
		ports := slices.Clone(rules[uid])
		if len(ports) == 0 {
			continue
		}
		slices.Sort(ports)
		ps := make([]string, len(ports))
		for i, p := range ports {
			ps[i] = strconv.Itoa(p)
		}
		set := strings.Join(ps, ", ")
		fmt.Fprintf(&b, "    meta skuid %d ip daddr 127.0.0.0/8 tcp dport { %s } reject with tcp reset\n", uid, set)
		fmt.Fprintf(&b, "    meta skuid %d ip6 daddr ::1 tcp dport { %s } reject with tcp reset\n", uid, set)
	}
	b.WriteString("  }\n}\n")
	return b.String()
}

// ErrNoNft means nft is not installed.
var ErrNoNft = errors.New("nft not installed")

// BlockApps implements System.
func (l *Linux) BlockApps(ctx context.Context, rules map[int][]int) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	script := NftScript(rules)
	if script == l.lastNft {
		return nil
	}
	if _, err := exec.LookPath("nft"); err != nil {
		return ErrNoNft
	}
	cmd := exec.CommandContext(ctx, "nft", "-f", "-")
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("nft: %w: %s", err, strings.TrimSpace(string(out)))
	}
	l.lastNft = script
	return nil
}

// Dry records what it would do. It is used by the UI screenshot run and by
// tests.
type Dry struct {
	mu      sync.Mutex
	Log     *slog.Logger
	users   map[string]int
	nextUID int
	Current Session
	Starts  []Session
	Rules   map[int][]int
	Active  bool
}

// NewDry makes a Dry system that already has the image's "student" user.
func NewDry(log *slog.Logger) *Dry {
	return &Dry{Log: log, users: map[string]int{"student": 1000}, nextUID: 1001, Active: true}
}

// UserUID implements System.
func (d *Dry) UserUID(name string) (int, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	uid, ok := d.users[name]
	return uid, ok
}

// CreateUser implements System.
func (d *Dry) CreateUser(_ context.Context, name string) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if uid, ok := d.users[name]; ok {
		return uid, nil
	}
	d.users[name] = d.nextUID
	d.nextUID++
	d.Log.Info("dry-run: useradd", "user", name, "uid", d.users[name])
	return d.users[name], nil
}

// RemoveUser implements System.
func (d *Dry) RemoveUser(_ context.Context, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.users, name)
	d.Log.Info("dry-run: userdel", "user", name)
	return nil
}

// SetSession implements System.
func (d *Dry) SetSession(_ context.Context, s Session, restart bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if s != d.Current || restart {
		d.Starts = append(d.Starts, s)
		d.Log.Info("dry-run: kiosk session", "user", s.User, "profile", s.Profile, "url", s.URL)
	}
	d.Current = s
	return nil
}

// KioskActive implements System.
func (d *Dry) KioskActive() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Active
}

// BlockApps implements System.
func (d *Dry) BlockApps(_ context.Context, rules map[int][]int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Rules = rules
	return nil
}

// Session returns the current session.
func (d *Dry) Session() Session {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.Current
}
