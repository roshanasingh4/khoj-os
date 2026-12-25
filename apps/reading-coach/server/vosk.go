//go:build vosk

package main

/*
#cgo LDFLAGS: -lvosk
#include <stdlib.h>
#include <vosk_api.h>
*/
import "C"

import (
	"encoding/json"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// VoskBuilt reports whether this binary has the Vosk recogniser (built with -tags vosk and libvosk).
const VoskBuilt = true

// VoskEngine runs Vosk (Kaldi) models on this computer. A model is loaded on first use and unloaded after
// IdleUnload without readings, so the coach costs no memory while nobody reads.
type VoskEngine struct {
	mu     sync.Mutex
	models map[string]ModelInfo
	loaded map[string]*voskModel
	Idle   time.Duration
}

type voskModel struct {
	m        *C.VoskModel
	lastUsed time.Time
	users    int
}

func init() { C.vosk_set_log_level(-1) }

// newVoskEngine uses the Vosk models installed under dir.
func newVoskEngine(dir string) (Engine, error) {
	e := &VoskEngine{models: map[string]ModelInfo{}, loaded: map[string]*voskModel{}, Idle: 5 * time.Minute}
	for _, mi := range ReadModels(dir) {
		if mi.Engine == "vosk" {
			e.models[mi.Lang] = mi
		}
	}
	go e.janitor()
	return e, nil
}

func (e *VoskEngine) Name() string { return "vosk" }

func (e *VoskEngine) Langs() []ModelInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []ModelInfo
	for _, mi := range e.models {
		out = append(out, mi)
	}
	sortModels(out)
	return out
}

func (e *VoskEngine) Has(lang string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, ok := e.models[lang]
	return ok
}

// model returns lang's model, loading it if needed, and counts one more user (release with done).
func (e *VoskEngine) model(lang string) (*voskModel, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if vm, ok := e.loaded[lang]; ok {
		vm.users++
		vm.lastUsed = time.Now()
		return vm, nil
	}
	mi, ok := e.models[lang]
	if !ok {
		return nil, errNoModel
	}
	p := C.CString(mi.Dir)
	defer C.free(unsafe.Pointer(p))
	m := C.vosk_model_new(p)
	if m == nil {
		return nil, errNoModel
	}
	vm := &voskModel{m: m, lastUsed: time.Now(), users: 1}
	e.loaded[lang] = vm
	return vm, nil
}

func (e *VoskEngine) done(vm *voskModel) {
	e.mu.Lock()
	vm.users--
	vm.lastUsed = time.Now()
	e.mu.Unlock()
}

func (e *VoskEngine) janitor() {
	for range time.Tick(30 * time.Second) {
		e.mu.Lock()
		for lang, vm := range e.loaded {
			if vm.users == 0 && time.Since(vm.lastUsed) > e.Idle {
				C.vosk_model_free(vm.m)
				delete(e.loaded, lang)
			}
		}
		e.mu.Unlock()
	}
}

func (e *VoskEngine) Prepare(lang string, tokens []Token, letters bool) ([]string, error) {
	vm, err := e.model(lang)
	if err != nil {
		return nil, err
	}
	defer e.done(vm)
	known := func(w string) bool {
		p := C.CString(w)
		defer C.free(unsafe.Pointer(p))
		return C.vosk_model_find_word(vm.m, p) >= 0
	}
	return grammarFor(lang, tokens, letters, known), nil
}

func (e *VoskEngine) New(lang string, grammar []string) (Recognizer, error) {
	vm, err := e.model(lang)
	if err != nil {
		return nil, err
	}
	g, _ := json.Marshal(grammar)
	p := C.CString(string(g))
	defer C.free(unsafe.Pointer(p))
	rec := C.vosk_recognizer_new_grm(vm.m, C.float(SampleRate), p)
	if rec == nil {
		e.done(vm)
		return nil, errNoModel
	}
	C.vosk_recognizer_set_words(rec, 1)
	return &voskRec{e: e, vm: vm, rec: rec}, nil
}

type voskRec struct {
	e       *VoskEngine
	vm      *voskModel
	rec     *C.VoskRecognizer
	done    []Heard
	partial []Heard
	closed  bool
}

type voskResult struct {
	Result []struct {
		Word  string  `json:"word"`
		Start float64 `json:"start"`
		End   float64 `json:"end"`
		Conf  float64 `json:"conf"`
	} `json:"result"`
	Partial string `json:"partial"`
}

func (r *voskRec) take(js *C.char) {
	var res voskResult
	if json.Unmarshal([]byte(C.GoString(js)), &res) != nil {
		return
	}
	for _, w := range res.Result {
		r.done = append(r.done, Heard{Word: w.Word, Start: w.Start, End: w.End, Conf: w.Conf})
	}
	r.partial = nil
}

func (r *voskRec) Accept(pcm []byte) error {
	if r.closed || len(pcm) < 2 {
		return nil
	}
	n := len(pcm) &^ 1
	switch C.vosk_recognizer_accept_waveform(r.rec, (*C.char)(unsafe.Pointer(&pcm[0])), C.int(n)) {
	case 1: // end of an utterance: its words are final
		r.take(C.vosk_recognizer_result(r.rec))
	case 0:
		var res voskResult
		if json.Unmarshal([]byte(C.GoString(C.vosk_recognizer_partial_result(r.rec))), &res) == nil {
			r.partial = r.partial[:0]
			for _, w := range strings.Fields(res.Partial) {
				r.partial = append(r.partial, Heard{Word: w})
			}
		}
	default:
		return errNoModel
	}
	return nil
}

func (r *voskRec) Heard() []Heard {
	out := append([]Heard(nil), r.done...)
	return append(out, r.partial...)
}

func (r *voskRec) Finish() []Heard {
	if !r.closed {
		r.take(C.vosk_recognizer_final_result(r.rec))
	}
	return append([]Heard(nil), r.done...)
}

func (r *voskRec) Close() {
	if r.closed {
		return
	}
	r.closed = true
	C.vosk_recognizer_free(r.rec)
	r.e.done(r.vm)
}
