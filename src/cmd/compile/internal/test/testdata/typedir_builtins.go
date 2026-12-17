// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"math/bits"
	"unsafe"
)

//go:noinline
func builtinValues(x, y uint64) {
	hi, lo := bits.Mul64(x, y)
	if hi != 0 || lo != 42 || bits.OnesCount64(lo) != 3 || min(x, y, lo) != 6 || max(x, y) != 7 {
		panic("intrinsics")
	}
}

//go:noinline
func overlap(dst, src *[5]int) { *dst = *src }

//go:noinline
func window(p unsafe.Pointer, n int) []int {
	return (*[128]int)(p)[:n:n]
}

func twice(yield func(int) bool) {
	_ = yield(1) && yield(2)
}

var order int

func save(n int) { order = order*10 + n }

func defers() {
	n := 0
	for range twice {
		for range twice {
			n++
			defer save(n)
		}
	}
}

func main() {
	builtinValues(7, 6)
	a := [6]int{1, 2, 3, 4, 5, 6}
	overlap((*[5]int)(a[1:]), (*[5]int)(a[:]))
	if a != [6]int{1, 1, 2, 3, 4, 5} {
		panic("overlap")
	}
	p := unsafe.Add(unsafe.Pointer(&a[0]), unsafe.Sizeof(a[0]))
	if window(p, 5)[4] != 5 {
		panic("pointer conversion")
	}
	defers()
	if order != 4321 {
		panic("range over func defers")
	}
}
