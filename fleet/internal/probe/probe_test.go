// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package probe

import (
	"context"
	"crypto/ed25519"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

const ataSmart = `{"model_name":"WDC WD5000AAKX-08U6AA0","smart_status":{"passed":true},
"power_on_time":{"hours":23145},"temperature":{"current":36},
"ata_smart_attributes":{"table":[{"id":5,"value":200,"raw":{"value":24}},{"id":197,"value":200,"raw":{"value":3}},
{"id":9,"value":69,"raw":{"value":23145}}]}}`

const nvmeSmart = `{"model_name":"KBG40ZNS256G NVMe KIOXIA 256GB","smart_status":{"passed":true},"power_on_time":{"hours":812},
"temperature":{"current":41},"nvme_smart_health_information_log":{"critical_warning":0,"percentage_used":7,"media_errors":0}}`

func TestParseSmartctl(t *testing.T) {
	var d record.Disk
	ParseSmartctl([]byte(ataSmart), &d)
	if d.Model != "WDC WD5000AAKX-08U6AA0" || d.Smart != "passed" || d.Reallocated != 24 || d.Pending != 3 ||
		d.PowerOnHours != 23145 || d.TempC == nil || *d.TempC != 36 {
		t.Fatalf("ata: %+v", d)
	}
	d = record.Disk{Smart: "unknown"}
	ParseSmartctl([]byte(nvmeSmart), &d)
	if d.WearPct == nil || *d.WearPct != 7 || d.Smart != "passed" {
		t.Fatalf("nvme: %+v", d)
	}
	d = record.Disk{Smart: "unknown"}
	ParseSmartctl([]byte(`{"smart_status":{"passed":false}}`), &d)
	if d.Smart != "failed" {
		t.Fatal("failed disk")
	}
	d = record.Disk{Smart: "unknown"}
	ParseSmartctl([]byte(`not json`), &d)
	if d.Smart != "unknown" {
		t.Fatal("garbage")
	}
}

func TestParseOstreeStatus(t *testing.T) {
	out := `  khoj-os 9c1d2e3f4a5b6c7d8e9f00112233445566778899aabbccddeeff001122334455.0 (staged)
    Version: 1.0.20261224
* khoj-os 3f2a1b0c9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d0e9f8a7b6c5d4e3f2a1.0
    Version: 1.0.20261201
    origin refspec: khoj:khoj-os/amd64
  khoj-os 77ab00112233445566778899aabbccddeeff00112233445566778899aabbccdd.0 (rollback)
    Version: 1.0.20261115
`
	dep, staged, rollback := ParseOstreeStatus(out)
	if dep != "3f2a1b0c9d8e" || !staged || !rollback {
		t.Fatalf("got %q %v %v", dep, staged, rollback)
	}
}

func TestParseFailedUnits(t *testing.T) {
	out := "khoj-tutor.service loaded failed failed Khoj tutor\n● cups.socket loaded failed failed CUPS\n\n"
	if got := ParseFailedUnits(out); !reflect.DeepEqual(got, []string{"cups.socket", "khoj-tutor.service"}) {
		t.Fatalf("got %v", got)
	}
}

func TestParseUPSC(t *testing.T) {
	u := ParseUPSC("battery.charge: 63\nbattery.runtime: 420\nups.status: OB DISCHRG\n")
	if u == nil || u.Status != "OB DISCHRG" || *u.Charge != 63 || *u.RuntimeS != 420 {
		t.Fatalf("got %+v", u)
	}
	if ParseUPSC("Init SSL without certificate database\n") != nil {
		t.Fatal("no status")
	}
}

func write(t *testing.T, root, p, s string) {
	t.Helper()
	full := filepath.Join(root, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSystemProbeOverAFixtureRoot(t *testing.T) {
	root := t.TempDir()
	write(t, root, "proc/uptime", "5400.21 9000.00\n")
	write(t, root, "proc/stat", "cpu 1 2 3\nbtime 1766550000\n")
	write(t, root, "proc/sys/kernel/random/boot_id", "6b1c7f0e-0000-4000-8000-000000000001\n")
	write(t, root, "proc/cpuinfo", "processor\t: 0\nmodel name\t: Intel(R) Celeron(R) N4020 CPU @ 1.10GHz\n")
	write(t, root, "proc/meminfo", "MemTotal:        3891200 kB\n")
	write(t, root, "etc/os-release", "NAME=\"Khoj OS\"\nVERSION_ID=1.0\nIMAGE_VERSION=1.0.20261224\n")
	write(t, root, "sys/block/sda/size", "976773168\n")
	write(t, root, "sys/block/sda/removable", "0\n")
	write(t, root, "sys/block/sdb/size", "60000000\n")
	write(t, root, "sys/block/sdb/removable", "1\n") // a USB stick
	write(t, root, "sys/block/loop0/size", "100\n")
	write(t, root, "sys/class/power_supply/AC/type", "Mains\n")
	write(t, root, "sys/class/power_supply/AC/online", "0\n")
	write(t, root, "sys/class/power_supply/BAT0/type", "Battery\n")
	write(t, root, "sys/class/power_supply/BAT0/capacity", "54\n")
	write(t, root, "sys/class/power_supply/BAT0/status", "Discharging\n")
	write(t, root, "sys/class/power_supply/BAT0/energy_full", "21000000\n")
	write(t, root, "sys/class/power_supply/BAT0/energy_full_design", "42000000\n")
	write(t, root, "sys/class/dmi/id/sys_vendor", "HP\n")
	write(t, root, "sys/class/dmi/id/product_name", "HP 250 G8 Notebook PC\n")
	write(t, root, "sys/class/dmi/id/product_serial", "To Be Filled By O.E.M.\n")
	write(t, root, "sys/fs/cgroup/user.slice/user-1000.slice/user@1000.service/app.slice/app-flatpak-org.kde.gcompris-4242.scope/x", "")

	run := func(_ context.Context, name string, args ...string) ([]byte, error) {
		switch name + " " + strings.Join(args, " ") {
		case "smartctl -j -i -H -A /dev/sda":
			return []byte(ataSmart), nil
		case "systemctl list-units --state=failed --no-legend --plain --no-pager":
			return []byte("khoj-tutor.service loaded failed failed Khoj tutor\n"), nil
		}
		return nil, errors.New("not installed")
	}
	s := &System{Root: root, Run: run}
	h := s.Health(context.Background())
	if h.UptimeSeconds != 5400 || h.LastBoot.Unix() != 1766550000 || h.OS.Name != "Khoj OS" || h.OS.Version != "1.0.20261224" {
		t.Fatalf("basics: %+v", h)
	}
	if len(h.Disks) != 1 || h.Disks[0].Name != "sda" || h.Disks[0].SizeGB != 500 || h.Disks[0].Reallocated != 24 {
		t.Fatalf("disks: %+v", h.Disks)
	}
	if !reflect.DeepEqual(h.FailedUnits, []string{"khoj-tutor.service"}) {
		t.Fatalf("units: %v", h.FailedUnits)
	}
	b := h.Power.Battery
	if b == nil || b.Percent != 54 || b.HealthPct == nil || *b.HealthPct != 50 {
		t.Fatalf("battery: %+v", b)
	}
	if h.Hardware.Vendor != "HP" || h.Hardware.Serial != "" || h.Hardware.RAMMB != 3800 || !strings.Contains(h.Hardware.CPU, "N4020") {
		t.Fatalf("hardware: %+v", h.Hardware)
	}
	if !s.OnBattery(context.Background()) {
		t.Fatal("mains is off: on battery")
	}
	if s.BootID() == "" {
		t.Fatal("boot id")
	}
	if got := RunningApps(root); !reflect.DeepEqual(got, []string{"org.kde.gcompris"}) {
		t.Fatalf("apps: %v", got)
	}
	// What it measured must fit in a record.
	if _, err := record.Sign(testKey(t), &record.Body{Type: record.TypeDay, Seq: 1, Date: "2026-12-24", Health: h}); err != nil {
		t.Fatal(err)
	}
}

func testKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, k, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
