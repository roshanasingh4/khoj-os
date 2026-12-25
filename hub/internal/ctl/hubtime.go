package ctl

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Hub time (docs/contracts.md, "Hub time"): lab computers that pinned this hub's public key in
// /etc/khoj/hub-time.conf ask GET http://khoj.lan/time/v1?nonce=<32 hex> (the hub proxy passes it here) and get the
// hub's time signed with its Ed25519 key, over "khoj-hub-time/1\n" + nonce + "\n" + time.

// HubTimeContext must match khoj-policyd's (policyd/internal/clock/hub.go).
const HubTimeContext = "khoj-hub-time/1"

// timeKey reads, or on first use makes, the hub's time signing key (a 32-byte seed, base64, in the state folder).
func (s *Server) timeKey() (ed25519.PrivateKey, error) {
	p := filepath.Join(s.cfg.StateDir, "time.key")
	if b, err := os.ReadFile(p); err == nil {
		seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(seed) != ed25519.SeedSize {
			return nil, errors.New(p + ": not a base64 Ed25519 seed")
		}
		return ed25519.NewKeyFromSeed(seed), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	seed := make([]byte, ed25519.SeedSize)
	if _, err := rand.Read(seed); err != nil {
		return nil, err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, []byte(base64.StdEncoding.EncodeToString(seed)+"\n"), 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, p); err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// TimePublicKey is the base64 public key a lab admin pins (key= in /etc/khoj/hub-time.conf).
func (s *Server) TimePublicKey() string {
	if s.timePriv == nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(s.timePriv.Public().(ed25519.PublicKey))
}

// serveTime is GET /time/v1?nonce=<32 hex>.
func (s *Server) serveTime(w http.ResponseWriter, r *http.Request) {
	nonce := r.URL.Query().Get("nonce")
	if b, err := hex.DecodeString(nonce); err != nil || len(b) != 16 || strings.ToLower(nonce) != nonce {
		errJSON(w, http.StatusBadRequest, "bad_nonce")
		return
	}
	if s.timePriv == nil {
		errJSON(w, http.StatusServiceUnavailable, "no_key")
		return
	}
	now := s.now().UTC().Format(time.RFC3339Nano)
	sig := ed25519.Sign(s.timePriv, []byte(HubTimeContext+"\n"+nonce+"\n"+now))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"time": now, "nonce": nonce,
		"sig": base64.StdEncoding.EncodeToString(sig)})
}
