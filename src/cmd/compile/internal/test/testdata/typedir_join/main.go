// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

//go:noinline
func high(k, x int) int { return x + 10*k }

//go:noinline
func low(k, x int) int { return x - 10*k }

//go:noinline
func classify(x int) int {
	var k int
	if x < 0 {
		k = 7
	} else if x == 0 {
		k = 0
	} else if x < 10 {
		k = 9
	} else {
		k = 1
	}
	if k > 5 {
		return high(k, x)
	}
	return low(k, x)
}

// Both consumers fall through. The chosen argument must still be
// available after the join, with the unsigned comparison preserved.
type tag uint64

func afterJoin(p, q bool) (int, tag) {
	var k tag
	var v int
	if p {
		k = 1 << 63
	} else if q {
		k = 1
	} else {
		k = 1<<63 + 2
	}
	if k >= 1<<63 {
		v = 10
	} else {
		v = 20
	}
	return v, k
}

var calls int

//go:noinline
func probe(x int) bool {
	calls++
	if x < 0 {
		panic("probe")
	}
	return x == 7
}

// A prefix in a producer arm and a dynamic value on the other path.
func mixed(p bool, x int) bool {
	var ok bool
	if p {
		calls += 10
		ok = false
	} else {
		ok = probe(x)
	}
	if !ok {
		calls += 100
	}
	return ok
}

func oneWay(x int) int {
	var k int
	if probe(x) {
		k = 3
	} else {
		k = 4
	}
	if k > 2 {
		return 42
	} else {
		return low(k, x)
	}
}

//go:noinline
func search(x []int) int {
	found := false
	for i := range x {
		if x[i] == 7 {
			found = true
			break
		}
	}
	if found {
		return high(1, len(x))
	}
	return low(1, len(x))
}

func searchCalls(x []int) bool {
	var found bool
	for _, v := range x {
		if probe(v) {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	return true
}

func searchFor(x []int) int {
	var found bool
	for i := 0; i < len(x); i++ {
		if x[i] == 7 {
			found = true
			break
		}
	}
	if !found {
		return -1
	}
	return 1
}

func liveFlag(x []int) bool {
	var found bool
	for i := range x {
		if x[i] == 7 {
			found = true
			break
		}
	}
	if found {
		calls++
	}
	return found
}

func extraExit(x []int) bool {
	var found bool
	for i := range x {
		if x[i] < 0 {
			break
		}
		if x[i] == 7 {
			found = true
			break
		}
	}
	if found {
		return true
	}
	return false
}

//go:noinline
func mutate(p *int) { *p = 33 }

func aliased(p bool) int {
	var k int
	if p {
		k = 1
	} else {
		k = 2
	}
	if k == 1 {
		mutate(&k)
	}
	return k
}

func dynamic(p, q, r bool) bool {
	var ok bool
	if p {
		ok = q
	} else {
		ok = r
	}
	if ok {
		return true
	}
	return false
}

func initialized(p bool) int {
	var k int
	if p {
		k = 1
	} else {
		k = 2
	}
	if calls++; k == 1 {
		return 1
	}
	return 2
}

func panicPath() {
	defer func() {
		if recover() != "probe" {
			panic("panic order")
		}
	}()
	mixed(false, -1)
}

// The last test is pushed into both result points of the first join.
// The earlier parameter k remains live in the final consumers.
func chain(x int) int {
	var code, k int
	if x < 0 {
		k = 7
	} else if x == 0 {
		k = 0
	} else if x < 10 {
		k = 9
	} else {
		k = 1
	}
	if k > 5 {
		code = 42
	} else {
		code = 1
	}
	if code == 42 {
		return high(k, x)
	}
	return low(k, x)
}

func searchChain(x []int) int {
	var code int
	found := false
	for i := range x {
		if x[i] == 7 {
			found = true
			break
		}
	}
	if found {
		code = 42
	} else {
		code = 1
	}
	if code == 42 {
		return high(1, len(x))
	}
	return low(1, len(x))
}

// The second case is dynamic on one path. A failed push must leave
// the first path and its effects intact.
func partial(p bool, x int) int {
	var a, b int
	if p {
		a = 1
	} else {
		a = 2
	}
	if a == 1 {
		calls++
		b = 3
	} else {
		b = x
	}
	if b == 3 {
		return 7
	}
	return 8
}

func main() {
	for _, x := range []int{-2, -1, 0, 1, 9, 10, 100} {
		want := x - 10
		if x < 0 {
			want = x + 70
		} else if x == 0 {
			want = 0
		} else if x < 10 {
			want = x + 90
		}
		if classify(x) != want || chain(x) != want {
			panic("classification")
		}
	}
	for _, p := range []bool{false, true} {
		for _, q := range []bool{false, true} {
			v, k := afterJoin(p, q)
			if p && (v != 10 || k != 1<<63) || !p && q && (v != 20 || k != 1) || !p && !q && (v != 10 || k != 1<<63+2) {
				panic("live join parameter")
			}
			if dynamic(p, q, !q) != (p == q) {
				panic("dynamic")
			}
		}
	}
	calls = 0
	if partial(true, 0) != 7 || partial(false, 3) != 7 || partial(false, 2) != 8 || calls != 1 {
		panic("partial push")
	}
	calls = 0
	if mixed(true, -1) || calls != 110 || !mixed(false, 7) || calls != 111 || mixed(false, 8) || calls != 212 {
		panic("effects")
	}
	panicPath()
	if calls != 213 || oneWay(7) != 42 || oneWay(8) != 42 || calls != 215 {
		panic("dead arm")
	}
	if initialized(true) != 1 || initialized(false) != 2 || calls != 217 {
		panic("initializer")
	}
	if aliased(true) != 33 || aliased(false) != 2 {
		panic("address")
	}
	for _, x := range [][]int{nil, {}, {1, 2}, {7, -1}, {1, 2, 7, -1}, {1, 7}} {
		found, n := false, 0
		for _, v := range x {
			n++
			if v == 7 {
				found = true
				break
			}
		}
		calls = 0
		if searchCalls(x) != found || calls != n {
			panic("first match")
		}
		want := -1
		if found {
			want = 1
		}
		if searchFor(x) != want || search(x) != len(x)+want*10 || searchChain(x) != len(x)+want*10 || liveFlag(x) != found {
			panic("loop exit")
		}
	}
	if extraExit([]int{-1, 7}) {
		panic("extra break")
	}
}
