// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"fmt"
)

// GoMLRegEdge exposes the mutable location index used while fixing up one
// edge. GoML owns the move list, including all phi references and retries.
// Reuse set and erase to keep the reverse index and register masks in sync.
type GoMLRegEdge struct {
	edgeState
	stack [][]ID
}

func (r *GoMLRegAllocator) EdgeState() *GoMLRegEdge {
	e := &GoMLRegEdge{stack: r.stack}
	e.s = r.s
	e.cache = make(map[ID][]*Value)
	e.contents = make(map[Location]contentRecord)
	return e
}

func (e *GoMLRegEdge) EdgeReset(p, b *Block) (end, spills, start int, noPos src.XPos) {
	e.p, e.b = p, b
	clear(e.cache)
	clear(e.contents)
	e.cachedVals = e.cachedVals[:0]
	e.usedRegs, e.uniqueRegs, e.finalRegs, e.rematerializeableRegs = 0, 0, 0, 0
	if e.s.f.pass.debug > regDebug {
		fmt.Printf("edge %s->%s\n", p, b)
	}
	return len(e.s.endRegs[p.ID]), len(e.stack[p.ID]), len(e.s.startRegs[b.ID]), src.NoXPos
}

func (e *GoMLRegEdge) EdgeEnd(i int) (Location, ID, *Value) {
	x := e.s.endRegs[e.p.ID][i]
	return &e.s.registers[x.r], x.v.ID, x.c
}

func (e *GoMLRegEdge) EdgeSpill(i int) (Location, ID, *Value) {
	id := e.stack[e.p.ID][i]
	v := e.s.orig[id]
	return e.s.f.getHome(id), v.ID, e.s.values[v.ID].spill
}

func (e *GoMLRegEdge) EdgeDominates(v *Value) bool {
	return e.s.sdom.IsAncestorEq(v.Block, e.p)
}

func (e *GoMLRegEdge) EdgeStart(i int) (Location, ID, src.XPos) {
	x := e.s.startRegs[e.b.ID][i]
	return &e.s.registers[x.r], x.v.ID, x.pos
}

func (e *GoMLRegEdge) EdgeHome(v *Value) (Location, bool) {
	h := e.s.f.getHome(v.ID)
	return h, h != nil
}

func GoMLRegEdgeLocation(h Location) (num register, ty *types.Type) {
	if r, ok := h.(*Register); ok {
		return register(r.num), nil
	}
	return noRegister, h.(LocalSlot).Type
}

func (e *GoMLRegEdge) EdgeContents(loc Location) (ID, *Value) {
	c := e.contents[loc]
	return c.vid, c.c
}

func (e *GoMLRegEdge) EdgeAvailable(id ID) []*Value { return e.cache[id] }

func (e *GoMLRegEdge) EdgeRegister(i register) Location { return &e.s.registers[i] }
func (e *GoMLRegEdge) EdgeSlot(v *Value) Location {
	return LocalSlot{N: e.s.f.NewLocal(v.Pos, v.Type), Type: v.Type}
}

// Marking an existing value is different from installing a new one. Its
// cached representative and the register masks stay as they were.
func (e *GoMLRegEdge) EdgeMark(loc Location, pos src.XPos) {
	c := e.contents[loc]
	c.final, c.pos = true, pos
	e.contents[loc] = c
}
func (e *GoMLRegEdge) EdgeUseCopy(c *Value) {
	if _, ok := e.s.copies[c]; ok {
		e.s.copies[c] = true
	}
}

func (e *GoMLRegEdge) EdgeExtraCount() int { return len(e.extra) }
func (e *GoMLRegEdge) EdgeExtra(i int) (Location, ID, src.XPos) {
	d := e.extra[i]
	return d.loc, d.vid, d.pos
}
func (e *GoMLRegEdge) EdgeClearExtra() { e.extra = e.extra[:0] }

func (e *GoMLRegEdge) EdgeCheckLoad(loc Location, x *Value, cycle bool) {
	if e.s.isGReg(register(loc.(*Register).num)) {
		if cycle {
			e.s.f.Fatalf("process.OpLoadReg targeting g: " + x.LongString())
		}
		e.s.f.Fatalf("processDest.OpLoadReg targeting g: " + x.LongString())
	}
}

func (e *GoMLRegEdge) EdgeNoSource(v *Value) {
	e.s.f.Fatalf("can't find source for %s->%s: %s\n", e.p, e.b, v.LongString())
}

func (e *GoMLRegEdge) EdgeNoRegister(m regMask) {
	fmt.Printf("m:%d unique:%d final:%d rematerializable:%d\n", m, e.uniqueRegs, e.finalRegs, e.rematerializeableRegs)
	for _, vid := range e.cachedVals {
		for _, c := range e.cache[vid] {
			fmt.Printf("v%d: %s %s\n", vid, c, e.s.f.getHome(c.ID))
		}
	}
	e.s.f.Fatalf("can't find empty register on edge %s->%s", e.p, e.b)
}

// Trace the same events as regalloc.go, without changing allocation state.
func (e *GoMLRegEdge) EdgeTrace(done bool) bool {
	if e.s.f.pass.debug <= regDebug {
		return false
	}
	if done {
		fmt.Print("post ")
	}
	fmt.Printf("shuffle %s\n", e.s.f.Name)
	fmt.Println(e.s.f.String())
	return true
}

func (e *GoMLRegEdge) EdgeTraceSources() {
	for _, id := range e.cachedVals {
		for _, c := range e.cache[id] {
			fmt.Printf("src %s: v%d cache=%s\n", e.s.f.getHome(c.ID), id, c)
		}
	}
}
func (e *GoMLRegEdge) EdgeTraceDestination(loc Location, id ID) {
	fmt.Printf("dst %s: v%d\n", loc, id)
}
func (e *GoMLRegEdge) EdgeTraceMove(loc Location, id ID, c *Value) {
	fmt.Printf("moving v%d to %s\n", id, loc)
	fmt.Printf("sources of v%d:", id)
	if !opcodeTable[e.s.orig[id].Op].fixedReg {
		for _, a := range e.cache[id] {
			fmt.Printf(" %s:%s", e.s.f.getHome(a.ID), a)
		}
	}
	if c != nil && e.s.f.getHome(c.ID) != nil {
		fmt.Printf(" [use %s]\n", e.s.f.getHome(c.ID))
	} else {
		fmt.Printf(" [no source]\n")
	}
}
func (e *GoMLRegEdge) EdgeTraceCycle(loc Location, id ID, c *Value) {
	fmt.Printf("breaking cycle with v%d in %s:%s\n", id, loc, c)
}
func (e *GoMLRegEdge) EdgeTraceSpill(r, t Location, v *Value) {
	fmt.Printf("  SPILL %s->%s %s\n", r, t, v.LongString())
}
