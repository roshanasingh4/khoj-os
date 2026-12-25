package qr

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Samples cover several versions. With QR_OUT set, each is written as a PNG; the workflow decodes them with
// zbarimg and checks the text comes back exactly (ci/check-qr.sh).
var samples = []string{
	"hi",
	"https://school.example.org/enrol?c=K7Q4MZ9TD2",
	"http://192.168.100.200:8740/classroom/remote/#c=0123456789abcdef.AbCdEfGhIjKlMnOpQrStUv",
	strings.Repeat("khoj-classroom ", 10),
	strings.Repeat("x", 200),
}

func TestEncode(t *testing.T) {
	out := os.Getenv("QR_OUT")
	for i, s := range samples {
		c, err := Encode([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		if c.Size != c.Version*4+17 {
			t.Fatal("size")
		}
		// Finder pattern corners are dark, separators light.
		for _, p := range [][2]int{{0, 0}, {c.Size - 1, 0}, {0, c.Size - 1}} {
			if !c.Modules[p[1]][p[0]] {
				t.Fatalf("finder corner %v light", p)
			}
		}
		if c.Modules[7][7] || !c.Modules[c.Size-8][8] {
			t.Fatal("separator or dark module wrong")
		}
		if !strings.HasPrefix(c.SVG(), "<svg") {
			t.Fatal("svg")
		}
		t.Logf("%d bytes -> version %d", len(s), c.Version)
		if out != "" {
			f, err := os.Create(filepath.Join(out, "qr-"+string(rune('a'+i))+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, c.Image(6))
			f.Close()
			os.WriteFile(filepath.Join(out, "qr-"+string(rune('a'+i))+".txt"), []byte(s), 0o644)
		}
	}
	if _, err := Encode([]byte(strings.Repeat("x", 300))); err == nil {
		t.Fatal("too long accepted")
	}
}

func TestRSKnown(t *testing.T) {
	// The degree-10 generator, for version 1-M, from the standard's Annex A (as exponents of alpha):
	// 251 67 46 61 118 70 64 94 32 45. rsDivisor drops the leading 1 and gives the coefficients.
	exp := []int{251, 67, 46, 61, 118, 70, 64, 94, 32, 45}
	alpha := make([]byte, 256)
	a := byte(1)
	for i := 0; i < 255; i++ {
		alpha[i] = a
		a = gfMul(a, 2)
	}
	d := rsDivisor(10)
	for i, e := range exp {
		if d[i] != alpha[e] {
			t.Fatalf("coefficient %d = %d, want alpha^%d = %d", i, d[i], e, alpha[e])
		}
	}
}
