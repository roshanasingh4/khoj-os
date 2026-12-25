// Package check signs the practice app's day totals with impact/record, as the fleet agent will, and checks that
// every record is valid and the chain verifies. PRACTICE_IMPACT_DAYS names the JSON that tests/impact-days.mjs wrote.
package check

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/impact/record"
)

type handoff struct {
	Days []struct {
		Date        string              `json:"date"`
		Practice    []record.Practice   `json:"practice"`
		Checkpoints []record.Checkpoint `json:"checkpoints"`
	} `json:"days"`
}

func TestPracticeDaysSignAndChain(t *testing.T) {
	path := os.Getenv("PRACTICE_IMPACT_DAYS")
	if path == "" {
		t.Skip("PRACTICE_IMPACT_DAYS not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var h handoff
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // the app hands on nothing beyond the contract's fields
	if err := dec.Decode(&h); err != nil {
		t.Fatalf("hand-off: %v", err)
	}
	if len(h.Days) < 7 {
		t.Fatalf("only %d days", len(h.Days))
	}
	seed := bytes.Repeat([]byte{7}, ed25519.SeedSize)
	priv := ed25519.NewKeyFromSeed(seed)
	var envs []record.Envelope
	prev, checks, practised := "", 0, 0
	for i, d := range h.Days {
		day := &record.Day{Seq: int64(i + 1), Prev: prev, Date: d.Date, TZ: "Asia/Kolkata",
			MadeAt: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), School: "TEST01",
			Practice: d.Practice, Checkpoints: d.Checkpoints}
		env, err := record.Sign(priv, day)
		if err != nil {
			t.Fatalf("%s: %v", d.Date, err)
		}
		opened, err := record.Open(env)
		if err != nil {
			t.Fatalf("%s: open: %v", d.Date, err)
		}
		for _, p := range opened.Practice {
			practised += p.Active
		}
		for _, c := range opened.Checkpoints {
			checks += c.Count
		}
		prev = record.Hash(env)
		envs = append(envs, env)
	}
	chains, problems := record.VerifyChain(envs)
	if len(problems) != 0 {
		t.Fatalf("problems: %+v", problems)
	}
	if len(chains) != 1 {
		t.Fatalf("%d chains", len(chains))
	}
	for _, c := range chains {
		if len(c.Days) != len(h.Days) {
			t.Fatalf("chain has %d of %d days", len(c.Days), len(h.Days))
		}
	}
	// 4 counted profiles × 5 areas, at the baseline and again at the T3 check.
	if checks != 2*4*5 {
		t.Fatalf("checkpoint counts %d, want 40", checks)
	}
	if practised == 0 {
		t.Fatal("no practice in 30 days")
	}
	t.Logf("%d days signed and chained; %d checkpoint counts; %d active profile-days", len(envs), checks, practised)
}
