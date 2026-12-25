// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package web

// The install icons, drawn at start-up from the Khoj OS symbol's geometry
// (branding/README.md: the Abhrak tile with its folded corner and the
// compass needle at 35 degrees, on a 48 unit grid), so no binary files are
// kept in the repository and the icons follow the mark in layout.html.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

var (
	neel     = [3]float64{0x14, 0x46, 0xA0}
	neelDeep = [3]float64{0x0B, 0x2A, 0x66}
	sui      = [3]float64{0x5E, 0xEA, 0xD4}
	paper    = [3]float64{0xE6, 0xEE, 0xF9}
	white    = [3]float64{0xFF, 0xFF, 0xFF}
)

// iconKind is what is drawn.
type iconKind int

const (
	iconTile     iconKind = iota // the tile on transparent, for "any"
	iconMaskable                 // full-bleed Neel with the needle in the safe zone
	iconBadge                    // the needle in white on transparent (Android status bar)
)

// needleAt returns the colour of the needle at grid point (x, y), centred
// on (cx, cy), scale s (1 = the symbol's own size), or ok=false.
func needleAt(x, y, cx, cy, s float64) ([3]float64, bool) {
	// Undo the 35 degree turn.
	a := -35 * math.Pi / 180
	dx, dy := (x-cx)/s, (y-cy)/s
	rx, ry := dx*math.Cos(a)-dy*math.Sin(a), dx*math.Sin(a)+dy*math.Cos(a)
	if rx*rx+ry*ry <= 2.2*2.2 {
		return neel, true
	}
	// North: apex at -13.5, base at 0 with half width 4.6; south mirrored.
	ay := math.Abs(ry)
	if ay <= 13.5 && math.Abs(rx) <= 4.6*(1-ay/13.5) {
		if ry < 0 {
			return sui, true
		}
		return paper, true
	}
	return [3]float64{}, false
}

// tileAt is the folded tile: a rounded square from 3 to 45, radius 10,
// its top-right corner cut from (32, 3) to (45, 16), with the fold drawn
// lighter.
func tileAt(x, y float64) ([3]float64, bool) {
	if x < 3 || x > 45 || y < 3 || y > 45 {
		return [3]float64{}, false
	}
	for _, c := range [][2]float64{{13, 13}, {13, 35}, {35, 35}} {
		inX := (c[0] == 13 && x < 13) || (c[0] == 35 && x > 35)
		inY := (c[1] == 13 && y < 13) || (c[1] == 35 && y > 35)
		if inX && inY && math.Hypot(x-c[0], y-c[1]) > 10 {
			return [3]float64{}, false
		}
	}
	if x-y > 29 {
		return [3]float64{}, false
	}
	t := (x + y - 6) / 84 // gradient from top left to bottom right
	col := mix(neel, neelDeep, t)
	if x >= 33.2 && y <= 14.8 {
		col = mix(col, white, 0.45)
	}
	return col, true
}

func mix(a, b [3]float64, t float64) [3]float64 {
	return [3]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t}
}

// drawIcon renders an icon of size px with 4x4 supersampling.
func drawIcon(kind iconKind, px int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, px, px))
	const ss = 4
	for py := 0; py < px; py++ {
		for pxl := 0; pxl < px; pxl++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(pxl) + (float64(sx)+0.5)/ss) * 48 / float64(px)
					y := (float64(py) + (float64(sy)+0.5)/ss) * 48 / float64(px)
					col, ok := sample(kind, x, y)
					if ok {
						r, g, b, a = r+col[0], g+col[1], b+col[2], a+1
					}
				}
			}
			if a == 0 {
				continue
			}
			img.SetNRGBA(pxl, py, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(255 * a / ss / ss)})
		}
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	_ = enc.Encode(&buf, img)
	return buf.Bytes()
}

func sample(kind iconKind, x, y float64) ([3]float64, bool) {
	switch kind {
	case iconMaskable:
		// The safe zone is the centre 80%: the needle at 1.15x stays well inside.
		if c, ok := needleAt(x, y, 24, 24, 1.15); ok {
			return c, true
		}
		return mix(neel, neelDeep, (x+y)/96), true
	case iconBadge:
		if _, ok := needleAt(x, y, 24, 24, 1.5); ok {
			return white, true
		}
		return [3]float64{}, false
	}
	if c, ok := needleAt(x, y, 23, 25, 1); ok {
		return c, true
	}
	return tileAt(x, y)
}
