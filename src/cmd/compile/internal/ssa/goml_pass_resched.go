// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
)

// Keep the ordered dominator links and the compiler's rewrite records
// stable until GoML has collected every use of the displaced memory.
type GoMLResched struct {
	f        *Func
	dom      SparseTree
	parents  []*Block
	changes  map[*Block]rewrite
	frontier map[rewriteTarget]bool
}

func (h *GoMLHost) ReschedNoSplit() bool { return h.f.NoSplit }
func (h *GoMLHost) ReschedPlan() *GoMLResched {
	f := h.f
	parents := f.Idom()
	dom := newSparseOrderedTree(f, parents, f.postorder())
	if f.pass.debug > 1 {
		fmt.Printf("before %s = %s\n", f.Name, dom.treestructure(f.Entry))
	}
	return &GoMLResched{f: f, dom: dom, parents: parents, changes: make(map[*Block]rewrite), frontier: make(map[rewriteTarget]bool)}
}
func (b *Block) ReschedInit() *Value { return b.NewValue0(b.Pos, OpInitMem, types.TypeMem) }
func (b *Block) ReschedSelect(v *Value, tuple bool) *Value {
	if tuple {
		return b.NewValue1(v.Pos, OpSelect1, types.TypeMem, v)
	}
	return b.NewValue1I(v.Pos, OpSelectN, types.TypeMem, int64(v.Type.NumFields()-1), v)
}
func (p *GoMLResched) ReschedParent(b *Block) *Block     { return p.parents[b.ID] }
func (p *GoMLResched) ReschedChild(b *Block) *Block      { return p.dom[b.ID].child }
func (p *GoMLResched) ReschedSibling(b *Block) *Block    { return p.dom[b.ID].sibling }
func (p *GoMLResched) ReschedDominates(a, b *Block) bool { return p.dom.isAncestor(a, b) }
func (p *GoMLResched) ReschedPhi(b *Block, old *Value) *Value {
	phi := newPhiFor(b, old)
	p.changes[b] = rewrite{before: old, after: phi}
	return phi
}
func (p *GoMLResched) ReschedChange(b *Block) (*Value, *Value, int) {
	r := p.changes[b]
	return r.before, r.after, len(r.rewrites)
}
func (p *GoMLResched) ReschedReserved(v *Value, slot int) bool {
	return p.frontier[rewriteTarget{v, slot}]
}
func (p *GoMLResched) ReschedTarget(header, from *Block, v *Value, slot int, phi bool) {
	t := rewriteTarget{v, slot}
	r := p.changes[header]
	r.rewrites = append(r.rewrites, t)
	p.changes[header] = r
	if phi {
		p.frontier[t] = true
	}
	if p.f.pass.debug > 1 {
		if phi {
			fmt.Printf("added phi target for h=%v, b=%v, s=%v, x=%v, y=%v, tgt.v=%s, tgt.i=%d\n", header, from, v.Block, r.before, r.after, v.LongString(), slot)
		} else {
			fmt.Printf("added block target for h=%v, b=%v, x=%v, y=%v, tgt.v=%s, tgt.i=%d\n", header, from, r.before, r.after, v, slot)
		}
	}
}
func (p *GoMLResched) ReschedUse(b *Block, i int) (*Value, int) {
	t := p.changes[b].rewrites[i]
	return t.v, t.i
}
func (p *GoMLResched) ReschedTrace(b *Block, mem *Value) {
	if p.f.pass.debug > 2 {
		fmt.Printf("memDefsAtBlockEnds[%s] = %s\n", b, mem)
	}
}
func (p *GoMLResched) ReschedDump(stage string) {
	if p.f.pass.debug > 0 {
		for b, r := range p.changes {
			fmt.Printf("%s b=%s, rewrite=%s\n", stage, b, r.String())
		}
	}
}
func (h *GoMLHost) ReschedSplit(header *Block, slot int, mem *Value) {
	insertReschedCheck(h.f, edgeMem{Edge{header, slot}, mem})
}
func (h *GoMLHost) ReschedAfter() {
	f := h.f
	if f.pass.debug > 1 {
		dom := newSparseTree(f, f.Idom())
		fmt.Printf("after %s = %s\n", f.Name, dom.treestructure(f.Entry))
	}
}
