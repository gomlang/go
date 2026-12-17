// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"testing"
)

func TestGoMLPairARM64(t *testing.T) {
	c := testConfigARM64(t)
	i, ptr := c.config.Types.Int64, c.config.Types.Uintptr
	s, u := &obj.LSym{Name: "s"}, &obj.LSym{Name: "u"}
	checkGoMLPlacement(t, c, "pair", pair,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpSP, ptr, 0, nil),
			// Interleaved symbols exercise ordering and tuple projection.
			Valu("a", OpARM64MOVDload, i, 8, s, "p", "m"),
			Valu("b", OpARM64MOVDload, i, 0, u, "p", "m"),
			Valu("c", OpARM64MOVDload, i, 0, s, "p", "m"),
			Valu("d", OpARM64MOVDload, i, 8, u, "p", "m"),
			// Pair in both orders across a disjoint store. A byte
			// overwrite at 48 prevents combining the final two words.
			Valu("s0", OpARM64MOVDstore, types.TypeMem, 8, nil, "p", "a", "m"),
			Valu("s1", OpARM64MOVDstore, types.TypeMem, 32, nil, "p", "b", "s0"),
			Valu("s2", OpARM64MOVDstore, types.TypeMem, 0, nil, "p", "c", "s1"),
			Valu("s3", OpARM64MOVDstore, types.TypeMem, 40, nil, "p", "d", "s2"),
			Valu("s4", OpARM64MOVDstore, types.TypeMem, 48, nil, "p", "b", "s3"),
			Valu("s5", OpARM64MOVBstore, types.TypeMem, 48, nil, "p", "a", "s4"),
			Valu("s6", OpARM64MOVDstore, types.TypeMem, 56, nil, "p", "c", "s5"),
			Exit("s6")))
}

func TestGoMLAddressAMD64(t *testing.T) {
	c := testConfig(t)
	i, ptr := c.config.Types.Int64, c.config.Types.Uintptr
	s := &obj.LSym{Name: "s"}
	checkGoMLPlacement(t, c, "addressing modes", addressingModes,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpSP, ptr, 0, nil),
			Valu("x", OpAMD64MOVQconst, i, 3, nil),
			Valu("addr", OpAMD64LEAQ8, ptr, 24, s, "p", "x"),
			Valu("sum", OpAMD64ADDQload, i, -8, nil, "x", "addr", "m"),
			Valu("twoSymbols", OpAMD64MOVQload, i, 0, s, "addr", "m"),
			Valu("overflow", OpAMD64MOVQload, i, 1<<31-1, nil, "addr", "m"),
			Valu("flags", OpAMD64CMPQconstload, types.TypeFlags, int64(makeValAndOff(3, 9)), nil, "addr", "m"),
			Valu("store", OpAMD64MOVQstoreconst, types.TypeMem, int64(makeValAndOff(-7, -15)), nil, "addr", "m"),
			Exit("store")))
}

func TestGoMLAddressS390X(t *testing.T) {
	c := testConfigS390X(t)
	i, ptr := c.config.Types.Int64, c.config.Types.Uintptr
	checkGoMLPlacement(t, c, "addressing modes", addressingModes,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpSP, ptr, 0, nil),
			Valu("x", OpS390XMOVDconst, i, 3, nil),
			Valu("addr", OpS390XMOVDaddridx, ptr, 1, nil, "p", "x"),
			Valu("last", OpS390XMOVDload, i, 1<<19-2, nil, "addr", "m"),
			Valu("overflow", OpS390XMOVDload, i, 1<<19-1, nil, "addr", "m"),
			Exit("m")))
}
