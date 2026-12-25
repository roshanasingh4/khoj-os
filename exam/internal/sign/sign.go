// Package sign holds the device keys, signed envelopes and hash chains that
// make exam submissions and logs tamper-evident.
//
// Every lab PC has its own Ed25519 key, made on first start and readable by
// root only. The agent signs the exact bytes it sends (the envelope's
// payload), so the server checks the signature over those bytes and nothing
// has to be canonicalised.
package sign

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Envelope is a signed message.
type Envelope struct {
	Payload string `json:"payload"` // base64 of the JSON message
	Sig     string `json:"sig"`     // base64 Ed25519 signature over the payload bytes
	Key     string `json:"key"`     // base64 public key of the signer
}

// LoadOrCreate reads the device key at path, or makes one.
func LoadOrCreate(path string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		if len(b) != ed25519.SeedSize {
			return nil, fmt.Errorf("device key %s is damaged", path)
		}
		return ed25519.NewKeyFromSeed(b), nil
	}
	if !os.IsNotExist(err) {
		return nil, err
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, priv.Seed(), 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return nil, err
	}
	return priv, nil
}

// PublicKey returns the base64 public key.
func PublicKey(k ed25519.PrivateKey) string {
	return base64.StdEncoding.EncodeToString(k.Public().(ed25519.PublicKey))
}

// Fingerprint is a short, readable id for a public key.
func Fingerprint(pub string) string {
	h := sha256.Sum256([]byte(pub))
	return hex.EncodeToString(h[:6])
}

// Seal signs v.
func Seal(k ed25519.PrivateKey, v any) (Envelope, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		Payload: base64.StdEncoding.EncodeToString(b),
		Sig:     base64.StdEncoding.EncodeToString(ed25519.Sign(k, b)),
		Key:     PublicKey(k),
	}, nil
}

// ErrBadSignature means the envelope was not signed by its key.
var ErrBadSignature = errors.New("bad signature")

// Open checks the signature and decodes the payload into v. It returns the
// payload bytes, so the receiver can keep exactly what was signed.
func Open(e Envelope, v any) ([]byte, error) {
	pub, err := base64.StdEncoding.DecodeString(e.Key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, ErrBadSignature
	}
	return OpenWith(e, ed25519.PublicKey(pub), v)
}

// OpenWith checks the signature against pub.
func OpenWith(e Envelope, pub ed25519.PublicKey, v any) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(e.Payload)
	if err != nil {
		return nil, ErrBadSignature
	}
	sig, err := base64.StdEncoding.DecodeString(e.Sig)
	if err != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, b, sig) {
		return nil, ErrBadSignature
	}
	if v != nil {
		if err := json.Unmarshal(b, v); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// Verify checks a stored payload and signature against a base64 key.
func Verify(key, payloadB64, sigB64 string) bool {
	_, err := Open(Envelope{Payload: payloadB64, Sig: sigB64, Key: key}, nil)
	return err == nil
}

// Chain returns the next link of a hash chain: sha256(prev || data), in hex.
// The first link uses prev "".
func Chain(prev string, data []byte) string {
	h := sha256.New()
	h.Write([]byte(prev))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

// SumHex is the sha256 of b in hex.
func SumHex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
