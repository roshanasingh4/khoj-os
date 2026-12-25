// Command crx3 packs a folder as a signed CRX3 browser extension, for the Chromium policy that force-installs the
// Khoj OS contrast extension from khoj-web. It prints the extension id.
//
//	crx3 -dir extension/ -key key.pem -out ext.crx
//
// If the key file does not exist, a new 2048-bit RSA key is made and written there (mode 0600). The key never
// leaves the build machine; a new image build may use a new key, and so a new extension id.
package main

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
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func main() {
	dir := flag.String("dir", "", "extension folder (with manifest.json)")
	keyPath := flag.String("key", "", "PEM private key (made if missing)")
	out := flag.String("out", "", "CRX file to write")
	flag.Parse()
	if *dir == "" || *keyPath == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	key, err := loadOrMakeKey(*keyPath)
	if err != nil {
		fail(err)
	}
	zipped, err := zipDir(*dir)
	if err != nil {
		fail(err)
	}
	crx, id, err := pack(zipped, key)
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, crx, 0o644); err != nil {
		fail(err)
	}
	fmt.Println(id)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "crx3:", err)
	os.Exit(1)
}

func loadOrMakeKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, err
		}
		der, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return nil, err
		}
		return k, os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600)
	}
	if err != nil {
		return nil, err
	}
	b, _ := pem.Decode(data)
	if b == nil {
		return nil, errors.New("no PEM block in key file")
	}
	if k, err := x509.ParsePKCS1PrivateKey(b.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(b.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("key is not RSA")
	}
	return rk, nil
}

// zipDir zips the folder with sorted names and a fixed time, so the same files give the same archive.
func zipDir(dir string) ([]byte, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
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
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil {
			return nil, err
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Deflate, Modified: when})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// pack builds a CRX3 file: "Cr24", version 3, the header length, a CrxFileHeader protobuf, then the zip.
func pack(zipped []byte, key *rsa.PrivateKey) ([]byte, string, error) {
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(spki)
	crxID := sum[:16]
	signedData := field(1, crxID) // SignedData { bytes crx_id = 1; }

	var msg bytes.Buffer
	msg.WriteString("CRX3 SignedData\x00")
	_ = binary.Write(&msg, binary.LittleEndian, uint32(len(signedData)))
	msg.Write(signedData)
	msg.Write(zipped)
	digest := sha256.Sum256(msg.Bytes())
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return nil, "", err
	}
	proof := append(field(1, spki), field(2, sig)...) // AsymmetricKeyProof { public_key = 1; signature = 2; }
	header := append(field(2, proof), field(10000, signedData)...)

	var out bytes.Buffer
	out.WriteString("Cr24")
	_ = binary.Write(&out, binary.LittleEndian, uint32(3))
	_ = binary.Write(&out, binary.LittleEndian, uint32(len(header)))
	out.Write(header)
	out.Write(zipped)

	id := make([]byte, 32)
	for i, b := range crxID {
		id[2*i] = 'a' + b>>4
		id[2*i+1] = 'a' + b&0xf
	}
	return out.Bytes(), string(id), nil
}

// field encodes a length-delimited protobuf field.
func field(num int, data []byte) []byte {
	b := binary.AppendUvarint(nil, uint64(num)<<3|2)
	b = binary.AppendUvarint(b, uint64(len(data)))
	return append(b, data...)
}
