// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"testing"
)

func TestGoMLPhaseMakeResult(t *testing.T) {
	c := testConfig(t)
	mem := Valu("mem", OpInitMem, types.TypeMem, 0, nil)
	result := Valu("result", OpMakeResult, types.TypeResultMem, 0, nil, "mem")
	// Dominating a return is sufficient during lowering. At checkLower,
	// MakeResult must be the first control of its own block.
	early := c.Fun("entry",
		Bloc("entry", mem, result, Goto("exit")),
		Bloc("exit", Ret("result")))
	gomlAudit(early.f, "lowering")
	expectGraphFailure(t, early.f, "lowered", "unlowered operation")

	local := c.Fun("entry",
		Bloc("entry", mem, Goto("exit")),
		Bloc("exit", result, Ret("result")))
	gomlAudit(local.f, "lowered")
}

func TestGoMLPhaseGetG(t *testing.T) {
	c := testConfig(t)
	ptr := c.config.Types.BytePtr
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("g", OpGetG, ptr, 0, nil, "mem"),
		Valu("result", OpMakeResult, types.NewResults([]*types.Type{ptr, types.TypeMem}), 0, nil, "g", "mem"),
		Ret("result")))
	// On targets with a dedicated g register, regalloc handles GetG.
	fn.f.Config.hasGReg = true
	gomlAudit(fn.f, "lowered")
	fn.f.Config.hasGReg = false
	gomlAudit(fn.f, "lowering")
	expectGraphFailure(t, fn.f, "lowered", "unlowered operation")
}

func TestGoMLPhaseRegisterOperations(t *testing.T) {
	for _, op := range []Op{OpCopy, OpStoreReg, OpLoadReg, OpClobberReg} {
		t.Run(op.String(), func(t *testing.T) {
			c := testConfig(t)
			i := c.config.Types.Int64
			src := Valu("src", OpAMD64MOVQconst, i, 1, nil)
			dst := Valu("dst", op, i, 0, nil, "src")
			var from, to Location = &c.config.registers[0], &c.config.registers[1]
			switch op {
			case OpStoreReg:
				to = LocalSlot{Type: i}
			case OpLoadReg:
				src = Valu("src", OpArg, i, 0, nil)
				from = LocalSlot{Type: i}
			case OpClobberReg:
				dst = Valu("dst", op, types.TypeVoid, 0, nil)
			}
			fn := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				src, dst, Exit("mem")))
			f := fn.f
			// Copy can be an SSA alias before checkLower and a physical
			// register move after allocation. The others originate in regalloc.
			for _, stage := range []string{"generic", "lowering"} {
				t.Run(stage, func(t *testing.T) {
					if op == OpCopy {
						gomlAudit(f, stage)
					} else {
						expectGraphFailure(t, f, stage, "before register allocation")
					}
				})
			}
			expectGraphFailure(t, f, "lowered", "unlowered operation")
			f.laidout, f.scheduled = true, true
			expectGraphFailure(t, f, "flagged", "unlowered operation")
			f.setHome(fn.values["src"], from)
			f.setHome(fn.values["dst"], to)
			gomlAudit(f, "allocated")
			gomlAudit(f, "final")

			if op == OpCopy {
				// The same operands and locations do not make arbitrary
				// generic instructions legal again.
				fn.values["dst"].Op = OpNeg64
				expectGraphFailure(t, f, "allocated", "unlowered operation")
			}
		})
	}
}
