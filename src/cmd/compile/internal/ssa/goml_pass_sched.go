// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"cmp"
	"container/heap"
	"slices"
	"sort"
)

// Reuse the native priority ordering, including source positions, register
// pressure heuristics, and target type comparisons. GoML constructs the
// constraints and decides when to enqueue each instruction.
type GoMLSchedule struct {
	q     ValHeap
	edges []goMLScheduleEdge
}
type goMLScheduleEdge struct{ from, to int }

func (h *GoMLHost) SchedNew() (*GoMLSchedule, bool) {
	f := h.f
	s := &GoMLSchedule{}
	s.q.score = f.Cache.allocInt8Slice(f.NumValues())
	s.q.inBlockUses = f.Cache.allocBoolSlice(f.NumValues())
	return s, f.Config.optimize
}
func (h *GoMLHost) SchedFinish(s *GoMLSchedule) {
	h.f.Cache.freeBoolSlice(s.q.inBlockUses)
	h.f.Cache.freeInt8Slice(s.q.score)
	h.f.scheduled = true
}
func (s *GoMLSchedule) SchedLocal(id int)              { s.q.inBlockUses[id] = true }
func (s *GoMLSchedule) SchedPriority(id int) int       { return int(s.q.score[id]) }
func (s *GoMLSchedule) SchedSetPriority(id, score int) { s.q.score[id] = int8(score) }
func (s *GoMLSchedule) SchedClear()                    { s.edges = s.edges[:0] }
func (s *GoMLSchedule) SchedEdge(from, to int)         { s.edges = append(s.edges, goMLScheduleEdge{from, to}) }
func (s *GoMLSchedule) SchedSort() {
	slices.SortFunc(s.edges, func(a, b goMLScheduleEdge) int { return cmp.Compare(a.from, b.from) })
}
func (s *GoMLSchedule) SchedRange(id int) (int, int) {
	i := sort.Search(len(s.edges), func(i int) bool { return s.edges[i].from >= id })
	j := sort.Search(len(s.edges), func(i int) bool { return s.edges[i].from > id })
	return i, j
}
func (s *GoMLSchedule) SchedTarget(i int) int { return s.edges[i].to }
func (s *GoMLSchedule) SchedPush(v *Value)    { heap.Push(&s.q, v) }
func (s *GoMLSchedule) SchedPop() *Value {
	if s.q.Len() == 0 {
		return nil
	}
	return heap.Pop(&s.q).(*Value)
}
func (h *GoMLHost) SchedValue(id int) *Value    { return h.value(id) }
func (v *Value) SchedFlags() (bool, bool)       { return v.hasFlagInput(), v.isFlagOp() }
func (v *Value) SchedVoid()                     { v.Type = types.TypeVoid }
func (v *Value) SchedClobber() bool             { return v.clobbersFlags() }
func (v *Value) SchedSplit() bool               { return v.Block.Func.Config.splitLoad(v) }
func (v *Value) SchedCopyFlags(b *Block) *Value { return copyFlags(v, b) }
func (b *Block) SchedEmit(v *Value)             { b.Values = append(b.Values, v) }
func (b *Block) SchedStart()                    { b.Values = b.Values[:0] }
func (b *Block) SchedSet(i int, v *Value)       { b.Values[i] = v }
func (b *Block) SchedLiveOut(live bool)         { b.FlagsLiveAtEnd = live }

// storeOrder is shared with other native passes. Keep its cache and
// dominator links on the Go side for the duration of a single walk.
type GoMLNilOrder struct {
	dom     SparseTree
	set     *sparseSet
	numbers []int32
}

func (h *GoMLHost) SchedNilStart() *GoMLNilOrder {
	f := h.f
	return &GoMLNilOrder{f.Sdom(), f.newSparseSet(f.NumValues()), f.Cache.allocInt32Slice(f.NumValues())}
}
func (h *GoMLHost) SchedNilFinish(s *GoMLNilOrder) {
	h.f.Cache.freeInt32Slice(s.numbers)
	h.f.retSparseSet(s.set)
}
func (s *GoMLNilOrder) SchedOrder(b *Block)          { b.Values = storeOrder(b.Values, s.set, s.numbers) }
func (s *GoMLNilOrder) SchedChild(b *Block) *Block   { return s.dom[b.ID].child }
func (s *GoMLNilOrder) SchedSibling(b *Block) *Block { return s.dom[b.ID].sibling }
func (v *Value) SchedTrue()                          { v.reset(OpConstBool); v.AuxInt = 1 }
func (v *Value) SchedCopyCheck(a *Value)             { v.Op = OpCopy; v.SetArgs1(a) }
func (v *Value) SchedWarn() {
	f := v.Block.Func
	if f.fe.Debug_checknil() && v.Pos.Line() > 1 {
		f.Warnl(v.Pos, "removed nil check")
	}
}
func (v *Value) SchedSaveLine(clear bool) {
	if v.Pos.IsStmt() == src.PosIsStmt {
		v.Block.Func.cachedLineStarts.add(v.Pos)
		if clear {
			v.Pos = v.Pos.WithNotStmt()
		}
	}
}
func (v *Value) SchedRestore(late bool) {
	pending := v.Block.Func.cachedLineStarts
	if late {
		if notStmtBoundary(v.Op) {
			return
		}
	} else if v.Pos.IsStmt() == src.PosNotStmt || isPoorStatementOp(v.Op) {
		return
	}
	if pending.contains(v.Pos) {
		v.Pos = v.Pos.WithIsStmt()
		pending.remove(v.Pos)
	}
}
func (b *Block) SchedEndLine(remove bool) {
	pending := b.Func.cachedLineStarts
	if pending.contains(b.Pos) {
		b.Pos = b.Pos.WithIsStmt()
		if remove {
			pending.remove(b.Pos)
		}
	}
}
func (v *Value) SchedSameLine(u *Value) bool { return v.Pos.SameFileAndLine(u.Pos) }
func (v *Value) SchedTakePos(u *Value)       { v.Pos = u.Pos }
func (v *Value) SchedHasPointers() bool      { return v.Aux.(*ir.Name).Type().HasPointers() }
func (v *Value) SchedFaults() (bool, bool, bool) {
	op := &opcodeTable[v.Op]
	return op.faultOnNilArg0, op.faultOnNilArg1, faultOnLoad
}
func (v *Value) SchedOffset() (bool, int64, int64) {
	return v.Aux != nil, int64(ValAndOff(v.AuxInt).Off()), minZeroPage
}
