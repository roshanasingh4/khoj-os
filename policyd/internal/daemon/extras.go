// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package daemon

import (
	"github.com/roshanasingh4/khoj-os/policyd/internal/enforce"
	"github.com/roshanasingh4/khoj-os/policyd/internal/policy"
)

// extraDesiredLocked adds the parts of the desired state that come from
// the classroom hub and child safety settings; d.mu must be held.
func (d *Daemon) extraDesiredLocked(desired *enforce.Desired) {
	desired.HubOff = d.policyLocked().EffectiveHub() == policy.HubOff
	desired.HubOn = d.policyLocked().EffectiveHub() == policy.HubOn
	desired.School = d.st.Onboarded && d.st.Mode == "school"
	if d.policyLocked().FamilyFilter {
		desired.DNSFilter = d.safety.dnsFilter
	}
}
