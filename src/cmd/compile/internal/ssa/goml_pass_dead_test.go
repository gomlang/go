// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"testing"
)

// A discarded branch feeds both a phi and a debug name. Removing it
// rewrites the surviving phi to a copy before the name list is deduplicated.
func TestGoMLPassDeadcode(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	slot := &LocalSlot{N: c.Temp(i), Type: i}
	build := func() fun {
		fn := c.Fun("entry",
			Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpConst64, i, 7, nil), ctrl{BlockFirst, "", []string{"join", "discard"}}),
			Bloc("discard", Valu("y", OpConst64, i, 3, nil), Goto("join")),
			Bloc("join", Valu("p", OpPhi, i, 0, nil, "x", "y"),
				Valu("ret", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "p", "mem"), Ret("ret")))
		fn.f.Names = append(fn.f.Names, slot)
		fn.f.NamedValues[*slot] = []*Value{fn.values["y"], fn.values["p"], fn.values["x"]}
		return fn
	}
	want, got := build(), build()
	deadcode(want.f)
	h := &GoMLHost{f: got.f, step: "generic deadcode"}
	h.IndexGraph()
	goMLRunPass(h, h.step)
	CheckFunc(got.f)
	if !bytes.Equal(goMLPassHash(want.f), goMLPassHash(got.f)) || len(got.f.Blocks) != 2 || len(got.f.NamedValues[*slot]) != 1 {
		t.Fatalf("deadcode differs\nGoML:\n%s\nGo:\n%s", got.f, want.f)
	}
	for x, y := want.f.freeValues, got.f.freeValues; x != nil || y != nil; x, y = x.argstorage[0], y.argstorage[0] {
		if x == nil || y == nil || x.ID != y.ID {
			t.Fatal("value free lists differ")
		}
	}
}

func TestGoMLPassDeadAuto(t *testing.T) {
	c := testConfig(t)
	i, p := c.config.Types.Int64, c.config.Types.Uintptr
	a, b, d := c.Temp(i), c.Temp(i), c.Temp(i)
	// B's VarLive protects A through the move. Only D may disappear.
	checkGoMLPlacement(t, c, "dead auto elim", elimDeadAutosGeneric,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("sp", OpSP, p, 0, nil),
			Valu("a", OpLocalAddr, p, 0, a, "sp", "m"), Valu("b", OpLocalAddr, p, 0, b, "sp", "m"),
			Valu("d", OpLocalAddr, p, 0, d, "sp", "m"),
			Valu("write", OpZero, types.TypeMem, 8, i, "a", "m"),
			Valu("move", OpMove, types.TypeMem, 8, i, "b", "a", "write"),
			Valu("unused", OpZero, types.TypeMem, 8, i, "d", "move"),
			Valu("keep", OpVarLive, types.TypeMem, 0, b, "unused"), Exit("keep")))
	checkGoMLPlacement(t, c, "elim unread autos", elimUnreadAutos,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("sp", OpSP, p, 0, nil),
			Valu("x", OpAMD64MOVQconst, i, 42, nil),
			Valu("write", OpAMD64MOVQstore, types.TypeMem, 0, a, "sp", "x", "m"),
			Valu("load", OpAMD64MOVQload, i, 0, a, "sp", "write"),
			Valu("unused", OpAMD64MOVQstore, types.TypeMem, 0, b, "sp", "load", "write"), Exit("unused")))
}

func TestGoMLPassDeadStore(t *testing.T) {
	c := testConfig(t)
	i, p := c.config.Types.Int32, c.config.Types.Uintptr
	name := c.Temp(c.config.Types.Int64)
	// Two separately computed addresses of the same local and two
	// adjacent half-width writes jointly shadow the initial zero.
	checkGoMLPlacement(t, c, "dse", dse,
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("sp", OpSP, p, 0, nil),
			Valu("p", OpLocalAddr, p, 0, name, "sp", "m"),
			Valu("zero", OpZero, types.TypeMem, 8, name.Type(), "p", "m"),
			Valu("q", OpLocalAddr, p, 0, name, "sp", "zero"),
			Valu("r", OpOffPtr, p, 4, nil, "q"), Valu("x", OpConst32, i, 7, nil),
			Valu("hi", OpStore, types.TypeMem, 0, i, "r", "x", "lo"),
			Valu("lo", OpStore, types.TypeMem, 0, i, "q", "x", "zero"), Exit("hi")))
}
