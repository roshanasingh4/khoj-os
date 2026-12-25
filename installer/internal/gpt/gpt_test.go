package gpt

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGUIDRoundTrip(t *testing.T) {
	for _, s := range []string{TypeBIOSBoot, TypeESP, TypeLinux} {
		g, err := ParseGUID(s)
		if err != nil {
			t.Fatal(err)
		}
		if FormatGUID(g) != s {
			t.Errorf("%s -> %s", s, FormatGUID(g))
		}
	}
	// The ESP type's first bytes on disk are 28 73 2A C1 (mixed endian).
	g, _ := ParseGUID(TypeESP)
	if g[0] != 0x28 || g[3] != 0xC1 || g[8] != 0xBA {
		t.Errorf("ESP bytes % x", g)
	}
}

func image(t *testing.T, size int64) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "disk.img"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestWriteAndRead(t *testing.T) {
	for _, ss := range []int64{512, 4096} {
		size := int64(20<<30) + 12345*ss // not a whole number of MiB
		f := image(t, size)
		// Old data at both ends must be gone.
		f.WriteAt([]byte("old-signature"), 4096)
		f.WriteAt([]byte("old-backup-gpt"), size-ss)
		tab, err := KhojLayout(size, ss)
		if err != nil {
			t.Fatal(err)
		}
		if err := tab.Write(f); err != nil {
			t.Fatal(err)
		}
		got, err := Read(f, size, ss)
		if err != nil {
			t.Fatalf("sector %d: %v", ss, err)
		}
		if len(got.Parts) != 3 {
			t.Fatalf("parts %+v", got.Parts)
		}
		names := []string{got.Parts[0].Name, got.Parts[1].Name, got.Parts[2].Name}
		if strings.Join(names, ",") != "BIOS,EFI,khoj-root" {
			t.Errorf("names %v", names)
		}
		root := got.Parts[2]
		if root.Start != 258*MiB || root.End%MiB != 0 || root.End > (tab.LastUsable()+1)*ss || size-root.End > 2*MiB {
			t.Errorf("root %d-%d of %d", root.Start, root.End, size)
		}
		if got.Parts[1].Type != TypeESP || got.Parts[0].Type != TypeBIOSBoot || root.Type != TypeLinux {
			t.Errorf("types %+v", got.Parts)
		}
		buf := make([]byte, 13)
		f.ReadAt(buf, 4096)
		if string(buf) == "old-signature" {
			t.Error("old data at the start was not wiped")
		}
	}
}

func TestRejectsTinyDisks(t *testing.T) {
	if _, err := KhojLayout(100*MiB, 512); err == nil {
		t.Error("a 100 MiB disk got a layout")
	}
	if _, err := KhojLayout(20<<30, 1024); err == nil {
		t.Error("1024-byte sectors accepted")
	}
}

// On the CI runner, check the table with util-linux's sfdisk, an independent reader.
func TestSfdiskAgrees(t *testing.T) {
	if _, err := exec.LookPath("sfdisk"); err != nil {
		t.Skip("no sfdisk")
	}
	size := int64(16 << 30)
	f := image(t, size)
	tab, _ := KhojLayout(size, 512)
	if err := tab.Write(f); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("sfdisk", "--verify", f.Name()).CombinedOutput(); err != nil {
		t.Fatalf("sfdisk --verify: %v\n%s", err, out)
	}
	out, err := exec.Command("sfdisk", "--json", f.Name()).Output()
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		PartitionTable struct {
			Label      string `json:"label"`
			Partitions []struct {
				Start int64  `json:"start"`
				Size  int64  `json:"size"`
				Type  string `json:"type"`
				Name  string `json:"name"`
			} `json:"partitions"`
		} `json:"partitiontable"`
	}
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatal(err)
	}
	p := v.PartitionTable.Partitions
	if v.PartitionTable.Label != "gpt" || len(p) != 3 || p[2].Name != "khoj-root" || p[1].Start != 4096 ||
		!strings.EqualFold(p[1].Type, TypeESP) {
		t.Errorf("sfdisk sees %s", out)
	}
}
