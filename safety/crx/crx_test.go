package crx

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestPackVerifies(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"manifest_version":3}`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, ".hidden"), []byte("x"), 0o644)
	k, pemData, err := LoadOrCreateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	k2, _, err := LoadOrCreateKey(pemData)
	if err != nil || !k2.Equal(k) {
		t.Fatalf("reload key: %v", err)
	}
	z, err := Zip(dir)
	if err != nil {
		t.Fatal(err)
	}
	zr, _ := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if len(zr.File) != 1 || zr.File[0].Name != "manifest.json" {
		t.Fatalf("zip has %d files", len(zr.File))
	}
	crxData, id, err := Pack(k, z)
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 32 {
		t.Fatalf("id %q", id)
	}
	for _, c := range id {
		if c < 'a' || c > 'p' {
			t.Fatalf("id %q has %q", id, c)
		}
	}
	if string(crxData[:4]) != "Cr24" || binary.LittleEndian.Uint32(crxData[4:]) != 3 {
		t.Fatal("bad magic")
	}
	hl := binary.LittleEndian.Uint32(crxData[8:])
	if !bytes.Equal(crxData[12+hl:], z) {
		t.Fatal("archive is not after the header")
	}
	// Check the signature as Chromium does.
	pub := PublicKeyDER(k)
	sum := sha256.Sum256(pub)
	sh := field(1, sum[:16])
	h := sha256.New()
	h.Write([]byte("CRX3 SignedData\x00"))
	var n [4]byte
	binary.LittleEndian.PutUint32(n[:], uint32(len(sh)))
	h.Write(n[:])
	h.Write(sh)
	h.Write(z)
	header := crxData[12 : 12+hl]
	// The proof holds the signature after the public key; find it by re-encoding.
	if !bytes.Contains(header, pub) || !bytes.Contains(header, sh) {
		t.Fatal("header lacks key or signed data")
	}
	sigStart := bytes.Index(header, pub) + len(pub)
	// field(2, sig): tag 0x12 then a 2-byte varint length (256 bytes for RSA-2048).
	sig := header[sigStart+3 : sigStart+3+256]
	if err := rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, h.Sum(nil), sig); err != nil {
		t.Fatalf("signature: %v", err)
	}
}
