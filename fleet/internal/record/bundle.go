// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package record

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
)

// Bundle kinds.
const (
	KindBundle = "khoj-fleet-bundle" // made by a school's collector, signed by it
	KindExport = "khoj-fleet-export" // made by a district server for funders, unsigned
)

const domainBundle = "khoj-fleet/bundle/v1\n"

// MaxBundle is the largest bundle accepted, after decompression.
const MaxBundle = 64 << 20

// School names the school a bundle is from.
type School struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	District string `json:"district,omitempty"`
	Block    string `json:"block,omitempty"`
}

// Item is a day record plus when the collector received it (by the
// collector's clock).
type Item struct {
	R          Envelope  `json:"r"`
	ReceivedAt time.Time `json:"received_at,omitempty"`
}

// Rejected is something a collector was sent that did not verify. It is
// passed on so that a failed attempt to change records is not hidden.
type Rejected struct {
	Line       []byte    `json:"line"`
	Reason     string    `json:"reason"`
	ReceivedAt time.Time `json:"received_at"`
}

// Bundle is what travels from a school to a district: on a USB stick, as
// QR codes, inside a PDF, or uploaded.
type Bundle struct {
	Schema    int        `json:"schema"`
	Kind      string     `json:"kind"`
	MadeAt    time.Time  `json:"made_at"`
	School    School     `json:"school"`
	Collector string     `json:"collector,omitempty"` // the collector's own seat name
	Records   []Item     `json:"records"`
	Status    []Envelope `json:"status"`
	Rejected  []Rejected `json:"rejected"`
}

type sealed struct {
	Body   []byte `json:"body"`
	PubKey []byte `json:"pubkey,omitempty"`
	Sig    []byte `json:"sig,omitempty"`
}

// BundleInfo says what was checked about the bundle as a whole.
type BundleInfo struct {
	SHA256   string // of the file as given
	Signed   bool
	SignerID string // device id of the collector key
}

// Seal encodes, signs (when priv is not nil) and gzips a bundle.
func Seal(b *Bundle, priv ed25519.PrivateKey) ([]byte, error) {
	b.Schema = Schema
	if b.Records == nil {
		b.Records = []Item{}
	}
	if b.Status == nil {
		b.Status = []Envelope{}
	}
	if b.Rejected == nil {
		b.Rejected = []Rejected{}
	}
	body, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	s := sealed{Body: body}
	if priv != nil {
		s.PubKey = priv.Public().(ed25519.PublicKey)
		s.Sig = ed25519.Sign(priv, append([]byte(domainBundle), body...))
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	zw.Name = "bundle.json"
	if _, err := zw.Write(raw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ErrBundleSignature means the bundle wrapper was changed after the
// collector signed it.
var ErrBundleSignature = errors.New("bundle signature does not match")

// OpenBundle reads a bundle (gzipped or not) and checks the collector's
// signature when there is one. It does not verify the records inside:
// call VerifyChain on them.
func OpenBundle(data []byte) (*Bundle, BundleInfo, error) {
	sum := sha256.Sum256(data)
	info := BundleInfo{SHA256: hex.EncodeToString(sum[:])}
	raw := data
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, info, fmt.Errorf("not a bundle: %v", err)
		}
		raw, err = io.ReadAll(io.LimitReader(zr, MaxBundle+1))
		if err != nil {
			return nil, info, fmt.Errorf("not a bundle: %v", err)
		}
		if len(raw) > MaxBundle {
			return nil, info, errors.New("bundle too large")
		}
	}
	var s sealed
	if err := json.Unmarshal(raw, &s); err != nil || len(s.Body) == 0 {
		return nil, info, errors.New("not a bundle")
	}
	if len(s.Sig) > 0 || len(s.PubKey) > 0 {
		if len(s.PubKey) != ed25519.PublicKeySize || len(s.Sig) != ed25519.SignatureSize ||
			!ed25519.Verify(ed25519.PublicKey(s.PubKey), append([]byte(domainBundle), s.Body...), s.Sig) {
			return nil, info, ErrBundleSignature
		}
		info.Signed = true
		info.SignerID = DeviceID(ed25519.PublicKey(s.PubKey))
	}
	var b Bundle
	if err := json.Unmarshal(s.Body, &b); err != nil {
		return nil, info, fmt.Errorf("not a bundle: %v", err)
	}
	if b.Schema != Schema || (b.Kind != KindBundle && b.Kind != KindExport) {
		return nil, info, fmt.Errorf("unsupported bundle (schema %d, kind %q)", b.Schema, b.Kind)
	}
	if b.Kind == KindBundle && !info.Signed {
		return nil, info, errors.New("a school bundle must be signed")
	}
	return &b, info, nil
}

// Envelopes returns the day records of a bundle.
func (b *Bundle) Envelopes() []Envelope {
	out := make([]Envelope, 0, len(b.Records))
	for _, it := range b.Records {
		out = append(out, it.R)
	}
	return out
}
