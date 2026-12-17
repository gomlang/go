// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Exercise the full SSA pipeline, including calls and target lowering.
// Emit deterministic observations for the native and GoML builds.
package main

import (
	"math"
	"math/bits"
	"sync/atomic"
)

type state struct {
	words [16]uint32
	name  string
	parts []uint32
}
type transform interface{ apply(uint64) uint64 }

func (s *state) apply(x uint64) uint64 {
	hi, lo := bits.Mul64(x, 0x9e3779b97f4a7c15)
	i := hi & 15
	atomic.AddUint32(&s.words[i], uint32(lo))
	return hi ^ bits.RotateLeft64(lo, int(i))
}

//go:noinline
func indirect(t transform, f func(uint64) uint64, x uint64) (uint64, uint64) {
	a := t.apply(x)
	return a, f(a)
}

//go:noinline
func selectWord(x uint32, y uint64) uint64 {
	switch x & 15 {
	case 0:
		return y + 1
	case 1:
		return y - 7
	case 2:
		return y * 9
	case 3:
		return y / 17
	case 4:
		return y % 31
	case 5:
		return y >> 35
	case 6:
		return uint64(bits.LeadingZeros64(y))
	case 7:
		return uint64(bits.OnesCount64(y))
	case 8:
		return bits.ReverseBytes64(y)
	case 9:
		return ^y
	case 10:
		return bits.Reverse64(y)
	default:
		return y
	}
}

//go:noinline
func guarded(s *state, k int, z uint32) (result uint32, reached int) {
	defer func() {
		if recover() != nil {
			result = 0xfeedface
		}
	}()
	s.parts[0] = z
	reached = 1
	p := &s.parts[k]
	reached = 2
	if k == 1 {
		p = nil
	}
	v := *p
	reached = 3
	result = v / uint32(k)
	reached = 4
	return
}

func main() {
	s := &state{name: "ssa"}
	s.parts = s.words[2:14]
	x := uint64(0xc001d00d)
	ch := make(chan uint64)
	for i := range 64 {
		k := uint64(i + 1)
		a, b := indirect(s, func(y uint64) uint64 { return y ^ k }, x)
		go func() { ch <- selectWord(uint32(i), b) }()
		x = <-ch
		r, stage := guarded(s, i%16-2, uint32(a))
		atomic.CompareAndSwapUint32(&s.words[0], s.words[0], r)
		copy(s.parts[1:], s.parts[:5])
		clear(s.parts[8:])
		f := complex(float64(int64(x)), math.Sqrt(float64(k)))
		g := f / complex(float64(k), 2)
		s.name = s.name[1:] + string(byte('a'+i%26))
		println(i, a, x, stage, r, s.name, math.Float64bits(real(g)), math.Float64bits(imag(g)))
		for _, word := range s.words {
			print(word, " ")
		}
		println()
	}
}
