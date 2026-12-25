// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Timedate is systemd-timedated: whether NTP has synchronised the clock,
// and setting the time and zone. Only khoj-policyd (root) may set them;
// polkit denies everyone else (dist/10-khoj-clock.rules).
type Timedate interface {
	NTPSynced(ctx context.Context) (bool, error)
	// SetTime sets the clock. timedated refuses while NTP is on, so NTP is
	// turned off for the change and back on after it.
	SetTime(ctx context.Context, t time.Time) error
	SetTimezone(ctx context.Context, zone string) error
}

// ErrUnavailable: there is no timedated to ask.
var ErrUnavailable = errors.New("clock: timedated unavailable")

// Output runs a command and returns its standard output.
type Output func(ctx context.Context, name string, args ...string) (string, error)

// ExecOutput runs commands for real.
func ExecOutput(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var stderr strings.Builder
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// Timedated talks to org.freedesktop.timedate1 with busctl.
type Timedated struct {
	Run Output
}

const (
	tdDest  = "org.freedesktop.timedate1"
	tdPath  = "/org/freedesktop/timedate1"
	tdIface = "org.freedesktop.timedate1"
)

func (t Timedated) call(ctx context.Context, method, sig string, args ...string) error {
	a := append([]string{"--timeout=20", "call", tdDest, tdPath, tdIface, method, sig}, args...)
	_, err := t.Run(ctx, "busctl", a...)
	return err
}

// NTPSynced implements Timedate (the NTPSynchronized property).
func (t Timedated) NTPSynced(ctx context.Context) (bool, error) {
	out, err := t.Run(ctx, "busctl", "--timeout=10", "get-property", tdDest, tdPath, tdIface, "NTPSynchronized")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) == "b true", nil
}

// SetTime implements Timedate.
func (t Timedated) SetTime(ctx context.Context, when time.Time) error {
	// SetNTP fails where there is no NTP service; SetTime then works.
	_ = t.call(ctx, "SetNTP", "bb", "false", "false")
	err := t.call(ctx, "SetTime", "xbb", strconv.FormatInt(when.UnixMicro(), 10), "false", "false")
	_ = t.call(ctx, "SetNTP", "bb", "true", "false")
	return err
}

var zoneRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+){0,2}$`)

// ValidZone reports whether zone is a time zone name that Go can load.
func ValidZone(zone string) bool {
	if len(zone) > 64 || zone == "Local" || !zoneRE.MatchString(zone) {
		return false
	}
	_, err := time.LoadLocation(zone)
	return err == nil
}

// SetTimezone implements Timedate.
func (t Timedated) SetTimezone(ctx context.Context, zone string) error {
	if !ValidZone(zone) {
		return fmt.Errorf("clock: bad time zone %q", zone)
	}
	return t.call(ctx, "SetTimezone", "sb", zone, "false")
}
