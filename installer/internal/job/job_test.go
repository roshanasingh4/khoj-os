package job

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/installer/internal/disk"
	"github.com/roshanasingh4/khoj-os/installer/internal/gpt"
)

func TestKargs(t *testing.T) {
	got := strings.Join(Kargs("BOOT_IMAGE=/boot/ostree/khoj-1/vmlinuz root=UUID=abc rw console=tty0 console=ttyS0,115200 "+
		"ostree=/ostree/boot.1/khoj/x/0 khoj.live khoj.session=kiosk khoj.installer.test=KHOJTEST01:en quiet splash"), " ")
	if got != "rw console=tty0 console=ttyS0,115200 quiet splash" {
		t.Errorf("got %q", got)
	}
}

func TestPartPath(t *testing.T) {
	for in, want := range map[string]string{"/dev/sda": "/dev/sda3", "/dev/nvme0n1": "/dev/nvme0n1p3", "/dev/mmcblk0": "/dev/mmcblk0p3", "/dev/vda": "/dev/vda3"} {
		if got := PartPath(in, 3); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
}

func fixture(t *testing.T) func(context.Context) ([]disk.Disk, error) {
	b, err := os.ReadFile("../../testdata/lsblk.json")
	if err != nil {
		t.Fatal(err)
	}
	return func(context.Context) ([]disk.Disk, error) {
		n, err := disk.Parse(b)
		if err != nil {
			return nil, err
		}
		return disk.Evaluate(n, disk.Env{BootSources: []string{"/dev/sda3"}, MinBytes: 15e9}), nil
	}
}

func idOf(t *testing.T, list func(context.Context) ([]disk.Disk, error), path string) string {
	ds, _ := list(context.Background())
	d, ok := disk.Find(ds, path)
	if !ok {
		t.Fatalf("no %s", path)
	}
	return d.ID
}

func TestStartRefusesWhatItMust(t *testing.T) {
	list := fixture(t)
	j := New(Config{DryRun: true, ListDisks: list, DryRunCopy: time.Millisecond})
	cases := []struct {
		path, id string
		want     error
	}{
		{"/dev/sda", idOf(t, list, "/dev/sda"), ErrRefused}, // the stick itself
		{"/dev/sdc", idOf(t, list, "/dev/sdc"), ErrRefused}, // mounted
		{"/dev/mmcblk0", idOf(t, list, "/dev/mmcblk0"), ErrRefused},
		{"/dev/vda", "0000000000000000", ErrChanged}, // the disk changed since the UI listed it
		{"/dev/sdq", "0000000000000000", ErrNotFound},
		{"/dev/sda3", idOf(t, list, "/dev/sda"), ErrNotFound}, // a partition is never a target
	}
	for _, c := range cases {
		if _, err := j.Start(c.path, c.id); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.path, err, c.want)
		}
		if s := j.Status(); s.State != "idle" {
			t.Fatalf("%s: state %s after a refusal", c.path, s.State)
		}
	}
}

func TestDryRunCompletesAndOnlyOnce(t *testing.T) {
	list := fixture(t)
	j := New(Config{DryRun: true, ListDisks: list, DryRunCopy: 300 * time.Millisecond, Cmdline: "root=UUID=x rw khoj.live"})
	if _, err := j.Start("/dev/vda", idOf(t, list, "/dev/vda")); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Start("/dev/sdb", idOf(t, list, "/dev/sdb")); !errors.Is(err, ErrBusy) {
		t.Errorf("second start: %v", err)
	}
	dl := time.Now().Add(10 * time.Second)
	for j.Status().State == "running" && time.Now().Before(dl) {
		time.Sleep(50 * time.Millisecond)
	}
	s := j.Status()
	if s.State != "done" || s.Percent != 100 || s.Disk.Path != "/dev/vda" || !s.DryRun {
		t.Fatalf("%+v", s)
	}
	for _, l := range s.Log {
		if strings.Contains(l, "/dev/sdb") || strings.Contains(l, "/dev/sda") || strings.Contains(l, "/dev/nvme") {
			t.Errorf("the log mentions another disk: %q", l)
		}
	}
	if _, err := j.Start("/dev/sdb", idOf(t, list, "/dev/sdb")); !errors.Is(err, ErrBusy) {
		t.Errorf("start after done: %v", err)
	}
}

func TestLoadOptionAndBootOrder(t *testing.T) {
	tab, err := gpt.KhojLayout(20<<30, 512)
	if err != nil {
		t.Fatal(err)
	}
	opt, err := LoadOption("Khoj OS", tab, 2, `\EFI\BOOT\BOOTX64.EFI`)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(opt) != 1 {
		t.Error("not active")
	}
	dpLen := int(binary.LittleEndian.Uint16(opt[4:]))
	desc := len("Khoj OS")*2 + 2
	dp := opt[6+desc:]
	if len(dp) != dpLen || dp[0] != 4 || dp[1] != 1 || binary.LittleEndian.Uint32(dp[4:]) != 2 ||
		binary.LittleEndian.Uint64(dp[8:]) != 4096 || dp[42] != 4 || dp[43] != 4 || dp[len(dp)-4] != 0x7f {
		t.Errorf("device path % x", dp)
	}

	dir := t.TempDir()
	write := func(name string, data []byte) {
		os.WriteFile(filepath.Join(dir, name+"-"+efiGlobal), append([]byte{7, 0, 0, 0}, data...), 0o644)
	}
	write("Boot0000", []byte{1})
	write("Boot0001", []byte{1})
	write("BootOrder", []byte{1, 0, 0, 0})
	num, err := AddBootEntry(dir, "Khoj OS", tab, 2, `\EFI\BOOT\BOOTX64.EFI`)
	if err != nil || num != 2 {
		t.Fatalf("num %d err %v", num, err)
	}
	if got := describeBootOrder(dir); got != "0002 0001 0000" {
		t.Errorf("boot order %q", got)
	}
	// A reinstall reuses its own entry instead of adding another.
	if again, err := AddBootEntry(dir, "Khoj OS", tab, 2, `\EFI\BOOT\BOOTX64.EFI`); err != nil || again != 2 {
		t.Errorf("reinstall: Boot%04X %v", again, err)
	}
	if got := describeBootOrder(dir); got != "0002 0001 0000" {
		t.Errorf("boot order after a reinstall %q", got)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "Boot0002-"+efiGlobal))
	if binary.LittleEndian.Uint32(b) != 7 || string(b[4:]) != string(opt) {
		t.Error("Boot0002 content")
	}
}
