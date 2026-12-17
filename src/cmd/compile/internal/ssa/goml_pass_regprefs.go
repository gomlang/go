// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "fmt"

// Keep the target's ordering of constrained operands, including dynamic
// ABI inputs and outputs. The spec is immutable for an instruction.
type GoMLRegChoices [4]register

func (v *Value) RegTied() (bool, bool) {
	op := &opcodeTable[v.Op]
	return op.resultInArg0, op.commutative
}
func (v *Value) RegNumber() register {
	if x, ok := v.Block.Func.getHome(v.ID).(*Register); ok {
		return register(x.num)
	}
	return noRegister
}
func (r *GoMLRegAllocator) Want(v *Value, n register)             { r.desired.add(v.ID, n) }
func (r *GoMLRegAllocator) WantList(v *Value, p GoMLRegChoices)   { r.desired.addList(v.ID, p) }
func (r *GoMLRegAllocator) Take(v *Value) GoMLRegChoices          { return r.desired.remove(v.ID) }
func (r *GoMLRegAllocator) Wishes(v *Value) GoMLRegChoices        { return r.desired.get(v.ID) }
func (r *GoMLRegAllocator) Forget(mask regMask)                   { r.desired.clobber(mask) }
func (r *GoMLRegAllocator) Avoid() regMask                        { return r.desired.avoid }
func (r *GoMLRegAllocator) NoteOutput(i int, p GoMLRegChoices)    { r.prefs[i].out = p }
func (r *GoMLRegAllocator) NoteInput(i, j int, p GoMLRegChoices)  { r.prefs[i].in[j] = p }
func (r *GoMLRegAllocator) NoteSecond(v *Value, p GoMLRegChoices) { r.second[v.ID] = p }
func (r *GoMLRegAllocator) OutPrefs(i int) GoMLRegChoices         { return r.prefs[i].out }
func (r *GoMLRegAllocator) InPrefs(i, j int) GoMLRegChoices       { return r.prefs[i].in[j] }
func (r *GoMLRegAllocator) SecondPrefs(v *Value) (GoMLRegChoices, bool) {
	p, ok := r.second[v.ID]
	return p, ok
}
func (p GoMLRegChoices) At(i int) register { return p[i] }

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
func (r *GoMLRegAllocator) Unlikely() int { return unlikelyDistance }
func (r *GoMLRegAllocator) NoteSpill(b *Block, v, spill *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("live-at-end spill for %s at %s\n", v, b)
	}
	r.s.spillLive[b.ID] = append(r.s.spillLive[b.ID], spill.ID)
}
func (r *GoMLRegAllocator) TraceControl(v *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("  processing control %s\n", v.LongString())
	}
}
