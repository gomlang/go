// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os"
	"testing"
)

func TestObjectAllocations(t *testing.T) {
	if os.Getenv("GO_TEST_TYPEDIR") != "1" {
		t.Skip("requires -d=typedir=1")
	}
	global = &point{}
	for _, tc := range []struct {
		name string
		fn   func(int, bool) int
	}{
		{"process", process},
		{"merged", merged},
		{"nested", nested},
		{"mutateTail", mutateTail},
	} {
		for _, save := range []bool{false, true} {
			want := 0.0
			if save {
				want = 1
			}
			if got := testing.AllocsPerRun(100, func() { tc.fn(7, save) }); got != want {
				t.Errorf("%s(save=%t): got %g allocations, want %g", tc.name, save, got, want)
			}
		}
	}
}

func BenchmarkObjects(b *testing.B) {
	b.Run("Local", func(b *testing.B) {
		for b.Loop() {
			build(7, false)
		}
	})
	b.Run("Publish", func(b *testing.B) {
		for b.Loop() {
			build(7, true)
		}
	})
	b.Run("Reject", func(b *testing.B) {
		for b.Loop() {
			filter(-4)
		}
	})
	b.Run("Accept", func(b *testing.B) {
		for b.Loop() {
			filter(7)
		}
	})
	// Count a batch to measure fractional allocations per call.
	b.Run("PublishOneIn100", func(b *testing.B) {
		for b.Loop() {
			for i := 0; i < 100; i++ {
				build(i, i == 0)
			}
		}
	})
}

func BenchmarkProcess(b *testing.B) {
	b.Run("Local", func(b *testing.B) {
		for b.Loop() {
			process(7, false)
		}
	})
	b.Run("PublishOneIn100", func(b *testing.B) {
		for b.Loop() {
			for i := 0; i < 100; i++ {
				process(i, i == 0)
			}
		}
	})
}
