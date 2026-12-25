// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/dashboard"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func TestPauseRules(t *testing.T) {
	r := PauseRules()
	for _, want := range []string{"table inet khoj_policyd_pause {", "delete table inet khoj_policyd_pause",
		"hook output priority 10", `oifname "lo" accept`, "ct direction reply accept", "meta mark 0x4b484a accept",
		"ip daddr 10.42.0.0/24 accept", "th dport { 53, 853 } accept", "meta l4proto ipv6-icmp accept",
		"set fetch_units {", "type cgroupsv2", "socket cgroupv2 level 2 @fetch_units tcp dport 443 accept",
		"ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16 } tcp dport 8750 accept",
		"ip6 daddr { fe80::/10, fc00::/7 } tcp dport 8750 accept"} {
		if !strings.Contains(r, want) {
			t.Errorf("pause rules missing %q:\n%s", want, r)
		}
	}
	// The last rule rejects everything else.
	lines := strings.Split(strings.TrimSpace(r), "\n")
	if strings.TrimSpace(lines[len(lines)-3]) != "reject" {
		t.Errorf("last rule is not reject:\n%s", r)
	}
	if SocketMark != dashboard.SocketMark {
		t.Errorf("socket marks differ: %x and %x", SocketMark, dashboard.SocketMark)
	}
	// CI checks the syntax with "sudo nft -c -f" (policyd.yml).
	if dir := os.Getenv("KHOJ_NFT_DIR"); dir != "" {
		for name, rules := range map[string]string{"pause.nft": PauseRules(), "dns.nft": NftRules(),
			"dns-filter.nft": NftRulesFor(true), "classroom-home.nft": ClassroomNftRules(false),
			"classroom-school.nft": ClassroomNftRules(true)} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(rules), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestSystemPauseInternet(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	d := desired(policy.Default(), false)
	if err := s.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	rec.take()
	d.InternetPaused = true
	for range 2 {
		if err := s.Apply(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	cmds := rec.take()
	if want := "nft -f " + filepath.Join(s.Root, PauseNftPath); !slices.Equal(cmds, []string{want}) {
		t.Errorf("pause ran %q, want once %q", cmds, want)
	}
	if got := readFile(t, s, PauseNftPath); got != PauseRules() {
		t.Errorf("pause file:\n%s", got)
	}
	d.InternetPaused = false
	if err := s.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	if cmds := rec.take(); !slices.Equal(cmds, []string{"nft delete table inet khoj_policyd_pause"}) {
		t.Errorf("resume ran %q", cmds)
	}
	if exists(s, PauseNftPath) {
		t.Error("pause file left behind")
	}
}

func TestCloseApp(t *testing.T) {
	s, rec := newSystem(t)
	if err := s.CloseApp(context.Background(), "khoj-wiki"); err != nil {
		t.Fatal(err)
	}
	if cmds := rec.take(); len(cmds) != 0 {
		t.Errorf("a web app is closed by the shell, ran %q", cmds)
	}
	if !IsFlatpakID("org.gnome.Calculator") || IsFlatpakID("khoj-wiki") {
		t.Error("IsFlatpakID")
	}
}
