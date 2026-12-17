// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"fmt"
)

// GoMLRegAllocator holds the live register file and pass-local scratch
// storage. GoML drives allocation, including the backwards and forwards
// walks over each block. No SSA snapshot is consulted after inserting code.
type GoMLRegAllocator struct {
	s       regAllocState
	live    *sparseSet
	args    []*Value
	outputs [32]register
	desired desiredState
	second  map[ID][4]register
	prefs   []regPreference
	stack   [][]ID
	copies  []*Value
}

func (h *GoMLHost) PassRegisters() *GoMLRegAllocator {
	r := &GoMLRegAllocator{}
	r.s.initRegisters(h.f)
	r.live = h.f.newSparseSet(h.f.NumValues())
	r.second = make(map[ID][4]register)
	return r
}
func (r *GoMLRegAllocator) Order() []*Block { return r.s.visitOrder }
func (r *GoMLRegAllocator) Begin(b *Block) {
	s := &r.s
	if s.f.pass.debug > regDebug {
		fmt.Printf("Begin processing block %v\n", b)
	}
	s.curBlock = b
	s.startRegsMask = 0
	s.usedSinceBlockStart = 0
	clear(r.second)
	r.live.clear()
	if s.live != nil {
		for _, e := range s.live[b.ID] {
			s.addUse(e.ID, int32(len(b.Values))+e.dist, e.pos)
			r.live.add(e.ID)
		}
	}
	if cap(s.nextCall) < len(b.Values) {
		s.nextCall = make([]int32, len(b.Values))
	} else {
		s.nextCall = s.nextCall[:len(b.Values)]
	}
	if len(b.Values) == 0 {
		s.printUseDistances(b)
	}
}
func (r *GoMLRegAllocator) Kill(v *Value) { r.live.remove(v.ID) }
func (r *GoMLRegAllocator) Call() {
	r.live.clear()
	for _, id := range [2]ID{r.s.sp, r.s.sb} {
		if id != 0 && r.s.values[id].uses != nil {
			r.live.add(id)
		}
	}
}
func (r *GoMLRegAllocator) Use(v *Value, i int, p src.XPos) {
	if r.s.values[v.ID].needReg {
		r.s.addUse(v.ID, int32(i), p)
		r.live.add(v.ID)
	}
}
func (r *GoMLRegAllocator) NextCall(i, next int) {
	r.s.nextCall[i] = int32(next)
	if i == 0 && r.s.f.pass.debug > regDebug {
		r.s.printUseDistances(r.s.curBlock)
	}
}
func (b *Block) PassResize(n int) { b.Values = b.Values[:n] }
func (r *GoMLRegAllocator) Inherit(p *Block) {
	s := &r.s
	s.setState(s.endRegs[p.ID])
}
func (r *GoMLRegAllocator) PredInfo(b *Block) (int, int, bool) {
	return int(r.s.blockOrder[b.ID]), len(r.s.spillLive[b.ID]), b.likelyBranch()
}
func (r *GoMLRegAllocator) StartMerge(b, p *Block) { r.s.beginMerge(b, p) }
func (r *GoMLRegAllocator) Needs(v *Value) bool    { return r.s.values[v.ID].needReg }
func (r *GoMLRegAllocator) Copy(p *Block, v *Value, src, dst int) {
	r.s.preserveMergeInput(p, v, register(src), register(dst))
}
func (r *GoMLRegAllocator) Free(n int) { r.s.freeReg(register(n)) }
func (r *GoMLRegAllocator) FromEdge(p *Block, v *Value) uint64 {
	for _, e := range r.s.endRegs[p.ID] {
		if e.v == r.s.orig[v.ID] {
			return 1 << e.r
		}
	}
	return 0
}
func (r *GoMLRegAllocator) SaveStart(b *Block, used uint64) {
	r.s.snapshotMergeRegs(b, regMask(used))
}
func GoMLPickReg(mask uint64) int { return int(pickReg(regMask(mask))) }

func (r *GoMLRegAllocator) Preferences(b *Block, n int) {
	if cap(r.prefs) < n {
		r.prefs = make([]regPreference, n)
	} else {
		r.prefs = r.prefs[:n]
		clear(r.prefs)
	}
	if r.s.desired != nil {
		r.desired.copy(&r.s.desired[b.ID])
	}
}
func (r *GoMLRegAllocator) Copies() []*Value {
	r.copies = r.copies[:0]
	for c, used := range r.s.copies {
		if !used {
			r.copies = append(r.copies, c)
		}
	}
	return r.copies
}
func (r *GoMLRegAllocator) Erase(c *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("delete copied value %s\n", c.LongString())
	}
	c.resetArgs()
	r.s.f.freeValue(c)
	delete(r.s.copies, c)
}
func (r *GoMLRegAllocator) Close() {
	r.s.f.retSparseSet(r.live)
	r.s.close()
}
