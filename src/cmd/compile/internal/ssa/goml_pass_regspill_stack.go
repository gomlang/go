// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"fmt"
)

// GoMLStack exposes the allocator's cached tables, sparse-set operations
// and the final assignment of homes. The pass owns the liveness traversal,
// interference edges and all slot selection decisions.
type GoMLStack struct {
	*stackAllocState
	set   *sparseSet
	slots []int
	used  []bool
}

func (r *GoMLRegAllocator) StackBegin() (*GoMLStack, int, int, bool) {
	f := r.s.f
	debug := f.pass.debug > stackDebug
	if debug {
		fmt.Println("before stackalloc")
		fmt.Println(f.String())
	}
	n, nb := f.NumValues(), f.NumBlocks()
	s := newStackAllocState(f)
	s.f = f
	if cap(s.values) < n {
		s.values = make([]stackValState, n)
	} else {
		s.values = s.values[:n]
	}
	if cap(s.interfere) < n {
		s.interfere = make([][]ID, n)
	} else {
		s.interfere = s.interfere[:n]
	}
	if cap(s.names) < n {
		s.names = make([]LocalSlot, n)
	} else {
		s.names = s.names[:n]
	}
	s.live = make([][]ID, nb)
	return &GoMLStack{stackAllocState: s, set: f.newSparseSet(n)}, n, nb, debug
}
func (s *GoMLStack) StackBlocks() []*Block                   { return s.f.Blocks }
func (s *GoMLStack) StackEntry() *Block                      { return s.f.Entry }
func (s *GoMLStack) StackNamedSlots() []*LocalSlot           { return s.f.Names }
func (s *GoMLStack) StackNamedDefs(name *LocalSlot) []*Value { return s.f.NamedValues[*name] }
func (s *GoMLStack) StackHasHome(v *Value) bool              { return s.f.getHome(v.ID) != nil }
func (v *Value) StackOnWasm() bool                           { return v.OnWasmStack }
func (s *GoMLStack) StackDefine(v *Value, need, arg bool) {
	x := &s.values[v.ID]
	x.typ, x.needSlot, x.isArg, x.defBlock = v.Type, need, arg, v.Block.ID
	if need && s.f.pass.debug > stackDebug {
		fmt.Printf("%s needs a stack slot\n", v)
	}
}
func (s *GoMLStack) StackStore(id int, v *Value)         { s.values[id].spill = v }
func (s *GoMLStack) StackSpilled(id int) *Value          { return s.values[id].spill }
func (s *GoMLStack) StackNeed(id int) bool               { return s.values[id].needSlot }
func (s *GoMLStack) StackArg(id int) bool                { return s.values[id].isArg }
func (s *GoMLStack) StackDefBlock(id int) int            { return int(s.values[id].defBlock) }
func (id ID) StackIndex() int                            { return int(id) }
func (r *GoMLRegAllocator) StackOutgoing(b *Block) []ID  { return r.s.spillLive[b.ID] }
func (s *GoMLStack) StackUse(id int, b *Block, out bool) { s.values[id].addUseBlock(b, out) }
func (s *GoMLStack) StackUseCount(id int) int            { return len(s.values[id].useBlocks) }
func (s *GoMLStack) StackUseAt(id, i int) (*Block, bool) {
	use := s.values[id].useBlocks[i]
	return use.b, use.liveout
}
func (s *GoMLStack) StackPush(b *Block, id int) { s.live[b.ID] = append(s.live[b.ID], ID(id)) }
func (s *GoMLStack) StackLiveStart(b *Block) {
	s.set.clear()
	s.set.addAll(s.live[b.ID])
}
func (s *GoMLStack) StackLiveAdd(id int)    { s.set.add(ID(id)) }
func (s *GoMLStack) StackLiveRemove(id int) { s.set.remove(ID(id)) }
func (s *GoMLStack) StackLiveSet() []ID     { return s.set.contents() }
func (s *GoMLStack) StackSameType(a, b int) bool {
	return s.values[a].typ.Compare(s.values[b].typ) == types.CMPeq
}
func (s *GoMLStack) StackLink(a, b int) {
	s.interfere[a] = append(s.interfere[a], ID(b))
	s.interfere[b] = append(s.interfere[b], ID(a))
}
func (s *GoMLStack) StackInterference(id int) []ID { return s.interfere[id] }
func (s *GoMLStack) StackTraceLive(b *Block)       { fmt.Printf("stacklive %s %v\n", b, s.live[b.ID]) }
func (s *GoMLStack) StackTraceEdges(id int) {
	fmt.Printf("v%d interferes with", id)
	for _, i := range s.interfere[id] {
		fmt.Printf(" v%d", i)
	}
	fmt.Println()
}

func (n *LocalSlot) StackArgMatches(v *Value) bool {
	aux := v.Aux.(*AuxNameOffset)
	return n.N == aux.Name && n.Off == aux.Offset
}
func (n *LocalSlot) StackParameter() bool { return n.N.Class == ir.PPARAM }
func (s *GoMLStack) StackSkipName(n *LocalSlot, v *Value, reg bool) {
	if reg {
		fmt.Printf("stackalloc register arg %s skipping name %s\n", v, n)
	} else {
		fmt.Printf("stackalloc PPARAM name %s skipping non-Arg %s\n", n, v)
	}
}
func (s *GoMLStack) StackHasName(id int) bool { return s.names[id] != (LocalSlot{}) }
func (s *GoMLStack) StackName(n *LocalSlot, v *Value) {
	if s.f.pass.debug > stackDebug {
		fmt.Printf("stackalloc value %s to name %s\n", v, *n)
	}
	s.names[v.ID] = *n
}
func (s *GoMLStack) StackCheckArg(v *Value) {
	if v.Aux == nil {
		s.f.Fatalf("%s has nil Aux\n", v.LongString())
	}
}
func (s *GoMLStack) StackBindArg(v *Value) {
	loc := LocalSlot{N: v.Aux.(*ir.Name), Type: v.Type, Off: v.AuxInt}
	if s.f.pass.debug > stackDebug {
		fmt.Printf("stackalloc OpArg %s to %s\n", v, loc)
	}
	s.f.setHome(v, loc)
}
func (s *GoMLStack) StackCandidate(id int, v *Value) (LocalSlot, bool) {
	loc := s.names[id]
	return loc, loc.N != nil && v.Type.Compare(loc.Type) == types.CMPeq
}
func (s *GoMLStack) StackOverlaps(n LocalSlot, id int) bool {
	h := s.f.getHome(ID(id))
	return h != nil && h.(LocalSlot).N == n.N && h.(LocalSlot).Off == n.Off
}
func (s *GoMLStack) StackScratch() ([]int, []bool) {
	n := s.f.NumValues()
	s.slots = s.f.Cache.allocIntSlice(n)
	s.used = s.f.Cache.allocBoolSlice(n)
	return s.slots, s.used
}
func (s *GoMLStack) StackNew(v *Value) LocalSlot {
	return LocalSlot{N: s.f.NewLocal(v.Pos, v.Type), Type: v.Type}
}
func (s *GoMLStack) StackBind(v *Value, loc LocalSlot) {
	if s.f.pass.debug > stackDebug {
		fmt.Printf("stackalloc %s to %s\n", v, loc)
	}
	s.f.setHome(v, loc)
}
func (r *GoMLRegAllocator) StackDone(s *GoMLStack, args, skipped, named, autos, reused, self int) {
	f := s.f
	f.Cache.freeBoolSlice(s.used)
	f.Cache.freeIntSlice(s.slots)
	f.retSparseSet(s.set)
	if f.pass.stats > 0 {
		f.LogStat("stack_alloc_stats", int32(args), "arg_slots", int32(skipped), "slot_not_needed",
			int32(named), "named_slots", int32(autos), "auto_slots", int32(reused), "reused_slots", int32(self), "self_interfering")
	}
	r.stack = s.live
	putStackAllocState(s.stackAllocState)
}
