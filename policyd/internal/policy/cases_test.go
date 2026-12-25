// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package policy

import (
	"os"
	"path/filepath"
	"testing"
)

// The shared policy cases in docs/policy-cases/ (security review D3). The
// dashboard's Validate must accept everything in valid/ and refuse
// everything in invalid/, and so must Parse here, so a policy the dashboard
// saves is never one the computer refuses.
func TestSharedPolicyCases(t *testing.T) {
	root := "../../../docs/policy-cases"
	for kind, wantOK := range map[string]bool{"valid": true, "invalid": false} {
		files, _ := filepath.Glob(filepath.Join(root, kind, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no cases in %s/%s", root, kind)
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			_, err = Parse(data)
			if (err == nil) != wantOK {
				t.Errorf("%s/%s: Parse error %v", kind, filepath.Base(f), err)
			}
		}
	}
}
