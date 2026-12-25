package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
	"time"
)

// Levels, in the order a child climbs them (as in ASER's reading tool).
var Levels = []string{"letters", "words", "sentences", "paragraph", "story"}

func levelOK(l string) bool {
	for _, x := range Levels {
		if x == l {
			return true
		}
	}
	return false
}

// Limits for one reading. Audio is never kept: each piece goes to the recogniser and is dropped.
const (
	MaxSessions     = 3
	MaxTextRunes    = 4000
	MaxTokens       = 400
	MaxChunkBytes   = 2 * 2 * SampleRate // 2 s of audio per request
	MaxAudioSeconds = 10 * 60
	SessionIdle     = 2 * time.Minute
)

var (
	errTooMany  = errors.New("too_many_readings")
	errNotFound = errors.New("not_found")
	errTooLong  = errors.New("too_long")
)

// Session is one reading of one page.
type Session struct {
	ID      string
	Lang    string
	Level   string
	Profile string
	Tokens  []Token

	mu      sync.Mutex
	rec     Recognizer
	audio   int // bytes
	last    time.Time
	started time.Time
	busy    time.Duration // time spent in the recogniser
	ended   bool
}

// AudioSeconds is how much audio the session has heard.
func (s *Session) AudioSeconds() float64 { return float64(s.audio) / 2 / SampleRate }

// Live is the state after a piece of audio: where the child is and the marks so far.
type Live struct {
	Current int    `json:"current"`
	Marks   string `json:"marks"`
	Heard   int    `json:"heard"` // words heard so far (for the "I can hear you" cue)
}

// Feed gives the session a piece of audio and returns the marks so far.
func (s *Session) Feed(pcm []byte) (Live, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return Live{}, errNotFound
	}
	if s.AudioSeconds() > MaxAudioSeconds {
		return Live{}, errTooLong
	}
	t0 := time.Now()
	if err := s.rec.Accept(pcm); err != nil {
		return Live{}, err
	}
	s.busy += time.Since(t0)
	s.audio += len(pcm)
	s.last = time.Now()
	heard := s.rec.Heard()
	a := Align(s.Tokens, heard, false)
	return Live{Current: a.Current, Marks: string(a.Marks), Heard: len(heard)}, nil
}

// Final is the end of a reading.
type Final struct {
	Live
	Summary Summary `json:"summary"`
}

// End flushes the recogniser and judges every word up to where the child stopped. The session is closed.
func (s *Session) End() Final {
	s.mu.Lock()
	defer s.mu.Unlock()
	heard := s.rec.Finish()
	s.rec.Close()
	s.ended = true
	a := Align(s.Tokens, heard, true)
	return Final{Live: Live{Current: a.Current, Marks: string(a.Marks), Heard: len(heard)}, Summary: Summarise(s.Tokens, heard, a, s.AudioSeconds())}
}

func (s *Session) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ended {
		s.ended = true
		s.rec.Close()
	}
}

// Sessions holds the readings in progress.
type Sessions struct {
	mu   sync.Mutex
	m    map[string]*Session
	eng  Engine
	stop chan struct{}
}

// NewSessions returns an empty set using eng; idle readings are closed after SessionIdle.
func NewSessions(eng Engine) *Sessions {
	ss := &Sessions{m: map[string]*Session{}, eng: eng, stop: make(chan struct{})}
	go func() {
		t := time.NewTicker(15 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ss.stop:
				return
			case <-t.C:
				ss.reap(time.Now())
			}
		}
	}()
	return ss
}

func (ss *Sessions) reap(now time.Time) {
	ss.mu.Lock()
	var old []*Session
	for id, s := range ss.m {
		s.mu.Lock()
		idle := now.Sub(s.last) > SessionIdle || s.ended
		s.mu.Unlock()
		if idle {
			old = append(old, s)
			delete(ss.m, id)
		}
	}
	ss.mu.Unlock()
	for _, s := range old {
		s.close()
	}
}

// Start prepares a reading of text in lang.
func (ss *Sessions) Start(lang, level, profile, text string) (*Session, error) {
	if ss.eng == nil || !ss.eng.Has(lang) {
		return nil, errNoModel
	}
	tokens := Tokenize(text)
	if len(tokens) == 0 || len(tokens) > MaxTokens {
		return nil, errTooLong
	}
	ss.mu.Lock()
	n := len(ss.m)
	ss.mu.Unlock()
	if n >= MaxSessions {
		ss.reap(time.Now())
		ss.mu.Lock()
		n = len(ss.m)
		ss.mu.Unlock()
		if n >= MaxSessions {
			return nil, errTooMany
		}
	}
	grammar, err := ss.eng.Prepare(lang, tokens, level == "letters")
	if err != nil {
		return nil, err
	}
	rec, err := ss.eng.New(lang, grammar)
	if err != nil {
		return nil, err
	}
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	now := time.Now()
	s := &Session{ID: hex.EncodeToString(b), Lang: lang, Level: level, Profile: profile, Tokens: tokens, rec: rec, last: now, started: now}
	ss.mu.Lock()
	ss.m[s.ID] = s
	ss.mu.Unlock()
	return s, nil
}

// Get finds a reading by id; only the profile that started it may use it.
func (ss *Sessions) Get(id, profile string) (*Session, bool) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	s, ok := ss.m[id]
	if !ok || s.Profile != profile {
		return nil, false
	}
	return s, true
}

// Drop forgets a reading and closes it.
func (ss *Sessions) Drop(id string) {
	ss.mu.Lock()
	s, ok := ss.m[id]
	delete(ss.m, id)
	ss.mu.Unlock()
	if ok {
		s.close()
	}
}

// Close ends every reading.
func (ss *Sessions) Close() {
	close(ss.stop)
	ss.reap(time.Now().Add(24 * time.Hour))
}
