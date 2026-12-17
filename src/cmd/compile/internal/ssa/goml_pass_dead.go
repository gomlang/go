// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/internal/src"
)

// The dead-code passes mutate existing nodes, without allocating new IDs.
// The host's indexes remain valid through the last compaction step.
func (h *GoMLHost) DeadShape() (entry, count, nb, nv int, allocated bool) {
	return int(h.f.Entry.ID), len(h.f.Blocks), len(h.blocks), len(h.values), h.f.RegAlloc != nil
}

func (h *GoMLHost) DeadFacts(id int) (op, nargs, uses int, memory, flags, effect, call, nilCheck bool) {
	v := h.value(id)
	info := &opcodeTable[v.Op]
	return int(v.Op), len(v.Args), int(v.Uses), v.Type.IsMemory(), v.Type.IsFlags(), info.hasSideEffects, info.call, info.nilCheck
}

func (h *GoMLHost) DeadAux(id int) (Aux, int64) {
	v := h.value(id)
	return v.Aux, v.AuxInt
}

func (h *GoMLHost) DeadSymbol(id int) (aux Aux, local, sym, write bool) {
	v := h.value(id)
	n, ok := v.Aux.(*ir.Name)
	e := v.Op.SymEffect()
	return v.Aux, ok && (n.Class == ir.PAUTO || isABIInternalParam(h.f, n)), e != SymNone, e == SymWrite
}

func (h *GoMLHost) DeadMemory(id int) (arg, block int) {
	if m := h.value(id).MemoryArg(); m != nil {
		return int(m.ID), int(m.Block.ID)
	}
	return -1, -1
}

func (h *GoMLHost) DeadCopyMemory(id int) {
	v := h.value(id)
	v.SetArgs1(v.MemoryArg())
	v.Aux, v.AuxInt, v.Op = nil, 0, OpCopy
}

func (h *GoMLHost) DeadKind(b int) int      { return int(h.block(b).Kind) }
func (h *GoMLHost) DeadRemoveEdge(b, i int) { h.block(b).removeEdge(i) }
func (h *GoMLHost) DeadPlain(b int) {
	block := h.block(b)
	block.Kind, block.Likely = BlockPlain, BranchUnknown
}
func (h *GoMLHost) DeadResetControls(b int) { h.block(b).ResetControls() }
func (h *GoMLHost) DeadResetArgs(id int)    { h.value(id).resetArgs() }
func (h *GoMLHost) DeadPhiPred(id, slot int) int {
	return int(h.value(id).Block.Preds[slot].b.ID)
}

// Access LocalSlots by their index in Names to retain compiler identity.
// The GoML pass chooses which entries survive and their destination slots.
func (h *GoMLHost) DeadNames() int          { return len(h.f.Names) }
func (h *GoMLHost) DeadNameSize(i int) int  { return len(h.f.NamedValues[*h.f.Names[i]]) }
func (h *GoMLHost) DeadNameAt(i, j int) int { return int(h.f.NamedValues[*h.f.Names[i]][j].ID) }
func (h *GoMLHost) DeadSetName(i, j, id int) {
	h.f.NamedValues[*h.f.Names[i]][j] = h.value(id)
}
func (h *GoMLHost) DeadEndName(i, dst, count int) {
	f := h.f
	name := f.Names[i]
	if count == 0 {
		delete(f.NamedValues, *name)
		return
	}
	f.Names[dst] = name
	values := f.NamedValues[*name]
	clear(values[count:])
	f.NamedValues[*name] = values[:count]
}
func (h *GoMLHost) DeadEndNames(n int) {
	clear(h.f.Names[n:])
	h.f.Names = h.f.Names[:n]
}

func (h *GoMLHost) deadPos(id int, block bool) src.XPos {
	if block {
		return h.block(id).Pos
	}
	return h.value(id).Pos
}
func (h *GoMLHost) DeadPosition(id int, block bool) (inl int, stmt, candidate bool) {
	p := h.deadPos(id, block)
	return h.f.Config.ctxt.PosTable.Pos(p).Base().InliningIndex(), p.IsStmt() == src.PosIsStmt, p.IsStmt() != src.PosNotStmt
}
func (h *GoMLHost) DeadClearLines() { h.f.cachedLineStarts.clear() }
func (h *GoMLHost) DeadSaveLine(id, index int) {
	h.f.cachedLineStarts.set(h.value(id).Pos, int32(index))
}
func (h *GoMLHost) DeadLineBlock(id int, block bool) int {
	if i, ok := h.f.cachedLineStarts.get(h.deadPos(id, block)); ok {
		return int(h.f.Blocks[i].ID)
	}
	return -1
}
func (h *GoMLHost) DeadStatement(id int, block bool) {
	if block {
		b := h.block(id)
		b.Pos = b.Pos.WithIsStmt()
		return
	}
	v := h.value(id)
	v.Pos = v.Pos.WithIsStmt()
	h.f.cachedLineStarts.remove(v.Pos)
}
func (h *GoMLHost) DeadOwner(id int) int { return int(h.value(id).Block.ID) }

// Compact the original slices in place. A negative slot returns the node
// to the compiler's free list, preserving the order of subsequent ID reuse.
func (h *GoMLHost) DeadPlaceValue(b, slot, id int) {
	if slot < 0 {
		h.f.freeValue(h.value(id))
		return
	}
	h.block(b).Values[slot] = h.value(id)
}
func (h *GoMLHost) DeadEndValues(b, n int) { h.block(b).truncateValues(n) }
func (h *GoMLHost) DeadPlaceBlock(slot, id int) {
	b := h.block(id)
	if slot < 0 {
		if len(b.Values) != 0 {
			b.Fatalf("live values in unreachable block %v: %v", b, b.Values)
		}
		h.f.freeBlock(b)
		return
	}
	h.f.Blocks[slot] = b
}
func (h *GoMLHost) DeadEndBlocks(n int) {
	clear(h.f.Blocks[n:])
	h.f.Blocks = h.f.Blocks[:n]
}
