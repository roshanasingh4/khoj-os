// Copyright (c) 2026 The Khoj Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dp

import (
	"math"
	"testing"
)

// The noise has mean 0, the variance it should, and the tails it should.
func TestNoiseDistribution(t *testing.T) {
	for _, c := range []struct{ eps, sens float64 }{{0.5, 1}, {0.2, 1}, {0.5, 2160}} {
		src := Seeded(7)
		const n = 200000
		var sum, sq float64
		margin := Margin(c.eps, c.sens, 0.05)
		outside := 0
		for i := 0; i < n; i++ {
			x := float64(Noise(src, c.eps, c.sens))
			sum += x
			sq += x * x
			if math.Abs(x) > float64(margin) {
				outside++
			}
		}
		mean, v := sum/n, sq/n-(sum/n)*(sum/n)
		want := Variance(c.eps, c.sens)
		if math.Abs(mean) > 5*math.Sqrt(want/n) {
			t.Errorf("eps %v sens %v: mean %.3f", c.eps, c.sens, mean)
		}
		if math.Abs(v/want-1) > 0.03 {
			t.Errorf("eps %v sens %v: variance %.1f, want %.1f", c.eps, c.sens, v, want)
		}
		if share := float64(outside) / n; share > 0.053 || share < 0.035 {
			t.Errorf("eps %v sens %v: %.4f outside the 95%% margin %d", c.eps, c.sens, share, margin)
		}
	}
}

// The probability ratio of neighbouring counts is at most e^eps: the
// mechanism's privacy guarantee, checked on its exact distribution.
func TestPrivacyRatio(t *testing.T) {
	eps := 0.5
	a := Alpha(eps, 1)
	pmf := func(x int) float64 { return (1 - a) / (1 + a) * math.Pow(a, math.Abs(float64(x))) }
	for out := -20; out <= 20; out++ {
		// Output out from true count c and from c+1.
		r := pmf(out) / pmf(out-1)
		if r > math.Exp(eps)+1e-12 || r < math.Exp(-eps)-1e-12 {
			t.Fatalf("ratio %.4f at %d", r, out)
		}
	}
	if s := TailProb(1, eps, 1); math.Abs(s-2*a/(1+a)) > 1e-12 {
		t.Fatalf("tail %v", s)
	}
}

func TestMargin(t *testing.T) {
	for _, p := range []float64{0.05, 1e-6, 1e-9} {
		m := Margin(0.5, 1, p)
		if TailProb(m+1, 0.5, 1) > p || (m > 0 && TailProb(m, 0.5, 1) <= p) {
			t.Errorf("p %v: margin %d is not the smallest", p, m)
		}
	}
	if Add(Seeded(1), 0, 0.5, 1) < 0 {
		t.Error("negative count")
	}
}

func TestCryptoSource(t *testing.T) {
	seen := map[int64]bool{}
	for i := 0; i < 200; i++ {
		seen[Noise(Crypto, 0.2, 1)] = true
	}
	if len(seen) < 5 {
		t.Fatalf("crypto noise looks constant: %v", seen)
	}
}
