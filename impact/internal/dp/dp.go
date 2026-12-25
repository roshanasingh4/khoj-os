// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dp adds differentially private noise to counts: the two-sided
// geometric mechanism (the discrete Laplace mechanism). A count whose value
// one person can change by at most sens gets noise X with
//
//	P(X = x) proportional to alpha^|x|, alpha = exp(-eps/sens)
//
// which is eps-differentially private for that count. Noise comes from
// crypto/rand; a seeded source exists only for tests and simulations, and
// reports made with it are marked as tests.
package dp

import (
	"crypto/rand"
	"encoding/binary"
	"math"
	mrand "math/rand/v2"
)

// Source gives uniform numbers in (0, 1).
type Source interface {
	Uniform() float64
}

type cryptoSource struct{}

func (cryptoSource) Uniform() float64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("dp: no randomness: " + err.Error())
	}
	u := binary.LittleEndian.Uint64(b[:]) >> 11
	return (float64(u) + 0.5) / (1 << 53)
}

// Crypto is the source for real reports.
var Crypto Source = cryptoSource{}

type seeded struct{ r *mrand.Rand }

func (s seeded) Uniform() float64 {
	return (float64(s.r.Uint64()>>11) + 0.5) / (1 << 53)
}

// Seeded is a repeatable source, for tests and simulations only.
func Seeded(seed uint64) Source {
	return seeded{mrand.New(mrand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
}

// Alpha is exp(-eps/sens).
func Alpha(eps, sens float64) float64 { return math.Exp(-eps / sens) }

// Noise draws two-sided geometric noise for the given eps and sensitivity.
func Noise(src Source, eps, sens float64) int64 {
	la := math.Log(Alpha(eps, sens))
	g := func() int64 { return int64(math.Floor(math.Log(src.Uniform()) / la)) }
	return g() - g()
}

// Add returns count plus noise, never below zero (clamping is
// post-processing, so it costs no privacy).
func Add(src Source, count int64, eps, sens float64) int64 {
	v := count + Noise(src, eps, sens)
	if v < 0 {
		return 0
	}
	return v
}

// TailProb is P(|X| >= t) for t >= 1: 2 alpha^t / (1 + alpha).
func TailProb(t int64, eps, sens float64) float64 {
	if t <= 0 {
		return 1
	}
	a := Alpha(eps, sens)
	return 2 * math.Pow(a, float64(t)) / (1 + a)
}

// Margin is the smallest m with P(|X| > m) <= p: the noise stays within
// plus or minus m with probability at least 1 - p.
func Margin(eps, sens, p float64) int64 {
	a := Alpha(eps, sens)
	t := math.Ceil(math.Log(p*(1+a)/2) / math.Log(a))
	if t < 1 {
		t = 1
	}
	return int64(t) - 1
}

// Variance is the variance of the noise: 2 alpha / (1 - alpha)^2.
func Variance(eps, sens float64) float64 {
	a := Alpha(eps, sens)
	return 2 * a / ((1 - a) * (1 - a))
}
