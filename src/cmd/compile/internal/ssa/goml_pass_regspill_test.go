// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"slices"
	"testing"
)

// Only the slow branch clobbers registers. Two loads are live across
// its first call and one across its second call, so we need two slots
// even when all three values represent the same source variable.
func TestGoMLRegSpillSlots(t *testing.T) {
	for _, mode := range []string{"auto", "named"} {
		t.Run(mode, func(t *testing.T) {
			build := func() fun {
				c := testConfig(t)
				i := c.config.Types.Int64
				f := c.Fun("entry",
					Bloc("entry",
						Valu("m", OpInitMem, types.TypeMem, 0, nil),
						Valu("p", OpArg, i.PtrTo(), 0, c.Temp(i.PtrTo())),
						Valu("a", OpAMD64MOVQload, i, 0, nil, "p", "m"),
						Valu("b", OpAMD64MOVQload, i, 8, nil, "p", "m"),
						Valu("cmp", OpAMD64TESTQ, types.TypeFlags, 0, nil, "a", "a"),
						Eq("cmp", "fast", "slow")),
					Bloc("fast",
						Valu("x", OpAMD64MOVQstore, types.TypeMem, 0, nil, "p", "a", "m"),
						Valu("y", OpAMD64MOVQstore, types.TypeMem, 8, nil, "p", "b", "x"),
						Exit("y")),
					Bloc("slow",
						Valu("call", OpAMD64CALLstatic, types.TypeMem, 0, AuxCallLSym("_"), "m"),
						Goto("next")),
					Bloc("next",
						Valu("u", OpAMD64MOVQstore, types.TypeMem, 0, nil, "p", "a", "call"),
						Valu("v", OpAMD64MOVQstore, types.TypeMem, 8, nil, "p", "b", "u"),
						Valu("c", OpAMD64MOVQload, i, 16, nil, "p", "v"),
						Valu("again", OpAMD64CALLstatic, types.TypeMem, 0, AuxCallLSym("_"), "v"),
						Valu("z", OpAMD64MOVQstore, types.TypeMem, 16, nil, "p", "c", "again"),
						Exit("z")))
				param := &LocalSlot{N: c.Temp(i), Type: i}
				param.N.Class = ir.PPARAM
				name := &LocalSlot{N: c.Temp(i), Type: i}
				f.f.Names = []*LocalSlot{param, name}
				values := []*Value{f.values["a"], f.values["b"], f.values["c"]}
				f.f.NamedValues[*param] = values // An argument slot is never eligible for these loads.
				if mode == "named" {
					f.f.NamedValues[*name] = values
				}
				return f
			}
			got := checkRewritePasses(t, build, "flagalloc", "regalloc")
			checkFunc(got.f)
			if numSpills(got.blocks["entry"]) != 0 || numSpills(got.blocks["fast"]) != 0 ||
				numSpills(got.blocks["slow"]) != 2 || numSpills(got.blocks["next"]) != 1 {
				t.Fatalf("unexpected spill placement\n%s", got.f)
			}
			var slots []LocalSlot
			for _, b := range got.f.Blocks {
				for _, v := range b.Values {
					if v.Op == OpStoreReg {
						slots = append(slots, got.f.getHome(v.ID).(LocalSlot))
					}
				}
			}
			if slots[0] == slots[1] || slots[0] != slots[2] {
				t.Fatalf("expected two interfering spills and one reuse, got %v", slots)
			}
			if slots[0].N.Class == ir.PPARAM || slots[1].N.Class == ir.PPARAM || (slots[0].N == got.f.Names[1].N) != (mode == "named") {
				t.Fatalf("wrong name for slots %v", slots)
			}
		})
	}
}

// Check live-out lists before edge shuffling consumes them. The phi
// reads x through its spill on the entry edge and a on the backedge.
// The allocator also requires b at the end of the backedge.
func TestGoMLRegSpillLive(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	f := c.Fun("entry",
		Bloc("entry",
			Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("a", OpArg, i, 0, c.Temp(i)),
			Valu("b", OpArg, i, 0, c.Temp(i)),
			Valu("x", OpAMD64ADDQ, i, 0, nil, "a", "b"),
			Valu("save", OpStoreReg, i, 0, nil, "x"),
			Goto("loop")),
		Bloc("loop",
			Valu("phi", OpPhi, i, 0, nil, "x", "a"),
			Valu("cmp", OpAMD64TESTQ, types.TypeFlags, 0, nil, "phi", "phi"),
			Eq("cmp", "body", "exit")),
		Bloc("body", Goto("loop")),
		Bloc("exit", Exit("m")))
	f.f.setHome(f.values["x"], &c.config.registers[0])
	a, b, save := f.values["a"].ID, f.values["b"].ID, f.values["save"].ID
	r := newGoMLRegAllocator()
	r.s.f = f.f
	r.s.spillLive = make([][]ID, f.f.NumBlocks())
	r.s.spillLive[f.blocks["body"].ID] = []ID{b, b}
	gssa_ir_p_reg__stack__slots(r)
	for name, want := range map[string][]ID{
		"entry": {a, b, save}, "loop": {a, b}, "body": {a, b}, "exit": nil,
	} {
		if got := r.stack[f.blocks[name].ID]; !slices.Equal(got, want) {
			t.Errorf("%s live out = %v, want %v", name, got, want)
		}
	}
}
