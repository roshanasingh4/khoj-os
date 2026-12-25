// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command khoj-fleet-verify checks a lab report on its own, without any
// server: every record's signature and every computer's chain.
//
//	khoj-fleet-verify lab-report.pdf
//	khoj-fleet-verify lab-report.khojfleet
//
// It exits 0 when everything verifies, 1 when something does not, and 2
// when the file cannot be read as a report.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/roshanasingh4/khoj-os/fleet/internal/pdf"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

var version = "dev"

// Result is the JSON output.
type Result struct {
	File      string           `json:"file"`
	SHA256    string           `json:"sha256"`
	Attached  string           `json:"attachment_sha256,omitempty"`
	Kind      string           `json:"kind"`
	School    record.School    `json:"school"`
	MadeAt    string           `json:"made_at"`
	Signed    bool             `json:"signed"`
	Signer    string           `json:"signer,omitempty"`
	Computers []Computer       `json:"computers"`
	Problems  []record.Problem `json:"problems"`
	Rejected  int              `json:"rejected_by_hub"`
	OK        bool             `json:"ok"`
}

// Computer is one computer's chain.
type Computer struct {
	DeviceID    string `json:"device_id"`
	Fingerprint string `json:"fingerprint"`
	Seat        string `json:"seat"`
	Records     int    `json:"records"`
	From        int64  `json:"from_seq"`
	To          int64  `json:"to_seq"`
	FirstDate   string `json:"first_date"`
	LastDate    string `json:"last_date"`
}

func main() {
	asJSON := flag.Bool("json", false, "print JSON")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: khoj-fleet-verify [-json] FILE (.pdf or .khojfleet)")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	res, err := verify(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "khoj-fleet-verify: %v\n", err)
		if errors.Is(err, record.ErrBundleSignature) {
			os.Exit(1)
		}
		os.Exit(2)
	}
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	} else {
		printResult(res)
	}
	if !res.OK {
		os.Exit(1)
	}
}

func verify(path string) (*Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	res := &Result{File: path, SHA256: hex.EncodeToString(sum[:]), Problems: []record.Problem{}, Computers: []Computer{}}
	if len(data) > 5 && string(data[:5]) == "%PDF-" {
		if data, err = pdf.Extract(data); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		a := sha256.Sum256(data)
		res.Attached = hex.EncodeToString(a[:])
	}
	b, info, err := record.OpenBundle(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	res.Kind, res.School, res.MadeAt = b.Kind, b.School, b.MadeAt.Format("2006-01-02 15:04 MST")
	res.Signed, res.Signer, res.Rejected = info.Signed, info.SignerID, len(b.Rejected)
	chains, problems := record.VerifyChain(b.Envelopes())
	res.Problems = append(res.Problems, problems...)
	for id, c := range chains {
		if len(c.Records) == 0 {
			continue
		}
		first, last := c.Records[0].Body, c.Records[len(c.Records)-1].Body
		res.Computers = append(res.Computers, Computer{DeviceID: id, Fingerprint: record.Fingerprint(id), Seat: c.Seat,
			Records: len(c.Records), From: first.Seq, To: last.Seq, FirstDate: first.Date, LastDate: last.Date})
	}
	sort.Slice(res.Computers, func(i, j int) bool { return res.Computers[i].Seat < res.Computers[j].Seat })
	res.OK = len(res.Problems) == 0
	return res, nil
}

func printResult(r *Result) {
	fmt.Printf("%s\n  SHA-256 %s\n", r.File, r.SHA256)
	if r.Attached != "" {
		fmt.Printf("  attached records SHA-256 %s\n", r.Attached)
	}
	fmt.Printf("  school %s (%s), made %s\n", r.School.Name, r.School.Code, r.MadeAt)
	switch {
	case r.Signed:
		fmt.Printf("  bundle signed by the hub %s\n", record.Fingerprint(r.Signer))
	default:
		fmt.Printf("  bundle not signed (a server export); each record is still signed by its computer\n")
	}
	fmt.Println()
	for _, c := range r.Computers {
		fmt.Printf("  %-16s %s  records %d to %d (%s to %s)\n", c.Seat, c.Fingerprint, c.From, c.To, c.FirstDate, c.LastDate)
	}
	fmt.Println()
	if r.Rejected > 0 {
		fmt.Printf("  the hub refused %d records it was sent (listed in the bundle)\n", r.Rejected)
	}
	if len(r.Problems) == 0 {
		fmt.Println("  OK: every record verifies and every chain is unbroken.")
		return
	}
	fmt.Printf("  %d PROBLEMS:\n", len(r.Problems))
	for _, p := range r.Problems {
		fmt.Printf("    %s record %d %s: %s: %s\n", record.Fingerprint(p.DeviceID), p.Seq, p.Date, p.Kind, p.Detail)
	}
}
