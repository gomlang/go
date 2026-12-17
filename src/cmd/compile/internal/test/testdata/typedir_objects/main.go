// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

type point struct{ x, y int }

var global *point

//go:noinline
func build(x int, save bool) int {
	p := &point{x, x + 1}
	if save {
		global = p
	}
	return p.x + p.y
}

//go:noinline
func filter(x int) *point {
	p := &point{y: x}
	p.x = p.y + 2
	if p.x < 0 {
		return nil
	}
	return p
}

func local(x int) int {
	p := new(point)
	p.x = x
	for i := 0; i < 3; i++ {
		p.x, p.y = p.y+1, p.x
	}
	p.y++
	return p.x - p.y
}

// The second initializer reads the first candidate. Both objects are
// materialized in the same return and the simultaneous store must swap
// the old values.
func pair(x int, keep bool) (*point, *point) {
	a := &point{x, x + 1}
	b := &point{x: a.y, y: a.x + 2}
	a.x, b.y = b.y, a.x
	if !keep {
		return nil, nil
	}
	return a, b
}

var order int

//go:noinline
func mark(i int) int {
	order = 10*order + i
	if i < 0 {
		panic(i)
	}
	return order
}

func effects(skip bool, v int) (*point, int) {
	p := &point{y: mark(1), x: mark(v)}
	if skip {
		return nil, p.x
	}
	if v == 2 {
		return p, p.y
	}
	p.y++
	return p, p.x
}

func checkPanic() {
	defer func() {
		if recover() != -1 || order != 9 {
			panic("initializer panic")
		}
	}()
	order = 0
	effects(true, -1)
	panic("missing panic")
}

type box struct {
	text string
	ptr  *int
}

func boxed(v int, keep bool) *box {
	b := &box{text: "hello", ptr: &v}
	*b.ptr++
	if keep {
		return b
	}
	return nil
}

// Each of the following functions needs the original object.
func alias(x int) *point {
	p := &point{x: x}
	a := &p.x
	*a++
	if x < 0 {
		return nil
	}
	return p
}

func mutate(x int, save bool) int {
	p := &point{x: x}
	if save {
		global = p
		global.x++
	}
	return p.x
}

//go:noinline
func change() int {
	global.x++
	return 1
}

func mutateTail(x int, save bool) int {
	p := &point{x: x}
	if save {
		global = p
	}
	return change() + p.x
}

func shared(x int) (*point, *point) {
	p := &point{x: x}
	p.y = x
	if x < 0 {
		return nil, nil
	}
	return p, p
}

func captured(x int) (*point, func() int) {
	p := &point{x: x}
	p.y++
	if x < 0 {
		return nil, nil
	}
	return p, func() int { return p.x }
}

func main() {
	if build(3, false) != 7 || global != nil || build(5, true) != 11 || global.x != 5 || global.y != 6 {
		panic("publish")
	}
	if filter(-4) != nil || *filter(3) != (point{5, 3}) || local(7) != -7 {
		panic("fields")
	}
	if a, b := pair(8, false); a != nil || b != nil {
		panic("skip pair")
	}
	if a, b := pair(8, true); a == b || *a != (point{10, 9}) || *b != (point{9, 8}) {
		panic("pair")
	}
	order = 0
	if p, v := effects(true, 2); p != nil || v != 12 || order != 12 {
		panic("skipped")
	}
	order = 0
	if p, v := effects(false, 2); *p != (point{12, 1}) || v != 1 || order != 12 {
		panic("first return")
	}
	order = 0
	if p, v := effects(false, 3); *p != (point{13, 2}) || v != 13 || order != 13 {
		panic("second return")
	}
	checkPanic()
	if b := boxed(5, true); b.text != "hello" || *b.ptr != 6 || boxed(4, false) != nil {
		panic("pointer")
	}
	if alias(1).x != 2 || mutate(2, true) != 3 || mutateTail(4, true) != 6 {
		panic("alias")
	}
	if a, b := shared(3); a != b {
		panic("identity")
	}
	p, get := captured(4)
	p.x = 9
	if get() != 9 {
		panic("capture")
	}
}
