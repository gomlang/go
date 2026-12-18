// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"testing"
)

// Both arms compute the same integer and forward the same argument through
// different instructions. Define the join first to exercise sparse revisits.
func TestGoMLPropagateJoin(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("arg", OpArg, i, 0, nil),
			Valu("zero", OpConst64, i, 0, nil),
			Valu("one", OpConst64, i, 1, nil),
			Valu("two", OpConst64, i, 2, nil),
			Valu("condition", OpArg, c.config.Types.Bool, 0, nil),
			If("condition", "left", "right")),
		Bloc("join",
			Valu("result", OpMul64, i, 0, nil, "merge", "two"),
			Valu("merge", OpPhi, i, 0, nil, "sum", "two"),
			Valu("alias", OpPhi, i, 0, nil, "leftarg", "rightarg"),
			Valu("div", OpDiv64, i, 0, nil, "result", "zero"),
			Exit("mem")),
		Bloc("left",
			Valu("sum", OpAdd64, i, 0, nil, "one", "one"),
			Valu("leftarg", OpMul64, i, 0, nil, "one", "arg"),
			Goto("join")),
		Bloc("right",
			Valu("rightarg", OpCopy, i, 0, nil, "forward"),
			Valu("forward", OpXor64, i, 0, nil, "arg", "zero"),
			Goto("join")))
	CheckFunc(f.f)
	if got := gomlOptimize(f.f); got != 7 {
		t.Errorf("got %d edits, want 7", got)
	}
	CheckFunc(f.f)
	for name, want := range map[string]int64{"sum": 2, "merge": 2, "result": 4} {
		if got := f.values[name]; got.Op != OpConst64 || got.AuxInt != want {
			t.Errorf("%s = %s, want Const64 [%d]", name, got.LongString(), want)
		}
	}
	for _, name := range []string{"leftarg", "forward", "rightarg", "alias"} {
		if got := f.values[name]; got.Op != OpCopy || got.Args[0] != f.values["arg"] {
			t.Errorf("%s = %s, want copy of arg", name, got.LongString())
		}
	}
	if got := f.values["div"]; got.Op != OpDiv64 {
		t.Errorf("lost potentially panicking division: %s", got.LongString())
	}
	if got := gomlOptimize(f.f); got != 0 {
		t.Errorf("second pass generated %d additional edits", got)
	}
}

func TestGoMLPropagateLoop(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("zero", OpConst32, i, 0, nil),
			Valu("one", OpConst32, i, 1, nil),
			Valu("condition", OpArg, c.config.Types.Bool, 0, nil),
			Goto("loop")),
		Bloc("loop",
			Valu("fixed", OpPhi, i, 0, nil, "one", "same"),
			Valu("index", OpPhi, i, 0, nil, "zero", "next"),
			Valu("same", OpAdd32, i, 0, nil, "fixed", "zero"),
			Valu("next", OpAdd32, i, 0, nil, "index", "one"),
			If("condition", "loop", "done")),
		Bloc("done", Exit("mem")))
	CheckFunc(f.f)
	gomlOptimize(f.f)
	CheckFunc(f.f)
	for _, name := range []string{"fixed", "same"} {
		if got := f.values[name]; got.Op != OpConst32 || got.AuxInt != 1 {
			t.Errorf("%s = %s, want Const32 [1]", name, got.LongString())
		}
	}
	if f.values["index"].Op != OpPhi || f.values["next"].Op != OpAdd32 {
		t.Error("folded induction variable before seeing the backedge")
	}
}

func TestGoMLPropagateWidth(t *testing.T) {
	c := testConfig(t)
	typ := c.config.Types
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("a", OpConst8, typ.UInt8, 127, nil),
			Valu("b", OpConst8, typ.UInt8, 1, nil),
			Valu("u8", OpAdd8, typ.UInt8, 0, nil, "a", "b"),
			Valu("c", OpConst16, typ.Int16, -1<<15, nil),
			Valu("i16", OpNeg16, typ.Int16, 0, nil, "c"),
			Valu("d", OpConst32, typ.UInt32, 1<<16, nil),
			Valu("u32", OpMul32, typ.UInt32, 0, nil, "d", "d"),
			Valu("e", OpConst64, typ.Int64, 1<<63-1, nil),
			Valu("i64", OpCom64, typ.Int64, 0, nil, "e"),
			Exit("mem")))
	gomlOptimize(f.f)
	CheckFunc(f.f)
	for _, tc := range []struct {
		name string
		op   Op
		bits int64
	}{
		{"u8", OpConst8, -128},
		{"i16", OpConst16, -1 << 15},
		{"u32", OpConst32, 0},
		{"i64", OpConst64, -1 << 63},
	} {
		if got := f.values[tc.name]; got.Op != tc.op || got.AuxInt != tc.bits {
			t.Errorf("%s = %s, want %s [%d]", tc.name, got.LongString(), tc.op, tc.bits)
		}
	}
}

func TestGoMLConstantCache(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Exit("mem"))).f
	a, b := f.ConstInt64(i, 30), f.ConstInt64(i, 12)
	existing := f.ConstInt64(i, 42)
	sum := f.Entry.NewValue2(a.Pos, OpAdd64, i, a, b)
	gomlOptimize(f)
	CheckFunc(f)
	if sum.Op != OpConst64 || sum.AuxInt != 42 || sum.InCache {
		t.Fatalf("invalid newly folded constant %s", sum.LongString())
	}
	if f.ConstInt64(i, 42) != existing || f.ConstInt64(i, 30) != a || f.ConstInt64(i, 12) != b {
		t.Fatal("folding replaced an existing cached constant")
	}
}

func TestGoMLMemorySpans(t *testing.T) {
	for _, tc := range []struct {
		name    string
		offset  int64
		op      Op
		forward bool
	}{
		{"adjacent", 8, OpStore, true},
		{"partial", 6, OpStore, false},
		{"contained", 2, OpStore, false},
		{"negative", -4, OpStore, false},
		{"overflow", 1<<63 - 2, OpStore, false},
		{"atomic", 8, OpAtomicStore32, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testConfig(t)
			i, u := c.config.Types.Int64, c.config.Types.UInt32
			var aux Aux
			if tc.op == OpStore {
				aux = u
			}
			f := c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("p", OpArg, i.PtrTo(), 0, nil),
				Valu("x", OpArg, i, 0, nil),
				Valu("first", OpStore, types.TypeMem, 0, i, "p", "x", "m"),
				Valu("q", OpOffPtr, u.PtrTo(), tc.offset, nil, "p"),
				Valu("y", OpConst32, u, 7, nil),
				Valu("next", tc.op, types.TypeMem, 0, aux, "q", "y", "first"),
				Valu("load", OpLoad, i, 0, nil, "p", "next"),
				Exit("next")))
			CheckFunc(f.f)
			gomlOptimize(f.f)
			CheckFunc(f.f)
			load := f.values["load"]
			if tc.forward {
				if load.Op != OpCopy || load.Args[0] != f.values["x"] {
					t.Fatalf("lost forwarding: %s", load.LongString())
				}
			} else if load.Op != OpLoad {
				t.Fatalf("unsafe forwarding: %s", load.LongString())
			}
		})
	}
}
