// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"cmd/internal/sys"
	"fmt"
)

func (r *GoMLRegAllocator) Wasm() bool { return r.s.f.Config.ctxt.Arch.Arch == sys.ArchWasm }
func (r *GoMLRegAllocator) ForgetEntry(n register) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("dropped from startRegs: %s\n", &r.s.registers[n])
	}
	r.s.startRegsMask &^= 1 << n
}
func (r *GoMLRegAllocator) RecordCopy(c *Value) { r.s.copies[c] = false }
func (r *GoMLRegAllocator) TraceMove(v, c *Value, n register) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("copy %s to %s : %s\n", v, c, &r.s.registers[n])
	}
}
func (r *GoMLRegAllocator) Load(v, spill *Value, p src.XPos) *Value {
	if r.s.f.pass.debug > logSpills {
		r.s.f.Warnl(spill.Pos, "load spill for %v from %v", v, spill)
	}
	return r.s.curBlock.NewValue1(p, OpLoadReg, v.Type, spill)
}
func (r *GoMLRegAllocator) BadReg(v *Value, message string) {
	if v == &tmpVal {
		r.s.f.Fatalf("%s for temporary register", message)
		return
	}
	r.s.f.Fatalf("%s: %s", message, v.LongString())
}
