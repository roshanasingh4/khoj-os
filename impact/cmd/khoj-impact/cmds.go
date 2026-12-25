// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/internal/aggregate"
	"github.com/roshanasingh4/khoj-os/impact/internal/dp"
	"github.com/roshanasingh4/khoj-os/impact/internal/keys"
	"github.com/roshanasingh4/khoj-os/impact/internal/sim"
	"github.com/roshanasingh4/khoj-os/impact/record"
)

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func cmdRelease(args []string) int {
	fs := flag.NewFlagSet("release", flag.ExitOnError)
	var configs multi
	fs.Var(&configs, "config", "settings file; repeat to overlay (defaults, then the school's)")
	inbox := fs.String("inbox", "/var/lib/khoj-impact/inbox", "folder of the computers' *.jsonl day records")
	state := fs.String("state", "/var/lib/khoj-impact/reports", "folder of released reports")
	anchorsPath := fs.String("anchors", "", "anchors of pruned records (default: anchors.json next to -state)")
	keyPath := fs.String("key", "", "the hub's fleet key file")
	nowFlag := fs.String("now", "", "today as YYYY-MM-DD (simulations; default: the clock)")
	seed := fs.Uint64("test-seed", 0, "repeatable noise for simulations; the reports are marked as tests")
	_ = fs.Parse(args)
	if len(configs) == 0 {
		configs = multi{"/usr/lib/khoj-os/impact/impact.json", "/etc/khoj/impact.json"}
	}
	c, err := aggregate.LoadConfig(configs...)
	if err != nil {
		return fail("settings: %v", err)
	}
	if c.OptIn == nil {
		fmt.Println("The school has not opted in to impact reports; nothing to do.")
		return 0
	}
	if *keyPath == "" {
		if p := os.Getenv("CREDENTIALS_DIRECTORY"); p != "" {
			*keyPath = filepath.Join(p, "hub.key")
		} else {
			return fail("-key is needed")
		}
	}
	key, err := keys.Load(*keyPath)
	if err != nil {
		return fail("%v", err)
	}
	now := time.Now()
	if *nowFlag != "" {
		if now, err = time.Parse("2006-01-02", *nowFlag); err != nil {
			return fail("-now: %v", err)
		}
	}
	src, test := dp.Crypto, false
	if *seed != 0 {
		src, test = dp.Seeded(*seed), true
	}
	envs, probs, err := aggregate.ReadInbox(*inbox)
	if err != nil {
		return fail("%v", err)
	}
	if *anchorsPath == "" {
		*anchorsPath = filepath.Join(filepath.Dir(filepath.Clean(*state)), "anchors.json")
	}
	anchors, err := aggregate.LoadAnchors(*anchorsPath)
	if err != nil {
		return fail("%v", err)
	}
	out, err := aggregate.Run(c, envs, probs, anchors, aggregate.Store{Dir: *state}, key, src, test, now)
	for _, o := range out {
		fmt.Printf("%s\t%s\t%s\n", o.Period, o.Action, o.Detail)
	}
	if err != nil {
		return fail("%v", err)
	}
	if n, err := aggregate.Prune(*inbox, *anchorsPath, now); err != nil {
		return fail("removing old records: %v", err)
	} else if n > 0 {
		fmt.Printf("removed %d day records older than %d days\n", n, aggregate.RetentionDays)
	}
	for _, o := range out {
		if o.Action == "refused" {
			return 3
		}
	}
	return 0
}

func cmdVerify(args []string) int {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	pin := fs.String("pubkey", "", "the hub's public key (base64); without it any signer is accepted and printed")
	_ = fs.Parse(args)
	code := 0
	for _, f := range fs.Args() {
		data, err := os.ReadFile(f)
		if err != nil {
			code = fail("%v", err)
			continue
		}
		r, pub, _, err := record.OpenReport(data)
		if err != nil {
			code = fail("%s: %v", f, err)
			continue
		}
		if *pin != "" && *pin != base64.StdEncoding.EncodeToString(pub) {
			code = fail("%s: signed by %s, not the pinned key", f, r.Signer)
			continue
		}
		fmt.Printf("%s: signature ok, %s %s, signed by %s\n", f, r.School.Code, r.Period.ID, r.Signer)
	}
	return code
}

// forbidden are keys that must never appear anywhere in a report, whatever
// the schema says: defence in depth against a field added by mistake.
var forbidden = map[string]bool{}

func init() {
	for _, k := range strings.Fields(`student students profile profile_id pid roll roll_no dob aadhaar email phone
		device_id device seat ip mac item items answer answers attempts sid skill skills user account`) {
		forbidden[k] = true
	}
}

func scanKeys(v any, path string, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, c := range x {
			if forbidden[strings.ToLower(k)] {
				*out = append(*out, fmt.Sprintf("forbidden field %s.%s", path, k))
			}
			scanKeys(c, path+"."+k, out)
		}
	case []any:
		for i, c := range x {
			scanKeys(c, fmt.Sprintf("%s[%d]", path, i), out)
		}
	}
}

// CheckBody runs every privacy check on a report body.
func CheckBody(body []byte, allowTest bool) []string {
	var probs []string
	var generic any
	if err := json.Unmarshal(body, &generic); err != nil {
		return []string{err.Error()}
	}
	scanKeys(generic, "body", &probs)
	r, err := record.DecodeReport(body)
	if err != nil {
		return append(probs, err.Error())
	}
	probs = append(probs, r.Check()...)
	if r.Test && !allowTest {
		probs = append(probs, "a test report (made with repeatable noise)")
	}
	return probs
}

func cmdCheck(args []string) int {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	allowTest := fs.Bool("allow-test", false, "accept simulation reports")
	unsigned := fs.Bool("unsigned", false, "the files are report bodies, not signed reports")
	_ = fs.Parse(args)
	code := 0
	for _, f := range fs.Args() {
		data, err := os.ReadFile(f)
		if err != nil {
			code = fail("%v", err)
			continue
		}
		body := bytes.TrimSpace(data)
		if !*unsigned {
			if _, _, body, err = record.OpenReport(data); err != nil {
				code = fail("%s: %v", f, err)
				continue
			}
		}
		if probs := CheckBody(body, *allowTest); len(probs) > 0 {
			for _, p := range probs {
				fmt.Fprintf(os.Stderr, "%s: %s\n", f, p)
			}
			code = 1
			continue
		}
		fmt.Printf("%s: privacy check passed\n", f)
	}
	return code
}

// The CSV export's header (www/impact.js writes it).
var csvHeader = []string{"school", "period", "section", "class", "area", "group_n", "bin", "value", "margin95"}

func cmdCheckCSV(args []string) int {
	fs := flag.NewFlagSet("check-csv", flag.ExitOnError)
	k := fs.Int("k", record.MinK, "smallest group allowed")
	_ = fs.Parse(args)
	code := 0
	for _, f := range fs.Args() {
		data, err := os.ReadFile(f)
		if err != nil {
			code = fail("%v", err)
			continue
		}
		rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))).ReadAll()
		if err != nil || len(rows) < 2 {
			code = fail("%s: not a CSV export (%v)", f, err)
			continue
		}
		if strings.Join(rows[0], ",") != strings.Join(csvHeader, ",") {
			code = fail("%s: header %v, want %v", f, rows[0], csvHeader)
			continue
		}
		bad := 0
		for i, row := range rows[1:] {
			n, err := strconv.Atoi(row[5])
			if err != nil || n < *k {
				fmt.Fprintf(os.Stderr, "%s: row %d: group of %q, under %d\n", f, i+2, row[5], *k)
				bad++
			}
		}
		if bad > 0 {
			code = 1
			continue
		}
		fmt.Printf("%s: %d rows, every group has at least %d profiles\n", f, len(rows)-1, *k)
	}
	return code
}

func cmdKeygen(args []string) int {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	out := fs.String("out", "", "key file to make")
	_ = fs.Parse(args)
	if *out == "" {
		return fail("-out is needed")
	}
	k, err := keys.Create(*out)
	if err != nil {
		return fail("%v", err)
	}
	fmt.Printf("made %s, signer %s\n", *out, record.DeviceID(k.Public().(ed25519.PublicKey)))
	return 0
}

func cmdSimulate(args []string) int {
	fs := flag.NewFlagSet("simulate", flag.ExitOnError)
	out := fs.String("out", "sim", "folder to write the schools into")
	seed := fs.Uint64("seed", 1, "simulation seed")
	_ = fs.Parse(args)
	for i, spec := range sim.Specs {
		s := sim.Make(spec, *seed+uint64(i))
		if err := s.Write(*out, i == 0); err != nil {
			return fail("%v", err)
		}
		n := 0
		for _, r := range s.Records {
			n += len(r)
		}
		fmt.Printf("%s: %d computers, %d day records\n", spec.Code, len(s.Records), n)
	}
	return 0
}

func cmdCompare(args []string) int {
	fs := flag.NewFlagSet("compare", flag.ExitOnError)
	truthPath := fs.String("truth", "", "the school's truth.json")
	p := fs.Float64("p", 1e-9, "chance a single count may fall outside its bound")
	k := fs.Int("k", record.MinK, "the k the reports should use")
	minNoisy := fs.Float64("min-noisy", 0.2, "least share of counts that must differ from the truth")
	_ = fs.Parse(args)
	data, err := os.ReadFile(*truthPath)
	if err != nil {
		return fail("%v", err)
	}
	var truth sim.SchoolTruth
	if err := json.Unmarshal(data, &truth); err != nil {
		return fail("%s: %v", *truthPath, err)
	}
	var res sim.Result
	for _, f := range fs.Args() {
		data, err := os.ReadFile(f)
		if err != nil {
			return fail("%v", err)
		}
		r, _, _, err := record.OpenReport(data)
		if err != nil {
			return fail("%s: %v", f, err)
		}
		t := truth.Periods[r.Period.ID]
		if t == nil {
			return fail("%s: no truth for %s", f, r.Period.ID)
		}
		sim.Compare(t, r, *k, *p, &res)
	}
	for _, pr := range res.Problems {
		fmt.Fprintln(os.Stderr, pr)
	}
	share := 0.0
	if res.Bins > 0 {
		share = float64(res.Noisy) / float64(res.Bins)
	}
	fmt.Printf("%d counts compared, %.0f%% changed by noise, all within bounds: %v\n", res.Bins, 100*share, len(res.Problems) == 0)
	if len(res.Problems) > 0 {
		return 1
	}
	if res.Bins > 0 && share < *minNoisy {
		return fail("only %.0f%% of counts carry noise: is the noise switched off?", 100*share)
	}
	return 0
}
