// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"math"
	"testing"
)

// Compare after every transition, including the order of live definitions,
// use counts and debug names. Later passes can mask an earlier discrepancy.
func checkRewritePasses(t *testing.T, build func() fun, names ...string) fun {
	t.Helper()
	a, b := build(), build()
	h := &GoMLHost{f: b.f}
	for _, name := range names {
		var current pass
		for _, p := range passes {
			if p.name == name {
				current = p
				break
			}
		}
		if current.fn == nil {
			t.Fatalf("unknown pass %s", name)
		}
		a.f.pass, b.f.pass = &current, &current
		current.fn(a.f)
		h.IndexGraph()
		goMLRunPass(h, name)
		if a.f.String() != b.f.String() || a.f.maxCPUFeatures != b.f.maxCPUFeatures {
			t.Fatalf("after %s\nnative:\n%s\nGoML:\n%s", name, a.f, b.f)
		}
		for i, x := range a.f.Blocks {
			y := b.f.Blocks[i]
			if x.CPUfeatures != y.CPUfeatures || len(x.Values) != len(y.Values) {
				t.Fatalf("%s: mismatched block %s", name, x)
			}
			for j, v := range x.Values {
				w := y.Values[j]
				if v.ID != w.ID || v.Op != w.Op || v.Uses != w.Uses || v.Pos != w.Pos || v.InCache != w.InCache {
					t.Fatalf("%s: mismatched value %s / %s", name, v.LongString(), w.LongString())
				}
			}
		}
	}
	return b
}

func TestGoMLRewritePipeline(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	build := func() fun {
		return c.Fun("entry", Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpArg, i, 0, nil),
			Valu("three", OpConst64, i, 3, nil),
			Valu("a", OpCopy, i, 0, nil, "x"),
			Valu("b", OpCopy, i, 0, nil, "a"),
			Valu("unused", OpAdd64, i, 0, nil, "three", "three"),
			Valu("dead", OpNeg64, i, 0, nil, "unused"),
			Valu("quotient", OpDiv64u, i, 0, nil, "b", "three"),
			Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "quotient", "m"),
			Ret("res")))
	}
	checkRewritePasses(t, build, "opt", "divisible", "divmod", "middle opt", "late opt", "lower", "late lower", "checkLower")
}

func TestGoMLRewriteCopies(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	build := func() fun {
		f := c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("x", OpArg, i, 0, nil),
				Valu("a", OpCopy, i, 0, nil, "x"), Valu("b", OpCopy, i, 0, nil, "a"),
				Valu("condition", OpArg, c.config.Types.Bool, 0, nil), Goto("loop")),
			Bloc("loop", Valu("merge", OpPhi, i, 0, nil, "b", "merge"),
				Valu("branch", OpCopy, c.config.Types.Bool, 0, nil, "condition"), If("branch", "loop", "exit")),
			Bloc("exit", Exit("m")),
			Bloc("unreachable", Valu("use", OpCopy, i, 0, nil, "c1"), Valu("c1", OpCopy, i, 0, nil, "c2"),
				Valu("c2", OpCopy, i, 0, nil, "c1"), Goto("unreachable")))
		slot := &LocalSlot{N: c.Temp(i), Type: i}
		f.f.Names = []*LocalSlot{slot}
		f.f.NamedValues[*slot] = []*Value{f.values["merge"]}
		return f
	}
	got := checkRewritePasses(t, build, "early phielim and copyelim", "late phielim and copyelim")
	if got.f.NamedValues[*got.f.Names[0]][0] != got.values["x"] || got.values["c2"].Op != OpUnknown {
		t.Fatal("failed to redirect a debug name or break the unreachable cycle")
	}
}

func TestGoMLRewriteDecompose(t *testing.T) {
	c := testConfig(t)
	elem := types.Types[types.TSTRING]
	array := types.NewArray(elem, 1)
	types.CalcSize(array)
	build := func() fun {
		f := c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("ptr", OpArg, c.config.Types.BytePtr, 0, nil),
				Valu("length", OpArg, c.config.Types.Int, 0, nil),
				Valu("str", OpStringMake, elem, 0, nil, "ptr", "length"),
				Valu("whole", OpArrayMake1, array, 0, nil, "str"),
				Valu("cond", OpArg, c.config.Types.Bool, 0, nil), If("cond", "join", "join")),
			Bloc("join", Valu("phi", OpPhi, array, 0, nil, "whole", "whole"),
				Valu("text", OpArraySelect, elem, 0, nil, "phi"),
				Valu("n", OpStringLen, c.config.Types.Int, 0, nil, "text"),
				Valu("res", OpMakeResult, types.NewResults([]*types.Type{c.config.Types.Int, types.TypeMem}), 0, nil, "n", "m"),
				Ret("res")))
		slot := &LocalSlot{N: c.Temp(array), Type: array}
		f.f.Names = []*LocalSlot{slot}
		f.f.NamedValues[*slot] = []*Value{f.values["whole"], f.values["phi"]}
		return f
	}
	checkRewritePasses(t, build, "decompose user", "decompose builtin")
}

func TestGoMLRewriteSoftfloat(t *testing.T) {
	c := testConfig(t)
	c.config.SoftFloat = true
	single, double := c.config.Types.Float32, c.config.Types.Float64
	build := func() fun {
		return c.Fun("entry", Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("a", OpConst32F, single, int64(math.Float64bits(-1.25)), nil),
			Valu("b", OpArg, double, 0, nil),
			Valu("x", OpNeg32F, single, 0, nil, "a"),
			Valu("y", OpNeg64F, double, 0, nil, "b"),
			Valu("round", OpRound64F, double, 0, nil, "y"), Exit("m")))
	}
	checkRewritePasses(t, build, "softfloat")
}

// A target with 32-bit registers needs a second decomposition after
// softfloat introduces a 64-bit integer and the sign-bit constant.
func TestGoMLRewriteSoftfloatNarrowRegisters(t *testing.T) {
	c := testConfig(t)
	c.config.SoftFloat = true
	c.config.RegSize = 4
	d := c.config.Types.Float64
	build := func() fun {
		return c.Fun("entry", Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("a", OpConst64F, d, int64(math.Float64bits(1.5)), nil),
			Valu("neg", OpNeg64F, d, 0, nil, "a"),
			Valu("round", OpRound64F, d, 0, nil, "neg"),
			Valu("res", OpMakeResult, types.NewResults([]*types.Type{d, types.TypeMem}), 0, nil, "round", "m"),
			Ret("res")))
	}
	checkRewritePasses(t, build, "softfloat")
}
