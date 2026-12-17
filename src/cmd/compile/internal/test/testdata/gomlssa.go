// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

//go:noinline
func readBack(p *int32, x int32) int32 {
	*p = x
	return *p
}

//go:noinline
func readLoop(p *int32, n int32) int32 {
	x := int32(1)
	for i := int32(0); i < n; i++ {
		*p = x
		x = *p + 1
	}
	return x
}

//go:noinline
func crossed(p, q *int32, x int32) int32 {
	*p = x
	*q = x + 1
	return *p
}

//go:noinline
func conditional(p *int32, x int32, b bool) int32 {
	*p = x
	if b {
		*p = x - 1
	}
	return *p
}

//go:noinline
func nilPanics() (panicked bool) {
	defer func() { panicked = recover() != nil }()
	readBack(nil, 7)
	return false
}

func main() {
	var a, b int32
	if readBack(&a, 12) != 12 || a != 12 ||
		readLoop(nil, 0) != 1 || readLoop(&a, 5) != 6 || a != 5 ||
		crossed(&a, &a, 13) != 14 || crossed(&a, &b, 15) != 15 ||
		conditional(&a, 12, true) != 11 || conditional(&a, 12, false) != 12 || !nilPanics() {
		panic("incorrect load forwarding")
	}
}
