// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"strings"
	"testing"
)

func BenchmarkAlloc(b *testing.B) {
	data := []byte(strings.Repeat("a", 4096))
	list := strings.Repeat("apple,orange,", 50) + "pear"
	b.Run("ReadBytes", func(b *testing.B) {
		for b.Loop() {
			checksum(data)
		}
	})
	for _, key := range []string{"apple", "pear", "missing"} {
		b.Run("Match/"+key, func(b *testing.B) {
			for b.Loop() {
				match(list, key)
			}
		})
	}
	b.Run("TwoFields", func(b *testing.B) {
		for b.Loop() {
			two("1080,1920")
		}
	})
}

func BenchmarkSink(b *testing.B) {
	in := []int{1}
	b.Run("Reject", func(b *testing.B) {
		for b.Loop() {
			buildObject(in, false)
		}
	})
	b.Run("Accept", func(b *testing.B) {
		for b.Loop() {
			buildObject(in, true)
		}
	})
	values := make([]int, 100)
	values[42] = 42
	b.Run("Sparse", func(b *testing.B) {
		for b.Loop() {
			keepPositive(values)
		}
	})
}
