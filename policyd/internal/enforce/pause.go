// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"strings"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
)

// Pause internet (a dashboard command) and closing apps over their rule.
const (
	PauseTable   = "khoj_policyd_pause"
	PauseNftPath = "run/khoj/policyd-pause.nft"
	// SocketMark is set (SO_MARK) on khoj-policyd's own connections to the
	// dashboard, so Pause internet does not cut the command channel.
	SocketMark = 0x4b484a
	// HubNet is the classroom hub's network (docs/contracts.md).
	HubNet = "10.42.0.0/24"
	// StudentUser runs the session and its Flatpak apps.
	StudentUser = "student"
	// FetchSet is the pause table's set of units that may still download
	// over HTTPS while the internet is paused (khoj-tts-fetch.service, the
	// voice download: pinned files, checked by sha256). A unit joins it with
	// NFTSet=cgroup:inet:khoj_policyd_pause:fetch_units.
	FetchSet = "fetch_units"
	// UpdatePort is the school hub's and LAN mirrors' file server (signed,
	// public files: updates, voices); reachable on the LAN while paused.
	UpdatePort = "8750"
)

// PauseRules replaces the khoj_policyd_pause table. Outgoing connections
// are rejected except loopback, answers to connections made to this
// computer (classroom hub phones), the hub network, DNS (still limited by
// the khoj_policyd table when the family filter is on), DHCP, ICMPv6
// (neighbour discovery), khoj-policyd's own marked sockets, the LAN file
// server on UpdatePort and HTTPS from the units in FetchSet.
func PauseRules() string {
	return "table inet " + PauseTable + "\n" +
		"delete table inet " + PauseTable + "\n" +
		"table inet " + PauseTable + " {\n" +
		"\tset " + FetchSet + " {\n" +
		"\t\ttype cgroupsv2\n" +
		"\t}\n" +
		"\tchain output {\n" +
		"\t\ttype filter hook output priority 10; policy accept;\n" +
		"\t\toifname \"lo\" accept\n" +
		"\t\tct direction reply accept\n" +
		fmt.Sprintf("\t\tmeta mark 0x%x accept\n", SocketMark) +
		"\t\tip daddr " + HubNet + " accept\n" +
		"\t\tip daddr { " + join(labNets4) + " } tcp dport " + UpdatePort + " accept\n" +
		"\t\tip6 daddr { " + join(labNets6) + " } tcp dport " + UpdatePort + " accept\n" +
		"\t\tsocket cgroupv2 level 2 @" + FetchSet + " tcp dport 443 accept\n" +
		"\t\tmeta l4proto { tcp, udp } th dport { 53, 853 } accept\n" +
		"\t\tudp dport { 67, 68, 546, 547 } accept\n" +
		"\t\tmeta l4proto ipv6-icmp accept\n" +
		"\t\treject\n" +
		"\t}\n" +
		"}\n"
}

func (s *System) applyPause(ctx context.Context, on bool) error {
	if s.pauseSet && s.pauseOn == on {
		return nil
	}
	if on {
		if _, err := s.write(PauseNftPath, []byte(PauseRules())); err != nil {
			return fmt.Errorf("pause internet: %w", err)
		}
		if err := s.Run(ctx, "nft", "-f", s.path(PauseNftPath)); err != nil {
			return err
		}
		s.Log.Info("internet paused")
	} else if _, err := os.Stat(s.path(PauseNftPath)); err == nil || s.pauseOn {
		// Paused before (the rules file in /run is left from before a
		// restart of khoj-policyd; the kernel keeps the table). Deleting a
		// table that is not there fails; that is fine.
		_ = s.Run(ctx, "nft", "delete", "table", "inet", PauseTable)
		if _, err := atomicfile.Remove(s.path(PauseNftPath)); err != nil {
			return err
		}
	}
	s.pauseSet, s.pauseOn = true, on
	return nil
}

// IsFlatpakID reports whether app is a Flatpak id (reverse DNS, such as
// org.gnome.Calculator) rather than one of Khoj's own web apps.
func IsFlatpakID(app string) bool { return strings.Count(app, ".") >= 2 }

// CloseApp implements Enforcer. A Flatpak app is killed in the student's
// session with "flatpak kill"; Khoj's web apps are closed by the shell
// (and blocked in the browser policy), so there is nothing to do here.
func (s *System) CloseApp(ctx context.Context, app string) error {
	if !IsFlatpakID(app) {
		return nil
	}
	u, err := user.Lookup(StudentUser)
	if err != nil {
		return fmt.Errorf("close %s: %w", app, err)
	}
	s.Log.Info("closing app over its rule", "app", app)
	return s.Run(ctx, "runuser", "-u", StudentUser, "--", "env", "XDG_RUNTIME_DIR=/run/user/"+u.Uid,
		"flatpak", "kill", app)
}
