// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

// Large enough to survive ordinary inlining. Both call sites must share
// one body, with a snapshot of k and two different argument lists.
func mix(x, k uint64) uint64 {
	f := func(a, b uint64) uint64 {
		y := a + k*b
		y = (y^b)*3 + k
		y = (y^a)*5 + k
		y = (y^b)*7 + k
		y = (y^a)*9 + k
		y = (y^b)*11 + k
		y = (y^a)*13 + k
		y = (y^b)*15 + k
		y = (y^a)*17 + k
		y = (y^b)*19 + k
		y = (y^a)*21 + k
		y = (y^b)*23 + k
		y = (y^a)*25 + k
		y = (y^b)*27 + k
		y = (y^a)*29 + k
		y = (y^b)*31 + k
		y = (y^a)*33 + k
		y = (y^b)*35 + k
		y = (y^a)*37 + k
		y = (y^b)*39 + k
		y = (y^a)*41 + k
		return y + b
	}
	if x&1 == 0 {
		return f(x, 3)
	}
	return f(k+2, x)
}

func reference(x, k uint64) uint64 {
	a, b := x, uint64(3)
	if x&1 != 0 {
		a, b = k+2, x
	}
	y := a + k*b
	for i := uint64(3); i <= 41; i += 2 {
		v := b
		if i%4 == 1 {
			v = a
		}
		y = (y^v)*i + k
	}
	return y + b
}

func many(x, bias, factor int) int {
	f := func(a, b int) int {
		a += bias
		return a*factor - b
	}
	if x < 0 {
		return f(-x, 1)
	}
	if x == 0 {
		return f(2, 3)
	}
	if x == 1 {
		return f(4, 5)
	}
	return f(x, 6)
}

var effects int

//go:noinline
func record(i int) int { effects = effects*10 + i; return i }

func shared(p bool, k int) int {
	f := func(a, b int) int { return k + a*10 + b }
	var r int
	if p {
		r = f(record(1), record(2))
	} else {
		r = f(record(3), record(4))
	}
	record(5)
	return r + 1
}

func single(x int8, k int8) int8 {
	f := func(a int8) int8 { return a*3 + k }
	v := f(x)
	return v - 1
}

func noArgs(p bool, k int) bool {
	f := func() bool { return k > 0 }
	if p {
		record(1)
		return f()
	}
	return f()
}

// Exercise a phi for a child local and an early return in the child.
func branched(p bool, x int32, bias int16) int32 {
	f := func(a int32) int32 {
		if a == 0 {
			return int32(bias)
		}
		var v int32
		if a < 0 {
			v = -a
		} else {
			v = a << 2
		}
		return v + int32(bias)
	}
	if p {
		return f(x)
	}
	return f(-x)
}

// A child return must never skip the common suffix when it was called
// to compute a value rather than return directly.
func earlyValue(p bool, x int) int {
	f := func(a int) int {
		if a < 0 {
			return x
		}
		return x + a
	}
	var y int
	if p {
		y = f(-1)
	} else {
		y = f(2)
	}
	return y + 10
}

func byReference(p bool, k int) int {
	f := func(a int) int { return k + a }
	k++
	if p {
		return f(1)
	}
	return f(2)
}

func repeated(x, k int) int {
	f := func(a int) int { return k + a }
	v := f(x)
	return f(v)
}

func panicBody(x, k int) int {
	f := func(a int) int { return k / a }
	return f(x)
}

func callBody(x, k int) int {
	f := func(a int) int { return record(a) + k }
	return f(x)
}

func different(p bool, k int) int {
	f := func(x int) int { return k + x }
	var a, b int
	if p {
		a = f(1)
	} else {
		b = f(2)
	}
	return a - b
}

var saved func(int) int

func escapes(x, k int) int {
	f := func(a int) int { return k + a }
	saved = f
	return f(x)
}

func checkPanic() {
	defer func() {
		if recover() == nil {
			panic("lost panic")
		}
	}()
	panicBody(0, 3)
}

func main() {
	for _, k := range []uint64{0, 1, 5, 1 << 63, ^uint64(0)} {
		for i := uint64(0); i < 120; i++ {
			x := i * 0x1e35a7bd325f9c43
			if mix(x, k) != reference(x, k) {
				panic("mix")
			}
		}
	}
	if many(-3, 4, 5) != 34 || many(0, 4, 5) != 27 || many(1, 4, 5) != 35 || many(3, 4, 5) != 29 {
		panic("parameters")
	}
	if shared(true, 100) != 113 || effects != 125 {
		panic("true arm")
	}
	effects = 0
	if shared(false, 100) != 135 || effects != 345 {
		panic("false arm")
	}
	if single(100, 55) != 98 {
		panic("overflow")
	}
	effects = 0
	if !noArgs(true, 5) || noArgs(false, -1) || effects != 1 {
		panic("no args")
	}
	if branched(true, 5, 3) != 23 || branched(false, 5, 3) != 8 || branched(false, 0, -9) != -9 {
		panic("branch")
	}
	if earlyValue(true, 3) != 13 || earlyValue(false, 3) != 15 {
		panic("early return")
	}
	if byReference(true, 7) != 9 || repeated(2, 10) != 22 || different(true, 4) != 5 || different(false, 4) != -6 {
		panic("context")
	}
	if escapes(1, 9) != 10 || saved(2) != 11 {
		panic("escape")
	}
	if callBody(2, 10) != 12 || effects != 12 {
		panic("callee effects")
	}
	checkPanic()
}
