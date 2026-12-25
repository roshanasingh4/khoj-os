// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-impact makes, checks and serves a school's impact reports on
// its hub or school server.
//
//	khoj-impact release   add up the computers' day records and release each finished term
//	khoj-impact verify    check a report's signature
//	khoj-impact check     the privacy check: no group under k, no field that is not in the schema
//	khoj-impact check-csv the same for an exported CSV
//	khoj-impact serve     the read-only impact page and its API, on 127.0.0.1:8752
//	khoj-impact keygen    make a hub key (only where the fleet collector has none)
//	khoj-impact simulate  simulated schools of synthetic students (CI)
//	khoj-impact compare   compare simulated reports with the truth (CI)
package main

import (
	"fmt"
	"os"
)

const usage = `usage: khoj-impact <command> [flags]

commands: release, verify, check, check-csv, serve, keygen, simulate, compare
Run "khoj-impact <command> -h" for a command's flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmds := map[string]func([]string) int{
		"release":   cmdRelease,
		"verify":    cmdVerify,
		"check":     cmdCheck,
		"check-csv": cmdCheckCSV,
		"serve":     cmdServe,
		"keygen":    cmdKeygen,
		"simulate":  cmdSimulate,
		"compare":   cmdCompare,
	}
	f, ok := cmds[os.Args[1]]
	if !ok {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	os.Exit(f(os.Args[2:]))
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "khoj-impact: "+format+"\n", args...)
	return 1
}
