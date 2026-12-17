// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.simd && amd64

package archsimd

import "testing"

// Keep the load in the same function as the ternary operation so that
// the backend can select VPTERNLOG with a memory operand.

//go:noinline
func ternLoad32(x, y Int32x4, z *Int32x4) Int32x4 {
	return x.tern(0x27, y, *z)
}

//go:noinline
func ternLoad64(x, y Int64x8, z *[2]Int64x8) Int64x8 {
	return x.tern(0x96, y, z[1])
}

func TestTernLoad(t *testing.T) {
	if !X86.AVX512() {
		t.Skip("requires AVX512")
	}
	a := LoadInt32x4Slice([]int32{0, 0, 1, 1})
	b := LoadInt32x4Slice([]int32{0, 1, 0, 1})
	c := LoadInt32x4Slice([]int32{0, 0, 1, 1})
	var r [4]int32
	ternLoad32(a, b, &c).StoreSlice(r[:])
	// The lookup indices are 0, 2, 5, 7. All higher bits select bit zero.
	if r != [4]int32{-1, -1, -1, -2} {
		t.Errorf("VPTERNLOGD result %v", r)
	}
	x := LoadInt64x8Slice([]int64{0, 0, 0, 0, 1, 1, 1, 1})
	y := LoadInt64x8Slice([]int64{0, 0, 1, 1, 0, 0, 1, 1})
	z := [2]Int64x8{1: LoadInt64x8Slice([]int64{0, 1, 0, 1, 0, 1, 0, 1})}
	var got [8]int64
	ternLoad64(x, y, &z).StoreSlice(got[:])
	if got != [8]int64{0, 1, 1, 0, 1, 0, 0, 1} {
		t.Errorf("VPTERNLOGQ result %v", got)
	}
}
