// Package crx packs a Chromium extension folder as a signed CRX3 file, so the image can install it from a local path.
// It writes only what Chromium needs: the RSA SHA-256 proof and the signed header data holding the extension id.
package crx

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// LoadOrCreateKey reads a PEM RSA key (PKCS#1 or PKCS#8) from pemData, or makes a new 2048-bit key when it is empty.
func LoadOrCreateKey(pemData []byte) (*rsa.PrivateKey, []byte, error) {
	if len(bytes.TrimSpace(pemData)) == 0 {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, nil, err
		}
		der, _ := x509.MarshalPKCS8PrivateKey(k)
		return k, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
	}
	blk, _ := pem.Decode(pemData)
	if blk == nil {
		return nil, nil, errors.New("key: no PEM block")
	}
	if k, err := x509.ParsePKCS1PrivateKey(blk.Bytes); err == nil {
		return k, pemData, nil
	}
	pk, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
	if err != nil {
		return nil, nil, err
	}
	k, ok := pk.(*rsa.PrivateKey)
	if !ok {
		return nil, nil, errors.New("key: not RSA")
	}
	return k, pemData, nil
}

// PublicKeyDER is the SubjectPublicKeyInfo of the key, as Chromium stores it.
func PublicKeyDER(k *rsa.PrivateKey) []byte {
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	return der
}

// ID is the extension id for a public key: the first 16 bytes of its SHA-256, written with the letters a to p.
func ID(pubDER []byte) string {
	sum := sha256.Sum256(pubDER)
	var b strings.Builder
	for _, c := range sum[:16] {
		b.WriteByte('a' + c>>4)
		b.WriteByte('a' + c&0xf)
	}
	return b.String()
}

// Zip makes a deterministic zip of a folder (sorted names, fixed times, no dot-files).
func Zip(dir string) ([]byte, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") && p != dir {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range names {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			return nil, err
		}
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(w, f)
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// protobuf helpers: length-delimited field.
func field(num int, b []byte) []byte {
	out := appendVarint(nil, uint64(num<<3|2))
	out = appendVarint(out, uint64(len(b)))
	return append(out, b...)
}

func appendVarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

// Pack signs zipData with k and returns the CRX3 file and the extension id.
func Pack(k *rsa.PrivateKey, zipData []byte) ([]byte, string, error) {
	pub := PublicKeyDER(k)
	sum := sha256.Sum256(pub)
	// SignedData { bytes crx_id = 1; }
	signedHeader := field(1, sum[:16])

	h := sha256.New()
	h.Write([]byte("CRX3 SignedData\x00"))
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], uint32(len(signedHeader)))
	h.Write(n[:])
	h.Write(signedHeader)
	h.Write(zipData)
	sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return nil, "", err
	}
	// CrxFileHeader { repeated AsymmetricKeyProof sha256_with_rsa = 2; bytes signed_header_data = 10000; }
	// AsymmetricKeyProof { bytes public_key = 1; bytes signature = 2; }
	proof := append(field(1, pub), field(2, sig)...)
	header := append(field(2, proof), field(10000, signedHeader)...)

	var out bytes.Buffer
	out.WriteString("Cr24")
	_ = binary.Write(&out, binary.LittleEndian, uint32(3))
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(header)))
	out.Write(header)
	out.Write(zipData)
	return out.Bytes(), ID(pub), nil
}
