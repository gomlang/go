// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "fmt"

// Keep the target's ordering of constrained operands, including dynamic
// ABI inputs and outputs. The spec is immutable for an instruction.
type GoMLRegSpec regInfo
type GoMLRegChoices [4]register

func (r *GoMLRegAllocator) Spec(v *Value) GoMLRegSpec { return GoMLRegSpec(r.s.regspec(v)) }
func (spec GoMLRegSpec) Counts() (int, int)           { return len(spec.inputs), len(spec.outputs) }
func (spec GoMLRegSpec) Input(i int) (int, uint64)    { x := spec.inputs[i]; return x.idx, uint64(x.regs) }
func (spec GoMLRegSpec) Output(i int) (int, uint64) {
	x := spec.outputs[i]
	return x.idx, uint64(x.regs)
}
func (spec GoMLRegSpec) Clobbers() (uint64, bool, bool) {
	return uint64(spec.clobbers), spec.clobbersArg0, spec.clobbersArg1
}
func (v *Value) RegTied() (bool, bool) {
	op := &opcodeTable[v.Op]
	return op.resultInArg0, op.commutative
}
func (v *Value) RegNumber() int {
	if x, ok := v.Block.Func.getHome(v.ID).(*Register); ok {
		return int(x.num)
	}
	return -1
}
func (r *GoMLRegAllocator) EntryCount(b *Block) int { return len(r.s.startRegs[b.ID]) }
func (r *GoMLRegAllocator) EntryAt(b *Block, i int) (*Value, int) {
	x := r.s.startRegs[b.ID][i]
	return x.v, int(x.r)
}
func (r *GoMLRegAllocator) Want(v *Value, n int)                  { r.desired.add(v.ID, register(n)) }
func (r *GoMLRegAllocator) WantList(v *Value, p GoMLRegChoices)   { r.desired.addList(v.ID, p) }
func (r *GoMLRegAllocator) Take(v *Value) GoMLRegChoices          { return r.desired.remove(v.ID) }
func (r *GoMLRegAllocator) Wishes(v *Value) GoMLRegChoices        { return r.desired.get(v.ID) }
func (r *GoMLRegAllocator) Forget(mask uint64)                    { r.desired.clobber(regMask(mask)) }
func (r *GoMLRegAllocator) Avoid() uint64                         { return uint64(r.desired.avoid) }
func (r *GoMLRegAllocator) NoteOutput(i int, p GoMLRegChoices)    { r.prefs[i].out = p }
func (r *GoMLRegAllocator) NoteInput(i, j int, p GoMLRegChoices)  { r.prefs[i].in[j] = p }
func (r *GoMLRegAllocator) NoteSecond(v *Value, p GoMLRegChoices) { r.second[v.ID] = p }
func (r *GoMLRegAllocator) OutPrefs(i int) GoMLRegChoices         { return r.prefs[i].out }
func (r *GoMLRegAllocator) InPrefs(i, j int) GoMLRegChoices       { return r.prefs[i].in[j] }
func (r *GoMLRegAllocator) SecondPrefs(v *Value) (GoMLRegChoices, bool) {
	p, ok := r.second[v.ID]
	return p, ok
}
func (p GoMLRegChoices) At(i int) int { return int(p[i]) }

func (r *GoMLRegAllocator) PopUse(v *Value) {
	vi := &r.s.values[v.ID]
	u := vi.uses
	vi.uses = u.next
	u.next = r.s.freeUseRecords
	r.s.freeUseRecords = u
}
func (r *GoMLRegAllocator) CallDistance(i int) int {
	if i == len(r.s.nextCall) {
		return 1<<31 - 1
	}
	return int(r.s.nextCall[i])
}
func (v *Value) RegFixed() bool { return opcodeTable[v.Op].fixedReg }
func (r *GoMLRegAllocator) LoopInfo(b *Block) (*Block, bool) {
	if l := r.s.loopnest.b2l[b.ID]; l != nil {
		return l.header, l.containsUnavoidableCall
	}
	return nil, false
}
func (r *GoMLRegAllocator) LiveCount(b *Block) int {
	if r.s.live == nil {
		return 0
	}
	return len(r.s.live[b.ID])
}
func (r *GoMLRegAllocator) LiveValue(b *Block, i int) (*Value, int) {
	e := r.s.live[b.ID][i]
	return r.s.orig[e.ID], int(e.dist)
}
func (r *GoMLRegAllocator) Unlikely() int     { return unlikelyDistance }
func (r *GoMLRegAllocator) Snapshot(b *Block) { r.s.snapshotRegs(b, r.live) }
func (r *GoMLRegAllocator) NoteSpill(b *Block, v, spill *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("live-at-end spill for %s at %s\n", v, b)
	}
	r.s.spillLive[b.ID] = append(r.s.spillLive[b.ID], spill.ID)
}
func (r *GoMLRegAllocator) Finish(b *Block) { r.s.finishBlock(b) }
func (r *GoMLRegAllocator) TraceControl(v *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("  processing control %s\n", v.LongString())
	}
}
