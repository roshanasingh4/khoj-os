// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/school"
)

// The update report (docs/contracts.md, "Update status on the dashboard"):
// sent when status.json changes, at most once every UpdateReportGap and at
// least once every UpdateReportEvery, to the linked parent dashboard and to
// the school.
const (
	UpdateReportGap   = 15 * time.Minute
	UpdateReportEvery = 24 * time.Hour
)

var (
	updateStates     = []string{"idle", "paused", "checking", "downloading", "staging", "staged", "rebooting", "booting", "rolled_back", "error"}
	updateVersionRe  = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,64}$`)
	updateCommitRe   = regexp.MustCompile(`^[0-9a-f]{0,128}$`)
	errNoUpdateState = errors.New("no update status")
)

// updateReportRuntime is what was last sent to each dashboard.
type updateReportRuntime struct {
	sent map[string]updateSent
	// noCheckedAt: that dashboard refused checked_at (400); it is sent
	// without it until khoj-policyd restarts.
	noCheckedAt map[string]bool
}

type updateSent struct {
	key string
	at  time.Time
}

// updateReportBody builds the report from status.json, only from values
// the dashboards take; nil when there is no usable status.
func updateReportBody(fallbackChannel string) (*dashboard.UpdateStatus, error) {
	raw := updateStatus()
	var s struct {
		State         string  `json:"state"`
		UpdatedAt     string  `json:"updated_at"`
		Booted        string  `json:"booted"`
		BootedVersion *string `json:"booted_version"`
		StagedVersion *string `json:"staged_version"`
		Channel       string  `json:"channel"`
		CheckedAt     *string `json:"checked_at"`
	}
	if err := json.Unmarshal(raw, &s); err != nil || string(raw) == "null" {
		return nil, errNoUpdateState
	}
	updated, err := time.Parse(time.RFC3339, s.UpdatedAt)
	if err != nil || !slices.Contains(updateStates, s.State) {
		return nil, errNoUpdateState
	}
	u := &dashboard.UpdateStatus{Schema: 1, State: s.State, UpdatedAt: updated.UTC().Format(time.RFC3339)}
	u.Channel = s.Channel
	if u.Channel != "canary" && u.Channel != "beta" && u.Channel != "stable" {
		u.Channel = fallbackChannel
	}
	if c := strings.ToLower(s.Booted); updateCommitRe.MatchString(c) {
		u.Commit = c
	}
	if s.BootedVersion != nil && updateVersionRe.MatchString(*s.BootedVersion) {
		u.Version = s.BootedVersion
	}
	if s.StagedVersion != nil && updateVersionRe.MatchString(*s.StagedVersion) {
		u.StagedVersion = s.StagedVersion
	}
	if s.CheckedAt != nil {
		if t, err := time.Parse(time.RFC3339, *s.CheckedAt); err == nil {
			v := t.UTC().Format(time.RFC3339)
			u.CheckedAt = &v
		}
	}
	return u, nil
}

// reportUpdates sends the update report to the parent dashboard and the
// school, each when due.
func (d *Daemon) reportUpdates(ctx context.Context) error {
	d.mu.Lock()
	ch := d.updateResponseLocked().Channel
	var targets []string
	var dashBase, dashToken, schoolBase, schoolToken string
	if d.st.Linked && d.token != "" {
		targets = append(targets, "dashboard")
		dashBase, dashToken = d.st.DashboardURL, d.token
	}
	if school.IsSchool(d.ownershipLocked()) && d.st.School != nil && d.schoolToken != "" {
		targets = append(targets, "school")
		schoolBase, schoolToken = d.st.School.URL, d.schoolToken
	}
	d.mu.Unlock()
	if len(targets) == 0 {
		return nil
	}
	body, err := updateReportBody(ch)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var errs []error
	for _, t := range targets {
		send := func(u dashboard.UpdateStatus) error {
			if t == "school" {
				return d.cfg.School.ReportUpdateStatus(ctx, schoolBase, schoolToken, u)
			}
			return d.cfg.Dashboard.ReportUpdateStatus(ctx, dashBase, dashToken, u)
		}
		errs = append(errs, d.reportUpdateTo(t, *body, send))
	}
	return errors.Join(errs...)
}

func (d *Daemon) reportUpdateTo(target string, u dashboard.UpdateStatus, send func(dashboard.UpdateStatus) error) error {
	d.mu.Lock()
	if d.updReport.noCheckedAt[target] {
		u.CheckedAt = nil
	}
	b, _ := json.Marshal(u)
	key := string(b)
	now := d.nowLocked()
	last, ok := d.updReport.sent[target]
	since := now.Sub(last.at)
	due := !ok || since < 0 || since >= UpdateReportEvery || (key != last.key && since >= UpdateReportGap)
	d.mu.Unlock()
	if !due {
		return nil
	}
	err := send(u)
	if u.CheckedAt != nil && isUpdateBadRequest(err) {
		d.cfg.Log.Warn("dashboard refused checked_at in the update report; sending without it", "to", target)
		u.CheckedAt = nil
		b, _ = json.Marshal(u)
		key = string(b)
		d.mu.Lock()
		if d.updReport.noCheckedAt == nil {
			d.updReport.noCheckedAt = map[string]bool{}
		}
		d.updReport.noCheckedAt[target] = true
		d.mu.Unlock()
		err = send(u)
	}
	// A dashboard without the endpoint (404) is not asked again until the
	// next report is due.
	if err != nil && !errors.Is(err, dashboard.ErrNotFound) && !errors.Is(err, school.ErrNotFound) {
		return err
	}
	d.mu.Lock()
	if d.updReport.sent == nil {
		d.updReport.sent = map[string]updateSent{}
	}
	d.updReport.sent[target] = updateSent{key: key, at: now}
	d.mu.Unlock()
	return nil
}

func isUpdateBadRequest(err error) bool {
	var de *dashboard.HTTPError
	var se *school.HTTPError
	return (errors.As(err, &de) && de.Status == http.StatusBadRequest) ||
		(errors.As(err, &se) && se.Status == http.StatusBadRequest)
}
