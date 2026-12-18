// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// Structural replay retains object identity for named values, debug info,
// constant caches and target side tables. It is only used for a checked,
// unmodified snapshot. Transformations go through the edit log below.
func (h *GoMLHost) BeginReplay(generation, entry int) {
	h.CheckGeneration(generation)
	h.f.Entry = h.block(entry)
	h.f.Blocks = h.f.Blocks[:0]
}

func (h *GoMLHost) ReplayBlock(id, kind int, pos src.XPos, aux Aux, auxInt int64, likely int, flags bool, hotness int, features uint32) {
	b := h.block(id)
	h.f.Blocks = append(h.f.Blocks, b)
	b.Kind, b.Pos, b.Aux, b.AuxInt = BlockKind(kind), pos, aux, auxInt
	b.Likely, b.FlagsLiveAtEnd, b.Hotness, b.CPUfeatures = BranchPrediction(likely), flags, Hotness(hotness), CPUfeatures(features)
	b.Preds, b.Succs, b.Values = b.Preds[:0], b.Succs[:0], b.Values[:0]
	b.Controls = [2]*Value{}
}

func (h *GoMLHost) ReplayEdge(id int, pred bool, other, slot int) {
	b := h.block(id)
	e := Edge{h.block(other), slot}
	if pred {
		b.Preds = append(b.Preds, e)
	} else {
		b.Succs = append(b.Succs, e)
	}
}

func (h *GoMLHost) ReplayControl(id, i, v int) { h.block(id).Controls[i] = h.value(v) }

func (h *GoMLHost) ReplayValue(id, block, opcode int, ty *types.Type, aux Aux, auxInt int64, pos src.XPos, uses int, wasm bool, home Location) {
	v, b := h.value(id), h.block(block)
	b.Values = append(b.Values, v)
	v.Block, v.Op, v.Type, v.Aux, v.AuxInt = b, Op(opcode), ty, aux, auxInt
	v.Pos, v.Uses, v.OnWasmStack = pos, int32(uses), wasm
	v.Args = v.Args[:0]
	if id < len(h.f.RegAlloc) {
		h.f.RegAlloc[id] = home
	}
}

func (h *GoMLHost) ReplayArg(id, arg int) {
	v := h.value(id)
	v.Args = append(v.Args, h.value(arg))
}

type gomlEdit struct {
	id     int
	op     Op
	source int
	bits   int64
}

func (h *GoMLHost) ReplaceCopy(id, source int) {
	h.edits = append(h.edits, gomlEdit{id: id, op: OpCopy, source: source})
}

func (h *GoMLHost) ReplaceInt(id, opcode int, bits int64) {
	h.edits = append(h.edits, gomlEdit{id: id, op: Op(opcode), source: -1, bits: bits})
}

// Validate the whole batch before mutating any value. The native reset and
// copyOf routines maintain use counts and evict modified cached constants.
func (h *GoMLHost) Commit(generation int) bool {
	h.CheckGeneration(generation)
	if len(h.edits) == 0 {
		return false
	}
	seen := make([]bool, len(h.values))
	for _, e := range h.edits {
		v := h.value(e.id)
		if seen[e.id] || opcodeTable[v.Op].hasSideEffects {
			h.Reject(int(v.Block.ID), e.id, "invalid edit target")
		}
		seen[e.id] = true
		if h.mode&1 != 0 && (v.Op == OpIsInBounds || v.Op == OpIsSliceInBounds) &&
			v.Type.IsBoolean() && e.source == -1 && e.op == OpConstBool && e.bits == 1 {
			continue
		}
		if !v.Type.IsInteger() {
			h.Reject(int(v.Block.ID), e.id, "invalid edit target")
		}
		if e.source >= 0 {
			if !h.CanForwardInteger(e.id, e.source) {
				h.Reject(int(v.Block.ID), e.id, "unavailable copy")
			}
		} else if !gomlConstantMatches(v.Type, e.op) {
			h.Reject(int(v.Block.ID), e.id, "invalid constant width")
		}
	}
	for _, e := range h.edits {
		v := h.value(e.id)
		if e.source >= 0 {
			v.copyOf(h.value(e.source))
		} else {
			v.reset(e.op)
			v.AuxInt = e.bits
		}
	}
	h.changes += len(h.edits)
	h.edits = h.edits[:0]
	h.generation++
	h.step = "goml generic"
	if checkEnabled {
		checkFunc(h.f)
	}
	return true
}

func gomlConstantMatches(t *types.Type, op Op) bool {
	switch op {
	case OpConst8:
		return t.Size() == 1
	case OpConst16:
		return t.Size() == 2
	case OpConst32:
		return t.Size() == 4
	case OpConst64:
		return t.Size() == 8
	}
	return false
}
