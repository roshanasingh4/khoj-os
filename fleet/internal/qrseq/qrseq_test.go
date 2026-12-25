// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package qrseq

import (
	"bytes"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

func TestFramesJoinInAnyOrder(t *testing.T) {
	data := make([]byte, 2000)
	_, _ = rand.Read(data)
	frames := Frames(data)
	if len(frames) != 5 {
		t.Fatalf("want 5 frames, got %d", len(frames))
	}
	for _, f := range frames {
		if strings.Trim(f, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ/") != "" {
			t.Fatalf("frame has characters outside the QR alphanumeric set: %q", f)
		}
		if _, err := PNG(f, 4); err != nil {
			t.Fatal(err)
		}
	}
	shuffled := []string{frames[3], frames[0], "", frames[4], frames[1], frames[0], strings.ToLower(frames[2])}
	got, err := Join(shuffled)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("join: %v", err)
	}
	var me *MissingError
	if _, err := Join(frames[:3]); !errors.As(err, &me) || len(me.Missing) != 2 || me.Missing[0] != 4 {
		t.Fatalf("missing: %v", err)
	}
	other := Frames([]byte("another report"))
	if _, err := Join(append(frames[:4:4], other[0])); err == nil {
		t.Fatal("mixed reports joined")
	}
	// A changed character inside a frame is caught by the id check.
	bad := append([]string(nil), frames...)
	b := []byte(bad[2])
	if b[len(b)-3] == 'A' {
		b[len(b)-3] = 'B'
	} else {
		b[len(b)-3] = 'A'
	}
	bad[2] = string(b)
	if _, err := Join(bad); err == nil {
		t.Fatal("changed frame accepted")
	}
}
