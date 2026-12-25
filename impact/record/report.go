// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package record

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// KindReport is the kind of a school impact report.
const KindReport = "khoj-impact-report"

// DomainReport prefixes the signed bytes of a report.
const DomainReport = "khoj-impact/report/v1\n"

// MinK is the smallest group size any report may show.
const MinK = 10

// Bins is the number of level bins (levels 0 to MaxLevel).
const Bins = MaxLevel + 1

// GainBins are the gain bins: -1 or less, 0, +1, +2 or more.
const GainBins = 4

// Report is what a hub releases for one school and one term. It holds
// group totals only: every group has at least K practice profiles, and every
// count has noise added (see impact/METHOD.md). Its fields are the complete
// list of what may be in a report: Check refuses anything else.
type Report struct {
	Schema     int          `json:"schema"`
	Kind       string       `json:"kind"`
	Test       bool         `json:"test"`
	School     School       `json:"school"`
	Period     Period       `json:"period"`
	MadeAt     time.Time    `json:"made_at"`
	Signer     string       `json:"signer"`
	Privacy    Privacy      `json:"privacy"`
	Inputs     Inputs       `json:"inputs"`
	Grades     []Grade      `json:"grades"`
	Suppressed []Suppressed `json:"suppressed"`
	Usage      SchoolUsage  `json:"usage"`
}

// School names the school.
type School struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	District string `json:"district"`
	Block    string `json:"block"`
}

// Period is the term reported (internal/period).
type Period struct {
	ID    string `json:"id"`
	Year  string `json:"year"`
	Term  int    `json:"term"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// Privacy is how the report was protected.
type Privacy struct {
	K               int     `json:"k"`
	Mechanism       string  `json:"mechanism"`
	Unit            string  `json:"unit"`
	EpsLevels       float64 `json:"eps_levels"`
	EpsGains        float64 `json:"eps_gains"`
	EpsUsage        float64 `json:"eps_usage"`
	EpsPeriod       float64 `json:"eps_period"`
	EpsYearSpent    float64 `json:"eps_year_spent"`
	EpsYearCap      float64 `json:"eps_year_cap"`
	ClipWeekMinutes int     `json:"clip_week_minutes"`
	MarginP         float64 `json:"margin_p"`
}

// Inputs says what the report was made from, without naming any computer.
type Inputs struct {
	Devices       int    `json:"devices"`
	Records       int    `json:"records"`
	Digest        string `json:"digest"`
	Rejected      int    `json:"rejected"`
	ChainProblems int    `json:"chain_problems"`
}

// Grade is one class's groups. A group under K is nil and listed in
// Suppressed.
type Grade struct {
	Grade  int         `json:"grade"`
	Paired *Paired     `json:"paired"`
	New    *Hist       `json:"new"`
	Usage  *GradeUsage `json:"usage"`
}

// Hist is a level distribution: Bins[l] is the noisy number of profiles at
// level l. Margin is the noise's 95% half-width for each bin.
type Hist struct {
	N      int   `json:"n"`
	Bins   []int `json:"bins"`
	Margin int   `json:"margin"`
}

// Paired is the profiles that took this term's checkpoint and had taken a
// baseline before: their baseline levels, their levels now, and their gains
// in each area.
type Paired struct {
	N           int   `json:"n"`
	Baseline    []int `json:"baseline"`
	Now         []int `json:"now"`
	LevelMargin int   `json:"level_margin"`
	Gains       Gains `json:"gains"`
	GainMargin  int   `json:"gain_margin"`
}

// Gains are gain distributions (GainBins each), one per area.
type Gains struct {
	Overall   []int `json:"overall"`
	Number    []int `json:"number"`
	Fractions []int `json:"fractions"`
	Measure   []int `json:"measure"`
	Algebra   []int `json:"algebra"`
}

// ByArea returns the gains of an area.
func (g *Gains) ByArea(area string) *[]int {
	switch area {
	case "overall":
		return &g.Overall
	case "number":
		return &g.Number
	case "fractions":
		return &g.Fractions
	case "measure":
		return &g.Measure
	case "algebra":
		return &g.Algebra
	}
	return nil
}

// GradeUsage is a class's practice time: Profiles counted, and the noisy
// total of capped minutes over the term.
type GradeUsage struct {
	Profiles int `json:"profiles"`
	Weeks    int `json:"weeks"`
	Minutes  int `json:"minutes"`
	Margin   int `json:"margin"`
}

// Suppressed names a group left out because it had fewer than K profiles.
// Its size is not given.
type Suppressed struct {
	Grade int    `json:"grade"`
	Group string `json:"group"`
}

// SchoolUsage is the school's totals. Practice minutes add the released
// classes and, when together they reach K, the left-out classes as one
// noisy group. Books and lab are machine counters, shown only when at least
// MinDevices computers and K profiles took part.
type SchoolUsage struct {
	Profiles         int            `json:"profiles"`
	PracticeMinutes  int            `json:"practice_minutes"`
	PracticeMargin   int            `json:"practice_margin"`
	Released         bool           `json:"released"`
	Devices          int            `json:"devices"`
	BooksOpened      int            `json:"books_opened"`
	BookMinutes      int            `json:"book_minutes"`
	LabOnMinutes     int            `json:"lab_on_minutes"`
	LabActiveMinutes int            `json:"lab_active_minutes"`
	Apps             map[string]int `json:"apps"`
}

// MinDevices is the fewest computers whose books and lab totals are shown.
const MinDevices = 3

// SignReport signs a report body with the hub's fleet key. The file is
//
//	{"body":{...},"pubkey":"<base64>","sig":"<base64>"}
//
// with the body first, so a page can verify it from the file's bytes.
func SignReport(priv ed25519.PrivateKey, r *Report) ([]byte, error) {
	pub := priv.Public().(ed25519.PublicKey)
	r.Schema = Schema
	r.Kind = KindReport
	r.Signer = DeviceID(pub)
	body, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, append([]byte(DomainReport), body...))
	var b bytes.Buffer
	b.WriteString(`{"body":`)
	b.Write(body)
	b.WriteString(`,"pubkey":"`)
	b.WriteString(base64.StdEncoding.EncodeToString(pub))
	b.WriteString(`","sig":"`)
	b.WriteString(base64.StdEncoding.EncodeToString(sig))
	b.WriteString("\"}\n")
	return b.Bytes(), nil
}

// ErrReportSignature means the report was changed after it was signed.
var ErrReportSignature = errors.New("report signature does not match")

// OpenReport checks a signed report and decodes it strictly. It returns the
// report, the signer's public key and the body bytes.
func OpenReport(data []byte) (*Report, ed25519.PublicKey, []byte, error) {
	var raw struct {
		Body   json.RawMessage `json:"body"`
		PubKey []byte          `json:"pubkey"`
		Sig    []byte          `json:"sig"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return nil, nil, nil, fmt.Errorf("not a report: %v", err)
	}
	if len(raw.PubKey) != ed25519.PublicKeySize || !Canonical(raw.Body) {
		return nil, nil, nil, errors.New("not a report: bad key or body")
	}
	pub := ed25519.PublicKey(raw.PubKey)
	if !ed25519.Verify(pub, append([]byte(DomainReport), raw.Body...), raw.Sig) {
		return nil, nil, nil, ErrReportSignature
	}
	r, err := DecodeReport(raw.Body)
	if err != nil {
		return nil, nil, nil, err
	}
	if r.Signer != DeviceID(pub) {
		return nil, nil, nil, errors.New("report signer does not match its key")
	}
	return r, pub, raw.Body, nil
}

// DecodeReport decodes a report body, refusing any field not in Report.
func DecodeReport(body []byte) (*Report, error) {
	var r Report
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("report: %v", err)
	}
	return &r, nil
}

// Check is the privacy check every released report must pass: the rules
// the CI job enforces on every report it makes.
//
//   - Only the fields of Report (DecodeReport already refused others).
//   - K is at least MinK, and every group shown has at least K profiles.
//   - A suppressed group is not shown, and no class appears twice.
//   - Distributions have the right number of bins and no negative counts.
//   - Noise was added: every epsilon is positive and finite, and the term's
//     total is the sum of its parts.
func (r *Report) Check() []string {
	var p []string
	add := func(format string, args ...any) { p = append(p, fmt.Sprintf(format, args...)) }
	if r.Schema != Schema || r.Kind != KindReport {
		add("not a report (schema %d, kind %q)", r.Schema, r.Kind)
	}
	k := r.Privacy.K
	if k < MinK {
		add("k is %d, under %d", k, MinK)
	}
	pv := r.Privacy
	for _, e := range []float64{pv.EpsLevels, pv.EpsGains, pv.EpsUsage, pv.EpsPeriod, pv.EpsYearCap} {
		if !(e > 0) || math.IsInf(e, 0) {
			add("an epsilon is not a positive number")
		}
	}
	if math.Abs(pv.EpsPeriod-(2*pv.EpsLevels+float64(len(Areas))*pv.EpsGains+pv.EpsUsage)) > 1e-9 {
		add("eps_period is not the sum of its parts")
	}
	if pv.EpsYearSpent > pv.EpsYearCap+1e-9 {
		add("the year's epsilon %.3f is over the cap %.3f", pv.EpsYearSpent, pv.EpsYearCap)
	}
	if pv.ClipWeekMinutes < 1 {
		add("no weekly cap on minutes")
	}
	nonneg := func(where string, bins []int, want int) {
		if len(bins) != want {
			add("%s: %d bins, want %d", where, len(bins), want)
		}
		for _, v := range bins {
			if v < 0 {
				add("%s: negative count", where)
			}
		}
	}
	supp := map[string]bool{}
	for _, s := range r.Suppressed {
		supp[fmt.Sprintf("%d/%s", s.Grade, s.Group)] = true
	}
	seen := map[int]bool{}
	for _, g := range r.Grades {
		if seen[g.Grade] {
			add("class %d appears twice", g.Grade)
		}
		seen[g.Grade] = true
		if g.Paired != nil {
			w := fmt.Sprintf("class %d paired", g.Grade)
			if g.Paired.N < k {
				add("%s: group of %d, under k", w, g.Paired.N)
			}
			if supp[fmt.Sprintf("%d/paired", g.Grade)] {
				add("%s: shown and suppressed", w)
			}
			nonneg(w+" baseline", g.Paired.Baseline, Bins)
			nonneg(w+" now", g.Paired.Now, Bins)
			for _, a := range Areas {
				nonneg(w+" gains "+a, *g.Paired.Gains.ByArea(a), GainBins)
			}
		}
		if g.New != nil {
			w := fmt.Sprintf("class %d new", g.Grade)
			if g.New.N < k {
				add("%s: group of %d, under k", w, g.New.N)
			}
			if supp[fmt.Sprintf("%d/new", g.Grade)] {
				add("%s: shown and suppressed", w)
			}
			nonneg(w, g.New.Bins, Bins)
		}
		if g.Usage != nil {
			w := fmt.Sprintf("class %d usage", g.Grade)
			if g.Usage.Profiles < k {
				add("%s: group of %d, under k", w, g.Usage.Profiles)
			}
			if supp[fmt.Sprintf("%d/usage", g.Grade)] {
				add("%s: shown and suppressed", w)
			}
			if g.Usage.Minutes < 0 {
				add("%s: negative minutes", w)
			}
		}
	}
	u := r.Usage
	if u.Profiles > 0 && u.Profiles < k {
		add("school usage: group of %d, under k", u.Profiles)
	}
	if u.Released && (u.Devices < MinDevices || u.Profiles < k) {
		add("school books and lab shown for %d computers and %d profiles", u.Devices, u.Profiles)
	}
	if !u.Released && (u.BooksOpened != 0 || u.BookMinutes != 0 || u.LabOnMinutes != 0 || u.LabActiveMinutes != 0 || len(u.Apps) != 0 || u.Devices != 0) {
		add("school books and lab not released but not empty")
	}
	for c := range u.Apps {
		if !isCategory(c) {
			add("unknown app category %q", c)
		}
	}
	return p
}
