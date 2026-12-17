// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"cmd/internal/sys"
	"fmt"
)

func (r *GoMLRegAllocator) Wasm() bool            { return r.s.f.Config.ctxt.Arch.Arch == sys.ArchWasm }
func (r *GoMLRegAllocator) ClearLive()            { r.live.clear() }
func (r *GoMLRegAllocator) AddLive(v *Value)      { r.live.add(v.ID) }
func (r *GoMLRegAllocator) Live(v *Value) bool    { return r.live.contains(v.ID) }
func (r *GoMLRegAllocator) Held(v *Value) uint64  { return uint64(r.s.values[v.ID].regs) }
func (r *GoMLRegAllocator) Remat(v *Value) bool   { return r.s.values[v.ID].rematerializeable }
func (r *GoMLRegAllocator) Resident(n int) *Value { return r.s.regs[n].v }
func (r *GoMLRegAllocator) Cached(n int) *Value   { return r.s.regs[n].c }
func (r *GoMLRegAllocator) NextUse(v *Value) int {
	if u := r.s.values[v.ID].uses; u != nil {
		return int(u.dist)
	}
	return -1
}
func (r *GoMLRegAllocator) EntryMasks() (uint64, uint64) {
	return uint64(r.s.startRegsMask), uint64(r.s.usedSinceBlockStart)
}
func (r *GoMLRegAllocator) ForgetEntry(n int) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("dropped from startRegs: %s\n", &r.s.registers[n])
	}
	r.s.startRegsMask &^= 1 << n
}
func (r *GoMLRegAllocator) RecordCopy(c *Value) { r.s.copies[c] = false }
func (r *GoMLRegAllocator) TraceMove(v, c *Value, n int) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("copy %s to %s : %s\n", v, c, &r.s.registers[n])
	}
}
func (r *GoMLRegAllocator) Materialize(v *Value, p src.XPos) *Value {
	return v.copyIntoWithXPos(r.s.curBlock, p)
}
func (r *GoMLRegAllocator) Move(v, c *Value, p src.XPos) *Value {
	return r.s.curBlock.NewValue1(p, OpCopy, v.Type, c)
}
func (r *GoMLRegAllocator) Load(v, spill *Value, p src.XPos) *Value {
	if r.s.f.pass.debug > logSpills {
		r.s.f.Warnl(spill.Pos, "load spill for %v from %v", v, spill)
	}
	return r.s.curBlock.NewValue1(p, OpLoadReg, v.Type, spill)
}
func (r *GoMLRegAllocator) GRegister() int {
	if !r.s.f.Config.hasGReg {
		return -1
	}
	return int(r.s.GReg)
}
func (r *GoMLRegAllocator) BadReg(v *Value, message string) {
	if v == &tmpVal {
		r.s.f.Fatalf("%s for temporary register", message)
		return
	}
	r.s.f.Fatalf("%s: %s", message, v.LongString())
}
