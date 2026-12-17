// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"math"
	"testing"
)

// Return named observations in order. This also tests returning aggregates
// directly, where comparing frame-local handles would give false positives.
func observeValues(c *Conf, entries []any, mem string, names ...string) fun {
	byName := make(map[string]*types.Type, len(entries))
	for _, e := range entries {
		v := e.(valu)
		byName[v.name] = v.t
	}
	var fields []*types.Type
	for _, name := range names {
		fields = append(fields, byName[name])
	}
	ret := types.NewResults(append(fields, types.TypeMem))
	return c.Fun("entry", Bloc("entry", append(entries, Valu("ret", OpMakeResult, ret, 0, nil, append(names, mem)...), Ret("ret"))...))
}

func TestGoMLInterpreterValues(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	slice := types.NewSlice(ty.UInt8)
	iface := types.NewInterface(nil)
	arr := types.NewArray(ty.Int, 1)
	empty := types.NewStruct(nil)
	record := types.NewStruct([]*types.Field{types.NewField(src.NoXPos, nil, arr), types.NewField(src.NoXPos, nil, ty.String)})
	x, y := int64(math.Float64bits(1.25)), int64(math.Float64bits(-3.5))
	fn := observeValues(c, []any{
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("literal", OpConstString, ty.String, 0, StringToAux("GoML")),
		Valu("p", OpStringPtr, ty.BytePtr, 0, nil, "literal"),
		Valu("n", OpStringLen, ty.Int, 0, nil, "literal"),
		Valu("one", OpConst64, ty.Int, 1, nil),
		Valu("len", OpSub64, ty.Int, 0, nil, "n", "one"),
		Valu("tail", OpOffPtr, ty.BytePtr, 1, nil, "p"),
		Valu("ch", OpLoad, ty.UInt8, 0, nil, "tail", "m"),
		Valu("str", OpStringMake, ty.String, 0, nil, "tail", "len"),
		Valu("slice", OpSliceMake, slice, 0, nil, "p", "len", "n"),
		Valu("ptr", OpSlicePtr, ty.BytePtr, 0, nil, "slice"),
		Valu("length", OpSliceLen, ty.Int, 0, nil, "slice"),
		Valu("capacity", OpSliceCap, ty.Int, 0, nil, "slice"),
		Valu("nilSlice", OpConstSlice, slice, 0, nil),
		Valu("nilPtr", OpSlicePtrUnchecked, ty.BytePtr, 0, nil, "nilSlice"),
		Valu("eqs", OpEqSlice, ty.Bool, 0, nil, "slice", "nilSlice"),
		Valu("nes", OpNeqSlice, ty.Bool, 0, nil, "nilSlice", "slice"),
		Valu("tab", OpConst64, ty.Uintptr, 7, nil),
		Valu("box", OpIMake, iface, 0, nil, "tab", "ptr"),
		Valu("nilBox", OpConstInterface, iface, 0, nil),
		Valu("eqi", OpEqInter, ty.Bool, 0, nil, "box", "nilBox"),
		Valu("nei", OpNeqInter, ty.Bool, 0, nil, "nilBox", "box"),
		Valu("itab", OpITab, ty.Uintptr, 0, nil, "box"),
		Valu("data", OpIData, ty.BytePtr, 0, nil, "box"),
		Valu("re", OpConst64F, ty.Float64, x, nil), Valu("im", OpConst64F, ty.Float64, y, nil),
		Valu("z", OpComplexMake, types.Types[types.TCOMPLEX128], 0, nil, "re", "im"),
		Valu("real", OpComplexReal, ty.Float64, 0, nil, "z"), Valu("imag", OpComplexImag, ty.Float64, 0, nil, "z"),
		Valu("arr", OpArrayMake1, arr, 0, nil, "n"),
		Valu("record", OpStructMake, record, 0, nil, "arr", "str"),
		Valu("field", OpStructSelect, arr, 0, nil, "record"),
		Valu("item", OpArraySelect, ty.Int, 0, nil, "field"),
		Valu("unit", OpEmpty, empty, 0, nil),
		Valu("pair", OpMakeTuple, types.NewTuple(ty.Int, ty.Int), 0, nil, "item", "length"),
		Valu("first", OpSelect0, ty.Int, 0, nil, "pair"), Valu("second", OpSelect1, ty.Int, 0, nil, "pair"),
		Valu("last", OpLast, ty.Int, 0, nil, "first", "second"),
	}, "m", "ch", "record", "ptr", "length", "capacity", "nilPtr", "eqs", "nes", "eqi", "nei", "itab", "data", "real", "imag", "unit", "first", "last")
	checkDifferential(t, fn.f, []executionCase{{want: scalarReturns('o', 4, 2, 3, 1, 3, 4, 0, 0, 1, 0, 1, 7, 1, x, y, 4, 3)}})
}

func TestGoMLInterpreterPointers(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	ptr := ty.Int32Ptr
	fn := observeValues(c, []any{
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("p", OpArg, ptr, 0, nil),
		Valu("offset", OpConst64, ty.Int, 8, nil),
		Valu("i", OpConst64, ty.Int, 2, nil),
		Valu("q", OpPtrIndex, ptr, 0, nil, "p", "i"),
		Valu("r", OpAddPtr, ptr, 0, nil, "p", "offset"),
		Valu("d", OpSubPtr, ty.Int, 0, nil, "q", "p"),
		Valu("nil", OpConstNil, ptr, 0, nil),
		Valu("eq", OpEqPtr, ty.Bool, 0, nil, "q", "r"),
		Valu("ne", OpNeqPtr, ty.Bool, 0, nil, "q", "nil"),
		Valu("nz", OpIsNonNil, ty.Bool, 0, nil, "nil"),
		Valu("bits", OpConvert, ty.Uintptr, 0, nil, "q", "m"),
	}, "m", "bits", "d", "eq", "ne", "nz")
	checkDifferential(t, fn.f, []executionCase{{args: map[ID]int64{fn.values["p"].ID: 3}, want: scalarReturns(11, 8, 1, 1, 0)}})
}

func TestGoMLInterpreterBounds(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	fn := observeValues(c, []any{
		Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("i", OpArg, ty.Int, 0, nil), Valu("n", OpConst64, ty.Int, 3, nil),
		Valu("ok", OpIsInBounds, ty.Bool, 0, nil, "i", "n"), Valu("end", OpIsSliceInBounds, ty.Bool, 0, nil, "i", "n"),
		Valu("idx", OpSpectreIndex, ty.Int, 0, nil, "i", "n"), Valu("slice", OpSpectreSliceIndex, ty.Int, 0, nil, "i", "n"),
	}, "m", "ok", "end", "idx", "slice")
	var cases []executionCase
	for i, want := range map[int64][]int64{-1: {0, 0, 0, 0}, 2: {1, 1, 2, 2}, 3: {0, 1, 0, 3}, 4: {0, 0, 0, 0}} {
		cases = append(cases, executionCase{args: map[ID]int64{fn.values["i"].ID: i}, want: scalarReturns(want...)})
	}
	checkDifferential(t, fn.f, cases)
	for _, op := range []Op{OpPanicBounds, OpPanicExtend} {
		args := []string{"i", "limit", "m"}
		want := "panic: PanicBounds[0](-2,4)"
		if op == OpPanicExtend {
			args = []string{"hi", "lo", "limit", "m"}
			want = "panic: PanicExtend[0](8589934590,4)"
		}
		f := c.Fun("entry", Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("i", OpConst64, ty.Int, -2, nil), Valu("limit", OpConst64, ty.Int, 4, nil),
			Valu("hi", OpConst32, ty.Int32, 1, nil), Valu("lo", OpConst32, ty.UInt32, -2, nil),
			Valu("fail", op, types.TypeMem, 0, nil, args...), Exit("fail")))
		checkDifferential(t, f.f, []executionCase{{want: observation{stop: want}}})
	}
}

func TestGoMLInterpreterRuntime(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	loc := c.Temp(ty.BytePtr)
	global, feature := &obj.LSym{Name: "global"}, &obj.LSym{Name: "feature"}
	fp := int64(math.Float64bits(2.5))
	fn := observeValues(c, []any{
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("arg", OpArgIntReg, ty.Int64, 0, &AuxNameOffset{Name: c.Temp(ty.Int64)}),
		Valu("farg", OpArgFloatReg, ty.Float64, 0, &AuxNameOffset{Name: c.Temp(ty.Float64)}),
		Valu("sp", OpSP, ty.Uintptr, 0, nil), Valu("sb", OpSB, ty.Uintptr, 0, nil),
		Valu("stack", OpSPanchored, ty.Uintptr, 0, nil, "sp", "m"),
		Valu("p", OpAddr, ty.BytePtr, 0, global, "sb"), Valu("q", OpLocalAddr, ty.BytePtrPtr, 0, loc, "sp", "m"),
		Valu("g", OpGetG, ty.BytePtr, 0, nil, "m"), Valu("closure", OpGetClosurePtr, ty.BytePtr, 0, nil),
		Valu("pc", OpGetCallerPC, ty.Uintptr, 0, nil), Valu("caller", OpGetCallerSP, ty.Uintptr, 0, nil, "m"),
		Valu("feature", OpHasCPUFeature, ty.Bool, 0, feature),
		Valu("def", OpVarDef, types.TypeMem, 0, loc, "m"), Valu("live", OpVarLive, types.TypeMem, 0, loc, "def"),
		Valu("keep", OpKeepAlive, types.TypeMem, 0, nil, "p", "live"), Valu("mark", OpInlMark, types.TypeVoid, 1, nil, "keep"),
		Valu("wb", OpWB, types.NewTuple(ty.BytePtr, types.TypeMem), 2, nil, "keep"),
		Valu("buf", OpSelect0, ty.BytePtr, 0, nil, "wb"), Valu("wm", OpSelect1, types.TypeMem, 0, nil, "wb"),
		Valu("end", OpWBend, types.TypeMem, 0, nil, "wm"),
	}, "end", "arg", "farg", "stack", "p", "q", "g", "closure", "pc", "caller", "feature", "buf")
	env := &executionEnv{registers: map[Op]int64{OpSP: 11, OpSB: 12, OpGetG: 15, OpGetClosurePtr: 16, OpGetCallerPC: 17, OpGetCallerSP: 18, OpWB: 19}, symbols: map[Aux]int64{global: 13, loc: 14, feature: 1}}
	checkDifferential(t, fn.f, []executionCase{{args: map[ID]int64{fn.values["arg"].ID: 7, fn.values["farg"].ID: fp}, env: env, want: scalarReturns(7, fp, 11, 13, 14, 15, 16, 17, 18, 1, 19)}})
}

func TestGoMLInterpreterIntrinsics(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	vec := types.TypeInt128
	fn := observeValues(c, []any{
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("g", OpConst64, ty.UInt64, 0x1234ff8012ff8001, nil), Valu("b", OpConst64, ty.UInt64, 128, nil),
		Valu("vg", OpAMD64MOVQi2f, vec, 0, nil, "g"), Valu("vb", OpAMD64MOVQi2f, vec, 0, nil, "b"),
		Valu("dup", OpAMD64PUNPCKLBW, vec, 0, nil, "vb", "vb"),
		Valu("sse2", OpAMD64PSHUFLW, vec, 0, nil, "dup"),
		Valu("ssse3", OpAMD64PSHUFBbroadcast, vec, 0, nil, "vb"),
		Valu("avx", OpAMD64VPBROADCASTB, vec, 0, nil, "b"),
		Valu("sign", OpAMD64PSIGNB, vec, 0, nil, "vg", "vg"),
		Valu("a", OpAMD64PCMPEQB, vec, 0, nil, "vg", "sse2"),
		Valu("b1", OpAMD64PCMPEQB, vec, 0, nil, "vg", "ssse3"),
		Valu("c", OpAMD64PCMPEQB, vec, 0, nil, "vg", "avx"),
		Valu("s", OpAMD64PMOVMSKB, ty.UInt16, 0, nil, "sign"),
		Valu("sa", OpAMD64PMOVMSKB, ty.UInt16, 0, nil, "a"),
		Valu("sb", OpAMD64PMOVMSKB, ty.UInt16, 0, nil, "b1"),
		Valu("sc", OpAMD64PMOVMSKB, ty.UInt16, 0, nil, "c"),
		Valu("m", OpAMD64VZEROUPPER, types.TypeMem, 0, nil, "mem"),
	}, "m", "s", "sa", "sb", "sc")
	checkDifferential(t, fn.f, []executionCase{{want: scalarReturns(0x12, -238, 0x12, 0x12)}})
}
