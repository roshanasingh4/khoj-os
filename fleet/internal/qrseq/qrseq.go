// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package qrseq splits a bundle into a numbered sequence of QR codes, for
// a school with no internet and no USB stick: an inspector's phone scans
// them off the screen or a printed sheet. Each frame is plain text in the
// QR alphanumeric set:
//
//	KF1/<id>/<i>/<n>/<base32 data>
//
// id is the first 8 hex digits of the bundle's SHA-256, so frames from two
// bundles can't be mixed and the joined bundle is checked.
package qrseq

import (
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"rsc.io/qr"
)

// ChunkBytes is the bundle bytes per QR code (about 730 characters, a
// version 17 code at level M: easy for a phone to read off a screen).
const ChunkBytes = 450

const prefix = "KF1/"

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// ID is the sequence id of a bundle.
func ID(data []byte) string {
	h := sha256.Sum256(data)
	return strings.ToUpper(hex.EncodeToString(h[:4]))
}

// Frames splits data into QR frame texts.
func Frames(data []byte) []string {
	id := ID(data)
	n := (len(data) + ChunkBytes - 1) / ChunkBytes
	if n == 0 {
		n = 1
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		end := min((i+1)*ChunkBytes, len(data))
		out = append(out, fmt.Sprintf("%s%s/%d/%d/%s", prefix, id, i+1, n, b32.EncodeToString(data[i*ChunkBytes:end])))
	}
	return out
}

// Join puts frames back together, in any order, ignoring repeats and blank
// lines. It says which frames are missing.
func Join(frames []string) ([]byte, error) {
	var id string
	total := 0
	parts := map[int][]byte{}
	for _, f := range frames {
		f = strings.ToUpper(strings.TrimSpace(f))
		if f == "" {
			continue
		}
		if !strings.HasPrefix(f, prefix) {
			return nil, errors.New("not a Khoj lab report QR code")
		}
		fs := strings.SplitN(strings.TrimPrefix(f, prefix), "/", 4)
		if len(fs) != 4 {
			return nil, errors.New("damaged QR code text")
		}
		i, err1 := strconv.Atoi(fs[1])
		n, err2 := strconv.Atoi(fs[2])
		if err1 != nil || err2 != nil || n < 1 || n > 10000 || i < 1 || i > n {
			return nil, errors.New("damaged QR code numbering")
		}
		if id == "" {
			id, total = fs[0], n
		} else if fs[0] != id || n != total {
			return nil, errors.New("QR codes from two different reports")
		}
		data, err := b32.DecodeString(fs[3])
		if err != nil {
			return nil, fmt.Errorf("QR code %d is damaged", i)
		}
		parts[i] = data
	}
	if id == "" {
		return nil, errors.New("no QR codes")
	}
	var missing []int
	for i := 1; i <= total; i++ {
		if _, ok := parts[i]; !ok {
			missing = append(missing, i)
		}
	}
	if len(missing) > 0 {
		sort.Ints(missing)
		return nil, &MissingError{Total: total, Missing: missing}
	}
	var out []byte
	for i := 1; i <= total; i++ {
		out = append(out, parts[i]...)
	}
	if ID(out) != id {
		return nil, errors.New("the joined report does not match its QR codes")
	}
	return out, nil
}

// MissingError lists frames not scanned yet.
type MissingError struct {
	Total   int
	Missing []int
}

func (e *MissingError) Error() string {
	s := make([]string, len(e.Missing))
	for i, m := range e.Missing {
		s[i] = strconv.Itoa(m)
	}
	return fmt.Sprintf("%d of %d QR codes are missing: %s", len(e.Missing), e.Total, strings.Join(s, ", "))
}

// Code encodes one frame.
func Code(frame string) (*qr.Code, error) { return qr.Encode(frame, qr.M) }

// PNG renders one frame with a quiet zone, scale pixels per module.
func PNG(frame string, scale int) ([]byte, error) {
	c, err := Code(frame)
	if err != nil {
		return nil, err
	}
	c.Scale = scale
	return c.PNG(), nil
}
