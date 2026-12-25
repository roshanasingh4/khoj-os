// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package integrations calls the other Khoj services the school dashboard
// shows: fleet/ (computer health and verified reports), exam/ (profiles,
// schedules and result summaries) and the update site (versions per
// channel). The endpoints are in docs/contracts.md, "What school/ reads
// from other components". Each client is optional: with no base URL it
// reports ErrNotConnected and the page says so.
package integrations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ErrNotConnected means no base URL was given.
var ErrNotConnected = errors.New("not connected")

// Client is a JSON client for one service.
type Client struct {
	Base  string // e.g. https://fleet.example.org; "" means not connected
	Token string // sent as a bearer token
	HTTP  *http.Client
}

func newClient(base, token string) *Client {
	return &Client{Base: strings.TrimRight(base, "/"), Token: token, HTTP: &http.Client{Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Connected reports whether the client has a base URL.
func (c *Client) Connected() bool { return c != nil && c.Base != "" }

// Error is a non-2xx reply.
type Error struct {
	Status int
	Code   string
}

func (e *Error) Error() string { return fmt.Sprintf("HTTP %d %s", e.Status, e.Code) }

// Raw does a request and returns the body (at most 16 MiB).
func (c *Client) Raw(ctx context.Context, method, path string, in any) ([]byte, http.Header, error) {
	if !c.Connected() {
		return nil, nil, ErrNotConnected
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, body)
	if err != nil {
		return nil, nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // keep the token-free part
		}
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Error string `json:"error"`
		}
		json.Unmarshal(data, &e)
		return nil, nil, &Error{Status: resp.StatusCode, Code: e.Error}
	}
	return data, resp.Header, nil
}

func (c *Client) json(ctx context.Context, method, path string, in, out any) error {
	data, _, err := c.Raw(ctx, method, path, in)
	if err != nil {
		return err
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

// ---------- fleet/ ----------

// Fleet is the fleet server.
type Fleet struct{ *Client }

// NewFleet makes the fleet client.
func NewFleet(base, token string) *Fleet { return &Fleet{newClient(base, token)} }

// FleetDevice is one computer as fleet/ sees it.
type FleetDevice struct {
	DeviceID   string    `json:"device_id"`
	Seat       string    `json:"seat"`
	OSVersion  string    `json:"os_version"`
	Deployment string    `json:"deployment"`
	Staged     bool      `json:"staged"`
	LastSeen   time.Time `json:"last_seen"`
	Health     string    `json:"health"` // ok, attention, failing
	Issues     []string  `json:"issues"`
}

// Devices lists a school's computers by device id.
func (f *Fleet) Devices(ctx context.Context, school string) (map[string]FleetDevice, error) {
	var out struct {
		Devices []FleetDevice `json:"devices"`
	}
	if err := f.json(ctx, http.MethodGet, "/api/fleet/v1/devices?school="+url.QueryEscape(school), nil, &out); err != nil {
		return nil, err
	}
	m := map[string]FleetDevice{}
	for _, d := range out.Devices {
		m[d.DeviceID] = d
	}
	return m, nil
}

// VerifiedPath is the path of fleet's verified report (format pdf or json).
func VerifiedPath(format, school, from, to string) string {
	q := url.Values{"school": {school}, "from": {from}, "to": {to}}
	return "/api/fleet/v1/reports/verified." + format + "?" + q.Encode()
}

// ---------- exam/ ----------

// Exam is the exam server's admin API.
type Exam struct{ *Client }

// NewExam makes the exam client.
func NewExam(base, token string) *Exam { return &Exam{newClient(base, token)} }

// Text is English and Hindi.
type Text struct {
	En string `json:"en,omitempty"`
	Hi string `json:"hi,omitempty"`
}

// Any is English, or Hindi when there is no English.
func (t Text) Any() string {
	if t.En != "" {
		return t.En
	}
	return t.Hi
}

// In picks the language.
func (t Text) In(lang string) string {
	if lang == "hi" && t.Hi != "" {
		return t.Hi
	}
	return t.Any()
}

// Profile is an exam profile. Only the fields the school's form edits are
// typed; the rest pass through unchanged as exam/ defines them.
type Profile struct {
	ID       string          `json:"id"`
	Name     Text            `json:"name"`
	Apps     []string        `json:"apps"`
	Internet ProfileInternet `json:"internet"`
	Timing   ProfileTiming   `json:"timing"`
	Language string          `json:"language"`
	Calc     string          `json:"calculator"`
	Results  string          `json:"results"`
	Rest     map[string]json.RawMessage
}

// ProfileInternet is off or an allow list.
type ProfileInternet struct {
	Mode  string   `json:"mode"`
	Sites []string `json:"sites,omitempty"`
}

// ProfileTiming is the duration and the start rule.
type ProfileTiming struct {
	DurationMinutes int    `json:"duration_minutes"`
	Start           string `json:"start"`
	GraceMinutes    int    `json:"grace_minutes"`
}

var profileKeys = []string{"id", "name", "apps", "internet", "timing", "language", "calculator", "results"}

// UnmarshalJSON keeps the fields the form does not know.
func (p *Profile) UnmarshalJSON(b []byte) error {
	type plain Profile
	var x plain
	if err := json.Unmarshal(b, &x); err != nil {
		return err
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	for _, k := range profileKeys {
		delete(all, k)
	}
	x.Rest = all
	*p = Profile(x)
	return nil
}

// MarshalJSON writes the typed fields over the kept ones.
func (p Profile) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	for k, v := range p.Rest {
		m[k] = v
	}
	m["id"], m["name"], m["apps"], m["internet"], m["timing"] = p.ID, p.Name, p.Apps, p.Internet, p.Timing
	m["language"], m["calculator"], m["results"] = p.Language, p.Calc, p.Results
	return json.Marshal(m)
}

// DefaultProfile is exam/'s strict default (model.DefaultProfile).
func DefaultProfile() Profile {
	return Profile{
		Apps: []string{}, Internet: ProfileInternet{Mode: "off"},
		Timing:   ProfileTiming{DurationMinutes: 60, Start: "fixed", GraceMinutes: 15},
		Language: "both", Calc: "none", Results: "release",
		Rest: map[string]json.RawMessage{
			"navigation":       json.RawMessage(`{"layout":"one","back":true,"review":true}`),
			"autosave_seconds": json.RawMessage(`5`),
			"on_disconnect":    json.RawMessage(`"pause"`),
			"proctoring":       json.RawMessage(`{"focus_loss":true,"idle":true,"idle_seconds":180}`),
		},
	}
}

// ExamApps are the apps an exam may allow (exam/ model.ExamApps).
var ExamApps = []string{"khoj-books", "khoj-wiki", "khoj-coding", "libreoffice-writer", "libreoffice-calc"}

// Profiles lists the profiles.
func (e *Exam) Profiles(ctx context.Context) ([]Profile, error) {
	var out struct {
		Profiles []Profile `json:"profiles"`
	}
	return out.Profiles, e.json(ctx, http.MethodGet, "/api/exam/v1/admin/profiles", nil, &out)
}

// SaveProfile creates or replaces a profile.
func (e *Exam) SaveProfile(ctx context.Context, p Profile) error {
	return e.json(ctx, http.MethodPut, "/api/exam/v1/admin/profiles/"+url.PathEscape(p.ID), p, nil)
}

// Paper is a question paper (id and title only here).
type Paper struct {
	ID    string `json:"id"`
	Title Text   `json:"title"`
}

// Papers lists the papers.
func (e *Exam) Papers(ctx context.Context) ([]Paper, error) {
	var out struct {
		Papers []Paper `json:"papers"`
	}
	return out.Papers, e.json(ctx, http.MethodGet, "/api/exam/v1/admin/papers", nil, &out)
}

// Scheduled is an exam on the calendar.
type Scheduled struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	PaperID   string    `json:"paper_id"`
	ProfileID string    `json:"profile_id"`
	Lab       string    `json:"lab"`
	StartsAt  time.Time `json:"starts_at"`
	State     string    `json:"state,omitempty"`
}

// Exams lists scheduled exams.
func (e *Exam) Exams(ctx context.Context) ([]Scheduled, error) {
	var out struct {
		Exams []Scheduled `json:"exams"`
	}
	return out.Exams, e.json(ctx, http.MethodGet, "/api/exam/v1/admin/exams", nil, &out)
}

// Schedule puts an exam on the calendar.
func (e *Exam) Schedule(ctx context.Context, s Scheduled) error {
	return e.json(ctx, http.MethodPost, "/api/exam/v1/admin/exams", s, nil)
}

// Summary is an exam's results without any student's marks.
type Summary struct {
	ExamID    string         `json:"exam_id"`
	Title     string         `json:"title"`
	Students  int            `json:"students"`
	Submitted int            `json:"submitted"`
	MeanPct   float64        `json:"mean_pct"`
	MedianPct float64        `json:"median_pct"`
	MaxPct    float64        `json:"max_pct"`
	Bands     map[string]int `json:"bands"`
}

// Summary reads an exam's summary.
func (e *Exam) Summary(ctx context.Context, id string) (Summary, error) {
	var s Summary
	return s, e.json(ctx, http.MethodGet, "/api/exam/v1/admin/exams/"+url.PathEscape(id)+"/summary", nil, &s)
}

// ---------- updates/ ----------

// Updates reads the update site's latest.txt.
type Updates struct{ *Client }

// NewUpdates makes the client (base is the Pages site).
func NewUpdates(base string) *Updates { return &Updates{newClient(base, "")} }

// Latest returns the newest version per channel, from lines
// "<channel>=<version> <commit>".
func (u *Updates) Latest(ctx context.Context) (map[string]string, error) {
	data, _, err := u.Raw(ctx, http.MethodGet, "/latest.txt", nil)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || k == "tag" {
			continue
		}
		if f := strings.Fields(v); len(f) > 0 {
			out[k] = f[0]
		}
	}
	return out, nil
}
