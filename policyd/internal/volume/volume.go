// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package volume sets the sound volume in the active seat0 session with
// wpctl. PipeWire runs in each user's session, so a system service cannot
// reach it directly: wpctl runs as the session's user with that user's
// XDG_RUNTIME_DIR (docs/contracts.md, "Sound"). khoj-policyd.service keeps
// /run/user visible (read-only) and CAP_SETUID/CAP_SETGID for this.
package volume

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Sink is the sink every Khoj volume control uses.
const Sink = "@DEFAULT_AUDIO_SINK@"

// ErrNoSession means no user session is active on seat0.
var ErrNoSession = errors.New("no active session")

// State is the volume, as /v1/volume answers it.
type State struct {
	Percent int  `json:"percent"`
	Muted   bool `json:"muted"`
}

// Mixer reads and sets the volume.
type Mixer interface {
	Get(ctx context.Context) (State, error)
	// Set changes what is given (nil leaves it) and returns the new state.
	Set(ctx context.Context, percent *int, muted *bool) (State, error)
}

// User is who a command runs as; nil is policyd itself (root).
type User struct {
	UID, GID uint32
	// Env is the command's whole environment.
	Env []string
}

// Output runs a command as as and returns its standard output.
type Output func(ctx context.Context, as *User, name string, args ...string) ([]byte, error)

// RunOutput runs a command for real. A command for a user runs with that
// user's ids and no other groups (no PAM, no setuid program), so wpctl never
// talks to the student's PipeWire as root.
func RunOutput(ctx context.Context, as *User, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if as != nil {
		cmd.Env = as.Env
		cmd.Dir = "/"
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: as.UID, Gid: as.GID, Groups: []uint32{}}}
	}
	return cmd.Output()
}

// WPCtl is the Mixer of a real computer.
type WPCtl struct {
	Run Output
	// LookupGID finds a user's primary group (default: os/user).
	LookupGID func(uid string) (string, error)
}

const timeout = 3 * time.Second

// session is the active seat0 session's user.
func (w WPCtl) session(ctx context.Context) (*User, error) {
	out, err := w.Run(ctx, nil, "loginctl", "show-seat", "seat0", "--property=ActiveSession", "--value")
	id := strings.TrimSpace(string(out))
	if err != nil || id == "" || !validID.MatchString(id) {
		return nil, ErrNoSession
	}
	out, err = w.Run(ctx, nil, "loginctl", "show-session", id, "--property=Name", "--property=User", "--property=State")
	if err != nil {
		return nil, ErrNoSession
	}
	props := map[string]string{}
	for line := range strings.Lines(string(out)) {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			props[k] = v
		}
	}
	name, uid := props["Name"], props["User"]
	// Root's session (a console login) is not a student's.
	if !validName.MatchString(name) || !validUID.MatchString(uid) || uid == "0" ||
		(props["State"] != "" && props["State"] != "active") {
		return nil, ErrNoSession
	}
	lookup := w.LookupGID
	if lookup == nil {
		lookup = func(uid string) (string, error) {
			u, err := user.LookupId(uid)
			if err != nil {
				return "", err
			}
			return u.Gid, nil
		}
	}
	gid, err := lookup(uid)
	if err != nil {
		return nil, ErrNoSession
	}
	u, err1 := strconv.ParseUint(uid, 10, 32)
	g, err2 := strconv.ParseUint(gid, 10, 32)
	if err1 != nil || err2 != nil || g == 0 {
		return nil, ErrNoSession
	}
	run := "/run/user/" + uid
	return &User{UID: uint32(u), GID: uint32(g), Env: []string{
		"XDG_RUNTIME_DIR=" + run, "HOME=" + run, "USER=" + name, "LOGNAME=" + name,
		"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C.UTF-8",
	}}, nil
}

var (
	validID   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)
	validName = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	validUID  = regexp.MustCompile(`^[0-9]{1,10}$`)
)

func (w WPCtl) wpctl(ctx context.Context, as *User, args ...string) ([]byte, error) {
	return w.Run(ctx, as, "wpctl", args...)
}

// Get implements Mixer.
func (w WPCtl) Get(ctx context.Context) (State, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	as, err := w.session(ctx)
	if err != nil {
		return State{}, err
	}
	return w.get(ctx, as)
}

func (w WPCtl) get(ctx context.Context, as *User) (State, error) {
	out, err := w.wpctl(ctx, as, "get-volume", Sink)
	if err != nil {
		return State{}, fmt.Errorf("wpctl get-volume: %w", err)
	}
	return Parse(string(out))
}

// Set implements Mixer.
func (w WPCtl) Set(ctx context.Context, percent *int, muted *bool) (State, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	as, err := w.session(ctx)
	if err != nil {
		return State{}, err
	}
	if percent != nil {
		p := min(max(*percent, 0), 100)
		if _, err := w.wpctl(ctx, as, "set-volume", "-l", "1.0", Sink, strconv.Itoa(p)+"%"); err != nil {
			return State{}, fmt.Errorf("wpctl set-volume: %w", err)
		}
	}
	if muted != nil {
		m := "0"
		if *muted {
			m = "1"
		}
		if _, err := w.wpctl(ctx, as, "set-mute", Sink, m); err != nil {
			return State{}, fmt.Errorf("wpctl set-mute: %w", err)
		}
	}
	return w.get(ctx, as)
}

// Parse reads wpctl get-volume's answer, such as "Volume: 0.40" or
// "Volume: 0.40 [MUTED]".
func Parse(out string) (State, error) {
	f := strings.Fields(out)
	if len(f) < 2 || f[0] != "Volume:" {
		return State{}, fmt.Errorf("wpctl: unexpected answer %q", out)
	}
	v, err := strconv.ParseFloat(f[1], 64)
	if err != nil || math.IsNaN(v) || v < 0 {
		return State{}, fmt.Errorf("wpctl: unexpected volume %q", f[1])
	}
	return State{Percent: min(int(math.Round(v*100)), 100), Muted: strings.Contains(out, "[MUTED]")}, nil
}
