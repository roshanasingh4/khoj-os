// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package enforce applies the device policy to the system. The daemon only
// talks to the Enforcer interface, so its tests run without root; System is
// the real implementation and itself works under any root directory.
package enforce

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
)

// Desired is what the system should look like.
type Desired struct {
	// School opens the classroom tools' ports to the lab network
	// (ClassroomNftRules); otherwise they are closed to the network.
	School bool
	// HubOff keeps the classroom hub (HubUnit) stopped: the policy's hub is
	// "off", or exam mode is on.
	HubOff bool
	// HubOn: the policy in force has hub "on", so khoj-hub-ctl
	// (HubCtlUnit), which starts on demand, is started to apply it.
	HubOn bool
	// Browser is the Chromium policy, written as JSON.
	Browser map[string]any
	// Blocked sends the kiosk to the "Computer time is over" page.
	Blocked bool
	// InstallLocked denies Flatpak installs and changes.
	InstallLocked bool
	// FamilyDNS sends all DNS to the family filter and blocks other DNS.
	FamilyDNS bool
	// InternetPaused blocks outgoing connections except local ones and
	// khoj-policyd's own (pause.go).
	InternetPaused bool
	// DNSFilter, with FamilyDNS, is the address of khoj-policyd's own DNS
	// filter (the safety blocklists), which systemd-resolved then uses
	// instead of the family servers. Empty: resolved asks them directly.
	DNSFilter string
	// SignIn sends the kiosk to the lab sign-in screen (no student is
	// signed in on a school lab computer).
	SignIn bool
	// Lab, when set, is written to /var/lib/khoj-lab/lab.conf for lab/
	// (docs/contracts.md, "Lab mode, notices and recovery"); nil leaves the
	// file alone, so root's "khoj-lab mode" still works.
	Lab *LabConf
	// NoRestart: do not restart the kiosk for a start page change;
	// EndSession is about to stop and start it.
	NoRestart bool
}

// LabConf is lab/'s lab mode setting: a clean student home on every start
// and the kept "My work" folder ("off", "usb" or "hub"; empty is "usb").
type LabConf struct {
	Mode   bool
	MyWork string
	// HubURL is the school hub's origin (http://host[:port]), where lab/
	// copies "My work" with MY_WORK=hub; empty without a hub.
	HubURL string
}

// hubOrigin returns u as http://host[:port] when it is a plain http URL
// with nothing a shell line could misread, else "".
func hubOrigin(u string) string {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "http" || p.Host == "" || p.User != nil {
		return ""
	}
	for _, c := range p.Host {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(".-:[]", c)) {
			return ""
		}
	}
	return "http://" + p.Host
}

// Enforcer applies a Desired state. Apply is called often (every tick) and
// must do nothing when nothing changed.
type Enforcer interface {
	Apply(ctx context.Context, d Desired) error
	// SessionActive reports whether the student session is running.
	SessionActive(ctx context.Context) bool
	// PowerOff shuts the computer down.
	PowerOff(ctx context.Context) error
	// CloseApp closes an app that is over its rule (pause.go).
	CloseApp(ctx context.Context, app string) error
	// EndSession ends a lab student's session: it stops the kiosk, wipes
	// the student's data (khoj-lab-wipe.service, from lab/) and starts the
	// kiosk again on the start page Apply wrote.
	EndSession(ctx context.Context) error
	// StartUpdate starts an update check now (khoj-update.service),
	// without waiting for it.
	StartUpdate(ctx context.Context) error
}

// UpdateUnit is khoj-update's service (updates/).
const UpdateUnit = "khoj-update.service"

// Paths, relative to System.Root.
const (
	BrowserPolicyPath = "etc/khoj/policies/managed/khoj-os.json"
	KioskEnvPath      = "run/khoj/kiosk.env"
	PolkitRulePath    = "etc/polkit-1/rules.d/49-khoj-policyd.rules"
	ResolvedPath      = "etc/systemd/resolved.conf.d/50-khoj-family-dns.conf"
	NftPath           = "run/khoj/policyd-dns.nft"
	LabConfPath       = "var/lib/khoj-lab/lab.conf"
	LabWipeUnit       = "khoj-lab-wipe.service"
	KioskUnit         = "khoj-kiosk.service"
	DesktopUnit       = "khoj-desktop.service"
	NftTable          = "khoj_policyd"
)

// SessionUnits are the student sessions: the kiosk, the desktop session
// (desktop/), and per-user instances of either. A start page change
// restarts whichever runs (systemctl try-restart leaves stopped units
// alone), and time counts while any of them is active.
var SessionUnits = []string{KioskUnit, DesktopUnit, "khoj-kiosk@*.service", "khoj-desktop@*.service"}

// Family DNS servers: Cloudflare for Families, blocking malware and adult
// content, as the browser's default (khoj-browser ADR 0005).
var (
	FamilyDNS4 = []string{"1.1.1.3", "1.0.0.3"}
	FamilyDNS6 = []string{"2606:4700:4700::1113", "2606:4700:4700::1003"}
)

const familyDoTName = "family.cloudflare-dns.com"

// Runner runs a command.
type Runner func(ctx context.Context, name string, args ...string) error

// Exec runs commands for real.
func Exec(ctx context.Context, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// System changes the real system: files under Root and systemctl and nft
// through Run.
type System struct {
	Root string
	Run  Runner
	Log  *slog.Logger

	mu        sync.Mutex
	nftSet    bool
	nftOn     bool
	nftFilter bool

	pauseSet bool
	pauseOn  bool

	classroomSet, classroomSchool bool

	// hubCtlStarted is when khoj-hub-ctl was last started for hub "on".
	hubCtlStarted time.Time
}

func (s *System) path(rel string) string { return filepath.Join(s.Root, rel) }

func (s *System) write(rel string, data []byte) (bool, error) {
	p := s.path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return atomicfile.WriteIfChanged(p, data, 0o644)
}

// Apply implements Enforcer. Each part is applied on its own, so one
// failing part does not stop the others; failed parts are retried on the
// next call.
func (s *System) Apply(ctx context.Context, d Desired) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return errors.Join(
		s.applyBrowser(ctx, d),
		s.applyInstallLock(d.InstallLocked),
		s.applyDNS(ctx, d.FamilyDNS, d.DNSFilter),
		s.applyHub(ctx, d.HubOff, d.HubOn),
		s.applyPause(ctx, d.InternetPaused),
		s.applyClassroom(ctx, d.School),
	)
}

func (s *System) applyBrowser(ctx context.Context, d Desired) error {
	data, err := json.MarshalIndent(d.Browser, "", "  ")
	if err != nil {
		return err
	}
	if _, err := s.write(BrowserPolicyPath, append(data, '\n')); err != nil {
		return fmt.Errorf("browser policy: %w", err)
	}
	// The browser reloads policy files by itself. The start page is only
	// read when the kiosk starts, so a change of Blocked restarts it.
	var changed bool
	switch {
	case d.Blocked:
		changed, err = s.write(KioskEnvPath, []byte("KHOJ_START_URL="+BlockedPage+"\n"))
	case d.SignIn:
		changed, err = s.write(KioskEnvPath, []byte("KHOJ_START_URL="+SignInPage+"\n"))
	default:
		changed, err = atomicfile.Remove(s.path(KioskEnvPath))
	}
	if err != nil {
		return fmt.Errorf("kiosk start page: %w", err)
	}
	if err := s.applyLab(d); err != nil {
		return err
	}
	if changed && !d.NoRestart {
		s.Log.Info("restarting kiosk", "blocked", d.Blocked, "sign_in", d.SignIn)
		if err := s.Run(ctx, "systemctl", append([]string{"try-restart"}, SessionUnits...)...); err != nil {
			return err
		}
	}
	return nil
}

// PolkitRule is the rule written while installs are locked or allowed. The
// image also ships a fallback rule that denies the same actions, so they
// stay denied if this file is missing.
func PolkitRule(locked bool) string {
	head := `// Written by khoj-policyd. Do not edit: it is replaced when the policy changes.
polkit.addRule(function(action, subject) {
    var id = action.id;
    if (id.indexOf("org.freedesktop.Flatpak.") !== 0 && id.indexOf("org.freedesktop.packagekit.") !== 0) {
        return polkit.Result.NOT_HANDLED;
    }
    if (id === "org.freedesktop.Flatpak.appstream-update" || id === "org.freedesktop.Flatpak.metadata-update") {
        return polkit.Result.NOT_HANDLED;
    }
`
	if locked {
		return head + `    // install_allowed is false.
    return polkit.Result.NO;
});
`
	}
	return head + `    // install_allowed is true: the person at the computer may install apps.
    if (subject.local && subject.active) {
        return polkit.Result.YES;
    }
    return polkit.Result.NOT_HANDLED;
});
`
}

func (s *System) applyInstallLock(locked bool) error {
	if _, err := os.Stat(s.path("etc/polkit-1")); err != nil {
		return nil // polkit is not installed: nothing can ask it
	}
	if _, err := s.write(PolkitRulePath, []byte(PolkitRule(locked))); err != nil {
		return fmt.Errorf("install lock: %w", err)
	}
	return nil
}

// ResolvedConf is the systemd-resolved drop-in for the family filter.
func ResolvedConf() string { return ResolvedConfFor("") }

// ResolvedConfFor is the drop-in with khoj-policyd's DNS filter at filter
// ("127.0.0.153:53"), or, if filter is empty, the family servers directly.
func ResolvedConfFor(filter string) string {
	if filter != "" {
		host, port, err := net.SplitHostPort(filter)
		if err == nil && port != "53" {
			host += ":" + port
		} else if err != nil {
			host = filter
		}
		return "# Written by khoj-policyd: its DNS filter (safety blocklists), then the family DNS filter.\n" +
			"[Resolve]\n" +
			"DNS=" + host + "\n" +
			"Domains=~.\n" +
			"DNSOverTLS=no\n" +
			"FallbackDNS=\n"
	}
	var dns []string
	for _, a := range append(append([]string{}, FamilyDNS4...), FamilyDNS6...) {
		dns = append(dns, a+"#"+familyDoTName)
	}
	return "# Written by khoj-policyd: family DNS filter (khoj-browser ADR 0005).\n" +
		"[Resolve]\n" +
		"DNS=" + strings.Join(dns, " ") + "\n" +
		"Domains=~.\n" +
		"DNSOverTLS=opportunistic\n" +
		"FallbackDNS=\n"
}

// NftRules replaces the khoj_policyd table: DNS (53 and 853) may only go to
// the family servers; other DNS is rejected so resolvers fail fast.
func NftRules() string { return NftRulesFor(false) }

// NftRulesFor is NftRules; with filter, only root (khoj-policyd's DNS
// filter) may reach the family servers, so nothing can go around the
// blocklists by asking them directly.
func NftRulesFor(filter bool) string {
	who := ""
	if filter {
		who = "meta skuid 0 "
	}
	return "table inet " + NftTable + "\n" +
		"delete table inet " + NftTable + "\n" +
		"table inet " + NftTable + " {\n" +
		"\tchain output {\n" +
		"\t\ttype filter hook output priority 0; policy accept;\n" +
		"\t\toifname \"lo\" accept\n" +
		"\t\t" + who + "ip daddr { " + strings.Join(FamilyDNS4, ", ") + " } meta l4proto { tcp, udp } th dport { 53, 853 } accept\n" +
		"\t\t" + who + "ip6 daddr { " + strings.Join(FamilyDNS6, ", ") + " } meta l4proto { tcp, udp } th dport { 53, 853 } accept\n" +
		"\t\tmeta l4proto { tcp, udp } th dport { 53, 853 } reject\n" +
		"\t}\n" +
		"}\n"
}

func (s *System) applyDNS(ctx context.Context, on bool, filter string) error {
	var changed bool
	var err error
	if on {
		changed, err = s.write(ResolvedPath, []byte(ResolvedConfFor(filter)))
	} else {
		changed, err = atomicfile.Remove(s.path(ResolvedPath))
	}
	if err != nil {
		return fmt.Errorf("resolved: %w", err)
	}
	if changed {
		s.Log.Info("restarting systemd-resolved", "family_dns", on)
		if err := s.Run(ctx, "systemctl", "try-restart", "systemd-resolved.service"); err != nil {
			return err
		}
	}
	useFilter := on && filter != ""
	if s.nftSet && s.nftOn == on && s.nftFilter == useFilter {
		return nil
	}
	if on {
		if _, err := s.write(NftPath, []byte(NftRulesFor(useFilter))); err != nil {
			return fmt.Errorf("nftables: %w", err)
		}
		if err := s.Run(ctx, "nft", "-f", s.path(NftPath)); err != nil {
			return err
		}
	} else {
		// Deleting a table that is not there fails; that is fine.
		_ = s.Run(ctx, "nft", "delete", "table", "inet", NftTable)
		if _, err := atomicfile.Remove(s.path(NftPath)); err != nil {
			return err
		}
	}
	s.nftSet, s.nftOn, s.nftFilter = true, on, useFilter
	return nil
}

// SessionActive implements Enforcer: the kiosk or the desktop session (or
// an instance of either, per profile user) is running. systemd keeps an
// invocation link in /run/systemd/units for each running unit, so no
// process is started each tick; systemctl is the fallback where that
// directory is missing.
func (s *System) SessionActive(ctx context.Context) bool {
	units := s.path("run/systemd/units")
	if _, err := os.Stat(units); err == nil {
		for _, u := range SessionUnits {
			if m, _ := filepath.Glob(filepath.Join(units, "invocation:"+u)); len(m) > 0 {
				return true
			}
		}
		return false
	}
	return s.Run(ctx, "systemctl", append([]string{"is-active", "--quiet"}, SessionUnits...)...) == nil
}

func (s *System) applyLab(d Desired) error {
	if d.Lab == nil {
		return nil
	}
	mode, work := "off", d.Lab.MyWork
	if d.Lab.Mode {
		mode = "on"
	}
	if work != "off" && work != "hub" {
		work = "usb"
	}
	conf := "LAB_MODE=" + mode + "\nMY_WORK=" + work + "\n"
	if hub := hubOrigin(d.Lab.HubURL); hub != "" {
		conf += "HUB_URL=" + hub + "\n"
	}
	_, err := s.write(LabConfPath, []byte(conf))
	return err
}

// EndSession implements Enforcer.
func (s *System) EndSession(ctx context.Context) error {
	s.Log.Info("lab sign-out: wiping the session")
	// Every student session (kiosk, desktop, per-profile) ends first.
	_ = s.Run(ctx, "systemctl", append([]string{"stop"}, SessionUnits...)...)
	wipe := s.Run(ctx, "systemctl", "start", LabWipeUnit)
	return errors.Join(wipe, s.Run(ctx, "systemctl", "start", KioskUnit))
}

// StartUpdate implements Enforcer.
func (s *System) StartUpdate(ctx context.Context) error {
	s.Log.Info("update check asked for")
	return s.Run(ctx, "systemctl", "start", "--no-block", UpdateUnit)
}

// PowerOff implements Enforcer.
func (s *System) PowerOff(ctx context.Context) error {
	s.Log.Warn("powering off: outside the allowed time")
	return s.Run(ctx, "systemctl", "poweroff")
}
