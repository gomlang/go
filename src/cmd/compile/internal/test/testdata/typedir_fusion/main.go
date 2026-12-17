// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

//go:noinline
func sumIndex(x []int) int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = x[i]*2 + 3
	}
	var s int
	for i := range tmp {
		s += tmp[i]
	}
	return s
}

//go:noinline
func sumRange(x []int) int {
	tmp := make([]int, len(x))
	for i, v := range x {
		tmp[i] = v*2 + 3
	}
	s := 0
	for _, v := range tmp {
		s += v
	}
	return s
}

//go:noinline
func subtract(x []int) int {
	tmp := make([]int, len(x))
	for i := 0; i < len(x); i++ {
		tmp[i] = x[i]*2 + 3
	}
	s := 7
	for i := 0; i < len(tmp); i++ {
		s -= tmp[i]
	}
	return s
}

//go:noinline
func mapTwice(x []int) []int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = x[i] + 2
	}
	y := make([]int, len(tmp))
	for i := range tmp {
		y[i] = tmp[i] * 3
	}
	return y
}

//go:noinline
func mix(x []uint32) uint32 {
	tmp := make([]uint32, len(x))
	for i := range x {
		tmp[i] = x[i] ^ 0xf00d
	}
	s := uint32(5)
	for _, v := range tmp {
		s ^= v * 3
	}
	return s
}

// Each index-only range may use any of the equal lengths.
func equalLengths(x []int) []int {
	tmp := make([]int, len(x))
	for i := range tmp {
		tmp[i] = x[i] + 2
	}
	y := make([]int, len(x))
	for i := range y {
		y[i] = tmp[i] * 3
	}
	return y
}

// Equal lengths alone do not justify substituting a range value.
func otherValues(x []int) int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = x[i] + 2
	}
	s := 0
	for _, v := range x {
		s += v
	}
	return s
}

// A later read, even in a conditional, keeps the temporary live.
func reuse(x []int) int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = x[i] + 1
	}
	s := 0
	for i := range tmp {
		s += tmp[i]
	}
	if len(x) != 0 {
		s += tmp[0]
	}
	return s
}

func reverse(x []int) []int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = x[i] + 2
	}
	y := make([]int, len(tmp))
	for i := range tmp {
		y[i] = tmp[len(tmp)-1-i] * 3
	}
	return y
}

func stride(x []int) int {
	tmp := make([]int, len(x))
	for i := 0; i < len(x); i += 2 {
		tmp[i] = x[i]
	}
	s := 0
	for i := range tmp {
		s += tmp[i]
	}
	return s
}

func differentBound(x, other []int) int {
	tmp := make([]int, len(x))
	for i := range other {
		tmp[i] = x[i]
	}
	s := 0
	for i := range tmp {
		s += tmp[i]
	}
	return s
}

var calls int

//go:noinline
func tick(x int) int {
	calls++
	return x
}

func effects(x []int) int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = tick(x[i])
	}
	s := 0
	for i := range tmp {
		s += tmp[i]
	}
	return s
}

func canPanic(x []int) int {
	tmp := make([]int, len(x))
	for i := range x {
		tmp[i] = 10 / x[i]
	}
	s := 0
	for i := range tmp {
		s += tmp[i]
	}
	return s
}

func main() {
	for _, n := range []int{0, 1, 3, 4, 5, 8, 9, 4096} {
		x := make([]int, n)
		var sum, even, raw int
		for i := range x {
			x[i] = (i - 7) * 123456789
			sum += x[i]*2 + 3
			raw += x[i]
			if i%2 == 0 {
				even += x[i]
			}
		}
		if sumIndex(x) != sum || sumRange(x) != sum || subtract(x) != 7-sum {
			panic("reduction")
		}
		y, z, w := mapTwice(x), reverse(x), equalLengths(x)
		if y == nil || len(y) != n || cap(y) != n {
			panic("result slice")
		}
		for i, v := range x {
			if y[i] != (v+2)*3 || z[n-1-i] != y[i] || w[i] != y[i] || v != (i-7)*123456789 {
				panic("mapping")
			}
		}
		want := raw + n
		if n != 0 {
			want += x[0] + 1
		}
		calls = 0
		if reuse(x) != want || stride(x) != even || differentBound(x, nil) != 0 || otherValues(x) != raw {
			panic("unexpected fusion")
		}
		if effects(x) != raw || calls != n {
			panic("lost side effect")
		}
	}
	x := []uint32{0, 1, 2, 0xffffffff, 0x80000000, 77, 9, 10, 43}
	want := uint32(5)
	for _, v := range x {
		want ^= (v ^ 0xf00d) * 3
	}
	if mix(x) != want || sumRange(nil) != 0 || mapTwice(nil) == nil {
		panic("unsigned or nil")
	}
	defer func() {
		if recover() == nil {
			panic("missing divide by zero")
		}
	}()
	canPanic([]int{1, 0})
}
