// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package school

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
)

// Signing contexts (docs/contracts.md, "School dashboard"). Every school
// signature starts with one of these lines, so a signature made for one
// purpose cannot be used for another.
const (
	CtxEnrolment = "khoj-school/enrol-file/v1\n"
	CtxConfig    = "khoj-school/config/v1\n"
	CtxCommand   = "khoj-school/command/v1\n"
)

// Errors about keys and signatures.
var (
	ErrBadKey       = errors.New("school: bad school key")
	ErrBadSignature = errors.New("school: signature does not match the school key")
	ErrKeyMismatch  = errors.New("school: not the school this computer belongs to")
	ErrExpired      = errors.New("school: enrolment file expired")
)

// ParseKey reads a school public key: base64 (standard) of the 32-byte
// Ed25519 key.
func ParseKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, ErrBadKey
	}
	return ed25519.PublicKey(b), nil
}

// Fingerprint is what the admin compares on the computer and on the school
// dashboard: the first 8 bytes of the key's SHA-256 in four groups.
func Fingerprint(key string) string {
	k, err := ParseKey(key)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(k)
	h := strings.ToUpper(hex.EncodeToString(sum[:8]))
	return h[0:4] + " " + h[4:8] + " " + h[8:12] + " " + h[12:16]
}

// Verify checks a base64 Ed25519 signature over ctx + msg with key.
func Verify(key, ctx string, msg []byte, sig string) error {
	k, err := ParseKey(key)
	if err != nil {
		return err
	}
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sig))
	if err != nil || len(s) != ed25519.SignatureSize {
		return ErrBadSignature
	}
	if !ed25519.Verify(k, append([]byte(ctx), msg...), s) {
		return ErrBadSignature
	}
	return nil
}

// CheckPinned refuses key if the computer already trusts another school key.
func CheckPinned(pinned, key string) error {
	if pinned == "" {
		return nil
	}
	a, err1 := ParseKey(pinned)
	b, err2 := ParseKey(key)
	if err1 != nil || err2 != nil || !a.Equal(b) {
		return ErrKeyMismatch
	}
	return nil
}

// KeyTrusted reports whether key is one of the school keys in the image:
// files matching the glob patterns, one base64 key per file.
func KeyTrusted(patterns []string, key string) bool {
	k, err := ParseKey(key)
	if err != nil {
		return false
	}
	for _, pat := range patterns {
		matches, _ := globSorted(pat)
		for _, m := range matches {
			data, err := os.ReadFile(m)
			if err != nil || len(data) > 1024 {
				continue
			}
			if t, err := ParseKey(string(data)); err == nil && t.Equal(k) {
				return true
			}
		}
	}
	return false
}

// signedFile is an enrolment file as school/ writes it: an imaging token
// baked into a disk image or a USB enrolment file.
type signedFile struct {
	Format         int    `json:"khoj_enrolment"`
	SchoolURL      string `json:"school_url"`
	SchoolName     string `json:"school_name"`
	LabName        string `json:"lab_name"`
	EnrolmentToken string `json:"enrolment_token"`
	Ownership      string `json:"ownership"`
	Language       string `json:"language"`
	AdminPINHash   string `json:"admin_pin_hash"`
	ExpiresAt      string `json:"expires_at"`
	SchoolKey      string `json:"school_key"`
	Signature      string `json:"signature"`
}

// FileMessage is what the school signs for an enrolment file, after
// CtxEnrolment: the fields that decide where and how the computer enrols.
func FileMessage(schoolURL, token, ownership, expiresAt, adminPINHash string) []byte {
	return []byte(schoolURL + "\n" + token + "\n" + ownership + "\n" + expiresAt + "\n" + adminPINHash + "\n")
}

// ReadSigned reads an enrolment file and checks its signature against the
// key in the file and, when the computer already trusts a school key,
// against that pinned key. Unsigned files are refused: offline enrolment
// only trusts the school's signature. now is used for expires_at.
func ReadSigned(path, pinned string, now time.Time) (*File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileBytes {
		return nil, ErrBadFile
	}
	var sf signedFile
	if err := json.Unmarshal(data, &sf); err != nil || sf.Format != 1 {
		return nil, ErrBadFile
	}
	if sf.Signature == "" || sf.SchoolKey == "" {
		return nil, ErrUnsigned
	}
	msg := FileMessage(sf.SchoolURL, sf.EnrolmentToken, sf.Ownership, sf.ExpiresAt, sf.AdminPINHash)
	if err := Verify(sf.SchoolKey, CtxEnrolment, msg, sf.Signature); err != nil {
		return nil, err
	}
	if err := CheckPinned(pinned, sf.SchoolKey); err != nil {
		return nil, err
	}
	ef := &File{SchoolURL: sf.SchoolURL, SchoolName: sf.SchoolName, LabName: sf.LabName, EnrolmentToken: sf.EnrolmentToken,
		Ownership: sf.Ownership, Language: sf.Language, AdminPINHash: sf.AdminPINHash, SchoolKey: sf.SchoolKey}
	if sf.ExpiresAt != "" {
		if ef.ExpiresAt, err = time.Parse(time.RFC3339, sf.ExpiresAt); err != nil {
			return nil, ErrBadFile
		}
	}
	if err := ef.check(); err != nil {
		return nil, err
	}
	if !ef.ExpiresAt.IsZero() && !now.Before(ef.ExpiresAt) {
		return nil, ErrExpired
	}
	return ef, nil
}

// FindSigned returns the first valid signed enrolment file matching one of
// the glob patterns, and the error of the last file that was refused (to
// tell the admin why a stick did not work).
func FindSigned(patterns []string, pinned string, now time.Time) (*File, error) {
	var last error
	for _, pat := range patterns {
		matches, _ := globSorted(pat)
		for _, m := range matches {
			ef, err := ReadSigned(m, pinned, now)
			if err == nil {
				return ef, nil
			}
			last = err
		}
	}
	return nil, last
}

// Pairing sources.
const (
	SourceQR  = "qr"
	SourceLAN = "lan"
)

// PairStart is the reply to POST /api/school/v1/devices/pair/start.
type PairStart struct {
	PairToken string    `json:"pair_token"`
	QRURL     string    `json:"qr_url"`
	Match     string    `json:"match"`
	ExpiresAt time.Time `json:"expires_at"`
	Lab       string    `json:"lab"`
}

// PairStatus is the reply to GET /api/school/v1/devices/pair/status:
// "approved" carries the enrolment (once).
type PairStatus struct {
	State     string     `json:"state"` // waiting, approved, denied, expired
	Enrolment *Enrolment `json:"enrolment"`
}

var matchCode = regexp.MustCompile(`^[0-9]{6}$`)

// StartPair starts QR pairing with the school dashboard (source "qr") or
// pairing over the school network with a hub (source "lan").
func (c *Client) StartPair(ctx context.Context, base, deviceID, deviceName, ownership, source string) (*PairStart, error) {
	var out PairStart
	body := map[string]string{"device_id": deviceID, "device_name": deviceName, "ownership": ownership, "source": source}
	if _, _, err := c.do(ctx, http.MethodPost, base+"/api/school/v1/devices/pair/start", "", "", body, &out); err != nil {
		return nil, err
	}
	if out.PairToken == "" || len(out.PairToken) > 512 {
		return nil, errors.New("school: no pair token in reply")
	}
	if !matchCode.MatchString(out.Match) {
		out.Match = ""
	}
	if !ValidName(out.Lab) {
		out.Lab = ""
	}
	if out.QRURL != "" {
		b, _ := url.Parse(base)
		q, err := url.Parse(out.QRURL)
		if err != nil || (q.Scheme != "https" && q.Scheme != "http") || (q.Host != b.Host && q.Scheme != "https") {
			return nil, errors.New("school: bad qr_url")
		}
	}
	return &out, nil
}

// PairState asks whether staff have approved the computer.
func (c *Client) PairState(ctx context.Context, base, pairToken string) (*PairStatus, error) {
	var out PairStatus
	u := base + "/api/school/v1/devices/pair/status?t=" + url.QueryEscape(pairToken)
	if _, _, err := c.do(ctx, http.MethodGet, u, "", "", nil, &out); err != nil {
		return nil, err
	}
	if out.State == "approved" {
		if out.Enrolment == nil {
			return nil, errors.New("school: approved without an enrolment")
		}
		if err := out.Enrolment.check(); err != nil {
			return nil, err
		}
	}
	return &out, nil
}

// NormalizeBase checks a school dashboard or hub address. It is
// NormalizeURL (https, or http for loopback), plus plain http for private
// LAN addresses, for LAN pairing with a school hub; there, the school's
// signatures, not TLS, prove who answers.
func NormalizeBase(raw string, lan bool) (string, error) {
	if b, err := dashboard.NormalizeURL(raw); err == nil {
		return b, nil
	}
	if !lan {
		return "", dashboard.ErrBadURL
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "http" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", dashboard.ErrBadURL
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if !(strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".lan") || (ip != nil && ip.IsPrivate())) {
		return "", dashboard.ErrBadURL
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

// IsLANBase reports whether base is a plain-http LAN address, whose
// replies must be signed by the school.
func IsLANBase(base string) bool {
	u, err := url.Parse(base)
	return err == nil && u.Scheme == "http" && !dashboard.IsLoopback(u.Hostname())
}
