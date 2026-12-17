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

func (r *GoMLRegAllocator) FlowInit() *GoMLRegFlow {
	s := r.s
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

func (p *GoMLRegFlow) FlowDepthOrder() []*loop {
	loops := slices.Clone(p.s.loopnest.loops)
	slices.SortFunc(loops, func(a, b *loop) int { return cmp.Compare(a.depth, b.depth) })
	return loops
}

// Snapshot/restore must preserve the dense iteration order. The allocator
// uses it to break ties between values with equal next-use distances.
func (p *GoMLRegFlow) FlowSave(b *Block, m *sparseMapPos) {
	p.s.live[b.ID] = updateLive(m, p.s.live[b.ID])
}
func (p *GoMLRegFlow) FlowIn(l *loop) []liveInfo { return p.headers[l] }
func (p *GoMLRegFlow) FlowSaveIn(l *loop, m *sparseMapPos) {
	if p.headers == nil {
		p.headers = make(map[*loop][]liveInfo)
	}
	p.headers[l] = updateLive(m, p.headers[l])
}
func (m *sparseMapPos) FlowGet(id ID) (int32, bool) { return m.get(id), m.contains(id) }
func (m *sparseMapPos) FlowAt(i int) (ID, int32, src.XPos) {
	e := m.contents()[i]
	return e.key, e.val, e.pos
}
func (m *sparseMapPos) FlowAdjust(i int, d int32) ID {
	e := &m.contents()[i]
	e.val += d
	return e.key
}

func (r *GoMLRegAllocator) FlowStartDesired(b *Block) { r.desired.copy(&r.s.desired[b.ID]) }
func (r *GoMLRegAllocator) FlowMerge(b *Block) bool   { return r.s.desired[b.ID].merge(&r.desired) }
