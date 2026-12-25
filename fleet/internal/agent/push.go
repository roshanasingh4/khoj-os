// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

// pushBatch is the most records sent in one request.
const pushBatch = 200

// PushResult is what a push did.
type PushResult struct {
	Sent     int
	Accepted int
	Head     int64 // the collector's head for this computer afterwards
	Impact   int   // impact records the collector accepted
}

var client = &http.Client{Timeout: 30 * time.Second}

// Push sends the collector every day record it does not have, then today's
// status. collector is http://host:port.
func (a *Agent) Push(ctx context.Context, collector string) (PushResult, error) {
	var res PushResult
	var head struct {
		Seq  int64  `json:"seq"`
		Hash string `json:"hash"`
	}
	if err := getJSON(ctx, collector+"/v1/head?device="+url.QueryEscape(a.DeviceID()), &head); err != nil {
		return res, err
	}
	recs, err := a.Records(head.Seq)
	if err != nil {
		return res, err
	}
	if head.Seq > 0 && head.Seq > a.Head().Seq {
		a.logf("the collector has %d records for this computer and the computer has %d", head.Seq, a.Head().Seq)
	}
	for len(recs) > 0 {
		n := min(len(recs), pushBatch)
		var body bytes.Buffer
		for _, e := range recs[:n] {
			body.Write(e.MarshalLine())
		}
		var out struct {
			Accepted int   `json:"accepted"`
			Seq      int64 `json:"seq"`
		}
		if err := postJSON(ctx, collector+"/v1/records", "application/x-ndjson", body.Bytes(), &out); err != nil {
			return res, err
		}
		res.Sent += n
		res.Accepted += out.Accepted
		res.Head = out.Seq
		recs = recs[n:]
		if out.Accepted == 0 {
			break // the collector refused them; it keeps the reason
		}
	}
	if n, err := a.pushImpact(ctx, collector); err != nil {
		a.logf("impact records: %v", err)
	} else {
		res.Impact = n
	}
	if a.Today().Date == "" {
		return res, nil
	}
	st, err := a.Status()
	if err != nil {
		return res, err
	}
	if err := postJSON(ctx, collector+"/v1/status", "application/json", st.MarshalLine(), nil); err != nil {
		return res, err
	}
	return res, nil
}

func getJSON(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("GET %s: %w", u, errNotFound)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", u, resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v)
}

func postJSON(ctx context.Context, u, ctype string, body []byte, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", ctype)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("POST %s: %s %s", u, resp.Status, bytes.TrimSpace(msg))
	}
	if v != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(v)
	}
	return nil
}

// Envelopes is a helper for tests and the simulator.
func (a *Agent) Envelopes() []record.Envelope {
	recs, _ := a.Records(0)
	return recs
}

// pushImpact sends the impact records the collector does not have. A
// collector without an impact inbox answers 404, and nothing is sent.
func (a *Agent) pushImpact(ctx context.Context, collector string) (int, error) {
	var opt ImpactOptIn
	if err := getJSON(ctx, collector+"/v1/impact/opt-in", &opt); err != nil {
		if !errors.Is(err, errNotFound) {
			return 0, err
		}
		opt = ImpactOptIn{} // a collector without an inbox
	}
	if err := a.SetImpactOptIn(opt); err != nil {
		return 0, err
	}
	if !opt.OptIn {
		return 0, nil
	}
	var head struct {
		Seq int64 `json:"seq"`
	}
	if err := getJSON(ctx, collector+"/v1/impact/head?device="+url.QueryEscape(a.DeviceID()), &head); err != nil {
		if errors.Is(err, errNotFound) {
			return 0, nil
		}
		return 0, err
	}
	recs, err := a.ImpactRecords(head.Seq)
	if err != nil || len(recs) == 0 {
		return 0, err
	}
	accepted := 0
	for len(recs) > 0 {
		n := min(len(recs), pushBatch)
		var body bytes.Buffer
		for _, e := range recs[:n] {
			body.Write(e.Line())
		}
		var out struct {
			Accepted int `json:"accepted"`
		}
		if err := postJSON(ctx, collector+"/v1/impact", "application/x-ndjson", body.Bytes(), &out); err != nil {
			return accepted, err
		}
		accepted += out.Accepted
		recs = recs[n:]
		if out.Accepted == 0 {
			break
		}
	}
	return accepted, nil
}

var errNotFound = errors.New("not found")
