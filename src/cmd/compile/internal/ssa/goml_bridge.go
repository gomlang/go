// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"fmt"
	"os"
	"strings"
)

//go:generate go run _goml/genops.go
//go:generate goml bind-go --project _goml --in-package
//go:generate goml export-go --in-package _goml

// GoMLHost is owned by one invocation of Compile. The graph contains IDs,
// never pointers to mutable blocks/values. Types, symbols and opaque target
// payloads retain compiler identity. The tables are rebuilt after native
// passes because both the pointer and the ID of a deleted node can be reused.
type GoMLHost struct {
	rewrite                  *GoMLRewrite
	f                        *Func
	run                      func(pass)
	mode, cursor, generation int
	stage, step              string
	blocks                   []*Block
	values                   []*Value
	edits                    []gomlEdit
	checkedDead              bool
	changes                  int
	dump                     strings.Builder
}

func runGoML(f *Func, mode int, run func(pass)) {
	h := &GoMLHost{f: f, mode: mode, run: run, step: "build"}
	goMLPipeline(h)
	if h.dump.Len() != 0 {
		fmt.Fprint(os.Stdout, h.dump.String())
	}
}

func gomlAudit(f *Func, stage string) {
	goMLAuditOnly(&GoMLHost{f: f, step: "audit"}, stage)
}

func gomlOptimize(f *Func) int {
	h := &GoMLHost{f: f, step: "optimize"}
	goMLOptimizeOnly(h)
	return h.changes
}

func (h *GoMLHost) Reject(b, v int, rule string) {
	if v >= 0 && v < len(h.values) && h.values[v] != nil {
		x := h.values[v]
		rule += fmt.Sprintf(" (%v, aux=%T/%d type=%v args=%d uses=%d)", x.Op, x.Aux, x.AuxInt, x.Type, len(x.Args), x.Uses)
	}
	panic(fmt.Sprintf("GoML SSA %s after %s (%s) b%d v%d: %s", h.f.Name, h.step, h.stage, b, v, rule))
}

func (h *GoMLHost) NextPass() string {
	for h.cursor < len(passes) {
		p := passes[h.cursor]
		if enabledPass(h.f, p) {
			return p.name
		}
		h.cursor++
	}
	return ""
}

func (h *GoMLHost) Step(generation int, name string) int {
	h.CheckGeneration(generation)
	if name == "" || h.NextPass() != name {
		h.Reject(-1, -1, "pass order mismatch")
	}
	p := passes[h.cursor]
	h.cursor++
	h.step = name
	if name == "lower" && h.mode&1 != 0 {
		h.vectorizeLoops()
	}
	if h.mode&goMLPasses != 0 {
		// Compile may randomize the value order immediately before p.fn.
		// Build the live index inside that callback, never before it.
		p.fn = func(f *Func) {
			h.IndexGraph()
			goMLRunPass(h, name)
		}
	}
	if h.mode&goMLValidate != 0 && name == "regalloc" {
		allocate := p.fn
		p.fn = func(f *Func) {
			before := goMLBeforeAllocation(f)
			allocate(f)
			if err := before.check(f); err != nil {
				panic(fmt.Sprintf("GoML SSA %s after regalloc: %v", f.Name, err))
			}
		}
	}
	h.run(p)
	h.generation++
	return h.generation
}

func (h *GoMLHost) CheckGeneration(n int) {
	if n != h.generation {
		h.Reject(-1, -1, "stale graph generation")
	}
}

func (h *GoMLHost) State(stage string) (bool, bool, bool) {
	h.stage = stage
	return h.f.laidout, h.f.scheduled, h.f.RegAlloc != nil
}

func (h *GoMLHost) block(id int) *Block { return h.blocks[id] }
func (h *GoMLHost) value(id int) *Value { return h.values[id] }

func gomlArena[T any](xs []*T, n int) []*T {
	if cap(xs) < n {
		return make([]*T, n)
	}
	clear(xs)
	return xs[:n]
}

// IndexGraph also checks the pointer identity properties that cannot be
// recovered once we have projected the edges onto integer IDs.
func (h *GoMLHost) IndexGraph() (generation, entry, count, nb, nv int) {
	f := h.f
	h.checkedDead = false
	h.blocks = gomlArena(h.blocks, f.NumBlocks())
	h.values = gomlArena(h.values, f.NumValues())
	for _, b := range f.Blocks {
		if b == nil || b.Func != f || b.ID < 0 || int(b.ID) >= len(h.blocks) || h.blocks[b.ID] != nil {
			h.Reject(-1, -1, "invalid or duplicate block")
		}
		h.blocks[b.ID] = b
		if b.Controls[0] == nil && b.Controls[1] != nil {
			h.Reject(int(b.ID), -1, "missing first control")
		}
		for _, v := range b.Values {
			if v == nil || v.Block != b || v.ID < 0 || int(v.ID) >= len(h.values) || h.values[v.ID] != nil || v.Type == nil {
				h.Reject(int(b.ID), -1, "invalid or duplicate value")
			}
			h.values[v.ID] = v
		}
	}
	return h.generation, h.blockID(f.Entry), len(f.Blocks), len(h.blocks), len(h.values)
}

func (h *GoMLHost) blockID(b *Block) int {
	if b == nil || b.ID < 0 || int(b.ID) >= len(h.blocks) || h.blocks[b.ID] != b {
		h.Reject(-1, -1, "foreign block reference")
	}
	return int(b.ID)
}

func (h *GoMLHost) valueID(v *Value) int {
	if v == nil || v.ID < 0 || int(v.ID) >= len(h.values) || h.values[v.ID] != v {
		h.Reject(-1, -1, "foreign value reference")
	}
	return int(v.ID)
}

func (h *GoMLHost) BlockInfo(id int) (live bool, kind int, pos src.XPos, aux Aux, auxInt int64, likely int, flags bool, hotness int, features uint32) {
	b := h.block(id)
	if b == nil {
		return
	}
	return true, int(b.Kind), b.Pos, b.Aux, b.AuxInt, int(b.Likely), b.FlagsLiveAtEnd, int(b.Hotness), uint32(b.CPUfeatures)
}

func (h *GoMLHost) BlockSize(id int) (int, int, int, int) {
	b := h.block(id)
	if b == nil {
		return 0, 0, 0, 0
	}
	return len(b.Preds), len(b.Succs), b.NumControls(), len(b.Values)
}

func (h *GoMLHost) EdgeAt(id int, pred bool, i int) (int, int) {
	b := h.block(id)
	es := b.Succs
	if pred {
		es = b.Preds
	}
	e := es[i]
	return h.blockID(e.b), e.i
}

func (h *GoMLHost) MemberAt(id int, control bool, i int) int {
	b := h.block(id)
	if control {
		return h.valueID(b.Controls[i])
	}
	return h.valueID(b.Values[i])
}

func (h *GoMLHost) ValueInfo(id int) (live bool, block, opcode int, ty *types.Type, aux Aux, auxInt int64, pos src.XPos, uses int, memory, phi, wasm bool, home Location, n int) {
	v := h.value(id)
	if v == nil {
		return
	}
	if id < len(h.f.RegAlloc) {
		home = h.f.RegAlloc[id]
	}
	return true, int(v.Block.ID), int(v.Op), v.Type, v.Aux, v.AuxInt, v.Pos, int(v.Uses), v.Type.IsMemory(), v.Op == OpPhi, v.OnWasmStack, home, len(v.Args)
}

func (h *GoMLHost) ArgAt(id, i int) int { return h.valueID(h.value(id).Args[i]) }

// CheckDeadInvalid shares the compiler's reachability and liveness rules,
// including BlockFirst and dead phi inputs. Run at most once per snapshot.
func (h *GoMLHost) CheckDeadInvalid() {
	if h.checkedDead {
		return
	}
	_, live := findlive(h.f)
	defer h.f.Cache.freeBoolSlice(live)
	for _, v := range h.values {
		if v != nil && v.Op == OpInvalid && live[v.ID] {
			h.Reject(int(v.Block.ID), int(v.ID), "live invalid opcode")
		}
	}
	h.checkedDead = true
}

func (h *GoMLHost) RegisterCount() int { return len(h.f.Config.registers) }

// HomeParts projects the five native Location variants. Only the bridge
// needs to know the concrete representation of Location.
func (h *GoMLHost) HomeParts(home Location) (kind, number int, typ *types.Type, offset int64) {
	switch loc := home.(type) {
	case nil:
		return 0, 0, nil, 0
	case *Register:
		if loc != nil {
			return 1, int(loc.num), nil, 0
		}
	case LocalSlot:
		return 2, 0, loc.Type, loc.Off
	case LocPair:
		return 3, 2, nil, 0
	case LocResults:
		return 4, len(loc), nil, 0
	}
	return -1, 0, nil, 0
}

func (h *GoMLHost) OutputRegister(home Location, index int) int {
	var output Location
	switch loc := home.(type) {
	case LocPair:
		output = loc[index]
	case LocResults:
		output = loc[index]
	default:
		return -2
	}
	if output == nil {
		return -1
	}
	if r, ok := output.(*Register); ok && r != nil && r.num >= 0 {
		return int(r.num)
	}
	return -2
}

func (h *GoMLHost) DumpHeader(gen int) {
	fmt.Fprintf(&h.dump, "GoML SSA for %s [%s] after %s (generation %d, edits %d)\n", h.f.Name, h.stage, h.step, gen, h.changes)
}
func (h *GoMLHost) DumpBlock(id int) {
	b := h.block(id)
	fmt.Fprintf(&h.dump, "  b%d %s", id, b.LongString())
	for i, e := range b.Preds {
		fmt.Fprintf(&h.dump, " pred[%d]=b%d:%d", i, e.b.ID, e.i)
	}
	h.dump.WriteByte('\n')
}
func (h *GoMLHost) DumpValue(id int) {
	v := h.value(id)
	fmt.Fprintf(&h.dump, "    %s uses=%d\n", v.LongString(), v.Uses)
}

// CheckValueOwner rejects references from another function even when the
// generations and the sparse native IDs happen to coincide.
func (h *GoMLHost) CheckValueOwner(owner *GoMLHost, generation, id int) {
	if h != owner {
		h.Reject(-1, id, "foreign typed value")
	}
	h.CheckGeneration(generation)
}
