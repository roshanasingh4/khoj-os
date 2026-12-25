package job

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/roshanasingh4/khoj-os/installer/internal/gpt"
)

// The EFI global variable GUID (Boot####, BootOrder).
const efiGlobal = "8be4df61-93ca-11d2-aa0d-00e098032b8c"

// Variable attributes: non-volatile, boot service and runtime access.
const efiAttrs = 0x7

func ucs2z(s string) []byte {
	u := append(utf16.Encode([]rune(s)), 0)
	b := make([]byte, 2*len(u))
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[2*i:], c)
	}
	return b
}

// LoadOption builds an EFI_LOAD_OPTION: active, with the description and a device path of
// HD(partition, GPT, partition GUID)/File(path)/End. This is what efibootmgr writes for "-d disk -p n -l path".
func LoadOption(desc string, tab *gpt.Table, partNum int, path string) ([]byte, error) {
	if partNum < 1 || partNum > len(tab.Parts) {
		return nil, fmt.Errorf("no partition %d", partNum)
	}
	p := tab.Parts[partNum-1]
	var dp bytes.Buffer
	// Hard drive media device path: type 4, subtype 1, length 42.
	hd := make([]byte, 42)
	hd[0], hd[1] = 4, 1
	binary.LittleEndian.PutUint16(hd[2:], 42)
	binary.LittleEndian.PutUint32(hd[4:], uint32(partNum))
	binary.LittleEndian.PutUint64(hd[8:], uint64(p.Start/tab.SectorSize))
	binary.LittleEndian.PutUint64(hd[16:], uint64((p.End-p.Start)/tab.SectorSize))
	copy(hd[24:40], p.GUID[:])
	hd[40], hd[41] = 2, 2 // GPT, GUID signature
	dp.Write(hd)
	// File path: type 4, subtype 4.
	fp := ucs2z(path)
	fh := make([]byte, 4)
	fh[0], fh[1] = 4, 4
	binary.LittleEndian.PutUint16(fh[2:], uint16(4+len(fp)))
	dp.Write(fh)
	dp.Write(fp)
	// End of the whole device path.
	dp.Write([]byte{0x7f, 0xff, 4, 0})

	var o bytes.Buffer
	_ = binary.Write(&o, binary.LittleEndian, uint32(1)) // LOAD_OPTION_ACTIVE
	_ = binary.Write(&o, binary.LittleEndian, uint16(dp.Len()))
	o.Write(ucs2z(desc))
	o.Write(dp.Bytes())
	return o.Bytes(), nil
}

var bootVar = regexp.MustCompile(`^Boot([0-9A-F]{4})-` + efiGlobal + `$`)

// AddBootEntry writes a Boot#### variable through efivarfs and puts it first in BootOrder. Other entries are left
// alone (a machine may still have Windows on another disk).
func AddBootEntry(efivars, desc string, tab *gpt.Table, partNum int, path string) (uint16, error) {
	opt, err := LoadOption(desc, tab, partNum, path)
	if err != nil {
		return 0, err
	}
	ents, err := os.ReadDir(efivars)
	if err != nil {
		return 0, err
	}
	// Reuse an earlier "Khoj OS" entry (a reinstall), so entries don't pile up; otherwise the lowest free number.
	used := map[uint16]bool{}
	reuse := -1
	for _, e := range ents {
		if m := bootVar.FindStringSubmatch(e.Name()); m != nil {
			n, _ := strconv.ParseUint(m[1], 16, 16)
			used[uint16(n)] = true
			if b, err := os.ReadFile(filepath.Join(efivars, e.Name())); err == nil && reuse < 0 && optionDesc(b) == desc {
				reuse = int(n)
			}
		}
	}
	num := uint16(0)
	if reuse >= 0 {
		num = uint16(reuse)
	} else {
		for used[num] {
			num++
			if num == 0xFFFF {
				return 0, errors.New("no free boot entry number")
			}
		}
	}
	if err := writeVar(efivars, fmt.Sprintf("Boot%04X", num), opt); err != nil {
		return 0, fmt.Errorf("Boot%04X: %w", num, err)
	}
	order := []uint16{num}
	if b, err := os.ReadFile(filepath.Join(efivars, "BootOrder-"+efiGlobal)); err == nil && len(b) >= 4 {
		for i := 4; i+1 < len(b); i += 2 {
			if n := binary.LittleEndian.Uint16(b[i:]); n != num {
				order = append(order, n)
			}
		}
	}
	data := make([]byte, 2*len(order))
	for i, n := range order {
		binary.LittleEndian.PutUint16(data[2*i:], n)
	}
	if err := writeVar(efivars, "BootOrder", data); err != nil {
		return num, fmt.Errorf("BootOrder: %w", err)
	}
	return num, nil
}

// optionDesc reads the description of a Boot#### variable as efivarfs returns it (4 attribute bytes first).
func optionDesc(b []byte) string {
	if len(b) < 10 {
		return ""
	}
	var u []uint16
	for i := 10; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

// writeVar writes one EFI variable: the 4-byte attributes and the data in a single write, as efivarfs requires.
// efivarfs marks existing variables immutable; that flag is cleared first.
func writeVar(efivars, name string, data []byte) error {
	p := filepath.Join(efivars, name+"-"+efiGlobal)
	if _, err := os.Stat(p); err == nil {
		if err := clearImmutable(p); err != nil {
			return err
		}
	}
	buf := make([]byte, 4+len(data))
	binary.LittleEndian.PutUint32(buf, efiAttrs)
	copy(buf[4:], data)
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(buf); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// describeBootOrder is for the log: "0003 0001 0000".
func describeBootOrder(efivars string) string {
	b, err := os.ReadFile(filepath.Join(efivars, "BootOrder-"+efiGlobal))
	if err != nil || len(b) < 4 {
		return ""
	}
	var s []string
	for i := 4; i+1 < len(b); i += 2 {
		s = append(s, fmt.Sprintf("%04X", binary.LittleEndian.Uint16(b[i:])))
	}
	return strings.Join(s, " ")
}
