// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "testing"

func BenchmarkFusion(b *testing.B) {
	x := make([]int, 4096)
	for i := range x {
		x[i] = i - 11
	}
	b.Run("SumIndex", func(b *testing.B) {
		for b.Loop() {
			sumIndex(x)
		}
	})
	b.Run("SumRange", func(b *testing.B) {
		for b.Loop() {
			sumRange(x)
		}
	})
	b.Run("MapTwice", func(b *testing.B) {
		for b.Loop() {
			mapTwice(x)
		}
	})
}
