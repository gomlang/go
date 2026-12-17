// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

//go:noinline
func foldChain(x int) int {
	a := int8(127)
	b := a + 1
	k := int(b) + 128
	if k == 0 {
		return ((x + 0) * 1) ^ 0
	}
	return 101
}

//go:noinline
func unsigned() uint64 {
	x := ^uint64(0)
	return (x >> 63) + x/3
}

type byteSize uint8

func arithmetic() {
	a := byteSize(255)
	b := a + 2
	c := int64(-1 << 63)
	d := int64(-1)
	u := ^uint64(0)
	text := "树\x00"
	if b != 1 || ^b != 254 || -b != 255 || b&^1 != 0 ||
		c/d != c || c%d != 0 || c>>u != -1 || u>>u != 0 || b<<u != 0 ||
		u < 1 || uint32(u) != 4294967295 || len(text) != 4 {
		panic("constant arithmetic")
	}
}

var calls int

//go:noinline
func side() bool { calls++; return true }

func logic() {
	no := false
	yes := true
	a := no && side()
	b := yes || side()
	c := side() && no
	d := side() || yes
	if a || !b || c || !d || calls != 2 {
		panic("short circuit")
	}
}

//go:noinline
func overwrite(p *int) { *p = 12 }

//go:noinline
func flow(test bool) int {
	a := 2
	overwrite(&a)
	b := 3
	if test {
		b = 5
	}
	n := 0
	for n < 3 {
		n++
	}
	x := 1
	if test {
		goto end
	}
	x = 2
end:
	return a + b + n + x
}

func mustPanic(f func()) {
	defer func() {
		if recover() == nil {
			panic("missing panic")
		}
	}()
	f()
}

func main() {
	if foldChain(17) != 17 || unsigned() != 6148914691236517206 {
		panic("fold")
	}
	if flow(false) != 20 || flow(true) != 21 {
		panic("control flow")
	}
	arithmetic()
	logic()
	mustPanic(func() { x, zero := 42, 0; _ = x / zero })
	mustPanic(func() { x, zero := 42, 0; _ = x % zero })
	mustPanic(func() { x, n := 1, -1; _ = x << n })
	mustPanic(func() { n := 2; _ = make([]int, n, 1) })
	mustPanic(func() { n := -1; _ = make([]int, n, 2) })
	mustPanic(func() { i := 8; _ = "abc"[i] * 0 })
}
