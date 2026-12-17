// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"cmp"
	"slices"
)

// GoMLRegFlow owns scratch space used while building the block boundary
// conditions. The persistent live and desired tables belong to the allocator.
type GoMLRegFlow struct {
	s          *regAllocState
	live, temp *sparseMapPos
	headers    map[*loop][]liveInfo
}

type GoMLFlowSet = sparseMapPos
type GoMLFlowLoop = loop
type GoMLFlowEntry = liveInfo

func (r *GoMLRegAllocator) FlowInit() *GoMLRegFlow {
	s := &r.s
	f := s.f
	s.live = make([][]liveInfo, f.NumBlocks())
	s.desired = make([]desiredState, f.NumBlocks())
	s.loopnest = f.loopnest()
	return &GoMLRegFlow{
		s:    s,
		live: f.newSparseMapPos(f.NumValues()),
		temp: f.newSparseMapPos(f.NumValues()),
	}
}

func (p *GoMLRegFlow) FlowData() ([]*Block, int, bool, int32, src.XPos) {
	return p.s.f.postorder(), p.s.f.NumBlocks(), p.s.loopnest.hasIrreducible, unlikelyDistance, src.NoXPos
}

func (p *GoMLRegFlow) FlowSets() (*GoMLFlowSet, *GoMLFlowSet) { return p.live, p.temp }
func (p *GoMLRegFlow) FlowEnd() {
	p.s.f.retSparseMapPos(p.temp)
	p.s.f.retSparseMapPos(p.live)
}
func (p *GoMLRegFlow) FlowDebug(stage string) {
	s := p.s
	if s.f.pass.debug > regDebug {
		s.debugPrintLive(stage, s.f, s.live, s.desired)
	}
}

func (p *GoMLRegFlow) FlowLoops() []*GoMLFlowLoop { return p.s.loopnest.loops }
func (p *GoMLRegFlow) FlowDepthOrder() []*GoMLFlowLoop {
	loops := slices.Clone(p.s.loopnest.loops)
	slices.SortFunc(loops, func(a, b *loop) int { return cmp.Compare(a.depth, b.depth) })
	return loops
}
func (p *GoMLRegFlow) FlowLoop(b *Block) *GoMLFlowLoop { return p.s.loopnest.b2l[b.ID] }
func (l *loop) FlowHeader() *Block                     { return l.header }
func (l *loop) FlowOuter() *GoMLFlowLoop               { return l.outer }
func (l *loop) FlowDepth() int                         { return int(l.depth) }
func (l *loop) FlowUnavoidable()                       { l.containsUnavoidableCall = true }

func (b *Block) FlowSucc(i int) (*Block, int)  { e := b.Succs[i]; return e.b, e.i }
func (b *Block) FlowDistance(dst *Block) int32 { return branchDistance(b, dst) }
func (p *GoMLRegFlow) FlowRemat(id int) bool   { return p.s.values[id].rematerializeable }

// Snapshot/restore must preserve the dense iteration order. The allocator
// uses it to break ties between values with equal next-use distances.
func (p *GoMLRegFlow) FlowLive(b *Block) []GoMLFlowEntry { return p.s.live[b.ID] }
func (p *GoMLRegFlow) FlowSave(b *Block, m *GoMLFlowSet) {
	p.s.live[b.ID] = updateLive(m, p.s.live[b.ID])
}
func (p *GoMLRegFlow) FlowIn(l *GoMLFlowLoop) []GoMLFlowEntry { return p.headers[l] }
func (p *GoMLRegFlow) FlowSaveIn(l *GoMLFlowLoop, m *GoMLFlowSet) {
	if p.headers == nil {
		p.headers = make(map[*loop][]liveInfo)
	}
	p.headers[l] = updateLive(m, p.headers[l])
}
func (e liveInfo) FlowEntry() (int, int32, src.XPos)          { return int(e.ID), e.dist, e.pos }
func (m *sparseMapPos) FlowClear()                            { m.clear() }
func (m *sparseMapPos) FlowSet(id int, d int32, pos src.XPos) { m.set(ID(id), d, pos) }
func (m *sparseMapPos) FlowGet(id int) (int32, bool)          { return m.get(ID(id)), m.contains(ID(id)) }
func (m *sparseMapPos) FlowRemove(id int)                     { m.remove(ID(id)) }
func (m *sparseMapPos) FlowSize() int                         { return m.size() }
func (m *sparseMapPos) FlowAt(i int) (int, int32, src.XPos) {
	e := m.contents()[i]
	return int(e.key), e.val, e.pos
}
func (m *sparseMapPos) FlowAdjust(i int, d int32) int {
	e := &m.contents()[i]
	e.val += d
	return int(e.key)
}

func (r *GoMLRegAllocator) FlowStartDesired(b *Block) { r.desired.copy(&r.s.desired[b.ID]) }
func (r *GoMLRegAllocator) FlowMerge(b *Block) bool   { return r.s.desired[b.ID].merge(&r.desired) }
