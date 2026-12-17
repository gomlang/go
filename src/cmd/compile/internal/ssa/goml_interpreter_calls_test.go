// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"slices"
	"testing"
)

// Use real static, closure, interface and tail-call nodes on both sides
// of call expansion. The indirect target and context are separate values.
func TestGoMLInterpreterCalls(t *testing.T) {
	for _, op := range []Op{OpStaticLECall, OpStaticCall, OpClosureLECall, OpClosureCall, OpInterLECall, OpInterCall, OpTailLECall, OpTailCall} {
		t.Run(op.String(), func(t *testing.T) {
			c := testConfig(t)
			ty := c.config.Types
			i := ty.Int64
			target := &obj.LSym{Name: "test.double"}
			aux := &AuxCall{Fn: target}
			args := []string{"arg", "m"}
			wantArgs := []int64{21}
			switch op {
			case OpInterCall, OpInterLECall:
				args = []string{"code", "arg", "m"}
				aux.Fn = nil
			case OpClosureCall, OpClosureLECall:
				args = []string{"code", "context", "arg", "m"}
				wantArgs = []int64{2, 21}
				aux.Fn = nil
			}
			result := types.NewResults([]*types.Type{i, types.TypeMem})
			entries := []any{
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("code", OpConst64, ty.Uintptr, 5, nil),
				Valu("context", OpArg, ty.BytePtr, 0, nil),
				Valu("a", OpConst64, i, 20, nil), Valu("one", OpConst64, i, 1, nil),
				Valu("arg", OpAdd64, i, 0, nil, "a", "one"),
				Valu("call", op, result, 0, aux, args...),
			}
			if op == OpTailCall || op == OpTailLECall {
				entries = append(entries, ctrl{BlockRetJmp, "call", nil})
			} else {
				entries = append(entries, Valu("x", OpSelectN, i, 0, nil, "call"),
					Valu("mem", OpSelectN, types.TypeMem, 1, nil, "call"),
					Valu("result", OpMakeResult, result, 0, nil, "x", "mem"), Ret("result"))
			}
			fn := c.Fun("entry", Bloc("entry", entries...))
			impl := func(_ *GoMLExecution, args []int64, mem []byte) callOutcome {
				if !slices.Equal(args, wantArgs) {
					t.Fatalf("call arguments %v, want %v", args, wantArgs)
				}
				mem[0]++
				if mem[1] == 0 {
					return callOutcome{trap: "panic: after write"}
				}
				return callOutcome{values: []int64{args[len(args)-1] * 2}}
			}
			env := &executionEnv{static: map[*obj.LSym]executionCall{target: impl}, indirect: map[int64]executionCall{5: impl}}
			params := map[ID]int64{fn.values["context"].ID: 2}
			if got := interpret(fn.f, executionCase{args: params}, 1); got.out.stop != "unsupported instruction" {
				t.Fatalf("unbound call accepted: %+v", got.out)
			}
			if checkDifferential(t, fn.f, []executionCase{
				{args: params, env: env, initial: []byte{1, 3}, want: observation{"return", []int64{42}, []byte{2, 3}}},
				{args: params, env: env, initial: []byte{8, 0}, want: observation{"panic: after write", nil, []byte{9, 0}}},
			}) == 0 {
				t.Fatal("missing argument fold")
			}
		})
	}
}

func TestGoMLInterpreterRecursion(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	res := types.NewResults([]*types.Type{i, types.TypeMem})
	sym := &obj.LSym{Name: "test.factorial"}
	fn := c.Fun("start",
		Bloc("start", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("n", OpArg, i, 0, nil), Valu("one", OpConst64, i, 1, nil),
			Valu("done", OpLeq64, c.config.Types.Bool, 0, nil, "n", "one"), If("done", "base", "rec")),
		Bloc("base", Valu("unit", OpMakeResult, res, 0, nil, "one", "m"), Ret("unit")),
		Bloc("rec", Valu("prev", OpSub64, i, 0, nil, "n", "one"),
			Valu("call", OpStaticLECall, res, 0, &AuxCall{Fn: sym}, "prev", "m"),
			Valu("value", OpSelectN, i, 0, nil, "call"), Valu("after", OpSelectN, types.TypeMem, 1, nil, "call"),
			Valu("product", OpMul64, i, 0, nil, "value", "n"),
			Valu("answer", OpMakeResult, res, 0, nil, "product", "after"), Ret("answer")))
	n := fn.values["n"].ID
	env := &executionEnv{static: map[*obj.LSym]executionCall{
		sym: func(caller *GoMLExecution, args []int64, image []byte) callOutcome {
			return caller.call(fn.f, executionCase{args: map[ID]int64{n: args[0]}}, image)
		},
	}}
	in := executionCase{env: env, args: map[ID]int64{n: 8}, want: scalarReturns(40320)}
	checkDifferential(t, fn.f, []executionCase{in})
	if r := interpret(fn.f, in, 15); r.out.stop != "step limit" {
		t.Fatalf("recursion did not share budget: %+v", r.out)
	}
}

func TestGoMLInterpreterDispatch(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	ret := types.NewResults([]*types.Type{ty.Int, types.TypeMem})
	done := func(name string, n int64, m string) bloc {
		return Bloc(name, Valu(name+"val", OpConst64, ty.Int, n, nil),
			Valu(name+"res", OpMakeResult, ret, 0, nil, name+"val", m), Ret(name+"res"))
	}
	fn := c.Fun("start",
		Bloc("start", Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("idx", OpArg, ty.UInt, 0, nil),
			ctrl{BlockJumpTable, "idx", []string{"left", "mid", "right"}}),
		done("left", 2, "m"), done("mid", 4, "m"), done("right", 6, "m"))
	var inputs []executionCase
	for i := range int64(3) {
		inputs = append(inputs, executionCase{args: map[ID]int64{fn.values["idx"].ID: i}, want: scalarReturns(2*i + 2)})
	}
	checkDifferential(t, fn.f, inputs)
	sym := &obj.LSym{Name: "runtime.deferproc"}
	fn = c.Fun("start",
		Bloc("start", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("call", OpStaticCall, types.TypeMem, 0, &AuxCall{Fn: sym}, "m"),
			ctrl{BlockDefer, "call", []string{"next", "recover"}}),
		Bloc("next", ctrl{BlockFirst, "", []string{"normal", "dead"}}),
		done("normal", 7, "call"), done("recover", 8, "call"), done("dead", 9, "call"))
	env := &executionEnv{static: map[*obj.LSym]executionCall{
		sym: func(_ *GoMLExecution, _ []int64, mem []byte) callOutcome { return callOutcome{recovered: mem[0] != 0} },
	}}
	checkDifferential(t, fn.f, []executionCase{
		{initial: []byte{0}, env: env, want: observation{"return", []int64{7}, []byte{0}}},
		{initial: []byte{1}, env: env, want: observation{"return", []int64{8}, []byte{1}}},
	})
}

func TestGoMLInterpreterStackResult(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	sym := &obj.LSym{Name: "test.stack"}
	buf := types.NewArray(ty.UInt8, 8)
	result := types.NewResults([]*types.Type{buf, types.TypeMem})
	fn := c.Fun("start", Bloc("start",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("call", OpStaticLECall, result, 0, &AuxCall{Fn: sym}, "mem"),
		Valu("p", OpSelectNAddr, buf.PtrTo(), 0, nil, "call"),
		Valu("after", OpSelectN, types.TypeMem, 1, nil, "call"),
		Valu("v", OpLoad, ty.UInt8, 0, nil, "p", "after"),
		Valu("ret", OpMakeResult, types.NewResults([]*types.Type{ty.UInt8, types.TypeMem}), 0, nil, "v", "after"), Ret("ret")))
	env := &executionEnv{static: map[*obj.LSym]executionCall{
		sym: func(_ *GoMLExecution, _ []int64, mem []byte) callOutcome {
			mem[0] = 39
			return callOutcome{values: []int64{39, 0, 0, 0, 0, 0, 0, 0}, addresses: map[int]int64{0: 1}}
		},
	}}
	checkDifferential(t, fn.f, []executionCase{{env: env, initial: make([]byte, 8), want: observation{"return", []int64{39}, []byte{39, 0, 0, 0, 0, 0, 0, 0}}}})
}
