// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import "testing"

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
