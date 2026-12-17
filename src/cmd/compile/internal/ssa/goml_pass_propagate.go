// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

type GoMLSCCP = worklist

func (h *GoMLHost) PassPropagation() *GoMLSCCP {
	f := h.f
	t := &worklist{
		f:            f,
		edges:        []Edge{{f.Entry, 0}},
		visited:      make(map[Edge]bool),
		defUse:       make(map[*Value][]*Value),
		defBlock:     make(map[*Value][]*Block),
		latticeCells: make(map[*Value]lattice),
		visitedBlock: f.Cache.allocBoolSlice(f.NumBlocks()),
	}
	t.buildDefUses()
	return t
}
func (t *worklist) NextEdge() (*Block, bool) {
	for len(t.edges) > 0 {
		e := t.edges[0]
		t.edges = t.edges[1:]
		if t.visited[e] {
			continue
		}
		first := !t.visitedBlock[e.b.ID]
		t.visited[e] = true
		t.visitedBlock[e.b.ID] = true
		return e.b, first
	}
	return nil, false
}
func (t *worklist) NextUse() *Value {
	if len(t.uses) == 0 {
		return nil
	}
	v := t.uses[0]
	t.uses = t.uses[1:]
	return v
}
func (v *Value) PassCandidate() bool             { return possibleConst(v) }
func (v *Value) PassLiteral() bool               { return isConst(v) }
func (t *worklist) Visited(v *Value, i int) bool { return t.visited[Edge{v.Block, i}] }
func (t *worklist) Get(v *Value) (int, *Value)   { l := t.getLatticeCell(v); return int(l.tag), l.val }
func (t *worklist) Set(v *Value, tag int, c *Value) {
	old := t.getLatticeCell(v)
	cell := lattice{int8(tag), c}
	if old.tag > cell.tag {
		t.f.Fatalf("Must lower lattice\n")
	}
	t.latticeCells[v] = cell
	if !equals(old, cell) {
		t.addUses(v)
	}
}
func (t *worklist) Eval(v, x, y *Value) *Value {
	if y == nil {
		return computeLattice(t.f, v, x).val
	}
	return computeLattice(t.f, v, x, y).val
}
func (t *worklist) Propagate(b *Block) { t.propagate(b) }
func (t *worklist) Finish() {
	n, m := t.replaceConst()
	f := t.f
	if f.pass.debug > 0 && (n > 0 || m > 0) {
		f.Warnl(f.Entry.Pos, "Phase SCCP for %v : %v constants, %v dce", f.Name, n, m)
	}
	f.Cache.freeBoolSlice(t.visitedBlock)
}

func (h *GoMLHost) PassUnaligned() bool          { return h.f.Config.unalignedOK }
func (v *Value) PassWidenLoads(width int64) bool { return combineLoads(v, width) }
func (v *Value) PassWidenStores()                { combineStores(v) }
func (v *Value) PassStoreSize() int64            { return GoMLStoreType(v.Aux).Size() }
