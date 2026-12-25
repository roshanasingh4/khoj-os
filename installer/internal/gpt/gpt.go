// Package gpt writes a fresh GUID partition table (protective MBR, primary and backup headers and entry arrays).
// It does what `sgdisk --zap-all` plus three `--new` calls would do, so the live image needs no partitioning tool.
package gpt

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"strings"
	"unicode/utf16"
)

// Partition type GUIDs.
const (
	TypeBIOSBoot = "21686148-6449-6E6F-744E-656564454649"
	TypeESP      = "C12A7328-F81F-11D2-BA4B-00A0C93EC93B"
	TypeLinux    = "0FC63DAF-8483-4772-8E79-3D69D8477DE4"
)

const (
	MiB        = 1 << 20
	numEntries = 128
	entrySize  = 128
	headerSize = 92
)

// Partition is one entry. Start and End are byte offsets; End is exclusive. End 0 means "to the end of the disk".
type Partition struct {
	Name  string
	Type  string
	Start int64
	End   int64
	GUID  [16]byte // filled in by Layout when zero
}

// Table is a full partition table for a disk of Size bytes with SectorSize-byte logical sectors.
type Table struct {
	Size       int64
	SectorSize int64
	DiskGUID   [16]byte
	Parts      []Partition
}

// KhojLayout is the installer's whole-disk layout: BIOS boot (1 MiB), EFI (256 MiB, as in the image) and the root
// file system on the rest, labelled khoj-root.
func KhojLayout(size, sectorSize int64) (*Table, error) {
	t := &Table{Size: size, SectorSize: sectorSize, Parts: []Partition{
		{Name: "BIOS", Type: TypeBIOSBoot, Start: 1 * MiB, End: 2 * MiB},
		{Name: "EFI", Type: TypeESP, Start: 2 * MiB, End: 258 * MiB},
		{Name: "khoj-root", Type: TypeLinux, Start: 258 * MiB, End: 0},
	}}
	if err := t.fill(); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Table) entrySectors() int64 { return (numEntries*entrySize + t.SectorSize - 1) / t.SectorSize }
func (t *Table) lastLBA() int64      { return t.Size/t.SectorSize - 1 }

// FirstUsable and LastUsable are LBAs.
func (t *Table) FirstUsable() int64 { return 2 + t.entrySectors() }
func (t *Table) LastUsable() int64  { return t.lastLBA() - 1 - t.entrySectors() }

func (t *Table) fill() error {
	if t.SectorSize != 512 && t.SectorSize != 4096 {
		return fmt.Errorf("unsupported sector size %d", t.SectorSize)
	}
	if t.Size < 64*MiB || t.Size%t.SectorSize != 0 {
		return fmt.Errorf("unsupported disk size %d", t.Size)
	}
	if t.DiskGUID == ([16]byte{}) {
		t.DiskGUID = randomGUID()
	}
	lastUsableByte := (t.LastUsable() + 1) * t.SectorSize
	for i := range t.Parts {
		p := &t.Parts[i]
		if p.End == 0 {
			p.End = lastUsableByte / MiB * MiB // align the end down to 1 MiB
		}
		if p.GUID == ([16]byte{}) {
			p.GUID = randomGUID()
		}
		if p.Start%t.SectorSize != 0 || p.End%t.SectorSize != 0 || p.End <= p.Start {
			return fmt.Errorf("partition %d (%s): bad range %d-%d", i+1, p.Name, p.Start, p.End)
		}
		if p.Start/t.SectorSize < t.FirstUsable() || p.End > lastUsableByte {
			return fmt.Errorf("partition %d (%s) is outside the usable area", i+1, p.Name)
		}
		if i > 0 && p.Start < t.Parts[i-1].End {
			return fmt.Errorf("partition %d (%s) overlaps the one before", i+1, p.Name)
		}
		if _, err := ParseGUID(p.Type); err != nil {
			return err
		}
	}
	return nil
}

// ParseGUID turns "C12A7328-F81F-11D2-BA4B-00A0C93EC93B" into GPT's on-disk byte order (the first three fields are
// little-endian).
func ParseGUID(s string) ([16]byte, error) {
	var g [16]byte
	h := strings.ReplaceAll(s, "-", "")
	if len(h) != 32 || strings.Count(s, "-") != 4 {
		return g, fmt.Errorf("bad GUID %q", s)
	}
	b, err := hex.DecodeString(h)
	if err != nil {
		return g, fmt.Errorf("bad GUID %q", s)
	}
	var raw [16]byte
	copy(raw[:], b)
	g = raw
	g[0], g[1], g[2], g[3] = raw[3], raw[2], raw[1], raw[0]
	g[4], g[5] = raw[5], raw[4]
	g[6], g[7] = raw[7], raw[6]
	return g, nil
}

// FormatGUID is the inverse of ParseGUID.
func FormatGUID(g [16]byte) string {
	return fmt.Sprintf("%02X%02X%02X%02X-%02X%02X-%02X%02X-%02X%02X-%02X%02X%02X%02X%02X%02X",
		g[3], g[2], g[1], g[0], g[5], g[4], g[7], g[6], g[8], g[9], g[10], g[11], g[12], g[13], g[14], g[15])
}

func randomGUID() [16]byte {
	var g [16]byte
	if _, err := rand.Read(g[:]); err != nil {
		panic(err)
	}
	g[7] = (g[7] & 0x0f) | 0x40 // version 4 (byte 7 holds the high byte of the third field, little-endian)
	g[8] = (g[8] & 0x3f) | 0x80
	return g
}

func (t *Table) entries() []byte {
	buf := make([]byte, t.entrySectors()*t.SectorSize)
	for i, p := range t.Parts {
		e := buf[i*entrySize : (i+1)*entrySize]
		typ, _ := ParseGUID(p.Type)
		copy(e[0:16], typ[:])
		copy(e[16:32], p.GUID[:])
		binary.LittleEndian.PutUint64(e[32:], uint64(p.Start/t.SectorSize))
		binary.LittleEndian.PutUint64(e[40:], uint64(p.End/t.SectorSize-1))
		name := utf16.Encode([]rune(p.Name))
		for j := 0; j < len(name) && j < 36; j++ {
			binary.LittleEndian.PutUint16(e[56+2*j:], name[j])
		}
	}
	return buf
}

func (t *Table) header(primary bool, entriesCRC uint32) []byte {
	h := make([]byte, t.SectorSize)
	copy(h[0:8], "EFI PART")
	binary.LittleEndian.PutUint32(h[8:], 0x00010000)
	binary.LittleEndian.PutUint32(h[12:], headerSize)
	my, alt, entryLBA := int64(1), t.lastLBA(), int64(2)
	if !primary {
		my, alt, entryLBA = t.lastLBA(), 1, t.lastLBA()-t.entrySectors()
	}
	binary.LittleEndian.PutUint64(h[24:], uint64(my))
	binary.LittleEndian.PutUint64(h[32:], uint64(alt))
	binary.LittleEndian.PutUint64(h[40:], uint64(t.FirstUsable()))
	binary.LittleEndian.PutUint64(h[48:], uint64(t.LastUsable()))
	copy(h[56:72], t.DiskGUID[:])
	binary.LittleEndian.PutUint64(h[72:], uint64(entryLBA))
	binary.LittleEndian.PutUint32(h[80:], numEntries)
	binary.LittleEndian.PutUint32(h[84:], entrySize)
	binary.LittleEndian.PutUint32(h[88:], entriesCRC)
	binary.LittleEndian.PutUint32(h[16:], crc32.ChecksumIEEE(h[:headerSize]))
	return h
}

func (t *Table) protectiveMBR() []byte {
	m := make([]byte, t.SectorSize)
	e := m[446:462]
	e[0] = 0x00
	e[1], e[2], e[3] = 0x00, 0x02, 0x00 // CHS of LBA 1
	e[4] = 0xEE
	e[5], e[6], e[7] = 0xFF, 0xFF, 0xFF
	binary.LittleEndian.PutUint32(e[8:], 1)
	n := t.lastLBA()
	if n > 0xFFFFFFFF {
		n = 0xFFFFFFFF
	}
	binary.LittleEndian.PutUint32(e[12:], uint32(n))
	m[510], m[511] = 0x55, 0xAA
	return m
}

// WriterAtSyncer is what Write needs: an open disk (or image file).
type WriterAtSyncer interface {
	io.WriterAt
	Sync() error
}

// Write wipes the first and last MiB of the disk (old MBR, GPT, and file-system signatures there) and writes the
// table: protective MBR, primary header and entries, backup entries and header.
func (t *Table) Write(w WriterAtSyncer) error {
	zero := make([]byte, MiB)
	if _, err := w.WriteAt(zero, 0); err != nil {
		return fmt.Errorf("wipe start: %w", err)
	}
	if _, err := w.WriteAt(zero, t.Size-MiB); err != nil {
		return fmt.Errorf("wipe end: %w", err)
	}
	ents := t.entries()
	crc := crc32.ChecksumIEEE(ents[:numEntries*entrySize])
	ss := t.SectorSize
	writes := []struct {
		off  int64
		data []byte
	}{
		{0, t.protectiveMBR()},
		{1 * ss, t.header(true, crc)},
		{2 * ss, ents},
		{(t.lastLBA() - t.entrySectors()) * ss, ents},
		{t.lastLBA() * ss, t.header(false, crc)},
	}
	for _, x := range writes {
		if _, err := w.WriteAt(x.data, x.off); err != nil {
			return fmt.Errorf("write at %d: %w", x.off, err)
		}
	}
	return w.Sync()
}

// Read parses and checks a GPT (both headers and both entry arrays, with their CRCs). Used by the tests and by
// the installer to check what it wrote.
func Read(r io.ReaderAt, size, sectorSize int64) (*Table, error) {
	t := &Table{Size: size, SectorSize: sectorSize}
	mbr := make([]byte, sectorSize)
	if _, err := r.ReadAt(mbr, 0); err != nil {
		return nil, err
	}
	if mbr[510] != 0x55 || mbr[511] != 0xAA || mbr[446+4] != 0xEE {
		return nil, errors.New("no protective MBR")
	}
	var parts []Partition
	for _, lba := range []int64{1, t.lastLBA()} {
		h := make([]byte, sectorSize)
		if _, err := r.ReadAt(h, lba*sectorSize); err != nil {
			return nil, err
		}
		if string(h[0:8]) != "EFI PART" {
			return nil, fmt.Errorf("no GPT header at LBA %d", lba)
		}
		want := binary.LittleEndian.Uint32(h[16:])
		hc := append([]byte(nil), h[:headerSize]...)
		binary.LittleEndian.PutUint32(hc[16:], 0)
		if crc32.ChecksumIEEE(hc) != want {
			return nil, fmt.Errorf("header CRC wrong at LBA %d", lba)
		}
		if int64(binary.LittleEndian.Uint64(h[24:])) != lba {
			return nil, fmt.Errorf("header at LBA %d names itself wrongly", lba)
		}
		copy(t.DiskGUID[:], h[56:72])
		entryLBA := int64(binary.LittleEndian.Uint64(h[72:]))
		ents := make([]byte, numEntries*entrySize)
		if _, err := r.ReadAt(ents, entryLBA*sectorSize); err != nil {
			return nil, err
		}
		if crc32.ChecksumIEEE(ents) != binary.LittleEndian.Uint32(h[88:]) {
			return nil, fmt.Errorf("entries CRC wrong (header at LBA %d)", lba)
		}
		var ps []Partition
		for i := 0; i < numEntries; i++ {
			e := ents[i*entrySize : (i+1)*entrySize]
			if bytes.Equal(e[0:16], make([]byte, 16)) {
				continue
			}
			var typ, guid [16]byte
			copy(typ[:], e[0:16])
			copy(guid[:], e[16:32])
			var name []uint16
			for j := 0; j < 36; j++ {
				c := binary.LittleEndian.Uint16(e[56+2*j:])
				if c == 0 {
					break
				}
				name = append(name, c)
			}
			ps = append(ps, Partition{
				Name: string(utf16.Decode(name)), Type: FormatGUID(typ), GUID: guid,
				Start: int64(binary.LittleEndian.Uint64(e[32:])) * sectorSize,
				End:   (int64(binary.LittleEndian.Uint64(e[40:])) + 1) * sectorSize,
			})
		}
		if parts == nil {
			parts = ps
		} else if fmt.Sprint(parts) != fmt.Sprint(ps) {
			return nil, errors.New("primary and backup entries differ")
		}
	}
	t.Parts = parts
	return t, nil
}
