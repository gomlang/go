// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

var calls int

//go:noinline
func tick(x int) int {
	calls++
	return x
}

type Count int

func sum(n int) Count {
	var total Count
outer:
	for i := 0; i < n; i++ {
		switch i {
		case 0:
			continue
		case 5:
			break outer
		}
		if i%2 == 0 || tick(i) > 1 {
			total += Count(i * i)
		} else {
			total--
		}
	}
	return total
}

func choose(ch chan int) (result int) {
	defer func() { result++ }()
	select {
	case v := <-ch:
		return v
	default:
		goto empty
	}
empty:
	return -1
}

func logic(x, y bool) bool {
	return !(x && y) && (x || y)
}

type adder interface {
	add(int, int) int
}

func (n Count) add(x, y int) int { return int(n) + x + y }

//go:noinline
func invoke(a adder, f func(int) int, x int) int {
	return a.add(x+1, f(x*2))
}

//go:noinline
func large(a [32]int) int { return a[1] }

func main() {
	more()
	if sum(8) != 28 || calls != 2 {
		panic("loop or short circuit")
	}
	if logic(false, false) || !logic(false, true) || logic(true, true) {
		panic("boolean expression")
	}
	if invoke(Count(3), tick, 4) != 16 || calls != 3 || large([32]int{1: 42}) != 42 {
		panic("argument evaluation")
	}
	ch := make(chan int, 1)
	ch <- 41
	if choose(ch) != 42 || choose(ch) != 0 {
		panic("select or defer")
	}
}

type record struct {
	x [1]int
	s []int
}

//go:noinline
func update(p *record, i int) int {
	var a struct{ v [1]int }
	a.v[i] = 19
	p.x[i] = a.v[i]
	p.s = append(p.s, p.x[i], 23)
	p.s = p.s[0:len(p.s):cap(p.s)]
	q := (*[2]int)(p.s)
	return q[0] + q[1]
}

//go:noinline
func extract[T any](x any) (T, bool) {
	v, ok := x.(T)
	return v, ok
}

//go:noinline
func many(a [32]int) ([32]int, int) {
	return a, a[1]
}

//go:noinline
func testPair(x any) {
	a, ok := x.([32]int)
	if !ok {
		panic("static assertion")
	}
	b, n := many(a)
	c, ok := extract[[32]int](x)
	if !ok || b != c || n != 42 {
		panic("multi-result call")
	}
	if _, ok := extract[Count](x); ok {
		panic("dynamic assertion")
	}
}

//go:noinline
func dispatch(x int) int {
	switch x {
	case 0:
		return 12
	case 1:
		return 3
	case 2:
		return 15
	case 3:
		return 1
	case 4:
		return 44
	case 5:
		return 42
	case 6:
		return 89
	case 7:
		return 10
	case 8:
		return 2
	case 9:
		return 16
	}
	return 0
}

type subtractor interface{ sub(int) int }

//go:noinline
func typeSwitch(x any) int {
	switch v := x.(type) {
	case adder:
		return v.add(10, 12)
	case subtractor:
		return v.sub(1)
	}
	return 0
}

func send(ch chan int, x int) { ch <- x }

//go:noinline
func async(ch chan int) {
	go send(ch, 42)
}

//go:noinline
func bounds(p []int, i int) (failed bool) {
	defer func() { failed = recover() != nil }()
	_ = p[i]
	return false
}

func more() {
	var r record
	if update(&r, 0) != 42 || dispatch(5) != 42 || dispatch(10) != 0 || typeSwitch(Count(20)) != 42 {
		panic("memory or switch")
	}
	testPair([32]int{1: 42})
	ch := make(chan int, 1)
	async(ch)
	if <-ch != 42 || !bounds(r.s, 2) || bounds(r.s, 1) {
		panic("go or bounds")
	}
}
