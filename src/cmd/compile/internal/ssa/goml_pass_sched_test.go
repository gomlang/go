// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"testing"
)

func TestGoMLPassSchedule(t *testing.T) {
	c := testConfig(t)
	i, p := c.config.Types.Int64, c.config.Types.Uintptr
	checkGoMLPlacement(t, c, "schedule", schedule,
		Bloc("entry",
			Valu("store", OpAMD64MOVQstore, types.TypeMem, 0, nil, "check", "x", "m"),
			Valu("load", OpAMD64MOVQload, i, 0, nil, "check", "m"),
			Valu("x", OpAMD64MOVQconst, i, 3, nil),
			Valu("check", OpAMD64LoweredNilCheck, p, 0, nil, "anchor", "m"),
			Valu("anchor", OpSPanchored, p, 0, nil, "sp", "m"),
			Valu("sp", OpSP, p, 0, nil), Valu("m", OpInitMem, types.TypeMem, 0, nil), Exit("store")))
}

func TestGoMLPassSchedFlags(t *testing.T) {
	c := testConfig(t)
	i, p := c.config.Types.Int64, c.config.Types.Uintptr
	// The second comparison clobbers the first. Reissuing the first
	// requires splitting its load at the original memory position.
	checkGoMLPlacement(t, c, "flagalloc", flagalloc,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("sp", OpSP, p, 0, nil),
			Valu("x", OpAMD64MOVQconst, i, 1, nil),
			Valu("first", OpAMD64CMPQconstload, types.TypeFlags, int64(makeValAndOff(1, 8)), nil, "sp", "m"),
			Valu("second", OpAMD64CMPQconst, types.TypeFlags, 2, nil, "x"),
			Valu("value", OpAMD64SETEQ, c.config.Types.Bool, 0, nil, "second"),
			Eq("first", "yes", "no")),
		Bloc("yes", Exit("m")), Bloc("no", Exit("m")))
}

func TestGoMLPassSchedNil(t *testing.T) {
	c := testConfig(t)
	i, p := c.config.Types.Int64, c.config.Types.BytePtr
	checkGoMLPlacement(t, c, "nilcheckelim", nilcheckelim,
		Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("p", OpArg, p, 0, nil),
			Valu("cond", OpIsNonNil, c.config.Types.Bool, 0, nil, "p"), If("cond", "yes", "no")),
		Bloc("yes", Valu("redundant", OpNilCheck, p, 0, nil, "p", "m"), Exit("m")),
		Bloc("no", Valu("needed", OpNilCheck, p, 0, nil, "p", "m"), Exit("m")))
	// The store faults in the zero page even on AIX, where a load may
	// succeed. The next load's offset is just outside that page.
	checkGoMLPlacement(t, c, "late nilcheck", nilcheckelim2,
		Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpArg, p, 0, nil), Valu("q", OpArg, p, 0, nil),
			Valu("a", OpAMD64LoweredNilCheck, types.TypeVoid, 0, nil, "p", "m"),
			Valu("x", OpAMD64MOVQstoreconst, types.TypeMem, int64(makeValAndOff(1, minZeroPage-1)), nil, "p", "m"),
			Valu("b", OpAMD64LoweredNilCheck, types.TypeVoid, 0, nil, "q", "x"),
			Valu("y", OpAMD64MOVQload, i, minZeroPage, nil, "q", "x"), Exit("x")))
}
