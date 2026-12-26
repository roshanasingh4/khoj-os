// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sim is a simulated Khoj OS computer that talks to the school
// dashboard's device API the way policyd does. The end-to-end test and
// the khoj-school-simdevice command use it.
package sim

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/school/internal/auth"
)

const api = "/api/school/v1/devices/"

// Device is one simulated computer.
type Device struct {
	Base   string // dashboard URL
	ID     string // device_id
	Name   string
	Client *http.Client
	Clock  func() time.Time // for the dates in usage reports; time.Now if nil

	mu        sync.Mutex
	Token     string
	SchoolKey ed25519.PublicKey
	School    string
	Ownership string
	Config    map[string]any
	etag      string
	Locked    bool
	Paused    bool
	Messages  []string
	Handled   []string // command types acted on, in order
	Rejected  int      // commands whose signature did not verify

	Seen  []ConfigSeen // every new configuration (200), in order
	Reset bool         // it sent the factory-reset notice
}

// Error is a non-2xx reply.
type Error struct {
	Status int
	Code   string
}

func (e *Error) Error() string { return fmt.Sprintf("HTTP %d %s", e.Status, e.Code) }

func (d *Device) client() *http.Client {
	if d.Client != nil {
		return d.Client
	}
	return &http.Client{Timeout: 40 * time.Second}
}

func (d *Device) call(ctx context.Context, method, path string, in, out any) (int, http.Header, error) {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(d.Base, "/")+api+path, body)
	if err != nil {
		return 0, nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	d.mu.Lock()
	if d.Token != "" {
		req.Header.Set("Authorization", "Bearer "+d.Token)
	}
	if path == "config" && d.etag != "" {
		req.Header.Set("If-None-Match", d.etag)
	}
	d.mu.Unlock()
	resp, err := d.client().Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 300 && resp.StatusCode != http.StatusNotModified {
		var e struct {
			Error string `json:"error"`
		}
		json.Unmarshal(b, &e)
		return resp.StatusCode, resp.Header, &Error{resp.StatusCode, e.Error}
	}
	if out != nil && len(b) > 0 && resp.StatusCode != http.StatusNotModified {
		if err := json.Unmarshal(b, out); err != nil {
			return resp.StatusCode, resp.Header, err
		}
	}
	return resp.StatusCode, resp.Header, nil
}

// Enrolment is the dashboard's reply to an enrolment.
type Enrolment struct {
	DeviceToken  string `json:"device_token"`
	DeviceName   string `json:"device_name"`
	Ownership    string `json:"ownership"`
	AdminPINHash string `json:"admin_pin_hash"`
	SchoolKey    string `json:"school_key"`
	School       struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"school"`
}

func (d *Device) take(e Enrolment) error {
	k, err := base64.StdEncoding.DecodeString(e.SchoolKey)
	if err != nil || len(k) != ed25519.PublicKeySize {
		return errors.New("bad school key")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Token, d.SchoolKey, d.School, d.Ownership = e.DeviceToken, k, e.School.ID, e.Ownership
	return nil
}

// EnrolCode enrols with a typed code.
func (d *Device) EnrolCode(ctx context.Context, code string) error {
	var e Enrolment
	if _, _, err := d.call(ctx, http.MethodPost, "enrol", map[string]string{"code": code, "device_id": d.ID, "device_name": d.Name, "khoj_version": "2026.12.2"}, &e); err != nil {
		return err
	}
	return d.take(e)
}

// EnrolFile enrols from an enrolment file (USB or disk image), checking its
// signature first as the computer does.
func (d *Device) EnrolFile(ctx context.Context, file []byte) error {
	var f struct {
		SchoolURL, EnrolmentToken, Ownership, ExpiresAt, AdminPINHash, SchoolKey, Signature string
	}
	var raw map[string]any
	if err := json.Unmarshal(file, &raw); err != nil {
		return err
	}
	str := func(k string) string { v, _ := raw[k].(string); return v }
	f.SchoolURL, f.EnrolmentToken, f.Ownership, f.ExpiresAt = str("school_url"), str("enrolment_token"), str("ownership"), str("expires_at")
	f.AdminPINHash, f.SchoolKey, f.Signature = str("admin_pin_hash"), str("school_key"), str("signature")
	key, err := base64.StdEncoding.DecodeString(f.SchoolKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("file: bad key")
	}
	signed := []byte(f.SchoolURL + "\n" + f.EnrolmentToken + "\n" + f.Ownership + "\n" + f.ExpiresAt + "\n" + f.AdminPINHash + "\n")
	if !auth.VerifySig(key, auth.DomainEnrolFile, signed, f.Signature) {
		return errors.New("file: bad signature")
	}
	var e Enrolment
	if _, _, err := d.call(ctx, http.MethodPost, "enrol", map[string]string{"token": f.EnrolmentToken, "device_id": d.ID, "device_name": d.Name}, &e); err != nil {
		return err
	}
	if e.SchoolKey != f.SchoolKey {
		return errors.New("reply key differs from the file's key")
	}
	return d.take(e)
}

// Pair is a pairing request in progress.
type Pair struct {
	Token string `json:"pair_token"`
	QRURL string `json:"qr_url"`
	Match string `json:"match"`
	Lab   string `json:"lab"`
}

// PairStart asks to join by QR code or over the LAN.
func (d *Device) PairStart(ctx context.Context, source string) (Pair, error) {
	var p Pair
	_, _, err := d.call(ctx, http.MethodPost, "pair/start", map[string]string{"device_id": d.ID, "device_name": d.Name, "source": source}, &p)
	return p, err
}

// PairWait polls until the request is approved, denied or ends.
func (d *Device) PairWait(ctx context.Context, p Pair) (string, error) {
	for {
		var st struct {
			State     string    `json:"state"`
			Enrolment Enrolment `json:"enrolment"`
		}
		if _, _, err := d.call(ctx, http.MethodGet, "pair/status?t="+p.Token, nil, &st); err != nil {
			return "", err
		}
		switch st.State {
		case "approved":
			return st.State, d.take(st.Enrolment)
		case "denied", "expired":
			return st.State, nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
}

// FetchConfig gets the configuration (304 keeps the last one).
func (d *Device) FetchConfig(ctx context.Context) (int, error) {
	var c map[string]any
	status, h, err := d.call(ctx, http.MethodGet, "config", nil, &c)
	if err != nil {
		return status, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if status == http.StatusOK {
		d.Config, d.etag = c, h.Get("ETag")
		seen := ConfigSeen{At: time.Now().UTC().Truncate(time.Second)}
		seen.ValidUntil, _ = c["valid_until"].(string)
		if r, ok := c["roster"].([]any); ok {
			seen.Roster = len(r)
			for _, e := range r {
				if m, ok := e.(map[string]any); ok {
					if cl, _ := m["class"].(string); cl != "" && !slices.Contains(seen.Classes, cl) {
						seen.Classes = append(seen.Classes, cl)
					}
				}
			}
		}
		d.Seen = append(d.Seen, seen)
	}
	return status, nil
}

// Policy is the policy part of the last configuration.
func (d *Device) Policy() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	p, _ := d.Config["policy"].(map[string]any)
	return p
}

// FactoryReset sends the notice policyd sends just before a factory reset
// from the recovery menu: the ownership mode and the time, nothing else.
func (d *Device) FactoryReset(ctx context.Context) error {
	now := time.Now()
	if d.Clock != nil {
		now = d.Clock()
	}
	_, _, err := d.call(ctx, http.MethodPost, "factory-reset", map[string]any{"schema": 1, "ownership": "school_lab", "reset_at": now.UTC().Format(time.RFC3339)}, nil)
	if err == nil {
		d.mu.Lock()
		d.Reset = true
		d.mu.Unlock()
	}
	return err
}

// Report sends update status and two days of use.
func (d *Device) Report(ctx context.Context, version string) error {
	if _, _, err := d.call(ctx, http.MethodPost, "update-status", map[string]any{"schema": 1, "channel": "stable", "version": version, "state": "idle"}, nil); err != nil {
		return err
	}
	now := time.Now()
	if d.Clock != nil {
		now = d.Clock()
	}
	days := []map[string]any{
		{"date": now.Format("2006-01-02"), "minutes": 42, "apps": map[string]int{"khoj-books": 20}, "safety_alerts": 0, "clock_changes": 0},
		{"date": now.AddDate(0, 0, -1).Format("2006-01-02"), "minutes": 75},
	}
	_, _, err := d.call(ctx, http.MethodPost, "usage", map[string]any{"schema": 1, "days": days}, nil)
	return err
}

type command struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Minutes      int    `json:"minutes"`
	Text         string `json:"text"`
	DelaySeconds int    `json:"delay_seconds"`
	Signed       string `json:"signed"`
	Sig          string `json:"sig"`
}

// Poll waits up to wait seconds for commands, acts on them and acks.
func (d *Device) Poll(ctx context.Context, wait int) (int, error) {
	d.mu.Lock()
	state := map[string]bool{"locked": d.Locked, "internet_paused": d.Paused}
	d.mu.Unlock()
	var out struct {
		Commands []command `json:"commands"`
	}
	if _, _, err := d.call(ctx, http.MethodPost, "commands/poll", map[string]any{"wait": wait, "state": state}, &out); err != nil {
		return 0, err
	}
	for _, c := range out.Commands {
		result, why := "done", ""
		signed, err := base64.StdEncoding.DecodeString(c.Signed)
		var body struct {
			ID, DeviceID, Type string
		}
		json.Unmarshal(signed, &struct {
			ID       *string `json:"id"`
			DeviceID *string `json:"device_id"`
			Type     *string `json:"type"`
		}{&body.ID, &body.DeviceID, &body.Type})
		d.mu.Lock()
		ok := err == nil && auth.VerifySig(d.SchoolKey, auth.DomainCommand, signed, c.Sig) && body.ID == c.ID && body.DeviceID == d.ID && body.Type == c.Type
		if !ok {
			d.Rejected++
			result, why = "failed", "bad_signature"
		} else {
			switch c.Type {
			case "lock":
				d.Locked = true
			case "unlock":
				d.Locked = false
			case "pause_internet":
				d.Paused = true
			case "resume_internet":
				d.Paused = false
			case "message":
				d.Messages = append(d.Messages, c.Text)
			}
			d.Handled = append(d.Handled, c.Type)
		}
		state := map[string]bool{"locked": d.Locked, "internet_paused": d.Paused}
		d.mu.Unlock()
		ack := map[string]any{"result": result, "state": state}
		if why != "" {
			ack["error"] = why
		}
		if _, _, err := d.call(ctx, http.MethodPost, "commands/"+c.ID+"/ack", ack, nil); err != nil {
			return len(out.Commands), err
		}
	}
	return len(out.Commands), nil
}

// ConfigSeen is one new configuration the device got: when, its
// valid_until, and the roster's size and classes.
type ConfigSeen struct {
	At         time.Time `json:"at"`
	ValidUntil string    `json:"valid_until"`
	Roster     int       `json:"roster"`
	Classes    []string  `json:"classes"`
}

// Snapshot is a copy of the device's state for reports.
type Snapshot struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	School   string       `json:"school"`
	Locked   bool         `json:"locked"`
	Paused   bool         `json:"internet_paused"`
	Messages []string     `json:"messages"`
	Handled  []string     `json:"handled"`
	Rejected int          `json:"rejected"`
	Apps     any          `json:"allowed_apps"`
	Configs  []ConfigSeen `json:"configs"`
	Reset    bool         `json:"factory_reset"`
}

// Snapshot copies the state.
func (d *Device) Snapshot() Snapshot {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := Snapshot{ID: d.ID, Name: d.Name, School: d.School, Locked: d.Locked, Paused: d.Paused, Messages: append([]string(nil), d.Messages...),
		Handled: append([]string(nil), d.Handled...), Rejected: d.Rejected, Configs: append([]ConfigSeen(nil), d.Seen...), Reset: d.Reset}
	if p, ok := d.Config["policy"].(map[string]any); ok {
		s.Apps = p["allowed_apps"]
	}
	return s
}
