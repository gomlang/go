// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"testing"
)

func TestGoMLSIMDPasses(t *testing.T) {
	c := testConfig(t)
	vec := types.TypeVec512
	build := func() fun {
		return c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArg, vec, 0, nil), Valu("y", OpArg, vec, 0, nil), Valu("z", OpArg, vec, 0, nil),
				Valu("u", OpArg, vec, 0, nil), Valu("w", OpArg, vec, 0, nil),
				Valu("cond", OpArg, c.config.Types.Bool, 0, nil), Goto("loop")),
			Bloc("loop", Valu("xy", OpAndInt32x16, vec, 0, nil, "x", "y"),
				Valu("xyz", OpXorInt32x16, vec, 0, nil, "xy", "z"),
				Valu("uw", OpAndNotInt32x16, vec, 0, nil, "u", "w"),
				Valu("out", OpOrInt32x16, vec, 0, nil, "xyz", "uw"), If("cond", "loop", "done")),
			Bloc("done", Exit("m")))
	}
	got := checkRewritePasses(t, build, "cpufeatures", "rewrite tern")
	if got.values["xyz"].Op != OpternInt32x16 || got.values["out"].Op != OpternInt32x16 {
		t.Fatalf("missing ternary rewrite: %s", got.f)
	}
}

// An inverted feature probe grants AVX only on the false edge. At the
// join the intersection must discard this fact.
func TestGoMLSIMDPassFeatureEdges(t *testing.T) {
	c := testConfig(t)
	flag := c.config.Types.Bool
	record := types.NewStruct([]*types.Field{types.NewField(src.NoXPos, &types.Sym{Name: "HasAVX"}, flag)})
	types.CalcSize(record)
	sym := &obj.LSym{Name: "internal/cpu.X86"}
	build := func() fun {
		return c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("sb", OpSB, c.config.Types.Uintptr, 0, nil),
				Valu("features", OpAddr, record.PtrTo(), 0, sym, "sb"),
				Valu("field", OpOffPtr, flag.PtrTo(), 0, nil, "features"),
				Valu("has", OpLoad, flag, 0, nil, "field", "m"),
				Valu("cond", OpNot, flag, 0, nil, "has"), If("cond", "slow", "fast")),
			Bloc("slow", Goto("join")), Bloc("fast", Goto("join")),
			Bloc("join", Exit("m")))
	}
	got := checkRewritePasses(t, build, "cpufeatures")
	if got.blocks["fast"].CPUfeatures != CPUavx || got.blocks["slow"].CPUfeatures != CPUNone || got.blocks["join"].CPUfeatures != CPUNone {
		t.Fatalf("incorrect conditional CPU features: %s", got.f)
	}
}
