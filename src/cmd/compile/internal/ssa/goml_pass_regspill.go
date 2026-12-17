// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "fmt"

// The GoML spill pass reads the allocator's original values and saved
// register snapshots. New spill and reload IDs need not be in IndexGraph.
func (r *GoMLRegAllocator) SpillCount() int { return len(r.s.values) }
func (r *GoMLRegAllocator) SpillInfo(i int) (*Value, int32, int32) {
	info := &r.s.values[i]
	return info.spill, info.restoreMin, info.restoreMax
}
func (r *GoMLRegAllocator) SpillOriginal(i int) *Value {
	v := r.s.orig[i]
	if v == nil {
		info := r.s.values[i]
		panic(fmt.Errorf("nil v, s.orig[%d], vi = %v, spill = %s", i, info, info.spill.LongString()))
	}
	return v
}
func (r *GoMLRegAllocator) SpillLoopDepth(b *Block) int {
	if nest := r.s.loopnest; nest != nil && nest.b2l[b.ID] != nil {
		return int(nest.b2l[b.ID].depth)
	}
	return 0
}
func (r *GoMLRegAllocator) SpillChild(b *Block) *Block   { return r.s.sdom.Child(b) }
func (r *GoMLRegAllocator) SpillSibling(b *Block) *Block { return r.s.sdom.Sibling(b) }
func (r *GoMLRegAllocator) SpillSpan(b *Block) (int32, int32) {
	x := r.s.sdom[b.ID]
	return x.entry, x.exit
}
func (r *GoMLRegAllocator) SpillRegCount(b *Block, end bool) int {
	if end {
		return len(r.s.endRegs[b.ID])
	}
	return len(r.s.startRegs[b.ID])
}
func (r *GoMLRegAllocator) SpillRegAt(b *Block, end bool, i int) (*Value, *Value) {
	if end {
		e := r.s.endRegs[b.ID][i]
		return e.v, e.c
	}
	e := r.s.startRegs[b.ID][i]
	return e.v, e.c
}
func (v *Value) SpillMove(b *Block) { v.Block = b }
func (r *GoMLRegAllocator) SpillNew(v *Value) *Value {
	return r.s.f.newValueNoBlock(OpStoreReg, v.Type, v.Pos)
}
func (r *GoMLRegAllocator) SpillRange(v, spill *Value, lo, hi int32) {
	vi := &r.s.values[v.ID]
	vi.spill, vi.restoreMin, vi.restoreMax = spill, lo, hi
}
