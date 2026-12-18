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

func TestGoMLRewriteNestedChoices(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	for order := range 8 {
		build := func() fun {
			pair := func(bit int, x, y string) []string {
				if order&bit != 0 {
					return []string{y, x}
				}
				return []string{x, y}
			}
			return c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArg, i, 0, nil), Valu("y", OpArg, i, 0, nil), Valu("z", OpArg, i, 0, nil),
				Valu("a", OpMul64, i, 0, nil, pair(1, "x", "y")...),
				Valu("b", OpMul64, i, 0, nil, pair(2, "x", "z")...),
				Valu("sum", OpAdd64, i, 0, nil, pair(4, "a", "b")...),
				Valu("ret", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "sum", "m"), Ret("ret")))
		}
		f := checkRewritePasses(t, build, "opt")
		sum := f.values["sum"]
		if sum.Op != OpMul64 || sum.Args[0] != f.values["x"] || sum.Args[1].Op != OpAdd64 {
			t.Fatalf("order %d did not factor the shared operand: %s", order, sum.LongString())
		}
	}
}

func TestGoMLRewriteNamedResult(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	build := func() fun {
		return c.Fun("entry", Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpArg, c.config.Types.Float32, 0, nil),
			Valu("convert", OpCvt32Fto32, i, 0, nil, "x"),
			Valu("ret", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "convert", "m"), Ret("ret")))
	}
	f := checkRewritePasses(t, build, "lower")
	v := f.values["convert"]
	if v.Op != OpAMD64XORL || v.Args[0].Op != OpAMD64CVTTSS2SL || v.Args[0].Uses != 2 || v.Args[1].Args[0].Args[0] != v.Args[0] {
		t.Fatalf("lost shared converted value: %s", f.f)
	}
}

func TestGoMLRewriteBlock(t *testing.T) {
	c := testConfig(t)
	build := func() fun {
		return c.Fun("entry", Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("cond", OpArg, c.config.Types.Bool, 0, nil),
			Valu("not", OpNot, c.config.Types.Bool, 0, nil, "cond"), If("not", "left", "right")),
			Bloc("left", Exit("m")), Bloc("right", Exit("m")))
	}
	f := checkRewritePasses(t, build, "opt")
	b := f.f.Entry
	if b.Controls[0] != f.values["cond"] || b.Succs[0].b != f.blocks["right"] || b.Succs[1].b != f.blocks["left"] || b.Succs[0].b.Preds[0].i != 0 || b.Succs[1].b.Preds[0].i != 1 {
		t.Fatalf("failed to exchange successors: %s", f.f)
	}
}

func TestGoMLRewriteMovedLoad(t *testing.T) {
	c := testConfig(t)
	str := types.Types[types.TSTRING]
	i := c.config.Types.Int
	build := func() fun {
		return c.Fun("entry", Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpArg, str.PtrTo(), 0, nil), Valu("s", OpLoad, str, 0, nil, "p", "m"), Goto("end")),
			Bloc("end", Valu("len", OpStringLen, i, 0, nil, "s"),
				Valu("ret", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "len", "m"), Ret("ret")))
	}
	f := checkRewritePasses(t, build, "decompose builtin")
	v := f.values["ret"].Args[0]
	if v.Op != OpLoad || v.Block != f.f.Entry || v.Type != i || v.Args[0].Op != OpOffPtr || v.Args[0].AuxInt != c.config.PtrSize {
		t.Fatalf("misplaced or incorrectly typed length load: %s", f.f)
	}
}
