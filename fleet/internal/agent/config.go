// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

// Config is /etc/khoj/fleet.conf (defaults in /usr/lib/khoj-os/fleet/fleet.conf):
// shell-style KEY=value lines.
type Config struct {
	School       string // school code, such as the UDISE+ code
	SchoolName   string
	District     string
	Block        string
	Seat         string // this computer's name; default: the name set at onboarding
	Collector    string // http://<collector>:8762, or "" to find one on the LAN
	Server       string // district or NGO server for uploads (collector only)
	TokenFile    string // the school's upload token (collector only)
	TZ           string
	CollectorOn  bool // this computer collects the lab's records
	ListenUDP    bool // listen for collector announcements
}

// Defaults are used for keys the files do not set.
func Defaults() Config {
	return Config{TZ: "Asia/Kolkata", ListenUDP: true, TokenFile: "/etc/khoj/fleet-token"}
}

var reSchool = regexp.MustCompile(`^[A-Za-z0-9._-]{0,32}$`)

// LoadConfig reads the files in order; later files win.
func LoadConfig(paths ...string) Config {
	c := Defaults()
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			switch strings.TrimSpace(k) {
			case "SCHOOL":
				if reSchool.MatchString(v) {
					c.School = v
				}
			case "SCHOOL_NAME":
				c.SchoolName = v
			case "DISTRICT":
				c.District = v
			case "BLOCK":
				c.Block = v
			case "SEAT":
				c.Seat = v
			case "COLLECTOR":
				c.Collector = strings.TrimRight(v, "/")
			case "SERVER":
				c.Server = strings.TrimRight(v, "/")
			case "TOKEN_FILE":
				c.TokenFile = v
			case "TZ":
				c.TZ = v
			case "ROLE":
				c.CollectorOn = v == "collector"
			case "DISCOVER":
				c.ListenUDP = v != "no"
			}
		}
		f.Close()
	}
	return c
}
