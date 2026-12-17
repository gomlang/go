// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"strings"
)

//go:noinline
func checksum(b []byte) int {
	s := string(b)
	sum := 0
	for i := 0; i < len(s); i++ {
		sum += int(s[i])
	}
	return sum
}

//go:noinline
func runes(b []byte) int {
	s := string(b)
	sum := 0
	for _, r := range s {
		sum += int(r)
	}
	return sum
}

//go:noinline
func equal(b []byte, want string) bool {
	s := string(b)
	return s == want
}

//go:noinline
func clone(b []byte) []byte {
	s := string(b)
	return []byte(s)
}

//go:noinline
func snapshot(b, alias []byte) byte {
	s := string(b)
	alias[0]++
	return s[0]
}

//go:noinline
func change(b []byte) { b[0]++ }

//go:noinline
func acrossCall(b []byte) byte {
	s := string(b)
	change(b)
	return s[0]
}

//go:noinline
func escape(b []byte) string { s := string(b); return s }

//go:noinline
func match(s, want string) bool {
	for _, field := range strings.Split(s, ",") {
		if field == want {
			return true
		}
	}
	return false
}

//go:noinline
func indexed(s string) []string {
	var a []string
outer:
	for i, field := range strings.Split(s, ",") {
		s = "new value"
		if field == "skip" {
			continue outer
		}
		if field == "stop" {
			break outer
		}
		a = append(a, fmt.Sprintf("%d=%s", i, field))
	}
	return a
}

//go:noinline
func two(s string) (string, string) {
	parts := strings.Split(s, ",")
	s = "changed"
	if len(parts) != 2 {
		return "bad", "bad"
	}
	return parts[0], parts[1]
}

//go:noinline
func second(s string) string { return strings.Split(s, ",")[1] }

//go:noinline
func size(s string) int { return len(strings.Split(s, ",")) }

//go:noinline
func address(s string) *string {
	parts := strings.Split(s, ",")
	return &parts[0]
}

//go:noinline
func mutate(s string) string {
	parts := strings.Split(s, ",")
	parts[0] = "changed"
	return parts[0]
}

//go:noinline
func keep(s string) []string { return strings.Split(s, ",") }

//go:noinline
func unicodeFields(s string) int {
	n := 0
	for _, x := range strings.Split(s, "") {
		n += len(x) + 1
	}
	return n
}

//go:noinline
func multiple(s string) string { return strings.Split(s, "::")[0] }

//go:noinline
func repeated(s string, n int) int {
	parts := strings.Split(s, ",")
	sum := 0
	for i := 0; i < n; i++ {
		sum += len(parts[0])
	}
	return sum
}

//go:noinline
func data(s string, calls *int) string {
	*calls++
	return s
}

//go:noinline
func once(s string) int {
	calls := 0
	for _, p := range strings.Split(data(s, &calls), ",") {
		if p == "stop" {
			break
		}
	}
	return calls
}

func result(f func(string) string, s string) (out string) {
	defer func() {
		if p := recover(); p != nil {
			out = fmt.Sprint(p)
		}
	}()
	return f(s)
}

func main() {
	testSink()
	inputs := []string{"", ",", "a,", ",b", ",,", "x,y", "ab,cd,ef", "a::b", "skip,a,stop,skip", "中,\xff,\x00", "\xc0\x80", strings.Repeat("hi,", 1000)}
	for _, n := range []int{1, 31, 32, 33, 64, 4096} {
		inputs = append(inputs, strings.Repeat("z", n))
	}
	for _, s := range inputs {
		parts := keep(s)
		if size(s) != len(parts) || once(s) != 1 || mutate(s) != "changed" || multiple(s) != strings.SplitN(s, "::", 2)[0] {
			panic("split")
		}
		var want []string
		for i, p := range parts {
			if p == "skip" {
				continue
			}
			if p == "stop" {
				break
			}
			want = append(want, fmt.Sprintf("%d=%s", i, p))
		}
		if fmt.Sprint(indexed(s)) != fmt.Sprint(want) {
			panic("index")
		}
		if repeated(s, 4) != 4*len(parts[0]) {
			panic("repeat")
		}
		if unicodeFields(s) != len(s)+len(strings.Split(s, "")) {
			panic("unicode")
		}
		for _, q := range []string{"", "a", "hi", "stop", "\xff", "中", "not present"} {
			found := false
			for _, p := range parts {
				found = found || p == q
			}
			if match(s, q) != found {
				panic("match")
			}
		}
		ptr := address(s)
		if *ptr != parts[0] {
			panic("address")
		}
		*ptr = "other"
		first, last := two(s)
		if len(parts) == 2 {
			if first != parts[0] || last != parts[1] {
				panic("pair")
			}
		} else if first != "bad" || last != "bad" {
			panic("length")
		}
		if result(second, s) != result(func(x string) string { return keep(x)[1] }, s) {
			panic("bounds")
		}
		b := []byte(s)
		sum, rs := 0, 0
		for _, c := range b {
			sum += int(c)
		}
		for _, r := range s {
			rs += int(r)
		}
		if checksum(b) != sum || runes(b) != rs || !equal(b, s) || equal(b, s+"!") {
			panic("borrow")
		}
		copy := clone(b)
		if string(copy) != s || copy == nil {
			panic("clone")
		}
		if len(b) > 0 {
			saved := escape(b)
			copy[0]++
			if b[0] != s[0] || snapshot(b, b) != s[0] || acrossCall(b) != s[0]+1 || saved != s {
				panic("mutation")
			}
		}
	}
}

//go:noinline
func less(b []byte, other string) bool {
	s := string(b)
	return s < other
}

type resultObject struct {
	key  int
	text string
	next *resultObject
}

//go:noinline
func buildObject(in []int, ok bool) *resultObject {
	p := &resultObject{}
	if len(in) == 0 {
		return nil
	}
	if !ok {
		return nil
	}
	p.key = in[0]
	return p
}

//go:noinline
func keepPositive(xs []int) (out []*int) {
	for _, x := range xs {
		p := new(int)
		if x <= 0 {
			continue
		}
		*p = x
		out = append(out, p)
	}
	return
}

//go:noinline
func pair(ok bool) *resultObject {
	x := new(resultObject)
	y := &resultObject{}
	if !ok {
		return nil
	}
	x.next = y
	return x
}

//go:noinline
func publish(p *resultObject) bool { p.key = 17; return true }

//go:noinline
func observed(ok bool) *resultObject {
	p := &resultObject{}
	if !publish(p) || !ok {
		return nil
	}
	return p
}

//go:noinline
func reassigned(q *resultObject, stop bool) *resultObject {
	p := new(resultObject)
	if q != nil {
		p = q
	}
	if stop {
		return nil
	}
	return p
}

//go:noinline
func earlyUse(skip bool) *resultObject {
	p := &resultObject{}
	if skip {
		return p
	}
	p.key = 1
	return p
}

func testSink() {
	in := []int{7}
	if buildObject(nil, true) != nil || buildObject(in, false) != nil || buildObject(in, true).key != 7 {
		panic("guards")
	}
	vals := keepPositive([]int{-1, 3, 0, 4, -2})
	if len(vals) != 2 || *vals[0] != 3 || *vals[1] != 4 || vals[0] == vals[1] {
		panic("loop objects")
	}
	x := pair(true)
	if x.next == nil || x.next == x || pair(false) != nil {
		panic("pair")
	}
	if observed(true).key != 17 || observed(false) != nil || reassigned(x, false) != x || reassigned(nil, false) == nil || earlyUse(true).key != 0 || earlyUse(false).key != 1 {
		panic("observable object")
	}
	if !less([]byte("foo"), "goo") || less([]byte("abc"), "abc") {
		panic("compare")
	}
}
