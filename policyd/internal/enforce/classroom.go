// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package enforce

import (
	"context"
	"fmt"

	"github.com/roshanasingh4/khoj-os/policyd/internal/atomicfile"
)

// The classroom tools' LAN ports (classroom/, docs/contracts.md): signed
// commands to the agent, the teacher server, and mDNS to find the class.
const (
	ClassroomNftTable = "khoj_policyd_classroom"
	ClassroomNftPath  = "run/khoj/policyd-classroom.nft"
	classroomTCP      = "8743, 8744"
)

// Lab networks: private and link-local addresses (RFC 1918, RFC 3927,
// fe80::/10, unique local fc00::/7).
var (
	labNets4 = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16"}
	labNets6 = []string{"fe80::/10", "fc00::/7"}
)

func join(xs []string) string {
	out := ""
	for i, x := range xs {
		if i > 0 {
			out += ", "
		}
		out += x
	}
	return out
}

// ClassroomNftRules replaces the classroom table. mDNS (UDP 5353, for
// avahi's printer discovery and the classroom tools) is let in from the home
// or school LAN only, never from the hub's hotspot network (HubNet). In
// school mode the lab network may also reach TCP 8743 and 8744; nothing
// else may reach them, and outside school mode nobody may (loopback always
// can).
func ClassroomNftRules(school bool) string {
	rules := "\t\tiifname \"lo\" accept\n" +
		"\t\tip saddr " + HubNet + " udp dport 5353 drop\n"
	if school {
		rules += "\t\tip saddr " + HubNet + " tcp dport { " + classroomTCP + " } drop\n" +
			"\t\tip saddr { " + join(labNets4) + " } tcp dport { " + classroomTCP + " } accept\n" +
			"\t\tip6 saddr { " + join(labNets6) + " } tcp dport { " + classroomTCP + " } accept\n"
	}
	rules += "\t\tip saddr { " + join(labNets4) + " } udp dport 5353 accept\n" +
		"\t\tip6 saddr { " + join(labNets6) + " } udp dport 5353 accept\n" +
		"\t\ttcp dport { " + classroomTCP + " } drop\n" +
		"\t\tudp dport 5353 drop\n"
	return "table inet " + ClassroomNftTable + "\n" +
		"delete table inet " + ClassroomNftTable + "\n" +
		"table inet " + ClassroomNftTable + " {\n" +
		"\tchain input {\n" +
		"\t\ttype filter hook input priority 0; policy accept;\n" +
		rules +
		"\t}\n" +
		"}\n"
}

func (s *System) applyClassroom(ctx context.Context, school bool) error {
	if s.classroomSet && s.classroomSchool == school {
		return nil
	}
	if _, err := s.write(ClassroomNftPath, []byte(ClassroomNftRules(school))); err != nil {
		return fmt.Errorf("classroom firewall: %w", err)
	}
	if err := s.Run(ctx, "nft", "-f", s.path(ClassroomNftPath)); err != nil {
		_, _ = atomicfile.Remove(s.path(ClassroomNftPath))
		return err
	}
	s.classroomSet, s.classroomSchool = true, school
	return nil
}
