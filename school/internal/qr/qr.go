// Copied from classroom/internal/qr (Go's internal rule stops one module importing
// another's); keep the two in step.

// Package qr makes QR codes (ISO/IEC 18004) for short URLs: byte mode, error correction level M,
// versions 1 to 10 (up to 213 bytes). It follows the structure of Project Nayuki's reference encoder.
package qr

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"strings"
)

// Code is a finished symbol. Modules[y][x] is true for a dark module.
type Code struct {
	Version int
	Size    int
	Modules [][]bool
}

// Level M block structure for versions 1-10: error correction codewords per block, and number of blocks.
var eccPerBlock = [11]int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26}
var numBlocks = [11]int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5}

var alignPos = [11][]int{nil, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

// rawModules is the number of data modules (codeword bits) in a version, after the function patterns.
func rawModules(ver int) int {
	r := (16*ver+128)*ver + 64
	if ver >= 2 {
		na := ver/7 + 2
		r -= (25*na-10)*na - 55
		if ver >= 7 {
			r -= 36
		}
	}
	return r
}

func dataCodewords(ver int) int { return rawModules(ver)/8 - eccPerBlock[ver]*numBlocks[ver] }

// Encode makes the smallest symbol that holds data.
func Encode(data []byte) (*Code, error) {
	ver := 0
	for v := 1; v <= 10; v++ {
		ccBits := 8
		if v >= 10 {
			ccBits = 16
		}
		if 4+ccBits+8*len(data) <= dataCodewords(v)*8 {
			ver = v
			break
		}
	}
	if ver == 0 {
		return nil, errors.New("qr: data too long")
	}
	// Bit stream: byte mode, count, data, terminator, padding.
	var bits []bool
	put := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (v>>i)&1 == 1)
		}
	}
	put(4, 4)
	if ver >= 10 {
		put(len(data), 16)
	} else {
		put(len(data), 8)
	}
	for _, b := range data {
		put(int(b), 8)
	}
	capBits := dataCodewords(ver) * 8
	for i := 0; i < 4 && len(bits) < capBits; i++ {
		bits = append(bits, false)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	for pad := 0xEC; len(bits) < capBits; pad ^= 0xEC ^ 0x11 {
		put(pad, 8)
	}
	cw := make([]byte, len(bits)/8)
	for i, b := range bits {
		if b {
			cw[i>>3] |= 1 << (7 - uint(i&7))
		}
	}
	all := addECC(cw, ver)

	q := newGrid(ver)
	q.drawFunctionPatterns()
	q.drawCodewords(all)
	best, bestPen := -1, 0
	for m := 0; m < 8; m++ {
		q.applyMask(m)
		q.drawFormat(m)
		p := q.penalty()
		if best < 0 || p < bestPen {
			best, bestPen = m, p
		}
		q.applyMask(m) // undo (XOR)
	}
	q.applyMask(best)
	q.drawFormat(best)
	return &Code{Version: ver, Size: q.size, Modules: q.mod}, nil
}

type grid struct {
	ver, size int
	mod, fn   [][]bool
}

func newGrid(ver int) *grid {
	s := ver*4 + 17
	g := &grid{ver: ver, size: s}
	g.mod = make([][]bool, s)
	g.fn = make([][]bool, s)
	for i := range g.mod {
		g.mod[i] = make([]bool, s)
		g.fn[i] = make([]bool, s)
	}
	return g
}

func (g *grid) set(x, y int, dark bool) { g.mod[y][x] = dark; g.fn[y][x] = true }

func (g *grid) drawFunctionPatterns() {
	for i := 0; i < g.size; i++ {
		g.set(6, i, i%2 == 0)
		g.set(i, 6, i%2 == 0)
	}
	g.finder(3, 3)
	g.finder(g.size-4, 3)
	g.finder(3, g.size-4)
	ap := alignPos[g.ver]
	n := len(ap)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if (i == 0 && j == 0) || (i == 0 && j == n-1) || (i == n-1 && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					g.set(ap[i]+dx, ap[j]+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	g.drawFormat(0) // reserve; overwritten later
	if g.ver >= 7 {
		rem := g.ver
		for i := 0; i < 12; i++ {
			rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
		}
		bits := g.ver<<12 | rem
		for i := 0; i < 18; i++ {
			bit := (bits>>i)&1 == 1
			a, b := g.size-11+i%3, i/3
			g.set(a, b, bit)
			g.set(b, a, bit)
		}
	}
}

func (g *grid) finder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := cx+dx, cy+dy
			if x >= 0 && x < g.size && y >= 0 && y < g.size {
				d := max(abs(dx), abs(dy))
				g.set(x, y, d != 2 && d != 4)
			}
		}
	}
}

// drawFormat writes the 15 format bits for level M (format bits 00) and mask m.
func (g *grid) drawFormat(m int) {
	data := 0<<3 | m
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (bits>>i)&1 == 1 }
	for i := 0; i <= 5; i++ {
		g.set(8, i, bit(i))
	}
	g.set(8, 7, bit(6))
	g.set(8, 8, bit(7))
	g.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		g.set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		g.set(g.size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		g.set(8, g.size-15+i, bit(i))
	}
	g.set(8, g.size-8, true)
}

func (g *grid) drawCodewords(data []byte) {
	i := 0
	for right := g.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < g.size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := (right+1)&2 == 0
				y := vert
				if upward {
					y = g.size - 1 - vert
				}
				if !g.fn[y][x] && i < len(data)*8 {
					g.mod[y][x] = (data[i>>3]>>(7-uint(i&7)))&1 == 1
					i++
				}
			}
		}
	}
}

func (g *grid) applyMask(m int) {
	for y := 0; y < g.size; y++ {
		for x := 0; x < g.size; x++ {
			if g.fn[y][x] {
				continue
			}
			var inv bool
			switch m {
			case 0:
				inv = (x+y)%2 == 0
			case 1:
				inv = y%2 == 0
			case 2:
				inv = x%3 == 0
			case 3:
				inv = (x+y)%3 == 0
			case 4:
				inv = (x/3+y/2)%2 == 0
			case 5:
				inv = x*y%2+x*y%3 == 0
			case 6:
				inv = (x*y%2+x*y%3)%2 == 0
			case 7:
				inv = ((x+y)%2+x*y%3)%2 == 0
			}
			if inv {
				g.mod[y][x] = !g.mod[y][x]
			}
		}
	}
}

// penalty scores a masked symbol (rules N1-N4 of the standard); lower is better.
func (g *grid) penalty() int {
	s := g.size
	p := 0
	at := func(x, y int, row bool) bool {
		if row {
			return g.mod[y][x]
		}
		return g.mod[x][y]
	}
	for _, row := range []bool{true, false} {
		for a := 0; a < s; a++ {
			run := 1
			for b := 1; b < s; b++ {
				if at(b, a, row) == at(b-1, a, row) {
					run++
					if run == 5 {
						p += 3
					} else if run > 5 {
						p++
					}
				} else {
					run = 1
				}
			}
			// N3: 1:1:3:1:1 finder-like patterns with 4 light modules on one side.
			for b := 0; b+10 < s; b++ {
				pat := [11]bool{true, false, true, true, true, false, true, false, false, false, false}
				m1, m2 := true, true
				for k := 0; k < 11; k++ {
					v := at(b+k, a, row)
					if v != pat[k] {
						m1 = false
					}
					if v != pat[10-k] {
						m2 = false
					}
				}
				if m1 {
					p += 40
				}
				if m2 {
					p += 40
				}
			}
		}
	}
	dark := 0
	for y := 0; y < s; y++ {
		for x := 0; x < s; x++ {
			if g.mod[y][x] {
				dark++
			}
			if x+1 < s && y+1 < s {
				c := g.mod[y][x]
				if g.mod[y][x+1] == c && g.mod[y+1][x] == c && g.mod[y+1][x+1] == c {
					p += 3
				}
			}
		}
	}
	total := s * s
	k := (abs(dark*20-total*10) + total - 1) / total
	return p + (k-1)*10
}

func addECC(data []byte, ver int) []byte {
	nb := numBlocks[ver]
	ecl := eccPerBlock[ver]
	raw := rawModules(ver) / 8
	numShort := nb - raw%nb
	shortLen := raw / nb
	div := rsDivisor(ecl)
	blocks := make([][]byte, nb)
	k := 0
	for i := 0; i < nb; i++ {
		n := shortLen - ecl
		if i >= numShort {
			n++
		}
		dat := append([]byte(nil), data[k:k+n]...)
		k += n
		ecc := rsRemainder(dat, div)
		if i < numShort {
			dat = append(dat, 0)
		}
		blocks[i] = append(dat, ecc...)
	}
	var out []byte
	for i := 0; i < len(blocks[0]); i++ {
		for j, b := range blocks {
			if i != shortLen-ecl || j >= numShort {
				out = append(out, b[i])
			}
		}
	}
	return out
}

func gfMul(x, y byte) byte {
	var z int
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x11D)
		z ^= int((y>>uint(i))&1) * int(x)
	}
	return byte(z)
}

func rsDivisor(degree int) []byte {
	r := make([]byte, degree)
	r[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < degree; j++ {
			r[j] = gfMul(r[j], root)
			if j+1 < degree {
				r[j] ^= r[j+1]
			}
		}
		root = gfMul(root, 2)
	}
	return r
}

func rsRemainder(data, div []byte) []byte {
	r := make([]byte, len(div))
	for _, b := range data {
		f := b ^ r[0]
		copy(r, r[1:])
		r[len(r)-1] = 0
		for i := range r {
			r[i] ^= gfMul(div[i], f)
		}
	}
	return r
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// SVG renders the code with a 4-module quiet zone as one path, scaling to its container.
func (c *Code) SVG() string {
	n := c.Size + 8
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges" role="img">`, n, n)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n, n)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.Modules[y][x] {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x+4, y+4)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String()
}

// Image renders the code at scale pixels per module, with a quiet zone (for tests).
func (c *Code) Image(scale int) image.Image {
	n := (c.Size + 8) * scale
	img := image.NewGray(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			mx, my := x/scale-4, y/scale-4
			v := uint8(255)
			if mx >= 0 && my >= 0 && mx < c.Size && my < c.Size && c.Modules[my][mx] {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	return img
}
