// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package probe reads a computer's health: disks (SMART), free space,
// uptime and boots, the OS deployment, failed units, battery and UPS, and
// the hardware asset. It reads files under /proc and /sys and runs
// smartctl, ostree, systemctl and upsc when they are installed. Nothing it
// reads is about a person.
package probe

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// Probe is what the agent asks about the computer.
type Probe interface {
	// Health returns everything except the day's counters (boots, unclean
	// shutdowns, minutes on battery), which the agent keeps.
	Health(ctx context.Context) record.Health
	// OnBattery is true while the computer runs on a battery or a UPS.
	OnBattery(ctx context.Context) bool
	// BootID changes on every boot.
	BootID() string
}

// Runner runs a command and returns its standard output. A non-zero exit
// with output is not an error (smartctl reports through its exit code).
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// Exec is the real Runner.
func Exec(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	out, err := cmd.Output()
	if len(out) > 0 {
		return out, nil
	}
	return out, err
}

// System is the real probe.
type System struct {
	Root string // "/" normally; a fixture directory in tests
	Run  Runner
}

// NewSystem returns the probe for this computer.
func NewSystem() *System { return &System{Root: "/", Run: Exec} }

func (s *System) path(p string) string { return filepath.Join(s.Root, p) }

func (s *System) read(p string) string {
	b, err := os.ReadFile(s.path(p))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// BootID implements Probe.
func (s *System) BootID() string { return s.read("proc/sys/kernel/random/boot_id") }

// Health implements Probe.
func (s *System) Health(ctx context.Context) record.Health {
	h := record.Health{SampledAt: time.Now()}
	if up := strings.Fields(s.read("proc/uptime")); len(up) > 0 {
		if f, err := strconv.ParseFloat(up[0], 64); err == nil {
			h.UptimeSeconds = int64(f)
		}
	}
	for _, line := range strings.Split(s.read("proc/stat"), "\n") {
		if v, ok := strings.CutPrefix(line, "btime "); ok {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				h.LastBoot = time.Unix(n, 0)
			}
		}
	}
	h.OS = s.os(ctx)
	h.Disks = s.disks(ctx)
	h.Filesystems = s.filesystems()
	h.FailedUnits = s.failedUnits(ctx)
	h.Power = s.power(ctx)
	h.Hardware = s.hardware()
	return h
}

func (s *System) os(ctx context.Context) record.OS {
	rel := s.read("etc/os-release")
	if rel == "" {
		rel = s.read("usr/lib/os-release")
	}
	o := ParseOSRelease(rel)
	if s.Run != nil {
		args := []string{"admin", "status"}
		if s.Root != "/" {
			args = append(args, "--sysroot="+s.Root)
		}
		if out, err := s.Run(ctx, "ostree", args...); err == nil {
			dep, staged, rollback := ParseOstreeStatus(string(out))
			o.Deployment, o.Staged, o.Rollback = dep, staged, rollback
		}
	}
	return o
}

// ParseOSRelease reads NAME and the version from os-release.
func ParseOSRelease(text string) record.OS {
	kv := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			kv[k] = strings.Trim(v, `"'`)
		}
	}
	o := record.OS{Name: kv["NAME"], Version: kv["IMAGE_VERSION"]}
	if o.Version == "" {
		o.Version = kv["VERSION_ID"]
	}
	if o.Version == "" {
		o.Version = kv["VERSION"]
	}
	return o
}

// ParseOstreeStatus reads `ostree admin status`: the booted commit (first
// 12 hex digits), whether an update is staged, and whether a rollback
// deployment exists.
func ParseOstreeStatus(text string) (deployment string, staged, rollback bool) {
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || (strings.Contains(t, ":") && !strings.HasPrefix(t, "* ")) {
			continue // "Version: ...", "origin refspec: ..."
		}
		f := strings.Fields(strings.TrimPrefix(t, "* "))
		if len(f) < 2 {
			continue
		}
		if strings.Contains(t, "(staged)") || strings.Contains(t, "(pending)") {
			staged = true
		}
		if strings.HasPrefix(t, "* ") {
			c := strings.SplitN(f[1], ".", 2)[0]
			if len(c) > 12 {
				c = c[:12]
			}
			deployment = c
		} else if !strings.Contains(t, "(staged)") && !strings.Contains(t, "(pending)") {
			rollback = true
		}
	}
	return deployment, staged, rollback
}

func (s *System) disks(ctx context.Context) []record.Disk {
	entries, _ := os.ReadDir(s.path("sys/block"))
	var out []record.Disk
	for _, e := range entries {
		name := e.Name()
		if !isDisk(name) {
			continue
		}
		if s.read("sys/block/"+name+"/removable") == "1" {
			continue // USB sticks come and go
		}
		d := record.Disk{Name: name, Smart: "unknown"}
		if n, err := strconv.ParseInt(s.read("sys/block/"+name+"/size"), 10, 64); err == nil {
			d.SizeGB = n * 512 / 1_000_000_000
		}
		d.Model = clean(s.read("sys/block/" + name + "/device/model"))
		if s.Run != nil {
			if out, err := s.Run(ctx, "smartctl", "-j", "-i", "-H", "-A", "/dev/"+name); err == nil {
				ParseSmartctl(out, &d)
			}
		}
		out = append(out, d)
		if len(out) == 16 {
			break
		}
	}
	return out
}

func isDisk(name string) bool {
	switch {
	case strings.HasPrefix(name, "sd"), strings.HasPrefix(name, "vd"), strings.HasPrefix(name, "hd"):
		return true
	case strings.HasPrefix(name, "nvme"):
		return strings.Contains(name, "n") && !strings.Contains(name[4:], "c")
	case strings.HasPrefix(name, "mmcblk"):
		return !strings.Contains(name, "boot") && !strings.Contains(name, "rpmb")
	}
	return false
}

// ParseSmartctl fills a disk from `smartctl -j -i -H -A` output.
func ParseSmartctl(out []byte, d *record.Disk) {
	var j struct {
		ModelName   string `json:"model_name"`
		SmartStatus *struct {
			Passed bool `json:"passed"`
		} `json:"smart_status"`
		PowerOnTime struct {
			Hours int64 `json:"hours"`
		} `json:"power_on_time"`
		Temperature struct {
			Current *int `json:"current"`
		} `json:"temperature"`
		ATA struct {
			Table []struct {
				ID    int `json:"id"`
				Value int `json:"value"`
				Raw   struct {
					Value int64 `json:"value"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
		NVMe *struct {
			PercentageUsed *int  `json:"percentage_used"`
			MediaErrors    int64 `json:"media_errors"`
			CriticalWarn   int   `json:"critical_warning"`
		} `json:"nvme_smart_health_information_log"`
	}
	if json.Unmarshal(out, &j) != nil {
		return
	}
	if j.ModelName != "" {
		d.Model = clean(j.ModelName)
	}
	if j.SmartStatus != nil {
		d.Smart = "failed"
		if j.SmartStatus.Passed {
			d.Smart = "passed"
		}
	}
	d.PowerOnHours = j.PowerOnTime.Hours
	d.TempC = j.Temperature.Current
	for _, a := range j.ATA.Table {
		switch a.ID {
		case 5:
			d.Reallocated = a.Raw.Value
		case 197:
			d.Pending = a.Raw.Value
		case 177, 231, 233:
			if d.WearPct == nil && a.Value > 0 && a.Value <= 100 {
				w := 100 - a.Value
				d.WearPct = &w
			}
		}
	}
	if j.NVMe != nil {
		d.WearPct = j.NVMe.PercentageUsed
		d.Reallocated = j.NVMe.MediaErrors
		if j.NVMe.CriticalWarn != 0 && d.Smart == "passed" {
			d.Smart = "failed"
		}
	}
}

func (s *System) filesystems() []record.FS {
	var out []record.FS
	seen := map[uint64]bool{}
	for _, m := range []string{"/", "/var"} {
		total, free, dev, ok := statfs(s.path(m))
		if !ok || seen[dev] {
			continue
		}
		seen[dev] = true
		out = append(out, record.FS{Mount: m, TotalMB: int64(total >> 20), FreeMB: int64(free >> 20)})
	}
	return out
}

func (s *System) failedUnits(ctx context.Context) []string {
	if s.Run == nil {
		return nil
	}
	out, err := s.Run(ctx, "systemctl", "list-units", "--state=failed", "--no-legend", "--plain", "--no-pager")
	if err != nil {
		return nil
	}
	return ParseFailedUnits(string(out))
}

// ParseFailedUnits reads the unit names from `systemctl list-units --plain`.
func ParseFailedUnits(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "● "))
		if len(f) == 0 || !strings.Contains(f[0], ".") {
			continue
		}
		out = append(out, f[0])
		if len(out) == 64 {
			break
		}
	}
	sort.Strings(out)
	return out
}

func (s *System) power(ctx context.Context) record.Power {
	var p record.Power
	entries, _ := os.ReadDir(s.path("sys/class/power_supply"))
	for _, e := range entries {
		base := "sys/class/power_supply/" + e.Name() + "/"
		switch s.read(base + "type") {
		case "Battery":
			if s.read(base+"scope") == "Device" {
				continue // a mouse or keyboard battery
			}
			b := &record.Battery{Status: s.read(base + "status")}
			b.Percent, _ = strconv.Atoi(s.read(base + "capacity"))
			full, design := s.read(base+"energy_full"), s.read(base+"energy_full_design")
			if full == "" {
				full, design = s.read(base+"charge_full"), s.read(base+"charge_full_design")
			}
			f, _ := strconv.ParseFloat(full, 64)
			d, _ := strconv.ParseFloat(design, 64)
			if f > 0 && d > 0 {
				hp := int(f * 100 / d)
				if hp > 100 {
					hp = 100
				}
				b.HealthPct = &hp
			}
			if p.Battery == nil {
				p.Battery = b
			}
		case "UPS":
			if p.UPS == nil {
				u := &record.UPS{Status: "OL"}
				if st := s.read(base + "status"); st == "Discharging" {
					u.Status = "OB"
				}
				if c, err := strconv.Atoi(s.read(base + "capacity")); err == nil {
					u.Charge = &c
				}
				p.UPS = u
			}
		}
	}
	if s.Run != nil {
		if list, err := s.Run(ctx, "upsc", "-l"); err == nil {
			names := strings.Fields(string(list))
			if len(names) > 0 {
				if out, err := s.Run(ctx, "upsc", names[0]); err == nil {
					if u := ParseUPSC(string(out)); u != nil {
						p.UPS = u
					}
				}
			}
		}
	}
	return p
}

// ParseUPSC reads `upsc <ups>` output.
func ParseUPSC(text string) *record.UPS {
	kv := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if ok {
			kv[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	st, ok := kv["ups.status"]
	if !ok {
		return nil
	}
	u := &record.UPS{Status: st}
	if c, err := strconv.ParseFloat(kv["battery.charge"], 64); err == nil {
		n := int(c)
		u.Charge = &n
	}
	if r, err := strconv.ParseFloat(kv["battery.runtime"], 64); err == nil {
		n := int(r)
		u.RuntimeS = &n
	}
	return u
}

// OnBattery implements Probe.
func (s *System) OnBattery(ctx context.Context) bool {
	entries, _ := os.ReadDir(s.path("sys/class/power_supply"))
	mains, online := false, false
	for _, e := range entries {
		base := "sys/class/power_supply/" + e.Name() + "/"
		switch s.read(base + "type") {
		case "Mains":
			mains = true
			if s.read(base+"online") == "1" {
				online = true
			}
		case "UPS":
			if s.read(base+"status") == "Discharging" {
				return true
			}
		}
	}
	if mains && !online {
		return true
	}
	if s.Run != nil {
		if list, err := s.Run(ctx, "upsc", "-l"); err == nil {
			if names := strings.Fields(string(list)); len(names) > 0 {
				if out, err := s.Run(ctx, "upsc", names[0], "ups.status"); err == nil {
					return bytes.Contains(out, []byte("OB"))
				}
			}
		}
	}
	return false
}

func (s *System) hardware() record.Hardware {
	hw := record.Hardware{
		Vendor: clean(s.read("sys/class/dmi/id/sys_vendor")),
		Model:  clean(s.read("sys/class/dmi/id/product_name")),
		Serial: clean(s.read("sys/class/dmi/id/product_serial")),
	}
	for _, line := range strings.Split(s.read("proc/cpuinfo"), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
			hw.CPU = clean(v)
			break
		}
	}
	for _, line := range strings.Split(s.read("proc/meminfo"), "\n") {
		if v, ok := strings.CutPrefix(line, "MemTotal:"); ok {
			f := strings.Fields(v)
			if len(f) > 0 {
				kb, _ := strconv.ParseInt(f[0], 10, 64)
				hw.RAMMB = kb / 1024
			}
		}
	}
	return hw
}

// placeholders are what firmware writes when the maker did not fill a field.
var placeholders = []string{"to be filled", "default string", "system serial", "not specified", "not applicable",
	"0123456789", "system product name", "system manufacturer", "o.e.m."}

// clean trims a firmware or kernel string, drops placeholders and anything
// unprintable, and keeps it under 64 bytes.
func clean(s string) string {
	s = strings.TrimSpace(s)
	l := strings.ToLower(s)
	if l == "none" || l == "n/a" {
		return ""
	}
	for _, p := range placeholders {
		if strings.Contains(l, p) {
			return ""
		}
	}
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r < 0x7f {
			b.WriteRune(r)
		}
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}
