// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package agent

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/roshanasingh4/khoj-os/fleet/internal/keys"
	"github.com/roshanasingh4/khoj-os/fleet/internal/probe"
	"github.com/roshanasingh4/khoj-os/fleet/internal/record"
)

var ist = time.FixedZone("IST", 5*3600+1800)

type rig struct {
	t     *testing.T
	dir   string
	clock time.Time
	fake  *probe.Fake
}

func newRig(t *testing.T) *rig {
	r := &rig{t: t, dir: t.TempDir(), clock: time.Date(2026, 12, 21, 9, 0, 0, 0, ist)}
	r.fake = &probe.Fake{Now: func() time.Time { return r.clock }, State: probe.FakeState{BootID: "b1"}}
	return r
}

// agent makes a fresh Agent over the same directory, as after a restart.
func (r *rig) agent() *Agent {
	key, _, err := keys.LoadOrCreate(r.dir + "/device.key")
	if err != nil {
		r.t.Fatal(err)
	}
	a := &Agent{Dir: r.dir, Key: key, Probe: r.fake, Activity: r.fake, Loc: ist, Now: func() time.Time { return r.clock },
		Conf: Config{School: "UD-0001", Seat: "Lab PC 1"}, Version: "test", Persist: true}
	if err := a.Start(context.Background()); err != nil {
		r.t.Fatal(err)
	}
	return a
}

// run ticks for n minutes, with input when active is true.
func (r *rig) run(a *Agent, n int, active bool) {
	r.fake.State.Active = active
	for i := 0; i < n; i++ {
		r.clock = r.clock.Add(time.Minute)
		a.Tick(context.Background())
	}
}

func TestDayIsCountedSignedAndChained(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	a.Foreground("khoj-books")
	r.run(a, 30, true) // a session of 30 minutes
	r.run(a, 15, false)
	a.Foreground("org.kde.gcompris")
	r.run(a, 20, true) // a second session after 15 idle minutes
	r.run(a, 5, false)
	if err := a.Stop(); err != nil {
		t.Fatal(err)
	}
	// The next morning: a clean boot closes yesterday.
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b2"
	a = r.agent()
	recs := a.Envelopes()
	if len(recs) != 1 {
		t.Fatalf("want 1 record, got %d", len(recs))
	}
	b, err := record.Open(recs[0])
	if err != nil {
		t.Fatal(err)
	}
	u := b.Usage
	if b.Date != "2026-12-21" || b.Seq != 1 || u.OnMinutes != 70 || u.Sessions != 2 {
		t.Fatalf("usage %+v date %s seq %d", u, b.Date, b.Seq)
	}
	// The minute the second app was reported counts under it, as do the rest.
	if u.ActiveMinutes != 50 || u.Apps["books"] != 30 || u.Apps["learning"] != 20 {
		t.Fatalf("active %d apps %v", u.ActiveMinutes, u.Apps)
	}
	if b.Health.Boots != 1 || b.Health.UncleanShutdowns != 0 || b.Seat != "Lab PC 1" || b.School != "UD-0001" {
		t.Fatalf("health %+v", b.Health)
	}
	if !b.MadeAt.After(time.Date(2026, 12, 22, 8, 0, 0, 0, ist)) {
		t.Fatalf("made_at %v: the record is signed when the day is closed", b.MadeAt)
	}

	// Day two links to day one.
	r.run(a, 10, true)
	_ = a.Stop()
	r.clock = time.Date(2026, 12, 23, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b3"
	a = r.agent()
	chains, problems := record.VerifyChain(a.Envelopes())
	if len(problems) != 0 || len(chains[a.DeviceID()].Records) != 2 {
		t.Fatalf("chain: %v", problems)
	}
}

func TestPowerCutIsCountedOnTheDayItHappened(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	r.fake.State.OnBattery = true
	r.run(a, 25, true)
	// No Stop: the power went. It comes back the same day.
	r.fake.State.BootID = "b2"
	r.fake.State.OnBattery = false
	r.clock = r.clock.Add(40 * time.Minute)
	a = r.agent()
	r.run(a, 5, false)
	_ = a.Stop()
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b3"
	a = r.agent()
	b, err := record.Open(a.Envelopes()[0])
	if err != nil {
		t.Fatal(err)
	}
	if b.Health.Boots != 2 || b.Health.UncleanShutdowns != 1 || b.Health.Power.OnBatteryMinutes != 25 {
		t.Fatalf("health %+v", b.Health)
	}
	// A restart of the agent itself (same boot) is not a power cut.
	a = r.agent()
	if a.Today().Date != "2026-12-22" {
		t.Fatal("today")
	}
	_ = a.Stop()
	r.clock = time.Date(2026, 12, 23, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b4"
	a = r.agent()
	b, _ = record.Open(a.Envelopes()[1])
	if b.Health.UncleanShutdowns != 0 || b.Health.Boots != 1 {
		t.Fatalf("health day 2 %+v", b.Health)
	}
}

func TestCrashAfterSigningDoesNotSignTwice(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	r.run(a, 10, true)
	_ = a.Stop()
	saved, _ := os.ReadFile(r.dir + "/state.json")
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b2"
	a = r.agent()
	if len(a.Envelopes()) != 1 {
		t.Fatal("want 1 record")
	}
	// Simulate a crash after the record was written but before the state
	// was reset: yesterday's state comes back.
	_ = os.WriteFile(r.dir+"/state.json", saved, 0o600)
	a = r.agent()
	if n := len(a.Envelopes()); n != 1 {
		t.Fatalf("want 1 record after the crash, got %d", n)
	}
}

func TestTornLastLineIsSkippedAndNotGluedTo(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	r.run(a, 10, true)
	_ = a.Stop()
	r.clock = time.Date(2026, 12, 22, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b2"
	a = r.agent()
	f, _ := os.OpenFile(r.dir+"/records.jsonl", os.O_WRONLY|os.O_APPEND, 0)
	_, _ = f.WriteString(`{"body":"eyJzY2hl`) // half a line, as a power cut leaves it
	f.Close()
	r.run(a, 10, true)
	_ = a.Stop()
	r.clock = time.Date(2026, 12, 23, 9, 0, 0, 0, ist)
	r.fake.State.BootID = "b3"
	a = r.agent()
	if _, problems := record.VerifyChain(a.Envelopes()); len(problems) != 0 || len(a.Envelopes()) != 2 {
		t.Fatalf("records %d problems %v", len(a.Envelopes()), problems)
	}
}

func TestLocalAPIGuards(t *testing.T) {
	r := newRig(t)
	a := r.agent()
	if err := a.SetImpactOptIn(ImpactOptIn{OptIn: true, School: "UD-0001"}); err != nil {
		t.Fatal(err)
	}
	h := a.Handler()
	do := func(method, path, host, origin, ctype, body string) int {
		req := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
		req.Host = host
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	const pr = "/v1/impact/practice"
	ok := `{"days":[{"date":"2026-12-21","practice":[{"grade":6,"profiles":2,"active":1,"minutes":10,"items":5,"mastered":0}],"checkpoints":[]}]}`
	if c := do("POST", pr, "127.0.0.1:8764", "http://127.0.0.1:8730", "application/json", ok); c != http.StatusNoContent {
		t.Fatalf("from khoj-web: %d", c)
	}
	if c := do("POST", pr, "10.0.0.5:8764", "", "application/json", ok); c != http.StatusMisdirectedRequest {
		t.Fatalf("LAN host: %d", c)
	}
	if c := do("POST", pr, "127.0.0.1:8764", "http://evil.example", "application/json", ok); c != http.StatusForbidden {
		t.Fatalf("other origin: %d", c)
	}
	if c := do("POST", pr, "127.0.0.1:8764", "", "application/json", `{"days":[],"name":"Asha"}`); c != http.StatusBadRequest {
		t.Fatalf("an unknown field: %d", c)
	}
	if c := do("POST", pr, "127.0.0.1:8764", "", "text/plain", ok); c != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain: %d", c)
	}
	// The app in front is policyd's to know; the agent takes no reports of it.
	if c := do("POST", "/v1/foreground", "127.0.0.1:8764", "", "application/json", `{"app":"khoj-books"}`); c != http.StatusNotFound {
		t.Fatalf("/v1/foreground: %d", c)
	}
	if c := do("GET", "/v1/impact", "127.0.0.1:8764", "", "", ""); c != http.StatusOK {
		t.Fatalf("GET /v1/impact: %d", c)
	}
}

func TestSimulatorMakesAVerifiableHistory(t *testing.T) {
	for _, p := range Profiles {
		t.Run(p, func(t *testing.T) {
			a, err := Simulate(context.Background(), SimOptions{Dir: t.TempDir(), Seat: "Lab PC 2", Profile: p, Days: 30,
				End: "2026-12-24", Seed: 7, Loc: ist, Version: "test", Conf: Config{School: "UD-0001"}})
			if err != nil {
				t.Fatal(err)
			}
			chains, problems := record.VerifyChain(a.Envelopes())
			if len(problems) != 0 {
				t.Fatalf("problems: %v", problems)
			}
			c := chains[a.DeviceID()]
			if c == nil || len(c.Records) < 12 {
				t.Fatalf("too few records")
			}
			last := c.Records[len(c.Records)-1].Body
			if p != "offline" && last.Date != "2026-12-24" {
				t.Fatalf("last day %s", last.Date)
			}
			for _, r := range c.Records {
				if r.Body.Usage.ActiveMinutes > r.Body.Usage.OnMinutes {
					t.Fatal("active over on")
				}
			}
		})
	}
}
