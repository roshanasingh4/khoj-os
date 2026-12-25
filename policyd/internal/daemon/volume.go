// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"errors"
	"net/http"

	"github.com/roshanasingh4/khoj-os/policyd/internal/volume"
)

// handleVolume is GET and POST /v1/volume: the volume of the active seat0
// session. No PIN, like /v1/focus: the volume is the child's to set.
func (d *Daemon) handleVolume(_ http.ResponseWriter, r *http.Request, _ bool) (any, error) {
	var (
		st  volume.State
		err error
	)
	if r.Method == http.MethodGet {
		st, err = d.cfg.Mixer.Get(r.Context())
	} else {
		var req struct {
			Percent *int  `json:"percent"`
			Muted   *bool `json:"muted"`
		}
		if err := decode(r, &req); err != nil {
			return nil, err
		}
		if p := req.Percent; p != nil && (*p < 0 || *p > 100) {
			return nil, fail(http.StatusBadRequest, "bad_percent")
		}
		st, err = d.cfg.Mixer.Set(r.Context(), req.Percent, req.Muted)
	}
	switch {
	case errors.Is(err, volume.ErrNoSession):
		return nil, fail(http.StatusServiceUnavailable, "no_session")
	case err != nil:
		d.cfg.Log.Warn("volume", "err", err)
		return nil, fail(http.StatusServiceUnavailable, "no_mixer")
	}
	return st, nil
}
