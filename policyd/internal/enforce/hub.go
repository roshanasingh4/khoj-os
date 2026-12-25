// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// HubUnit is the classroom hub's LAN proxy (hub/). khoj-hub-ctl starts and
// stops it; khoj-policyd only makes sure it is stopped while the policy
// keeps the hub off, in case khoj-hub-ctl is not running or out of date.
const HubUnit = "khoj-hub.service"

// HubCtlUnit is the hub switch (hub/). It starts on demand and exits when
// idle, so it only applies a policy of hub "on" when khoj-policyd starts it.
const HubCtlUnit = "khoj-hub-ctl.service"

// HubCtlRetry is the least time between two starts of HubCtlUnit while it
// is not running and the hub should be on.
const HubCtlRetry = time.Minute

// unitActive reports whether a unit is running, from systemd's invocation
// links in /run/systemd/units (no process per tick), or systemctl where
// that directory is missing.
func (s *System) unitActive(ctx context.Context, unit string) bool {
	units := s.path("run/systemd/units")
	if _, err := os.Stat(units); err == nil {
		_, err := os.Lstat(filepath.Join(units, "invocation:"+unit))
		return err == nil
	}
	return s.Run(ctx, "systemctl", "is-active", "--quiet", unit) == nil
}

// applyHub runs with s.mu held (Apply).
func (s *System) applyHub(ctx context.Context, off, on bool) error {
	if on && !off {
		return s.startHubCtl(ctx)
	}
	s.hubCtlStarted = time.Time{}
	if !off || !s.unitActive(ctx, HubUnit) {
		return nil
	}
	s.Log.Info("stopping the classroom hub: the policy keeps it off")
	return s.Run(ctx, "systemctl", "stop", HubUnit)
}

// startHubCtl starts khoj-hub-ctl, which then turns the hub on, when the
// policy in force has hub "on" and it is not running: when the setting
// changes to "on", and again (at most once a minute) if it stopped.
func (s *System) startHubCtl(ctx context.Context) error {
	if s.unitActive(ctx, HubCtlUnit) {
		return nil
	}
	now := time.Now()
	if !s.hubCtlStarted.IsZero() && now.Sub(s.hubCtlStarted) < HubCtlRetry && !now.Before(s.hubCtlStarted) {
		return nil
	}
	s.hubCtlStarted = now
	s.Log.Info("starting the hub switch: the policy turns the hub on")
	return s.Run(ctx, "systemctl", "start", "--no-block", HubCtlUnit)
}
