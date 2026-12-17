// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/obj/s390x"
	"math"
	"testing"
)

func TestGoMLAux(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	for _, test := range []struct {
		op              Op
		typ             *types.Type
		good, bad       int64
		goodAux, badAux Aux
	}{
		{OpConstBool, ty.Bool, 1, 2, nil, nil},
		{OpConst8, ty.Int8, -128, 128, nil, nil},
		{OpConst16, ty.Int16, 32767, -32769, nil, nil},
		{OpConst32, ty.Int32, -1 << 31, 1 << 31, nil, nil},
		{OpConst64, ty.Int64, -1 << 63, 0, nil, StringToAux("extra")},
		{OpConst32F, ty.Float32, int64(math.Float64bits(0.5)), int64(math.Float64bits(0.1)), nil, nil},
		{OpConst64F, ty.Float64, int64(math.Float64bits(0.1)), int64(math.Float64bits(math.NaN())), nil, nil},
		{OpConstString, ty.String, 0, 0, StringToAux("s"), int64Aux(0)},
	} {
		t.Run(test.op.String(), func(t *testing.T) {
			f := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", test.op, test.typ, test.good, test.goodAux),
				Exit("mem")))
			gomlAudit(f.f, "generic")
			v := f.values["x"]
			v.AuxInt, v.Aux = test.bad, test.badAux
			expectGraphFailure(t, f.f, "generic", "invalid Aux or AuxInt")
		})
	}
}

func TestGoMLStaticCall(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpConst64, c.config.Types.Int64, 42, nil),
		Valu("call", OpStaticCall, types.TypeMem, 8, AuxCallLSym("callee"), "x", "mem"),
		Exit("call")))
	gomlAudit(f.f, "generic")
	call := f.values["call"]
	call.Aux = &AuxCall{}
	expectGraphFailure(t, f.f, "generic", "invalid Aux or AuxInt")
	call.Aux = AuxCallLSym("callee")
	call.SetArg(1, f.values["x"])
	expectGraphFailure(t, f.f, "generic", "expected memory operand")
}

func TestGoMLTarget(t *testing.T) {
	c := testConfig(t)
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpAMD64MOVQconst, c.config.Types.Int64, 42, nil),
			Valu("flags", OpAMD64FlagEQ, types.TypeFlags, 0, nil),
			Eq("flags", "yes", "no")),
		Bloc("yes", Exit("mem")),
		Bloc("no", Exit("mem")))
	gomlAudit(f.f, "lowered")
	// Identical arities and operand encodings, but neither belongs to amd64.
	f.values["x"].Op = OpARM64MOVDconst
	expectGraphFailure(t, f.f, "lowered", "opcode belongs to a different architecture")
	f.values["x"].Op = OpAMD64MOVQconst
	f.f.Entry.Kind = BlockARM64EQ
	expectGraphFailure(t, f.f, "lowered", "block kind belongs to a different architecture")
}

func TestGoMLBlockAux(t *testing.T) {
	for _, test := range []struct {
		arch      string
		kind      BlockKind
		op        Op
		aux       Aux
		good, bad int64
	}{
		{"arm64", BlockARM64TBZ, OpARM64MOVDconst, nil, 63, 64},
		{"s390x", BlockS390XCLGIJ, OpS390XMOVDconst, s390x.Equal, -1, 255},
		{"amd64", BlockAMD64JUMPTABLE, OpAMD64MOVQconst, &obj.LSym{}, 0, 1},
	} {
		t.Run(test.arch, func(t *testing.T) {
			c := testConfigArch(t, test.arch)
			f := c.Fun("entry",
				Bloc("entry",
					Valu("mem", OpInitMem, types.TypeMem, 0, nil),
					Valu("x", test.op, c.config.Types.Int64, 1, nil),
					ctrl{test.kind, "x", []string{"yes", "no"}}),
				Bloc("yes", Exit("mem")),
				Bloc("no", Exit("mem")))
			b := f.f.Entry
			if test.kind == BlockAMD64JUMPTABLE {
				b.AddControl(f.values["x"])
			}
			b.Aux, b.AuxInt = test.aux, test.good
			gomlAudit(f.f, "lowered")
			b.AuxInt = test.bad
			expectGraphFailure(t, f.f, "lowered", "invalid block Aux or AuxInt")
			b.Aux, b.AuxInt = StringToAux("bad"), test.good
			expectGraphFailure(t, f.f, "lowered", "invalid block Aux or AuxInt")
		})
	}
}
