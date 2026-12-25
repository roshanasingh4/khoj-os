// Package disk lists the computer's disks (from lsblk), says what is on each one, and decides which ones the
// installer may erase. It never opens, mounts or writes a disk: it only reads lsblk's view of them.
package disk

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

// Reasons a disk can't be chosen. The UI shows a sentence for each one.
const (
	RefuseInstallerMedia = "installer_media" // the USB stick (or other disk) the installer runs from
	RefuseMounted        = "mounted"         // a partition on it is mounted or used as swap
	RefuseInUse          = "in_use"          // part of an active LVM, RAID or encrypted volume
	RefuseReadOnly       = "read_only"
	RefuseTooSmall       = "too_small"
)

// LiveLabel is the file-system label of the live USB stick's root partition. A disk carrying it is never offered,
// even when it is not the one the installer booted from (a second Khoj OS stick).
const LiveLabel = "khoj-live"

// RootLabel is the label the installer gives the new root partition.
const RootLabel = "khoj-root"

// lsblk's columns. MOUNTPOINTS (plural, an array) needs util-linux 2.37 or later; Debian trixie has 2.41.
var Columns = "NAME,KNAME,PATH,TYPE,SIZE,MODEL,VENDOR,SERIAL,WWN,TRAN,RM,RO,HOTPLUG,MOUNTPOINTS,FSTYPE,LABEL,UUID,PARTLABEL,PARTTYPE,PKNAME"

// Lsblk runs lsblk and returns its JSON.
func Lsblk(ctx context.Context) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "lsblk", "--json", "--bytes", "--tree", "--output", Columns)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("lsblk: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// flexBool reads lsblk's booleans, which are JSON booleans in new versions and "0"/"1" strings in old ones.
type flexBool bool

func (b *flexBool) UnmarshalJSON(p []byte) error {
	s := strings.Trim(string(p), `"`)
	*b = s == "1" || s == "true"
	return nil
}

// flexInt reads a size that may be a number or a string.
type flexInt int64

func (n *flexInt) UnmarshalJSON(p []byte) error {
	s := strings.Trim(string(p), `"`)
	if s == "" || s == "null" {
		*n = 0
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("size %q: %v", s, err)
	}
	*n = flexInt(v)
	return nil
}

// Node is one lsblk device (disk, partition, LVM volume ...).
type Node struct {
	Name        string    `json:"name"`
	KName       string    `json:"kname"`
	Path        string    `json:"path"`
	Type        string    `json:"type"`
	Size        flexInt   `json:"size"`
	Model       string    `json:"model"`
	Vendor      string    `json:"vendor"`
	Serial      string    `json:"serial"`
	WWN         string    `json:"wwn"`
	Tran        string    `json:"tran"`
	RM          flexBool  `json:"rm"`
	RO          flexBool  `json:"ro"`
	Hotplug     flexBool  `json:"hotplug"`
	Mountpoints []*string `json:"mountpoints"`
	Mountpoint  *string   `json:"mountpoint"` // lsblk before 2.37
	FSType      string    `json:"fstype"`
	Label       string    `json:"label"`
	UUID        string    `json:"uuid"`
	PartLabel   string    `json:"partlabel"`
	PartType    string    `json:"parttype"`
	PKName      string    `json:"pkname"`
	Children    []Node    `json:"children"`
}

// Parse reads lsblk --json output.
func Parse(data []byte) ([]Node, error) {
	var v struct {
		BlockDevices []Node `json:"blockdevices"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("lsblk output: %v", err)
	}
	return v.BlockDevices, nil
}

func (n Node) mounts() []string {
	var m []string
	for _, p := range n.Mountpoints {
		if p != nil && *p != "" {
			m = append(m, *p)
		}
	}
	if n.Mountpoint != nil && *n.Mountpoint != "" && len(m) == 0 {
		m = append(m, *n.Mountpoint)
	}
	return m
}

func (n Node) devPath() string {
	if n.Path != "" {
		return n.Path
	}
	return "/dev/" + n.Name
}

// walk calls fn for n's descendants (not n itself).
func (n Node) walk(fn func(Node)) {
	for _, c := range n.Children {
		fn(c)
		c.walk(fn)
	}
}

// Part is a partition as the UI shows it.
type Part struct {
	Path      string `json:"path"`
	Size      int64  `json:"size"`
	FSType    string `json:"fstype"`
	Label     string `json:"label"`
	PartLabel string `json:"partlabel"`
}

// Disk is a whole disk, what is on it, and whether it may be erased.
type Disk struct {
	Path      string   `json:"path"`
	ID        string   `json:"id"` // fingerprint of the disk and its partitions; the install request must repeat it
	Model     string   `json:"model"`
	Vendor    string   `json:"vendor"`
	Serial    string   `json:"serial"`
	Tran      string   `json:"tran"` // sata, nvme, usb, mmc, virtio ("" when unknown)
	Size      int64    `json:"size"`
	Removable bool     `json:"removable"`
	OSes      []string `json:"oses"` // khoj, windows, macos, linux, files, unknown, empty
	Parts     []Part   `json:"parts"`
	Refused   string   `json:"refused"` // "" when the disk may be chosen
	Mounts    []string `json:"mounts,omitempty"`
}

// Env is what Evaluate needs to know about the running system.
type Env struct {
	// BootSources are the devices the running system came from (the partitions behind /sysroot and /, and the
	// kernel's root=), already resolved to /dev/... paths.
	BootSources []string
	MinBytes    int64
}

// ESP, Microsoft reserved and Apple partition type GUIDs (lower case, as lsblk prints them).
const (
	typeESP   = "c12a7328-f81f-11d2-ba4b-00a0c93ec93b"
	typeMSR   = "e3c9e316-0b5c-4db8-817d-f92df00215ae"
	typeWinRE = "de94bba4-06d1-4d40-a16a-bfd50179d6ac"
	typeAPFS  = "7c3457ef-0000-11aa-aa11-00306543ecac"
	typeHFS   = "48465300-0000-11aa-aa11-00306543ecac"
)

// Evaluate turns lsblk's tree into the list of disks, each with its refusal reason (if any). Only whole disks are
// listed; zram, loop and CD drives are left out.
func Evaluate(nodes []Node, env Env) []Disk {
	boot := map[string]bool{}
	for _, s := range env.BootSources {
		if s != "" {
			boot[s] = true
		}
	}
	var out []Disk
	for _, n := range nodes {
		if n.Type != "disk" || strings.HasPrefix(n.Name, "zram") || n.Size <= 0 {
			continue
		}
		d := Disk{
			Path: n.devPath(), Model: strings.TrimSpace(n.Model), Vendor: strings.TrimSpace(n.Vendor),
			Serial: strings.TrimSpace(n.Serial), Tran: n.Tran, Size: int64(n.Size), Removable: bool(n.RM) || bool(n.Hotplug),
			OSes: detectOSes(n), Parts: []Part{},
		}
		for _, c := range n.Children {
			if c.Type == "part" {
				d.Parts = append(d.Parts, Part{Path: c.devPath(), Size: int64(c.Size), FSType: c.FSType, Label: c.Label, PartLabel: c.PartLabel})
			}
		}
		d.ID = fingerprint(n)

		isBoot := boot[d.Path] || boot["/dev/"+n.KName] || n.Label == LiveLabel
		mounts := n.mounts()
		inUse := false
		n.walk(func(c Node) {
			if boot[c.devPath()] || (c.KName != "" && boot["/dev/"+c.KName]) || c.Label == LiveLabel {
				isBoot = true
			}
			mounts = append(mounts, c.mounts()...)
			switch {
			case c.Type == "crypt", c.Type == "lvm", c.Type == "dm", strings.HasPrefix(c.Type, "raid"):
				inUse = true
			}
		})
		d.Mounts = mounts
		switch {
		case isBoot:
			d.Refused = RefuseInstallerMedia
		case len(mounts) > 0:
			d.Refused = RefuseMounted
		case inUse:
			d.Refused = RefuseInUse
		case bool(n.RO):
			d.Refused = RefuseReadOnly
		case env.MinBytes > 0 && d.Size < env.MinBytes:
			d.Refused = RefuseTooSmall
		}
		out = append(out, d)
	}
	// Disks that can be chosen first, then by path, so the list is stable.
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Refused == "") != (out[j].Refused == "") {
			return out[i].Refused == ""
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// Find returns the disk with this path from a fresh evaluation.
func Find(disks []Disk, path string) (Disk, bool) {
	for _, d := range disks {
		if d.Path == path {
			return d, true
		}
	}
	return Disk{}, false
}

func fingerprint(n Node) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%d|%s|%s|%s\n", n.devPath(), n.Size, n.Model, n.Serial, n.WWN)
	n.walk(func(c Node) { fmt.Fprintf(h, "%s|%d|%s|%s|%s\n", c.devPath(), c.Size, c.FSType, c.UUID, c.Label) })
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// detectOSes says what is on a disk, from file-system types, labels and partition types only (nothing is mounted).
func detectOSes(n Node) []string {
	found := map[string]bool{}
	hasData := n.FSType != "" || len(n.Children) > 0
	check := func(c Node) {
		fs, pt, label := strings.ToLower(c.FSType), strings.ToLower(c.PartType), c.Label
		switch {
		case label == RootLabel || label == LiveLabel:
			found["khoj"] = true
		case fs == "ntfs" || fs == "bitlocker" || pt == typeMSR || pt == typeWinRE ||
			strings.Contains(strings.ToLower(c.PartLabel), "microsoft"):
			found["windows"] = true
		case fs == "apfs" || fs == "hfsplus" || fs == "hfs" || pt == typeAPFS || pt == typeHFS:
			found["macos"] = true
		case fs == "ext4" || fs == "ext3" || fs == "ext2" || fs == "btrfs" || fs == "xfs" || fs == "f2fs" ||
			fs == "jfs" || fs == "swap" || fs == "lvm2_member" || fs == "crypto_luks" || fs == "linux_raid_member":
			found["linux"] = true
		case (fs == "vfat" || fs == "exfat") && pt != typeESP:
			found["files"] = true
		}
	}
	check(n)
	n.walk(check)
	var out []string
	for _, k := range []string{"khoj", "windows", "macos", "linux", "files"} {
		if found[k] {
			out = append(out, k)
		}
	}
	switch {
	case len(out) > 0:
	case !hasData:
		out = []string{"empty"}
	default:
		out = []string{"unknown"}
	}
	return out
}
