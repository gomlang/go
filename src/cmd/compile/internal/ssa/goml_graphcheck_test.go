// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
	"strings"
	"testing"
)

func expectGraphFailure(t *testing.T, f *Func, phase, rule string) {
	t.Helper()
	defer func() {
		if err := recover(); err == nil || !strings.Contains(fmt.Sprint(err), rule) {
			t.Errorf("wanted %q in graph diagnostic, got %v", rule, err)
		}
	}()
	gomlAudit(f, phase)
}

func TestGoMLGraphPhi(t *testing.T) {
	c := testConfig(t)
	diamond := func() fun {
		i := c.config.Types.Int64
		return c.Fun("entry",
			Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
				If("cond", "left", "right")),
			Bloc("left", Valu("a", OpConst64, i, 1, nil), Goto("join")),
			Bloc("right", Valu("b", OpConst64, i, 2, nil), Goto("join")),
			Bloc("join", Valu("x", OpPhi, i, 0, nil, "a", "b"), Exit("mem")))
	}
	// Neither input dominates join, but each dominates its own edge.
	gomlAudit(diamond().f, "generic")
	// The large-function phi inserter can leave untyped placeholders
	// for variables that are out of scope on one of the incoming paths.
	partial := diamond()
	partial.values["x"].Type = c.config.Types.Float64
	partial.values["a"].reset(OpConst64F)
	partial.values["a"].Type = c.config.Types.Float64
	partial.values["b"].reset(OpUnknown)
	partial.values["b"].Type = types.TypeInvalid
	gomlAudit(partial.f, "generic")
	for _, test := range []struct {
		rule       string
		breakGraph func(fun)
	}{
		{"does not dominate", func(f fun) {
			p := f.values["x"].Args
			p[0], p[1] = p[1], p[0]
		}},
		{"phi arity", func(f fun) { f.values["x"].AddArg(f.values["b"]) }},
		{"incompatible phi", func(f fun) { f.values["x"].SetArg(1, f.values["mem"]) }},
		{"wrong use count", func(f fun) { f.values["cond"].Uses++ }},
		{"branch control must be boolean", func(f fun) { f.f.Entry.SetControl(f.values["mem"]) }},
		{"control must carry memory", func(f fun) { f.blocks["join"].SetControl(f.values["x"]) }},
		{"slot mismatch", func(f fun) { f.blocks["join"].Preds[0].i = 1 }},
	} {
		t.Run(test.rule, func(t *testing.T) {
			f := diamond()
			test.breakGraph(f)
			expectGraphFailure(t, f.f, "generic", test.rule)
		})
	}
}

func TestGoMLGraphMemory(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	// The store remains live when changing the memory phi's argument.
	// The old incoming memory still dominates the predecessor, so only a
	// check of the actual memory flow will catch the stale argument.
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("addr", OpSP, c.config.Types.Uintptr, 0, nil),
			Valu("n", OpConst64, i, 42, nil),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
			If("cond", "left", "right")),
		Bloc("left",
			Valu("write", OpStore, types.TypeMem, 0, i, "addr", "n", "mem"),
			Valu("read", OpLoad, i, 0, nil, "addr", "write"),
			Goto("middle")),
		Bloc("right", Goto("join")),
		Bloc("middle", Goto("join")),
		Bloc("join", Valu("m", OpPhi, types.TypeMem, 0, nil, "mem", "write"), Exit("m")))
	gomlAudit(f.f, "generic")
	f.values["m"].SetArg(1, f.values["mem"])
	expectGraphFailure(t, f.f, "generic", "memory phi disagrees")
}

func TestGoMLGraphCritical(t *testing.T) {
	c := testConfig(t)
	// Two parallel edges have distinct slots in both directions.
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("flags", OpAMD64FlagEQ, types.TypeFlags, 0, nil),
			Eq("flags", "join", "join")),
		Bloc("join", Exit("mem")))
	gomlAudit(f.f, "lowered")
	expectGraphFailure(t, f.f, "prepared", "critical edge")
	critical(f.f)
	gomlAudit(f.f, "prepared")
}

func TestGoMLGraphSchedule(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry", Bloc("entry",
		Valu("ret", OpMakeResult, types.TypeResultMem, 0, nil, "mem"),
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Ret("ret")))
	// Values are an unordered set until the scheduler runs.
	gomlAudit(f.f, "prepared")
	f.f.laidout, f.f.scheduled = true, true
	expectGraphFailure(t, f.f, "scheduled", "operand scheduled after its use")
	v := f.f.Entry.Values
	v[0], v[1] = v[1], v[0]
	gomlAudit(f.f, "scheduled")
}

func TestGoMLGraphScheduledMemory(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("sp", OpSP, c.config.Types.Uintptr, 0, nil),
		Valu("n", OpAMD64MOVQconst, i, 1, nil),
		Valu("read", OpAMD64MOVQload, i, 0, nil, "sp", "mem"),
		Valu("write", OpAMD64MOVQstore, types.TypeMem, 0, nil, "sp", "n", "mem"),
		Exit("write")))
	f.f.laidout, f.f.scheduled = true, true
	gomlAudit(f.f, "scheduled")
	// Both instructions still follow all their explicit operands, but a
	// load of the old memory is no longer valid after the store.
	v := f.f.Entry.Values
	v[3], v[4] = v[4], v[3]
	expectGraphFailure(t, f.f, "scheduled", "scheduled read of stale memory")
}

func TestGoMLGraphTypes(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("sp", OpSP, c.config.Types.Uintptr, 0, nil),
		Valu("n", OpConst64, c.config.Types.Int64, 8, nil),
		Valu("addr", OpAddPtr, c.config.Types.Uintptr, 0, nil, "sp", "n"),
		Valu("check", OpNilCheck, c.config.Types.Uintptr, 0, nil, "addr", "mem"),
		Exit("mem")))
	gomlAudit(f.f, "generic")
	f.values["sp"].Type = c.config.Types.Int
	expectGraphFailure(t, f.f, "generic", "SP and SB must have type uintptr")
	f.values["sp"].Type = c.config.Types.Uintptr
	f.values["addr"].SetArg(0, f.values["n"])
	expectGraphFailure(t, f.f, "generic", "requires a pointer base")
	f.values["addr"].SetArg(0, f.values["sp"])
	f.values["check"].Type = types.TypeVoid
	expectGraphFailure(t, f.f, "generic", "unscheduled nil check")
}
