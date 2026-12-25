// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/keys"
	"github.com/roshanasingh4/khoj-os/fleet/internal/probe"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// Profiles the simulator knows. They stand in for real lab computers in
// CI: the agent's own counting, signing and chaining run unchanged, only
// the clock, the input and the health readings are simulated.
var Profiles = []string{"healthy", "disk-failing", "power-cuts", "low-disk", "unused", "offline", "worn-battery"}

// SimOptions describes one simulated computer.
type SimOptions struct {
	Dir     string
	Seat    string
	Conf    Config
	Profile string
	Days    int    // how many days of history
	End     string // the last day, YYYY-MM-DD (usually yesterday)
	Seed    uint64
	Loc     *time.Location
	Version string
}

var slots = [][2]int{{9*60 + 40, 10*60 + 20}, {10*60 + 30, 11*60 + 10}, {11*60 + 20, 12 * 60}, {12*60 + 40, 13*60 + 20},
	{13*60 + 30, 14*60 + 10}, {14*60 + 20, 15 * 60}}

var simApps = []struct {
	id string
	w  int
}{{"khoj-books", 25}, {"khoj-tutor", 12}, {"khoj-wiki", 10}, {"khoj-coding", 18}, {"org.kde.gcompris", 12},
	{"org.libreoffice.LibreOffice", 9}, {"org.tuxpaint.Tuxpaint", 5}, {"khoj-browser", 6}, {"khoj-home", 3}}

// Simulate writes a computer's history into opt.Dir: a key, chained and
// signed day records up to opt.End, and today's state after a morning boot.
func Simulate(ctx context.Context, opt SimOptions) (*Agent, error) {
	if opt.Loc == nil {
		opt.Loc = time.UTC
	}
	key, _, err := keys.LoadOrCreate(opt.Dir + "/device.key")
	if err != nil {
		return nil, err
	}
	end, err := time.ParseInLocation("2006-01-02", opt.End, opt.Loc)
	if err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewPCG(opt.Seed, opt.Seed^0x9e3779b97f4a7c15))
	var clock time.Time
	fake := &probe.Fake{Now: func() time.Time { return clock }}
	conf := opt.Conf
	conf.Seat = opt.Seat
	a := &Agent{Dir: opt.Dir, Key: key, Probe: fake, Activity: fake, Loc: opt.Loc, Conf: conf,
		Now: func() time.Time { return clock }, Version: opt.Version}
	start := end.AddDate(0, 0, -opt.Days+1)
	lastDay := end
	if opt.Profile == "offline" {
		lastDay = end.AddDate(0, 0, -9) // broke down nine days ago
	}
	boots := 0
	for d := start; !d.After(lastDay); d = d.AddDate(0, 0, 1) {
		i := int(d.Sub(start).Hours() / 24)
		if d.Weekday() == time.Sunday || rng.IntN(25) == 0 { // Sundays and the odd holiday
			continue
		}
		on := d.Add(time.Duration(9*60+10+rng.IntN(30)) * time.Minute)
		off := d.Add(time.Duration(15*60+rng.IntN(50)) * time.Minute)
		cut := time.Time{}
		if opt.Profile == "power-cuts" && rng.IntN(100) < 40 {
			cut = d.Add(time.Duration(11*60+rng.IntN(150)) * time.Minute)
		}
		periods := pickPeriods(rng, opt.Profile)
		fake.State.Health = simHealth(opt, i, rng)
		bootAt := on
		for bootAt.Before(off) {
			boots++
			fake.State.BootID = fmt.Sprintf("sim-%d", boots)
			clock = bootAt
			fake.State.Active = false
			if err := a.Start(ctx); err != nil {
				return nil, err
			}
			stop := off
			unclean := false
			if !cut.IsZero() && cut.After(bootAt) && cut.Before(off) {
				stop, unclean = cut, true
			}
			for clock = bootAt.Add(time.Minute); clock.Before(stop); clock = clock.Add(time.Minute) {
				m := clock.Hour()*60 + clock.Minute()
				fake.State.Active = false
				for _, p := range periods {
					if m >= p.from && m < p.to && rng.Float64() < p.busy {
						fake.State.Active = true
						a.Foreground(p.app)
					}
				}
				fake.State.OnBattery = opt.Profile == "power-cuts" && !cut.IsZero() && clock.After(cut.Add(-50*time.Minute))
				a.Tick(ctx)
			}
			if unclean {
				// The power went: no clean stop. It comes back 40 minutes later.
				bootAt, cut = stop.Add(40*time.Minute), time.Time{}
				continue
			}
			if err := a.Stop(); err != nil {
				return nil, err
			}
			break
		}
	}
	// The next morning: the agent starts and closes the last day.
	if opt.Profile != "offline" {
		boots++
		fake.State.BootID = fmt.Sprintf("sim-%d", boots)
		clock = end.AddDate(0, 0, 1).Add(9*time.Hour + 20*time.Minute)
		if err := a.Start(ctx); err != nil {
			return nil, err
		}
	}
	a.Now = nil
	a.Probe = &probe.Fake{State: fake.State}
	a.Activity = a.Probe.(*probe.Fake)
	return a, a.Save()
}

type period struct {
	from, to int
	busy     float64
	app      string
}

func pickPeriods(rng *rand.Rand, profile string) []period {
	n := 3 + rng.IntN(4)
	if profile == "unused" {
		if rng.IntN(4) != 0 {
			return nil
		}
		n = 1
	}
	perm := rng.Perm(len(slots))[:n]
	var out []period
	for _, k := range perm {
		total := 0
		for _, a := range simApps {
			total += a.w
		}
		r, app := rng.IntN(total), simApps[0].id
		for _, a := range simApps {
			if r < a.w {
				app = a.id
				break
			}
			r -= a.w
		}
		busy := 0.6 + rng.Float64()*0.35
		if profile == "unused" {
			busy = 0.15
		}
		out = append(out, period{slots[k][0], slots[k][1], busy, app})
	}
	return out
}

func intp(n int) *int { return &n }

func simHealth(opt SimOptions, i int, rng *rand.Rand) record.Health {
	left := opt.Days - i // days before the end
	h := record.Health{
		OS: record.OS{Name: "Khoj OS", Version: "1.0.20261201", Deployment: fmt.Sprintf("%012x", opt.Seed*0x5deece66d)[:12],
			Rollback: true},
		Disks: []record.Disk{{Name: "sda", Model: "WDC WD5000AAKX", SizeGB: 500, Smart: "passed",
			PowerOnHours: int64(9000 + int(opt.Seed%7)*900 + i*6), TempC: intp(33 + rng.IntN(5))}},
		Filesystems: []record.FS{{Mount: "/", TotalMB: 460000, FreeMB: int64(300000 - i*120)}},
		FailedUnits: []string{},
		Power:       record.Power{UPS: &record.UPS{Status: "OL", Charge: intp(100), RuntimeS: intp(1500)}},
		Hardware: record.Hardware{Vendor: "Acer", Model: "Veriton M200", Serial: fmt.Sprintf("DTVQ%08d", opt.Seed*7919%100000000),
			CPU: "Intel(R) Core(TM) i3-10100 CPU @ 3.60GHz", RAMMB: 7800},
		UptimeSeconds: int64(3600 + rng.IntN(14000)),
	}
	switch opt.Profile {
	case "disk-failing":
		if left <= 14 {
			h.Disks[0].Reallocated = int64(8 * (15 - left))
			h.Disks[0].Pending = int64(2 * (15 - left))
		}
		if left <= 4 {
			h.Disks[0].Smart = "failed"
		}
	case "power-cuts":
		h.Power.UPS = &record.UPS{Status: "OL", Charge: intp(55), RuntimeS: intp(240)}
		if left <= 6 {
			h.Power.UPS.Status = "OL RB"
			h.FailedUnits = []string{"khoj-tutor.service"}
		}
	case "low-disk":
		h.Filesystems[0].FreeMB = 17000
	case "worn-battery":
		h.Power.UPS = nil
		h.Power.Battery = &record.Battery{Percent: 80, HealthPct: intp(41), Status: "Charging"}
		h.Hardware = record.Hardware{Vendor: "HP", Model: "250 G8 Notebook PC", Serial: fmt.Sprintf("CND%07d", opt.Seed%10000000),
			CPU: "Intel(R) Celeron(R) N4020 CPU @ 1.10GHz", RAMMB: 3800}
		h.Disks[0] = record.Disk{Name: "nvme0n1", Model: "KBG40ZNS256G", SizeGB: 256, Smart: "passed", WearPct: intp(14),
			PowerOnHours: int64(4000 + i*5), TempC: intp(41)}
	}
	return h
}
