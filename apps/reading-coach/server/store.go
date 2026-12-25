package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Record is what is kept of one reading: numbers only. No audio, no words, no story names: enough to show a child
// and a guardian how reading grows, and nothing that profiles behaviour (DPDP).
type Record struct {
	Date     string  `json:"date"` // local date, YYYY-MM-DD
	Lang     string  `json:"lang"`
	Level    string  `json:"level"`
	Words    int     `json:"words"`
	Read     int     `json:"read"`
	Correct  int     `json:"correct"`
	Seconds  float64 `json:"seconds"`
	WCPM     float64 `json:"wcpm"`
	Accuracy float64 `json:"accuracy"`
}

// Keep at most this much history per profile.
const (
	MaxRecords = 1000
	KeepDays   = 366
)

var profileRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// Store keeps each profile's records in <dir>/<profile>.json.
type Store struct {
	dir string
	mu  sync.Mutex
	now func() time.Time
}

type storeFile struct {
	Schema  int      `json:"schema"`
	Records []Record `json:"records"`
}

// NewStore uses dir (made if missing).
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir, now: time.Now}, nil
}

func (s *Store) path(profile string) (string, error) {
	if !profileRe.MatchString(profile) {
		return "", errors.New("bad profile")
	}
	return filepath.Join(s.dir, profile+".json"), nil
}

// Load returns a profile's records, oldest first.
func (s *Store) Load(profile string) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load(profile)
}

func (s *Store) load(profile string) ([]Record, error) {
	p, err := s.path(profile)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return []Record{}, nil
	}
	if err != nil {
		return nil, err
	}
	var f storeFile
	if err := json.Unmarshal(b, &f); err != nil {
		return []Record{}, nil // a damaged file starts again rather than breaking the app
	}
	return f.Records, nil
}

// Add keeps one more record for profile.
func (s *Store) Add(profile string, r Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	recs, err := s.load(profile)
	if err != nil {
		return err
	}
	if r.Date == "" {
		r.Date = s.now().Format("2006-01-02")
	}
	recs = append(recs, r)
	cut := s.now().AddDate(0, 0, -KeepDays).Format("2006-01-02")
	kept := recs[:0]
	for _, x := range recs {
		if x.Date >= cut {
			kept = append(kept, x)
		}
	}
	if len(kept) > MaxRecords {
		kept = kept[len(kept)-MaxRecords:]
	}
	b, err := json.Marshal(storeFile{Schema: 1, Records: kept})
	if err != nil {
		return err
	}
	p, _ := s.path(profile)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Erase deletes a profile's records.
func (s *Store) Erase(profile string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.path(profile)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Profiles lists the profiles that have records.
func (s *Store) Profiles() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	ents, _ := os.ReadDir(s.dir)
	var out []string
	for _, e := range ents {
		if n, ok := strings.CutSuffix(e.Name(), ".json"); ok && profileRe.MatchString(n) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// Day is one day of reading, in aggregate: what the guardian's dashboard may see.
type Day struct {
	Date     string  `json:"date"`
	Sessions int     `json:"sessions"`
	Minutes  int     `json:"minutes"`  // whole minutes spent reading aloud
	Words    int     `json:"words"`    // words read correctly
	WCPM     float64 `json:"wcpm"`     // median words correct per minute (sentences, paragraphs and stories)
	Accuracy float64 `json:"accuracy"` // median accuracy, 0..1
}

// fluent reports whether words per minute means something at this level (not for single letters and words).
func fluent(level string) bool {
	return level == "sentences" || level == "paragraph" || level == "story"
}

// Days sums records by date, from since (YYYY-MM-DD, inclusive) on, oldest first.
func Days(recs []Record, since string) []Day {
	by := map[string][]Record{}
	for _, r := range recs {
		if r.Date >= since {
			by[r.Date] = append(by[r.Date], r)
		}
	}
	out := []Day{}
	for date, rs := range by {
		d := Day{Date: date, Sessions: len(rs)}
		var secs float64
		var wcpm, acc []float64
		for _, r := range rs {
			secs += r.Seconds
			d.Words += r.Correct
			acc = append(acc, r.Accuracy)
			if fluent(r.Level) {
				wcpm = append(wcpm, r.WCPM)
			}
		}
		d.Minutes = int(math.Round(secs / 60))
		d.WCPM = median(wcpm)
		d.Accuracy = median(acc)
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	var m float64
	if len(s)%2 == 1 {
		m = s[len(s)/2]
	} else {
		m = (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	return math.Round(m*1000) / 1000
}
