package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// SampleRate is the audio the recogniser takes: 16 kHz, mono, 16-bit little-endian PCM. The page records at this rate
// (an AudioContext at 16 kHz), so the server never resamples.
const SampleRate = 16000

// Recognizer follows one reading.
type Recognizer interface {
	// Accept takes the next piece of audio.
	Accept(pcm []byte) error
	// Heard is every word so far: finished words with times, then the words of the current partial result.
	Heard() []Heard
	// Finish flushes the recogniser and returns every word with its times.
	Finish() []Heard
	Close()
}

// Engine is a speech recogniser with models for some languages.
type Engine interface {
	Name() string
	Langs() []ModelInfo
	Has(lang string) bool
	// Prepare loads lang's model and fills in each token's Key (the vocabulary's spelling) and Alts, marking the
	// words the model cannot hear as OOV. It returns the grammar: the words the recogniser may choose from. A page
	// of letters (letters true) is heard by the letters' spoken names.
	Prepare(lang string, tokens []Token, letters bool) ([]string, error)
	New(lang string, grammar []string) (Recognizer, error)
}

// ModelInfo describes one installed model (models/<lang>/model.json, written by ci-prebuild.sh).
type ModelInfo struct {
	Lang    string `json:"lang"`
	Engine  string `json:"engine"`
	Name    string `json:"name"`
	Licence string `json:"licence"`
	// Quality is "good" (tested in CI, marks are reliable), "fair" (works, more mistakes) or "beta".
	Quality string `json:"quality"`
	Dir     string `json:"-"`
}

var errNoModel = errors.New("no model for this language")

// ReadModels lists the models installed under dir: one folder per language, each with model.json and the model in
// model/.
func ReadModels(dir string) []ModelInfo {
	var out []ModelInfo
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name(), "model.json"))
		if err != nil {
			continue
		}
		var mi ModelInfo
		if json.Unmarshal(b, &mi) != nil || mi.Lang != e.Name() {
			continue
		}
		mi.Dir = filepath.Join(dir, e.Name(), "model")
		if st, err := os.Stat(mi.Dir); err != nil || !st.IsDir() {
			continue
		}
		if mi.Quality == "" {
			mi.Quality = "beta"
		}
		out = append(out, mi)
	}
	sortModels(out)
	return out
}

func sortModels(m []ModelInfo) { sort.Slice(m, func(i, j int) bool { return m[i].Lang < m[j].Lang }) }

// grammarFor fills tokens from a vocabulary lookup and returns the grammar. known reports whether the model has a
// spelling; it is tried with each of the word's variants.
func grammarFor(lang string, tokens []Token, letters bool, known func(string) bool) []string {
	seen := map[string]bool{}
	var grammar []string
	add := func(w string) {
		if !seen[w] {
			seen[w] = true
			grammar = append(grammar, w)
		}
	}
	find := func(word string) (string, bool) {
		for _, v := range Variants(word) {
			if v != "" && known(v) {
				return v, true
			}
		}
		return "", false
	}
	for i := range tokens {
		t := &tokens[i]
		forms := []string{t.Key}
		if letters {
			forms = LetterAlts(lang, t.Key)
		}
		var found []string
		for _, f := range forms {
			if v, ok := find(f); ok {
				found = append(found, v)
			}
		}
		if len(found) == 0 {
			t.OOV = true
			continue
		}
		t.OOV = false
		t.Key, t.Alts = found[0], found[1:]
		for _, f := range found {
			add(f)
		}
	}
	add(UnknownWord)
	return grammar
}

// ---------- A scripted engine, for tests and for screens without a model ----------

// ScriptEngine "hears" a fixed list of words: each Accept call with at least Step bytes of audio releases the next
// word. Words in Unknown are not in its vocabulary.
type ScriptEngine struct {
	mu      sync.Mutex
	Script  map[string][]string
	Unknown map[string]bool
	Step    int
}

func (e *ScriptEngine) Name() string { return "script" }
func (e *ScriptEngine) Langs() []ModelInfo {
	var out []ModelInfo
	for l := range e.Script {
		out = append(out, ModelInfo{Lang: l, Engine: "script", Name: "script", Licence: "test", Quality: "good"})
	}
	sortModels(out)
	return out
}
func (e *ScriptEngine) Has(lang string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, ok := e.Script[lang]
	return ok
}
func (e *ScriptEngine) Prepare(lang string, tokens []Token, letters bool) ([]string, error) {
	if !e.Has(lang) {
		return nil, errNoModel
	}
	return grammarFor(lang, tokens, letters, func(w string) bool { return !e.Unknown[w] }), nil
}
func (e *ScriptEngine) New(lang string, grammar []string) (Recognizer, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	words, ok := e.Script[lang]
	if !ok {
		return nil, errNoModel
	}
	step := e.Step
	if step <= 0 {
		step = SampleRate / 2 // a word every 0.25 s of audio
	}
	return &scriptRec{words: words, step: step}, nil
}

type scriptRec struct {
	words []string
	step  int
	bytes int
	out   []Heard
}

func (r *scriptRec) Accept(pcm []byte) error {
	r.bytes += len(pcm)
	for len(r.out) < len(r.words) && r.bytes >= (len(r.out)+1)*r.step {
		i := len(r.out)
		start := float64(i*r.step) / 2 / SampleRate
		r.out = append(r.out, Heard{Word: strings.ToLower(r.words[i]), Start: start, End: start + float64(r.step)/2/SampleRate, Conf: 1})
	}
	return nil
}
func (r *scriptRec) Heard() []Heard  { return append([]Heard(nil), r.out...) }
func (r *scriptRec) Finish() []Heard { return r.Heard() }
func (r *scriptRec) Close()          {}
