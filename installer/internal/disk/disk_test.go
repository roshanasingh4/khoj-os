package disk

import (
	"os"
	"strings"
	"testing"
)

func load(t *testing.T) []Node {
	t.Helper()
	b, err := os.ReadFile("../../testdata/lsblk.json")
	if err != nil {
		t.Fatal(err)
	}
	n, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEvaluateFixture(t *testing.T) {
	disks := Evaluate(load(t), Env{BootSources: []string{"/dev/sda3"}, MinBytes: 15e9})
	want := map[string]struct {
		refused string
		oses    string
	}{
		"/dev/sda":     {RefuseInstallerMedia, "khoj"},
		"/dev/nvme0n1": {"", "windows"},
		"/dev/sdb":     {"", "linux"},
		"/dev/sdc":     {RefuseMounted, "files"},
		"/dev/mmcblk0": {RefuseTooSmall, "empty"},
		"/dev/vda":     {"", "empty"},
		"/dev/sdd":     {"", "khoj"},
	}
	if len(disks) != len(want) {
		t.Fatalf("got %d disks, want %d (zram must be left out): %+v", len(disks), len(want), disks)
	}
	seenRefused := false
	for _, d := range disks {
		w, ok := want[d.Path]
		if !ok {
			t.Errorf("unexpected disk %s", d.Path)
			continue
		}
		if d.Refused != w.refused {
			t.Errorf("%s: refused %q, want %q", d.Path, d.Refused, w.refused)
		}
		if got := strings.Join(d.OSes, ","); got != w.oses {
			t.Errorf("%s: oses %q, want %q", d.Path, got, w.oses)
		}
		if len(d.ID) != 16 {
			t.Errorf("%s: id %q", d.Path, d.ID)
		}
		if d.Refused != "" {
			seenRefused = true
		} else if seenRefused {
			t.Errorf("choosable disk %s listed after a refused one", d.Path)
		}
	}
}

// The live stick is refused by its label even when the boot source is unknown, and a stick the system booted from is
// refused even if its label was changed.
func TestInstallerMediaTwoWays(t *testing.T) {
	nodes := load(t)
	for _, d := range Evaluate(nodes, Env{}) {
		if d.Path == "/dev/sda" && d.Refused != RefuseInstallerMedia {
			t.Errorf("label: sda refused %q", d.Refused)
		}
	}
	for i := range nodes {
		if nodes[i].Name == "sda" {
			nodes[i].Children[2].Label = "renamed"
			nodes[i].Children[2].Mountpoints = nil
		}
	}
	for _, d := range Evaluate(nodes, Env{BootSources: []string{"/dev/sda3"}}) {
		if d.Path == "/dev/sda" && d.Refused != RefuseInstallerMedia {
			t.Errorf("boot source: sda refused %q", d.Refused)
		}
	}
	for _, d := range Evaluate(nodes, Env{}) {
		if d.Path == "/dev/sda" && d.Refused != "" {
			t.Errorf("nothing marks sda any more, but it is refused %q", d.Refused)
		}
	}
}

func TestSwapAndLVMAreRefused(t *testing.T) {
	swap := "[SWAP]"
	nodes := []Node{
		{Name: "sdx", Path: "/dev/sdx", Type: "disk", Size: 64e9, Children: []Node{
			{Name: "sdx1", Path: "/dev/sdx1", Type: "part", Size: 8e9, FSType: "swap", Mountpoints: []*string{&swap}},
		}},
		{Name: "sdy", Path: "/dev/sdy", Type: "disk", Size: 64e9, Children: []Node{
			{Name: "sdy1", Path: "/dev/sdy1", Type: "part", Size: 64e9, FSType: "LVM2_member", Children: []Node{
				{Name: "vg-data", Path: "/dev/mapper/vg-data", Type: "lvm", Size: 64e9},
			}},
		}},
		{Name: "sdz", Path: "/dev/sdz", Type: "disk", Size: 64e9, RO: true},
	}
	got := map[string]string{}
	for _, d := range Evaluate(nodes, Env{}) {
		got[d.Path] = d.Refused
	}
	if got["/dev/sdx"] != RefuseMounted || got["/dev/sdy"] != RefuseInUse || got["/dev/sdz"] != RefuseReadOnly {
		t.Errorf("refusals: %v", got)
	}
}

func TestFingerprintChangesWithPartitions(t *testing.T) {
	nodes := load(t)
	before := map[string]string{}
	for _, d := range Evaluate(nodes, Env{}) {
		before[d.Path] = d.ID
	}
	for i := range nodes {
		if nodes[i].Name == "vda" {
			nodes[i].Children = []Node{{Name: "vda1", Path: "/dev/vda1", Type: "part", Size: 1e9, FSType: "ext4"}}
		}
	}
	for _, d := range Evaluate(nodes, Env{}) {
		if d.Path == "/dev/vda" && d.ID == before["/dev/vda"] {
			t.Error("the fingerprint did not change when a partition appeared")
		}
		if d.Path == "/dev/sdb" && d.ID != before["/dev/sdb"] {
			t.Error("the fingerprint of an unchanged disk changed")
		}
	}
}

func TestOldLsblkBooleans(t *testing.T) {
	n, err := Parse([]byte(`{"blockdevices":[{"name":"sda","type":"disk","size":"64000000000","ro":"1","rm":"0","mountpoint":null}]}`))
	if err != nil {
		t.Fatal(err)
	}
	d := Evaluate(n, Env{})
	if len(d) != 1 || d[0].Refused != RefuseReadOnly || d[0].Path != "/dev/sda" || d[0].Size != 64e9 {
		t.Errorf("%+v", d)
	}
}
