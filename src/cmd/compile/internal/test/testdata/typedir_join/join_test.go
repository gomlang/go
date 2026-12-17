// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "testing"

func BenchmarkClassify(b *testing.B) {
	i := 0
	for b.Loop() {
		classify((i & 31) - 8)
		i++
	}
}

func BenchmarkSearch(b *testing.B) {
	x := make([]int, 256)
	x[len(x)-1] = 7
	for b.Loop() {
		search(x)
	}
}

func BenchmarkChain(b *testing.B) {
	i := 0
	for b.Loop() {
		chain((i & 31) - 8)
		i++
	}
}
