// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"reflect"
	"testing"
)

// Compare the complete boundary tables before the register walk can hide
// a discrepancy. Entry order, source positions and ties all affect spills.
func TestGoMLRegFlow(t *testing.T) {
	c := testConfig(t)
	i, flag := c.config.Types.Int64, c.config.Types.Bool
	m := Valu("mem", OpInitMem, types.TypeMem, 0, nil)
	x := Valu("x", OpArg, i, 0, nil)
	y := Valu("y", OpArg, i, 0, nil)
	k := Valu("k", OpAMD64MOVQconst, i, 3, nil)
	cond := Valu("cond", OpArg, flag, 0, nil)
	check := func(name string, blocks ...bloc) {
		t.Run(name, func(t *testing.T) {
			init := func() *GoMLRegAllocator {
				f := c.Fun("entry", blocks...).f
				var tab src.PosTable
				base := src.NewFileBase("flow.go", "flow.go")
				for _, b := range f.Blocks {
					b.Pos = tab.XPos(src.MakePos(base, uint(b.ID), 1))
					if len(b.Succs) == 2 {
						b.Likely = BranchLikely
						if b.ID%2 == 0 {
							b.Likely = BranchUnlikely
						}
					}
					for _, v := range b.Values {
						v.Pos = tab.XPos(src.MakePos(base, uint(b.ID), 1+uint(v.ID)))
					}
				}
				r := new(GoMLRegAllocator)
				r.s.initRegisters(f)
				return r
			}
			want, got := init(), init()
			want.s.computeLive()
			gssa_ir_p_reg__flow(got)
			if !reflect.DeepEqual(got.s.live, want.s.live) {
				t.Errorf("live-out = %v, want %v", got.s.live, want.s.live)
			}
			if !reflect.DeepEqual(got.s.desired, want.s.desired) {
				t.Errorf("desired = %v, want %v", got.s.desired, want.s.desired)
			}
			if want.s.loopnest == nil || got.s.loopnest == nil {
				if want.s.loopnest != got.s.loopnest {
					t.Error("loop analysis differs for single-block function")
				}
				return
			}
			for _, l := range want.s.loopnest.loops {
				id := l.header.ID
				if got := got.s.loopnest.b2l[id].containsUnavoidableCall; got != l.containsUnavoidableCall {
					t.Errorf("b%d containsUnavoidableCall = %v, want %v", id, got, l.containsUnavoidableCall)
				}
			}
		})
	}
	check("single", Bloc("entry", m, Exit("mem")))
	check("parallel-phi",
		Bloc("entry", m, cond, x, y, If("cond", "merge", "merge")),
		Bloc("merge", Valu("p", OpPhi, i, 0, nil, "x", "y"),
			Valu("use", OpAMD64SHLQ, i, 0, nil, "x", "p"), Exit("mem")))
	check("fixed-operands",
		Bloc("entry", m, x, y, Goto("middle")),
		Bloc("middle", Valu("and", OpAMD64ANDQ, i, 0, nil, "x", "y"),
			Valu("add", OpAMD64ADDQconst, i, 1, nil, "and"), Goto("end")),
		Bloc("end", Valu("mul", OpAMD64MULQU2, types.NewTuple(i, i), 0, nil, "x", "y"),
			Valu("hi", OpSelect0, i, 0, nil, "mul"),
			Valu("shift", OpAMD64SHLQ, i, 0, nil, "hi", "add"), Exit("mem")))
	check("nested",
		Bloc("entry", m, x, y, cond, k, Goto("outer")),
		Bloc("outer", Valu("mo", OpPhi, types.TypeMem, 0, nil, "mem", "mi"),
			Valu("p", OpPhi, i, 0, nil, "x", "next"), If("cond", "inner", "exit")),
		Bloc("inner", Valu("mi", OpPhi, types.TypeMem, 0, nil, "mo", "invoke"), If("cond", "call", "latch")),
		Bloc("call", Valu("invoke", OpAMD64CALLstatic, types.TypeMem, 0, nil, "mi"), Goto("inner")),
		Bloc("latch", Valu("next", OpAMD64ADDQ, i, 0, nil, "p", "k"), Goto("outer")),
		Bloc("exit", Valu("use", OpAMD64SHLQ, i, 0, nil, "p", "y"), Exit("mo")))
	check("call-rematerialization",
		Bloc("entry", m, x, k, Goto("call")),
		Bloc("call", Valu("invoke", OpAMD64CALLstatic, types.TypeMem, 0, nil, "mem"), Goto("exit")),
		Bloc("exit", Valu("use", OpAMD64ADDQ, i, 0, nil, "x", "k"), Exit("invoke")))
	check("irreducible",
		Bloc("entry", m, x, y, cond, If("cond", "left", "right")),
		Bloc("left", Valu("use", OpAMD64SHLQ, i, 0, nil, "x", "y"), Goto("right")),
		Bloc("right", If("cond", "left", "exit")),
		Bloc("exit", Exit("mem")))
	// The extra natural loop causes the live-out walk to iterate as well
	// as the register preferences when the CFG is irreducible.
	check("mixed-loops",
		Bloc("entry", m, x, y, cond, If("cond", "left", "right")),
		Bloc("left", Valu("use", OpAMD64SHLQ, i, 0, nil, "x", "y"), Goto("right")),
		Bloc("right", If("cond", "left", "tail")),
		Bloc("tail", If("cond", "tail", "exit")),
		Bloc("exit", Exit("mem")))
}
