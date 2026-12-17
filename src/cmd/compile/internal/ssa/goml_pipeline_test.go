// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestGoMLReplay(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("hole", OpConst64, i, 7, nil),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
			Valu("a", OpConst64, i, 5, nil),
			Valu("b", OpConst64, i, -3, nil),
			If("cond", "join", "join")),
		Bloc("hole", Exit("mem")),
		Bloc("join", Valu("phi", OpPhi, i, 0, nil, "a", "b"), Exit("mem")))
	f, b, j, phi := fn.f, fn.f.Entry, fn.blocks["join"], fn.values["phi"]
	// Sparse IDs and parallel edges. Each input is identified by its slot.
	b.Values = slices.Delete(b.Values, 1, 2)
	f.freeValue(fn.values["hole"])
	fn.blocks["hole"].ResetControls()
	f.Blocks = slices.Delete(f.Blocks, 1, 2)
	f.freeBlock(fn.blocks["hole"])
	slot := LocalSlot{Type: i}
	f.NamedValues[slot] = []*Value{phi}
	b.Likely = BranchLikely
	h := &GoMLHost{f: f, mode: 4}
	goMLAuditOnly(h, "generic")
	if len(f.Blocks) != 2 || f.Entry != b || f.Blocks[0] != b || f.Blocks[1] != j ||
		b.Controls[0] != fn.values["cond"] || b.Likely != BranchLikely || j.Values[0] != phi ||
		f.NamedValues[slot][0] != phi || phi.Block != j || phi.Type != i || phi.Args[1].AuxInt != -3 {
		t.Fatal("replay changed the graph or named value identities")
	}
	for k, name := range []string{"a", "b"} {
		if b.Succs[k] != (Edge{j, k}) || j.Preds[k] != (Edge{b, k}) || phi.Args[k] != fn.values[name] {
			t.Fatalf("incoming slot %d lost during replay", k)
		}
	}
	gomlAudit(f, "generic")
}

func TestGoMLDeadSubtree(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("invalid", OpInvalid, c.config.Types.Bool, 0, nil),
		Valu("cond", OpCopy, c.config.Types.Bool, 0, nil, "invalid"),
		Valu("ok", OpConstBool, c.config.Types.Bool, 1, nil),
		If("ok", "a", "b")), Bloc("a", Exit("mem")), Bloc("b", Exit("mem")))
	gomlAudit(f.f, "expanded")
	f.f.Entry.SetControl(f.values["cond"])
	expectGraphFailure(t, f.f, "expanded", "live invalid opcode")
}

func TestGoMLPhaseGuards(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("n", OpConst64, c.config.Types.Int64, 1, nil),
		Exit("mem")))
	gomlAudit(f.f, "lowering")
	expectGraphFailure(t, f.f, "lowered", "unlowered operation")
	expectGraphFailure(t, f.f, "scheduled", "native pass state")
	expectGraphFailure(t, f.f, "absent", "unknown phase")
	f.values["n"].Op = OpAMD64MOVQconst
	f.f.laidout, f.f.scheduled = true, true
	gomlAudit(f.f, "scheduled")
	f.f.Entry.FlagsLiveAtEnd = true
	expectGraphFailure(t, f.f, "flagged", "flags unavailable at block exit")
}

func TestGoMLTransaction(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpConst64, i, 2, nil),
		Valu("y", OpAdd64, i, 0, nil, "x", "x"),
		Exit("mem")))
	x, y := fn.values["x"], fn.values["y"]
	h := &GoMLHost{f: fn.f}
	h.IndexGraph()
	expect := func(s string, action func()) {
		t.Helper()
		defer func() {
			if err := recover(); err == nil || !strings.Contains(fmt.Sprint(err), s) {
				t.Errorf("want %q, got %v", s, err)
			}
		}()
		action()
	}
	expect("pass order", func() { h.Step(0, "schedule") })
	h.ReplaceInt(int(y.ID), int(OpConst64), 4)
	h.ReplaceInt(int(x.ID), int(OpConst8), 2)
	expect("constant width", func() { h.Commit(0) })
	if y.Op != OpAdd64 || x.Uses != 2 {
		t.Fatal("partial commit")
	}
	h.edits = h.edits[:1]
	if !h.Commit(0) || y.Op != OpConst64 || y.AuxInt != 4 || x.Uses != 0 {
		t.Fatal("edit not applied")
	}
	expect("stale graph", func() { h.Commit(0) })
	expect("stale graph", func() { h.BeginReplay(0, int(fn.f.Entry.ID)) })
}

func TestGoMLAllocatedOutputs(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.UInt64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpAMD64MOVQconst, i, 1, nil),
		Valu("prod", OpAMD64MULQU2, types.NewTuple(i, i), 0, nil, "x", "x"),
		Valu("lo", OpSelect0, i, 0, nil, "prod"),
		Exit("mem")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	r0, r1 := &f.Config.registers[0], &f.Config.registers[1]
	f.setHome(fn.values["x"], r0)
	f.setHome(fn.values["prod"], LocPair{r0, r1})
	f.setHome(fn.values["lo"], r0)
	goMLAuditOnly(&GoMLHost{f: f, mode: 4}, "allocated")
	if f.getHome(fn.values["prod"].ID) != (LocPair{r0, r1}) {
		t.Fatal("lost output locations")
	}
	f.setHome(fn.values["lo"], r1)
	expectGraphFailure(t, f, "allocated", "selector register differs")
	f.setHome(fn.values["prod"], LocPair{LocalSlot{Type: i}, r1})
	expectGraphFailure(t, f, "final", "invalid output register")
}
