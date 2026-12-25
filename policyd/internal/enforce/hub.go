// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"os"
	"path/filepath"
)

// HubUnit is the classroom hub's LAN proxy (hub/). khoj-hub-ctl starts and
// stops it; khoj-policyd only makes sure it is stopped while the policy
// keeps the hub off, in case khoj-hub-ctl is not running or out of date.
const HubUnit = "khoj-hub.service"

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

func (s *System) applyHub(ctx context.Context, off bool) error {
	if !off || !s.unitActive(ctx, HubUnit) {
		return nil
	}
	s.Log.Info("stopping the classroom hub: the policy keeps it off")
	return s.Run(ctx, "systemctl", "stop", HubUnit)
}
