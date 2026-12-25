// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestProfilesAndRotaKept(t *testing.T) {
	p, err := Parse([]byte(`{"version":1,"profiles":[ {"id":"asha","name":"Asha","kind":"student","avatar":"lotus"} ],
		"rota":{"strict":false,"slots":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(p)
	if !strings.Contains(string(b), `"profiles":[{"id":"asha","name":"Asha","kind":"student","avatar":"lotus"}]`) ||
		!strings.Contains(string(b), `"rota":{"strict":false,"slots":[]}`) {
		t.Errorf("not kept: %s", b)
	}
	p, err = Parse([]byte(`{"version":1,"profiles":null}`))
	if err != nil || p.Profiles != nil {
		t.Errorf("null profiles: %v %s", err, p.Profiles)
	}
	if b, _ := json.Marshal(p); strings.Contains(string(b), "profiles") || strings.Contains(string(b), "rota") {
		t.Errorf("empty fields sent: %s", b)
	}
	for _, bad := range []string{`{"version":1,"profiles":{}}`, `{"version":1,"rota":[]}`, `{"version":1,"profiles":"x"}`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
