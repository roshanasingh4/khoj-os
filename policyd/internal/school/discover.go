// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package school

import (
	"bufio"
	"context"
	"net"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// ServiceType is the mDNS service khoj-school announces on a school hub
// (docs/contracts.md, "School dashboard"), with TXT records v=1,
// name=<school>, path=<path>, pairing=1 while a lab is open for pairing,
// and key=<school key>, the school's public key, which the computer shows
// as a fingerprint and requires in the approval.
const ServiceType = "_khoj-school._tcp"

// Hub is a school hub found on the LAN.
type Hub struct {
	Name       string
	URL        string
	SchoolName string
	SchoolKey  string
	// Pairing: a lab is open for pairing on this hub now.
	Pairing bool
}

var txtRE = regexp.MustCompile(`"([^"]*)"`)

// AvahiDiscover browses for school hubs with avahi-browse (avahi-utils).
func AvahiDiscover(ctx context.Context) ([]Hub, error) {
	out, err := exec.CommandContext(ctx, "avahi-browse", "-rpt", "-k", ServiceType).Output()
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return ParseAvahi(string(out)), nil
}

// ParseAvahi reads avahi-browse -p resolved lines:
// =;iface;proto;name;type;domain;host;address;port;"txt" "txt"
// Only IPv4 private addresses are kept, one entry per address and port.
func ParseAvahi(out string) []Hub {
	var hubs []Hub
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		f := strings.SplitN(sc.Text(), ";", 10)
		if len(f) < 10 || f[0] != "=" || f[2] != "IPv4" {
			continue
		}
		ip := net.ParseIP(f[7])
		port, err := strconv.Atoi(f[8])
		if ip == nil || !ip.IsPrivate() || err != nil || port < 1 || port > 65535 {
			continue
		}
		h := Hub{Name: unescapeAvahi(f[3])}
		path, version := "", ""
		for _, m := range txtRE.FindAllStringSubmatch(f[9], -1) {
			t := m[1]
			if v, ok := strings.CutPrefix(t, "v="); ok {
				version = v
			}
			if v, ok := strings.CutPrefix(t, "name="); ok && ValidName(v) {
				h.SchoolName = v
			}
			if v, ok := strings.CutPrefix(t, "path="); ok && strings.HasPrefix(v, "/") && !strings.ContainsAny(v, "?#\\ ") && len(v) <= 64 {
				path = strings.TrimRight(v, "/")
			}
			if t == "pairing=1" {
				h.Pairing = true
			}
			if v, ok := strings.CutPrefix(t, "key="); ok {
				if _, err := ParseKey(v); err == nil {
					h.SchoolKey = v
				}
			}
		}
		if h.SchoolKey == "" || (version != "" && version != "1") {
			continue
		}
		u := "http://" + net.JoinHostPort(ip.String(), f[8]) + path
		if seen[u] {
			continue
		}
		h.URL = u
		seen[u] = true
		hubs = append(hubs, h)
	}
	return hubs
}

// unescapeAvahi undoes avahi's \DDD escapes in names.
func unescapeAvahi(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.Atoi(s[i+1 : i+4]); err == nil && n < 256 {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
