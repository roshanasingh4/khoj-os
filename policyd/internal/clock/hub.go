// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package clock

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// HubTimeContext is signed with the time, so the signature means nothing
// anywhere else.
const HubTimeContext = "khoj-hub-time/1"

// MaxHubRoundTrip is the longest hub request whose time is used.
const MaxHubRoundTrip = 5 * time.Second

// Hub asks a school hub for its signed time (docs/contracts.md, "Hub
// time"). The hub's Ed25519 public key is pinned in the device's
// configuration; the random nonce makes a recorded answer useless.
type Hub struct {
	URL  string
	Key  ed25519.PublicKey
	HTTP *http.Client
}

// HubTimeMessage is the signed message.
func HubTimeMessage(nonce, t string) []byte {
	return []byte(HubTimeContext + "\n" + nonce + "\n" + t)
}

// LoadHub reads a hub time configuration file: lines url=<http(s) URL>
// and key=<base64 Ed25519 public key>, # for comments. A missing file
// gives nil and no error.
func LoadHub(path string) (*Hub, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := &Hub{HTTP: &http.Client{
		Timeout:       MaxHubRoundTrip,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	sc := bufio.NewScanner(io.LimitReader(f, 4096))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: bad line %q", path, line)
		}
		switch strings.TrimSpace(k) {
		case "url":
			h.URL = strings.TrimSpace(v)
		case "key":
			key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(v))
			if err != nil || len(key) != ed25519.PublicKeySize {
				return nil, fmt.Errorf("%s: key must be a base64 Ed25519 public key", path)
			}
			h.Key = key
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	u, err := url.Parse(h.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" {
		return nil, fmt.Errorf("%s: url must be http(s)://host/path", path)
	}
	if h.Key == nil {
		return nil, fmt.Errorf("%s: no key", path)
	}
	return h, nil
}

// Fetch asks the hub for the time and checks its signature. The time
// returned is the hub's plus half the round trip.
func (h *Hub) Fetch(ctx context.Context) (time.Time, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Time{}, err
	}
	nonce := hex.EncodeToString(b[:])
	ctx, cancel := context.WithTimeout(ctx, MaxHubRoundTrip)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.URL+"?nonce="+nonce, nil)
	if err != nil {
		return time.Time{}, err
	}
	req.Header.Set("Accept", "application/json")
	start := time.Now()
	resp, err := h.HTTP.Do(req)
	if err != nil {
		return time.Time{}, err
	}
	defer resp.Body.Close()
	rtt := time.Since(start) // monotonic
	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("hub time: HTTP %d", resp.StatusCode)
	}
	var body struct {
		Time  string `json:"time"`
		Nonce string `json:"nonce"`
		Sig   string `json:"sig"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&body); err != nil {
		return time.Time{}, fmt.Errorf("hub time: %w", err)
	}
	if rtt > MaxHubRoundTrip {
		return time.Time{}, errors.New("hub time: answer too slow")
	}
	sig, err := base64.StdEncoding.DecodeString(body.Sig)
	if err != nil || body.Nonce != nonce || !ed25519.Verify(h.Key, HubTimeMessage(nonce, body.Time), sig) {
		return time.Time{}, errors.New("hub time: bad signature")
	}
	t, err := time.Parse(time.RFC3339Nano, body.Time)
	if err != nil {
		return time.Time{}, fmt.Errorf("hub time: %w", err)
	}
	return t.Add(rtt / 2), nil
}
