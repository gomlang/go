// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"slices"
	"strings"
	"testing"
)

// GoMLExecution is the test-only I/O boundary of the GoML interpreter.
// The input memory never aliases the memory returned by any run.
type GoMLExecution struct {
	input        executionCase
	host         *GoMLHost
	remaining    *int
	failure      string
	initial      []byte
	literals     map[string]int64
	calls        map[int]callOutcome
	out          observation
	block, value int
}

type observation struct {
	stop    string
	returns []int64
	memory  []byte
}

func (x *GoMLExecution) MemorySize() int         { return len(x.initial) }
func (x *GoMLExecution) InitialByte(i int) int64 { return int64(x.initial[i]) }
func (x *GoMLExecution) FinalByte(i int, b int64) {
	if i < len(x.out.memory) {
		x.out.memory[i] = byte(b)
	} else if byte(b) != x.initial[i] {
		panic("store to read-only literal")
	}
}
func (x *GoMLExecution) ReturnValue(v int64) { x.out.returns = append(x.out.returns, v) }
func (x *GoMLExecution) Halt(reason string, b, id int) {
	x.out.stop, x.block, x.value = reason, b, id
}

type executionCase struct {
	args    map[ID]int64
	parts   map[ID][]int64
	env     *executionEnv
	initial []byte
	want    observation
}

func interpret(f *Func, in executionCase, budget int) *GoMLExecution {
	return interpretFrame(f, in, &budget)
}

func interpretFrame(f *Func, in executionCase, budget *int) *GoMLExecution {
	run := &GoMLExecution{input: in, host: &GoMLHost{f: f, step: "interpret"}, initial: slices.Clone(in.initial), remaining: budget}
	run.out.memory = make([]byte, len(in.initial))
	run.prepareLiterals()
	goMLInterpret(run.host, run, *budget)
	if run.failure != "" {
		run.out.stop = run.failure
	}
	return run
}

func (x observation) equal(y observation) bool {
	return x.stop == y.stop && slices.Equal(x.returns, y.returns) && bytes.Equal(x.memory, y.memory)
}

// Never accept an interpreter limit, unsupported operation or internal
// failure as equivalent, even if both runs stopped for the same reason.
func runObserved(t *testing.T, f *Func, in executionCase) observation {
	t.Helper()
	r := interpret(f, in, 128)
	switch r.out.stop {
	case "return", "exit", "nil pointer", "integer divide by zero", "integer overflow":
		return r.out
	}
	if strings.HasPrefix(r.out.stop, "panic: ") {
		return r.out
	}
	t.Fatalf("interpreter stopped at b%d v%d: %q\n%s", r.block, r.value, r.out.stop, f)
	return observation{}
}

// Execute all inputs on the same native function, commit the real optimizer's
// edits once, then import the changed function into a fresh interpreter.
func checkDifferential(t *testing.T, f *Func, inputs []executionCase) int {
	t.Helper()
	CheckFunc(f)
	before := make([]observation, len(inputs))
	for i, in := range inputs {
		before[i] = runObserved(t, f, in)
		if !before[i].equal(in.want) {
			t.Fatalf("input %d args=%v memory=%x\nbefore: %+v\nGo oracle: %+v\n%s", i, in.args, in.initial, before[i], in.want, f)
		}
	}
	edits := gomlOptimize(f)
	CheckFunc(f)
	for i, in := range inputs {
		after := runObserved(t, f, in)
		if !after.equal(before[i]) {
			t.Fatalf("input %d args=%v memory=%x edits=%d\nbefore: %+v\nafter: %+v\n%s", i, in.args, in.initial, edits, before[i], after, f)
		}
	}
	return edits
}

// Both edges have the same source and destination. The phi must use the
// predecessor slot of the chosen edge, even with scrambled value order.
func TestGoMLInterpreterEdges(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	fn := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("cond", OpArg, c.config.Types.Bool, 0, nil),
			Valu("a", OpConst32, i, 11, nil), Valu("b", OpConst32, i, 22, nil),
			If("cond", "join", "join")),
		Bloc("join",
			Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "x", "mem"),
			Valu("x", OpAdd32, i, 0, nil, "choice", "a"),
			Valu("choice", OpPhi, i, 0, nil, "a", "b"), Ret("res")))
	cond := fn.values["cond"].ID
	checkDifferential(t, fn.f, []executionCase{
		{args: map[ID]int64{cond: 1}, want: observation{stop: "return", returns: []int64{22}}},
		{args: map[ID]int64{cond: 0}, want: observation{stop: "return", returns: []int64{33}}},
	})
}

func TestGoMLInterpreterStops(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("other", OpUnknown, i, 0, nil),
		Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "other", "mem"),
		Ret("res")))
	r := interpret(f.f, executionCase{}, 1)
	if r.out.stop != "unsupported instruction" || r.value != int(f.values["other"].ID) {
		t.Fatalf("unsupported instruction: %+v", r)
	}
	loop := c.Fun("entry", Bloc("entry", Goto("loop")), Bloc("loop", Goto("loop")))
	r = interpret(loop.f, executionCase{}, 4)
	if r.out.stop != "step limit" || r.block != int(loop.blocks["loop"].ID) {
		t.Fatalf("unbounded loop: %+v", r)
	}
}

// These three invalid rewrites still pass both structural checkers. Each
// changes a different observable, including a panic after a committed store.
func TestGoMLInterpreterDetectsEdits(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int16
	ptr := i.PtrTo()
	fn := c.Fun("entry", Bloc("entry",
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("p", OpArg, ptr, 0, nil), Valu("q", OpArg, ptr, 0, nil),
		Valu("x", OpConst16, i, 42, nil), Valu("y", OpConst16, i, 7, nil),
		Valu("write", OpStore, types.TypeMem, 0, i, "p", "x", "m"),
		Valu("check", OpNilCheck, ptr, 0, nil, "p", "write"),
		Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "x", "write"),
		Ret("res")))
	input := executionCase{args: map[ID]int64{fn.values["p"].ID: 1, fn.values["q"].ID: 0}, initial: []byte{0, 0}}
	before := runObserved(t, fn.f, input)
	for _, tc := range []struct {
		node    string
		arg     int
		replace string
		want    observation
	}{
		{"res", 0, "y", observation{"return", []int64{7}, []byte{42, 0}}},
		{"write", 1, "y", observation{"return", []int64{42}, []byte{7, 0}}},
		{"check", 0, "q", observation{"nil pointer", nil, []byte{42, 0}}},
	} {
		v := fn.values[tc.node]
		old := v.Args[tc.arg]
		v.SetArg(tc.arg, fn.values[tc.replace])
		CheckFunc(fn.f)
		after := runObserved(t, fn.f, input)
		if before.equal(after) || !after.equal(tc.want) {
			t.Errorf("%s change: before %+v, after %+v, want %+v", tc.node, before, after, tc.want)
		}
		v.SetArg(tc.arg, old)
	}
}

// Signed division truncates towards zero. In every width, min / -1
// produces min without a trap. The comparisons observe the narrowed result.
func TestGoMLInterpreterDivision(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	for _, tc := range []struct {
		typ           *types.Type
		div, eq, less Op
		min           int64
	}{
		{ty.Int8, OpDiv8, OpEq8, OpLess8, -1 << 7},
		{ty.Int16, OpDiv16, OpEq16, OpLess16, -1 << 15},
		{ty.Int32, OpDiv32, OpEq32, OpLess32, -1 << 31},
		{ty.Int64, OpDiv64, OpEq64, OpLess64, -1 << 63},
	} {
		t.Run(tc.div.String(), func(t *testing.T) {
			fn := c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArg, tc.typ, 0, nil), Valu("y", OpArg, tc.typ, 0, nil),
				Valu("d", tc.div, tc.typ, 0, nil, "x", "y"),
				Valu("eq", tc.eq, ty.Bool, 0, nil, "d", "x"),
				Valu("ne", OpNot, ty.Bool, 0, nil, "eq"),
				Valu("lt", tc.less, ty.Bool, 0, nil, "d", "x"),
				Valu("res", OpMakeResult, types.NewResults([]*types.Type{tc.typ, ty.Bool, ty.Bool, types.TypeMem}), 0, nil, "d", "ne", "lt", "m"),
				Ret("res")))
			input := func(x, y int64, returns ...int64) executionCase {
				want := observation{stop: "return", returns: returns}
				if y == 0 {
					want.stop = "integer divide by zero"
				}
				return executionCase{args: map[ID]int64{fn.values["x"].ID: x, fn.values["y"].ID: y}, want: want}
			}
			checkDifferential(t, fn.f, []executionCase{
				input(tc.min, -1, tc.min, 0, 0),
				input(-7, 2, -3, 1, 0),
				input(7, -2, -3, 1, 1),
				input(1, 0),
			})
		})
	}
}
