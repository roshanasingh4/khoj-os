package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/roshanasingh4/khoj-os/beta/report"
)

// totals are the sums for one channel and version on one day. A report is added and then forgotten.
type totals struct {
	Contrib   int            `json:"contrib"`    // reports that added anything here
	Reports   int            `json:"reports"`    // reports from computers running this version at the end of the day
	Boots     int            `json:"boots"`      // boots of computers running this version
	BootsGood int            `json:"boots_good"` // of those, boots that reached the session
	Trials    int            `json:"trials"`     // first boots of this version
	Rollbacks int            `json:"rollbacks"`  // this version failed to boot and was rolled back
	Crashes   map[string]int `json:"crashes"`
}

type healthTotals struct {
	path string
	mu   sync.Mutex
	// day -> channel -> version -> totals
	Days map[string]map[string]map[string]*totals `json:"days"`
}

const keepDays = 120

func loadHealth(path string) (*healthTotals, error) {
	h := &healthTotals{path: path, Days: map[string]map[string]map[string]*totals{}}
	b, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(b, h); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return h, nil
}

func (h *healthTotals) entry(day, ch, v string) *totals {
	if h.Days[day] == nil {
		h.Days[day] = map[string]map[string]*totals{}
	}
	if h.Days[day][ch] == nil {
		h.Days[day][ch] = map[string]*totals{}
	}
	t := h.Days[day][ch][v]
	if t == nil {
		t = &totals{Crashes: map[string]int{}}
		h.Days[day][ch][v] = t
	}
	if t.Crashes == nil {
		t.Crashes = map[string]int{}
	}
	return t
}

func (h *healthTotals) add(r *report.Health, now time.Time) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	touched := map[*totals]bool{}
	t := h.entry(r.Day, r.Channel, r.Version)
	touched[t] = true
	t.Reports++
	t.Boots += r.Boots
	t.BootsGood += r.BootsGood
	for c, n := range r.Crashes {
		t.Crashes[c] += n
	}
	for v, n := range r.Trials {
		e := h.entry(r.Day, r.Channel, v)
		e.Trials += n
		touched[e] = true
	}
	for v, n := range r.Rollbacks {
		e := h.entry(r.Day, r.Channel, v)
		e.Rollbacks += n
		touched[e] = true
	}
	for e := range touched {
		e.Contrib++
	}
	cut := now.AddDate(0, 0, -keepDays).Format("2006-01-02")
	for d := range h.Days {
		if d < cut {
			delete(h.Days, d)
		}
	}
	b, _ := json.Marshal(h)
	tmp := h.path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, h.path)
}

func (r *Receiver) postHealth(w http.ResponseWriter, req *http.Request) {
	if !r.limit.allow("h:"+r.clientKey(req), 500, time.Hour) {
		w.Header().Set("Retry-After", "3600")
		fail(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	b, err := io.ReadAll(io.LimitReader(req.Body, 16<<10+1))
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	h, err := report.DecodeHealth(b, r.now())
	if err != nil {
		fail(w, http.StatusBadRequest, report.Code(err))
		return
	}
	if err := r.health.add(h, r.now()); err != nil {
		fail(w, http.StatusInternalServerError, "failed")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// VersionSummary is one version's totals over the asked days.
type VersionSummary struct {
	Version        string         `json:"version"`
	Suppressed     bool           `json:"suppressed"` // fewer reports than -min-reports: no numbers are shown
	Reports        int            `json:"reports"`
	Boots          *int           `json:"boots"`
	BootsGood      *int           `json:"boots_good"`
	BootSuccessPct *float64       `json:"boot_success_pct"`
	Trials         *int           `json:"trials"`
	Rollbacks      *int           `json:"rollbacks"`
	RollbackPct    *float64       `json:"rollback_pct"` // rollbacks / trials
	Crashes        map[string]int `json:"crashes"`
	CrashesPer100  *float64       `json:"crashes_per_100_boots"`
}

func pct(a, b int) *float64 {
	if b == 0 {
		return nil
	}
	v := float64(int(float64(a)*1000/float64(b)+0.5)) / 10
	return &v
}

func ip(n int) *int { return &n }

// healthSummary: GET /v1/health/summary?channel=beta[&version=V][&days=30]. Totals only; any version with fewer
// contributing reports than -min-reports is shown without numbers, so no single school stands out.
func (r *Receiver) healthSummary(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	ch := report.NormalChannel(q.Get("channel"))
	if ch == "" || ch != q.Get("channel") {
		fail(w, http.StatusBadRequest, "bad_channel")
		return
	}
	days, _ := strconv.Atoi(q.Get("days"))
	if days < 1 || days > keepDays {
		days = 30
	}
	only := q.Get("version")
	since := r.now().AddDate(0, 0, -days).Format("2006-01-02")
	sum := map[string]*totals{}
	r.health.mu.Lock()
	for d, chans := range r.health.Days {
		if d < since {
			continue
		}
		for v, t := range chans[ch] {
			if only != "" && v != only {
				continue
			}
			s := sum[v]
			if s == nil {
				s = &totals{Crashes: map[string]int{}}
				sum[v] = s
			}
			s.Contrib += t.Contrib
			s.Reports += t.Reports
			s.Boots += t.Boots
			s.BootsGood += t.BootsGood
			s.Trials += t.Trials
			s.Rollbacks += t.Rollbacks
			for c, n := range t.Crashes {
				s.Crashes[c] += n
			}
		}
	}
	r.health.mu.Unlock()
	out := []VersionSummary{}
	for v, s := range sum {
		vs := VersionSummary{Version: v, Reports: s.Reports, Crashes: map[string]int{}}
		if s.Contrib < r.cfg.MinReports {
			vs.Suppressed = true
		} else {
			vs.Boots, vs.BootsGood, vs.Trials, vs.Rollbacks = ip(s.Boots), ip(s.BootsGood), ip(s.Trials), ip(s.Rollbacks)
			vs.BootSuccessPct = pct(s.BootsGood, s.Boots)
			vs.RollbackPct = pct(s.Rollbacks, s.Trials)
			total := 0
			for c, n := range s.Crashes {
				vs.Crashes[c] = n
				total += n
			}
			vs.CrashesPer100 = pct(total, s.Boots) // crashes per 100 boots

		}
		out = append(out, vs)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	writeJSON(w, 200, map[string]any{"channel": ch, "since": since, "min_reports": r.cfg.MinReports, "versions": out})
}
