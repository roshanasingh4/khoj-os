//go:build !vosk

package main

import "errors"

// VoskBuilt reports whether this binary has the Vosk recogniser (built with -tags vosk and libvosk).
const VoskBuilt = false

func newVoskEngine(dir string) (Engine, error) {
	return nil, errors.New("this build has no speech recogniser (build with -tags vosk)")
}
