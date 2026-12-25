// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

func TestDNSFilterInFrontOfTheFamilyServers(t *testing.T) {
	s, rec := newSystem(t)
	ctx := context.Background()
	d := desired(policy.Default(), false)
	d.DNSFilter = "127.0.0.153:53"
	if err := s.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	if got := rec.take(); !slices.Contains(got, "nft -f "+filepath.Join(s.Root, ClassroomNftPath)) {
		t.Errorf("classroom table not loaded: %q", got)
	}
	_, _ = atomicfile.Remove(filepath.Join(s.Root, ResolvedPath))
	s.nftSet = false
	if err := s.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	conf := readFile(t, s, ResolvedPath)
	if !strings.Contains(conf, "\nDNS=127.0.0.153\n") || strings.Contains(conf, "1.1.1.3") ||
		!strings.Contains(conf, "DNSOverTLS=no") || !strings.Contains(conf, "FallbackDNS=\n") {
		t.Errorf("resolved drop-in:\n%s", conf)
	}
	nft := readFile(t, s, NftPath)
	if !strings.Contains(nft, "meta skuid 0 ip daddr { 1.1.1.3, 1.0.0.3 }") || !strings.Contains(nft, "meta skuid 0 ip6 daddr") ||
		!strings.Contains(nft, "th dport { 53, 853 } reject") {
		t.Errorf("nft rules:\n%s", nft)
	}
	want := []string{"systemctl try-restart systemd-resolved.service", "nft -f " + filepath.Join(s.Root, NftPath)}
	if got := rec.take(); !slices.Equal(got, want) {
		t.Errorf("commands %q, want %q", got, want)
	}
	if err := s.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	if got := rec.take(); len(got) != 0 {
		t.Errorf("second apply ran %q", got)
	}

	// The filter goes away (it could not start): resolved asks the family
	// servers itself again, and anyone may reach them.
	d.DNSFilter = ""
	_ = s.Apply(ctx, d)
	if conf := readFile(t, s, ResolvedPath); conf != ResolvedConf() {
		t.Errorf("resolved drop-in without the filter:\n%s", conf)
	}
	if nft := readFile(t, s, NftPath); nft != NftRules() || strings.Contains(nft, "skuid") {
		t.Errorf("nft rules without the filter:\n%s", nft)
	}
	if got := rec.take(); !slices.Equal(got, want) {
		t.Errorf("commands %q, want %q", got, want)
	}

	// Family filter off: no filter either, whatever DNSFilter says.
	p := policy.Default()
	p.FamilyFilter = false
	d = desired(p, false)
	d.DNSFilter = "127.0.0.153:53"
	_ = s.Apply(ctx, d)
	if exists(s, ResolvedPath) || exists(s, NftPath) {
		t.Error("DNS files left with the family filter off")
	}
}

func TestResolvedConfForPort(t *testing.T) {
	if c := ResolvedConfFor("127.0.0.1:5353"); !strings.Contains(c, "\nDNS=127.0.0.1:5353\n") {
		t.Errorf("conf:\n%s", c)
	}
}
