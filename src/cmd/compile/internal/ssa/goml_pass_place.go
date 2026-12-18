// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/internal/src"
	"slices"
)

// Placement passes read the live ID index. They may rearrange f.Blocks
// without changing the IDs used by the cached loop and dominator analyses.

func (h *GoMLHost) PlaceOrder(order []int, laidOut bool) {
	f := h.f
	if laidOut {
		f.Blocks = make([]*Block, len(order), f.NumBlocks())
		f.laidout = true
	}
	for i, id := range order {
		f.Blocks[i] = h.block(id)
	}
	if len(order) < len(f.Blocks) {
		f.invalidateCFG()
		clear(f.Blocks[len(order):])
		f.Blocks = f.Blocks[:len(order)]
	}
}

func (h *GoMLHost) PlaceLoop(b int) (header, outer, depth int) {
	l := h.f.loopnest().b2l[b]
	if l == nil {
		return -1, -1, -1
	}
	outer = -1
	if l.outer != nil {
		outer = int(l.outer.header.ID)
	}
	return int(l.header.ID), outer, int(l.depth)
}

// Sort the loopnest indices using the same (unstable) sort as loopRotate.
// Equal-depth loops must be visited in exactly the same order.
func (h *GoMLHost) PlaceLoopHeaders() []int {
	nest := h.f.loopnest()
	if nest.hasIrreducible {
		return nil
	}
	order := make([]int, len(nest.loops))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		return int(nest.loops[j].depth) - int(nest.loops[i].depth)
	})
	for i, idx := range order {
		order[i] = int(nest.loops[idx].header.ID)
	}
	return order
}

func (h *GoMLHost) PlaceHot(id int, rotated bool) {
	b := h.block(id)
	b.Hotness |= HotInitial
	if h.f.IsPgoHot {
		b.Hotness |= HotPgo
	}
	if rotated {
		b.Hotness |= HotNotFlowIn
	}
}

func (h *GoMLHost) PlacePredict(b *Block, p BranchPrediction, update bool, low, high int) {
	f := h.f
	if f.pass.debug > 0 {
		if low < 0 {
			f.Warnl(b.Pos, "Branch prediction rule stay in loop%s", describePredictionAgrees(b, p))
		} else {
			describeBranchPrediction(f, b, int8(low), int8(high), p)
		}
	}
	if update {
		b.Likely = p
	}
}

func (h *GoMLHost) PlaceTrace(b *Block, local, certain int) {
	if h.f.pass.debug > 2 {
		h.f.Warnl(b.Pos, "BP: Block %s, local=%s, certain=%s", b, bllikelies[local-blMin], bllikelies[certain-blMin])
	}
}

// PlaceLink updates the two ends of one CFG edge. A negative slot means
// append. The caller invalidates the CFG once, after all splices are done.
func (h *GoMLHost) PlaceLink(p, pi, s, si int) {
	from, to := h.block(p), h.block(s)
	if pi < 0 {
		pi = len(from.Succs)
		from.Succs = append(from.Succs, Edge{})
	}
	if si < 0 {
		si = len(to.Preds)
		to.Preds = append(to.Preds, Edge{})
	}
	from.Succs[pi] = Edge{to, si}
	to.Preds[si] = Edge{from, pi}
}

func (h *GoMLHost) PlaceNewPlain(p int) int {
	b := h.f.NewBlock(BlockPlain)
	b.Pos = h.block(p).Pos
	if h.f.pass.debug > 0 {
		h.f.Warnl(b.Pos, "split critical edge")
	}
	id := int(b.ID)
	if id == len(h.blocks) {
		h.blocks = append(h.blocks, b)
	} else {
		h.blocks[id] = b
	}
	return id
}

func (h *GoMLHost) PlaceDropPred(b, phi, i int) {
	block := h.block(b)
	block.removePred(i)
	block.removePhiArg(h.value(phi), i)
}

// PlaceStatement preserves source stepping on the first usable instruction
// of the successor (or on its terminator if no instruction qualifies).
func (h *GoMLHost) PlaceStatement(b, s int) {
	pos := h.block(b).Pos
	if pos.IsStmt() != src.PosIsStmt {
		return
	}
	succ := h.block(s)
	for _, v := range succ.Values {
		if !isPoorStatementOp(v.Op) {
			if v.Pos.SameFileAndLine(pos) {
				v.Pos = v.Pos.WithIsStmt()
			}
			return
		}
	}
	if succ.Pos.SameFileAndLine(pos) {
		succ.Pos = succ.Pos.WithIsStmt()
	}
}

func (h *GoMLHost) PlacePrepend(b, s int, ids []int) {
	block, succ := h.block(b), h.block(s)
	for i, id := range ids {
		v := h.value(id)
		v.Block = succ
		block.Values[i] = v
	}
	block.Values = block.Values[:len(ids)]
	succ.Values = slices.Insert(succ.Values, 0, block.Values...)
}

func (v *Value) PlaceChecksNil() bool { return opcodeTable[v.Op].nilCheck }
func (h *GoMLHost) PlaceNoOpt() bool  { return base.Flag.N != 0 }

type GoMLPlaceLCA struct {
	h   *GoMLHost
	lca *lcaRange
}

func (h *GoMLHost) PlaceLCA() *GoMLPlaceLCA {
	return &GoMLPlaceLCA{h, makeLCArange(h.f)}
}

func (a *GoMLPlaceLCA) Find(x, y int) int {
	return int(a.lca.find(a.h.block(x), a.h.block(y)).ID)
}

func (b *Block) PlaceMove(i int, to *Block) {
	v := b.Values[i]
	if b.Func.pass.debug > 0 {
		b.Func.Warnl(v.Pos, "%v is moved", v.Op)
	}
	to.Values = append(to.Values, v)
	v.Block = to
	last := len(b.Values) - 1
	b.Values[i] = b.Values[last]
	b.Values[last] = nil
	b.Values = b.Values[:last]
}
