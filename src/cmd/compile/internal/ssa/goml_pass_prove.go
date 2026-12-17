// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

type GoMLProof struct {
	f     *Func
	ft    *factsTable
	vars  []indVar
	bound map[*Block]indVar
	idom  []*Block
	dom   SparseTree
}

func (h *GoMLHost) PassFacts() *GoMLProof {
	f := h.f
	iv := findIndVar(f)
	return &GoMLProof{f: f, ft: newFactsTable(f), vars: iv, bound: make(map[*Block]indVar), idom: f.Idom(), dom: f.Sdom()}
}
func (s *GoMLProof) Induction(i int) (*Value, *Value) {
	if i >= len(s.vars) {
		return nil, nil
	}
	v := s.vars[i]
	return v.ind, v.nxt
}
func (s *GoMLProof) Bind(i int) { v := s.vars[i]; s.bound[v.entry] = v }
func (s *GoMLProof) SliceFact(v *Value, capacity bool) {
	m := &s.ft.lens
	if capacity {
		m = &s.ft.caps
	}
	if *m == nil {
		*m = make(map[ID]*Value)
	}
	id := v.Args[0].ID
	if x := (*m)[id]; x != nil {
		s.ft.update(v.Block, v, x, signed, eq)
	} else {
		(*m)[id] = v
	}
}
func (s *GoMLProof) Checkpoint() { s.ft.checkpoint() }
func (s *GoMLProof) Restore()    { s.ft.restore() }
func (s *GoMLProof) InductionFacts(b *Block) {
	if iv, ok := s.bound[b]; ok {
		addIndVarRestrictions(s.ft, s.idom[b.ID], iv)
	}
}
func (s *GoMLProof) Branch(b *Block) int        { return int(getBranch(s.dom, s.idom[b.ID], b)) }
func (s *GoMLProof) Assume(b *Block, br int)    { addBranchRestrictions(s.ft, s.idom[b.ID], branch(br)) }
func (s *GoMLProof) SliceLengths(b *Block) bool { addSlicesOfSameLen(s.ft, b); return !s.ft.unsat }
func (s *GoMLProof) Prune(b *Block, br int)     { removeBranch(s.idom[b.ID], branch(br)) }
func (s *GoMLProof) Topo(b *Block)              { s.ft.topoSortValuesInBlock(b) }
func (s *GoMLProof) Flow(v *Value)              { s.ft.flowLimit(v) }
func (s *GoMLProof) Fold(v *Value)              { s.ft.constantFoldArguments(v) }
func (s *GoMLProof) Fact(v *Value)              { s.ft.addValueFact(v.Block, v) }
func (s *GoMLProof) Simplify(v *Value)          { s.ft.simplifyValue(v.Block, v) }
func (s *GoMLProof) FinishBlock(b *Block)       { s.ft.simplifyBlock(s.dom, b) }
func (s *GoMLProof) Child(b *Block) *Block      { return s.dom.Child(b) }
func (s *GoMLProof) Sibling(b *Block) *Block    { return s.dom.Sibling(b) }
func (s *GoMLProof) Close()                     { s.ft.cleanup(s.f) }
