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

func publish(p *point) {
	global = p
	p.x += 7
}

func process(x int, save bool) int {
	p := &point{x: x, y: x + 1}
	if x > 0 {
		p.x *= 2
	}
	if save {
		publish(p)
	}
	return p.x + p.y
}

func merged(x int, save bool) int {
	p := &point{x, x + 1}
	if !save {
		p.x += 2
	} else {
		p.y *= 2
		publish(p)
		p.y += global.x
	}
	p.x, p.y = p.y, p.x
	global.y += 2
	return p.x + p.y
}

type envelope struct {
	pos point
	id  int
}

var saved *envelope

func nested(x int, save bool) int {
	p := &envelope{pos: point{x, x + 1}, id: x * 3}
	if x > 0 {
		p.pos.x++
	}
	if save {
		saved = p
		saved.pos.y += 2
	}
	return p.pos.x + p.pos.y + p.id
}

func reenter(x int, save bool) int {
	p := new(point)
	p.x = x
	if save {
		publish(p)
		if x > 0 {
			reenter(0, true)
		}
		p.y++
	}
	return p.x + p.y
}

func retry(x int, save bool) int {
	p := &point{x: x}
again:
	if save {
		publish(p)
		save = false
		goto again
	}
	return p.x
}

func twice(x int, save bool) int {
	p := &point{x: x}
	if x > 0 {
		publish(p)
	}
	if save {
		publish(p)
	}
	return p.x
}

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
	original := global
	if process(4, false) != 13 || process(-2, false) != -3 || global != original {
		panic("virtual fields")
	}
	if process(4, true) != 20 || *global != (point{15, 5}) || process(-2, true) != 4 || *global != (point{5, -1}) {
		panic("published fields")
	}
	if merged(3, true) != 30 || *global != (point{18, 12}) || merged(3, false) != 9 || *global != (point{18, 14}) {
		panic("merged writes")
	}
	if nested(3, false) != 17 || saved != nil || nested(3, true) != 19 || *saved != (envelope{point{4, 6}, 9}) {
		panic("nested fields")
	}
	if reenter(3, false) != 3 || reenter(3, true) != 11 || *global != (point{7, 1}) {
		panic("reentrant publication")
	}
	if retry(3, true) != 10 || global.x != 10 {
		panic("publication back edge")
	}
	if twice(3, true) != 17 || global.x != 17 {
		panic("multiple publications")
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
