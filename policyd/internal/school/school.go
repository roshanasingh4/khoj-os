// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package school talks to a school dashboard (the school/ component): device
// enrolment and the device configuration of school lab and school-issued
// computers, as in docs/contracts.md ("School dashboard device endpoints").
// It also reads enrolment files (written during lab imaging or on a USB
// stick) and enrolment QR codes.
package school

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// Ownership modes (docs/contracts.md, "Device ownership modes").
const (
	Family = "family"
	Lab    = "school_lab"
	Issued = "school_issued"
)

// IsSchool reports whether o is one of the school modes.
func IsSchool(o string) bool { return o == Lab || o == Issued }

// Limits.
const (
	MaxConfigBytes = 8 << 20 // a roster with small photos
	MaxRoster      = 2000
	MaxPhotoBytes  = 48 << 10
	MaxFileBytes   = 16 << 10
)

// Errors with a meaning for the caller.
var (
	ErrUnauthorized = errors.New("school: device token unknown or revoked")
	ErrReleased     = errors.New("school: the school released this computer")
	ErrCodeInvalid  = errors.New("school: enrolment code or token unknown, expired or used")
	ErrRateLimited  = errors.New("school: rate limited")
	ErrNotFound     = errors.New("school: endpoint not found")
	ErrBadQR        = errors.New("school: not a Khoj enrolment QR code")
	ErrBadFile      = errors.New("school: not a Khoj enrolment file")
	ErrUnsigned     = errors.New("school: the enrolment file is not signed by a school")
)

// HTTPError is any other unexpected reply.
type HTTPError struct {
	Status int
	Code   string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("school: HTTP %d %s", e.Status, e.Code) }

// Info names the school.
type Info struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Exam is the school's exam switch, separate from the policy so a teacher
// can start an exam for a lab without editing the policy.
type Exam struct {
	Active bool      `json:"active"`
	Until  time.Time `json:"until"`
	Sites  []string  `json:"sites"`
}

// LabSettings are the lab-mode settings. Missing fields take the defaults
// (lab mode on, guests allowed).
type LabSettings struct {
	RestoreOnReboot bool `json:"restore_on_reboot"`
	Guest           bool `json:"guest"`
}

// Student is one entry of a class roster.
type Student struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Class   string `json:"class,omitempty"`
	Section string `json:"section,omitempty"`
	// PINHash is the student's sign-in PIN, in the guardian PIN's hash
	// format. Without one, tapping the name signs in.
	PINHash string `json:"pin_hash,omitempty"`
	// CardHash is the hex SHA-256 of the secret on the student's QR card.
	CardHash string `json:"card_hash,omitempty"`
	// Photo is a small JPEG, base64.
	Photo string `json:"photo,omitempty"`
}

// Config is GET /api/school/v1/devices/config.
type Config struct {
	School       Info              `json:"school"`
	Ownership    string            `json:"ownership"`
	Policy       policy.Policy     `json:"policy"`
	SchoolHours  []policy.RunHours `json:"school_hours"`
	Exam         Exam              `json:"exam"`
	Lab          LabSettings       `json:"lab"`
	Roster       []Student         `json:"roster"`
	AdminPINHash string            `json:"admin_pin_hash,omitempty"`
	// ValidUntil is the next timetable change (a lab booking starting or
	// ending): the roster is dropped then and the config fetched again.
	ValidUntil *time.Time `json:"valid_until,omitempty"`
}

// DefaultConfig is the configuration of a school computer that has not
// heard from its school yet: the default policy, no school hours, lab mode
// on and guests allowed.
func DefaultConfig() Config {
	return Config{
		Policy:      policy.Default(),
		SchoolHours: []policy.RunHours{},
		Exam:        Exam{Sites: []string{}},
		Lab:         LabSettings{RestoreOnReboot: true, Guest: true},
		Roster:      []Student{},
	}
}

// ParseConfig reads and checks a configuration.
func ParseConfig(data []byte) (Config, error) {
	var raw struct {
		Config
		Policy json.RawMessage `json:"policy"`
	}
	raw.Config = DefaultConfig()
	if err := json.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("school: config: %w", err)
	}
	c := raw.Config
	if len(raw.Policy) > 0 && string(raw.Policy) != "null" {
		p, err := policy.Parse(raw.Policy)
		if err != nil {
			return Config{}, fmt.Errorf("school: config: %w", err)
		}
		c.Policy = p
	} else {
		c.Policy = policy.Default()
	}
	if c.Ownership != "" && !IsSchool(c.Ownership) {
		return Config{}, fmt.Errorf("school: config: bad ownership %q", c.Ownership)
	}
	// School hours follow the run hours rules.
	check := policy.Default()
	check.RunHours = c.SchoolHours
	if err := check.Normalize(); err != nil {
		return Config{}, fmt.Errorf("school: config: school_hours: %w", err)
	}
	c.SchoolHours = check.RunHours
	ex := policy.Default()
	ex.ExamSites = c.Exam.Sites
	if err := ex.Normalize(); err != nil {
		return Config{}, fmt.Errorf("school: config: exam: %w", err)
	}
	c.Exam.Sites = ex.ExamSites
	if len(c.Roster) > MaxRoster {
		return Config{}, fmt.Errorf("school: config: at most %d students", MaxRoster)
	}
	if c.Roster == nil {
		c.Roster = []Student{}
	}
	seen := map[string]bool{}
	for i := range c.Roster {
		s := &c.Roster[i]
		if !ValidID(s.ID) || seen[s.ID] {
			return Config{}, fmt.Errorf("school: config: roster[%d]: bad or repeated id", i)
		}
		seen[s.ID] = true
		s.Name = strings.TrimSpace(s.Name)
		if !ValidName(s.Name) || len(s.Class) > 32 || len(s.Section) > 32 {
			return Config{}, fmt.Errorf("school: config: roster[%d]: bad name, class or section", i)
		}
		if s.CardHash != "" {
			if b, err := hex.DecodeString(s.CardHash); err != nil || len(b) != sha256.Size {
				return Config{}, fmt.Errorf("school: config: roster[%d]: bad card_hash", i)
			}
			s.CardHash = strings.ToLower(s.CardHash)
		}
		if s.Photo != "" {
			if b, err := base64.StdEncoding.DecodeString(s.Photo); err != nil || len(b) > MaxPhotoBytes ||
				len(b) < 3 || b[0] != 0xff || b[1] != 0xd8 {
				s.Photo = "" // not a small JPEG: show initials instead
			}
		}
	}
	return c, nil
}

// ValidID reports whether id is a usable roster or school id.
func ValidID(id string) bool {
	if len(id) < 1 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

// ValidName reports whether s is 1 to 64 printable characters.
func ValidName(s string) bool {
	n := utf8.RuneCountInString(s)
	if !utf8.ValidString(s) || n < 1 || n > 64 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// Card payloads are "KHOJCARD1:<student id>:<secret>".
const cardPrefix = "KHOJCARD1:"

// ParseCard splits a scanned card into the student id and its secret.
func ParseCard(payload string) (id, secret string, ok bool) {
	rest, found := strings.CutPrefix(strings.TrimSpace(payload), cardPrefix)
	if !found {
		return "", "", false
	}
	id, secret, found = strings.Cut(rest, ":")
	if !found || !ValidID(id) || len(secret) < 16 || len(secret) > 256 {
		return "", "", false
	}
	return id, secret, true
}

// CardMatches checks a card's secret against a roster card hash, in
// constant time.
func CardMatches(secret, hash string) bool {
	if hash == "" {
		return false
	}
	want, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	got := sha256.Sum256([]byte(secret))
	return subtle.ConstantTimeCompare(got[:], want) == 1
}

// ParseQR reads an enrolment QR code, "https://<school>/enrol?code=ABCD-EFGH"
// (the school dashboard's base URL may have a path), into the base URL and
// the code.
func ParseQR(payload string) (base, code string, err error) {
	u, err := url.Parse(strings.TrimSpace(payload))
	if err != nil || u.Fragment != "" {
		return "", "", ErrBadQR
	}
	c := u.Query().Get("code")
	if c == "" || len(u.Query()) != 1 {
		return "", "", ErrBadQR
	}
	p, ok := strings.CutSuffix(strings.TrimRight(u.Path, "/"), "/enrol")
	if !ok {
		return "", "", ErrBadQR
	}
	u.Path, u.RawPath, u.RawQuery = p, "", ""
	base, err = dashboard.NormalizeURL(u.String())
	if err != nil {
		return "", "", ErrBadQR
	}
	code, err = dashboard.NormalizeCode(c)
	if err != nil {
		return "", "", ErrBadQR
	}
	return base, code, nil
}

// File is a verified enrolment file: written during lab imaging
// (/etc/khoj/school-enrolment.json) or put on a USB stick (khoj-enrol.json).
// See ReadSigned.
type File struct {
	SchoolURL      string
	SchoolName     string
	LabName        string
	EnrolmentToken string
	Ownership      string
	Language       string
	AdminPINHash   string
	ExpiresAt      time.Time
	// SchoolKey is the key that signed the file.
	SchoolKey string
}

func (ef *File) check() error {
	var err error
	if ef.SchoolURL, err = NormalizeBase(ef.SchoolURL, true); err != nil {
		return ErrBadFile
	}
	if l := len(ef.EnrolmentToken); l < 16 || l > 512 || !IsSchool(ef.Ownership) {
		return ErrBadFile
	}
	// The setup languages (as policyd's onboarding); others mean English.
	switch ef.Language {
	case "en", "hi", "mr", "bn", "ta", "te", "gu", "kn":
	default:
		ef.Language = "en"
	}
	if ef.SchoolName != "" && !ValidName(ef.SchoolName) {
		ef.SchoolName = ""
	}
	if ef.LabName != "" && !ValidName(ef.LabName) {
		ef.LabName = ""
	}
	return nil
}

func globSorted(pat string) ([]string, error) {
	m, err := filepath.Glob(pat)
	slices.Sort(m)
	return m, err
}

// EnrolRequest is POST /api/school/v1/devices/enrol. Exactly one of Code
// (typed or scanned) and Token (from an enrolment file) is set.
type EnrolRequest struct {
	Code       string `json:"code,omitempty"`
	Token      string `json:"token,omitempty"`
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Ownership  string `json:"ownership"`
	Version    string `json:"khoj_version"`
}

// Enrolment is the reply to a successful enrolment.
type Enrolment struct {
	DeviceToken  string `json:"device_token"`
	School       Info   `json:"school"`
	DeviceName   string `json:"device_name"`
	Ownership    string `json:"ownership"`
	AdminPINHash string `json:"admin_pin_hash"`
	SchoolKey    string `json:"school_key"`
}

// Client calls a school dashboard.
type Client struct {
	HTTP    *http.Client
	Version string
}

// New returns a client that does not follow redirects, so the device token
// only goes to the school's own dashboard.
func New(version string) *Client {
	return &Client{
		HTTP: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Version: version,
	}
}

// check validates an enrolment reply (from enrol, or a pairing approval).
func (e *Enrolment) check() error {
	if e.DeviceToken == "" || len(e.DeviceToken) > 512 {
		return errors.New("school: no device token in reply")
	}
	if !IsSchool(e.Ownership) {
		return errors.New("school: bad ownership in reply")
	}
	if _, err := ParseKey(e.SchoolKey); err != nil {
		return err
	}
	if !ValidName(e.School.Name) {
		e.School.Name = ""
	}
	if !ValidName(e.DeviceName) {
		e.DeviceName = ""
	}
	return nil
}

// Enrol enrols the device with a code or an enrolment token.
func (c *Client) Enrol(ctx context.Context, base string, req EnrolRequest) (*Enrolment, error) {
	req.Version = c.Version
	var out Enrolment
	if _, _, err := c.do(ctx, http.MethodPost, base+"/api/school/v1/devices/enrol", "", "", req, &out); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrCodeInvalid
		}
		return nil, err
	}
	if out.Ownership == "" {
		out.Ownership = req.Ownership
	}
	if err := out.check(); err != nil {
		return nil, err
	}
	return &out, nil
}

// ConfigReply is the answer to FetchConfig.
type ConfigReply struct {
	NotModified bool
	Config      Config
	ETag        string
}

// FetchConfig gets the device configuration, sending etag as If-None-Match.
// From a plain-http LAN hub the body must carry the school's signature
// (X-Khoj-Signature over CtxConfig + body) for the pinned key.
func (c *Client) FetchConfig(ctx context.Context, base, token, etag, key string) (*ConfigReply, error) {
	status, hdr, data, err := c.raw(ctx, http.MethodGet, base+"/api/school/v1/devices/config", token, etag, nil)
	if errors.Is(err, ErrReleased) && IsLANBase(base) {
		// Over plain http on the school network anyone could answer 410
		// and free a lab computer, so the release must be signed too.
		if verr := Verify(key, CtxConfig, data, hdr.Get("X-Khoj-Signature")); verr != nil {
			return nil, fmt.Errorf("school: unsigned release ignored: %w", verr)
		}
	}
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotModified {
		return &ConfigReply{NotModified: true, ETag: etag}, nil
	}
	if IsLANBase(base) {
		if err := Verify(key, CtxConfig, data, hdr.Get("X-Khoj-Signature")); err != nil {
			return nil, err
		}
	}
	cfg, err := ParseConfig(data)
	if err != nil {
		return nil, err
	}
	return &ConfigReply{Config: cfg, ETag: hdr.Get("ETag")}, nil
}

// ReportUpdateStatus sends the computer's OS version and update state
// (POST /api/school/v1/devices/update-status, the dashboard's body).
func (c *Client) ReportUpdateStatus(ctx context.Context, base, token string, body any) error {
	_, _, err := c.do(ctx, http.MethodPost, base+"/api/school/v1/devices/update-status", token, "", body, nil)
	return err
}

// NotifyFactoryReset tells the school this computer is about to be reset
// from the recovery menu (POST /api/school/v1/devices/factory-reset; the
// body says nothing about anyone who used it).
func (c *Client) NotifyFactoryReset(ctx context.Context, base, token string, body any) error {
	_, _, err := c.do(ctx, http.MethodPost, base+"/api/school/v1/devices/factory-reset", token, "", body, nil)
	return err
}

// Unenrol tells the school to forget the device.
func (c *Client) Unenrol(ctx context.Context, base, token string) error {
	_, _, err := c.do(ctx, http.MethodPost, base+"/api/school/v1/devices/unenrol", token, "", struct{}{}, nil)
	return err
}

func (c *Client) do(ctx context.Context, method, u, token, etag string, in, out any) (int, http.Header, error) {
	status, hdr, data, err := c.raw(ctx, method, u, token, etag, in)
	if err != nil {
		return 0, nil, err
	}
	if out != nil && status != http.StatusNoContent && status != http.StatusNotModified {
		if err := json.Unmarshal(data, out); err != nil {
			return 0, nil, fmt.Errorf("school: bad reply: %w", err)
		}
	}
	return status, hdr, nil
}

func (c *Client) raw(ctx context.Context, method, u, token, etag string, in any) (int, http.Header, []byte, error) {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return 0, nil, nil, err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, nil, nil, fmt.Errorf("school: %s %s: %w", method, u, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxConfigBytes+1))
	if err != nil {
		return 0, nil, nil, err
	}
	if len(data) > MaxConfigBytes {
		return 0, nil, nil, errors.New("school: reply too large")
	}
	if resp.StatusCode == http.StatusNotModified || resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp.StatusCode, resp.Header, data, nil
	}
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(data, &e)
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return 0, nil, nil, ErrUnauthorized
	case resp.StatusCode == http.StatusGone && e.Error == "released":
		// The body and headers come back so that FetchConfig can check a
		// release over the school network is signed.
		return resp.StatusCode, resp.Header, data, ErrReleased
	case resp.StatusCode == http.StatusTooManyRequests:
		return 0, nil, nil, ErrRateLimited
	case resp.StatusCode == http.StatusNotFound && e.Error == "code_invalid":
		return 0, nil, nil, ErrCodeInvalid
	case resp.StatusCode == http.StatusNotFound:
		return 0, nil, nil, ErrNotFound
	}
	return 0, nil, nil, &HTTPError{Status: resp.StatusCode, Code: e.Error}
}
