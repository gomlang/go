// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"fmt"
)

func (h *GoMLHost) RewriteNames() []*LocalSlot         { return h.f.Names }
func (h *GoMLHost) RewriteNamed(s *LocalSlot) []*Value { return h.f.NamedValues[*s] }
func (b *Block) RewriteValues() []*Value               { return b.Values }
func (v *Value) RewriteSame(w *Value) bool             { return v == w }
func (v *Value) RewriteReset(op int)                   { v.reset(Op(op)) }
func (v *Value) RewritePhiCopy(w *Value) {
	v.Op = OpCopy
	v.SetArgs1(w)
	f := v.Block.Func
	if f.pass.debug > 0 {
		f.Warnl(v.Pos, "eliminated phi")
	}
}

type goMLRuleCode uint8

const (
	rwTry goMLRuleCode = iota
	rwArg
	rwControl
	rwOp
	rwArity
	rwAtLeast
	rwSame
	rwCommute
	rwSaveType
	rwSaveAux
	rwSaveInt
	rwTest
	rwRetag
	rwReset
	rwType
	rwNew
	rwCopy
	rwAdd
	rwMove
	rwEval
	rwSetType
	rwSetAux
	rwSetInt
	rwBlock
	rwSwap
	rwDone
)

type goMLRuleStep struct {
	kind goMLRuleCode
	a, b uint8
	arg  uint16
}

type goMLRuleSet struct {
	values, blocks []uint32
	code           []goMLRuleStep
}

type GoMLRewrite struct {
	f           *Func
	program     *goMLRuleSet
	block       *Block
	values      [goMLRuleSlots]*Value
	nums        [goMLRuleSlots]int64
	aux         [goMLRuleSlots]Aux
	types       [goMLRuleSlots]*types.Type
	choices     [goMLRuleChoices]int
	beforeBlock *Block
	beforeValue *Value
}

func (h *GoMLHost) ruleFrame(program *goMLRuleSet) *GoMLRewrite {
	if h.rewrite == nil {
		h.rewrite = &GoMLRewrite{f: h.f}
	}
	h.rewrite.program = program
	return h.rewrite
}

func (h *GoMLHost) RewriteStart() (int, int) {
	f := h.f
	f.cachedLineStarts.clear()
	if f.pass.debug > 1 {
		fmt.Printf("%s: rewriting for %s\n", f.pass.name, f.Name)
	}
	return f.pass.debug, f.NumBlocks()
}
func (r *GoMLRewrite) RewriteHash() string    { return r.f.rewriteHash() }
func (r *GoMLRewrite) RewriteCycle()          { r.f.Fatalf("rewrite cycle detected") }
func (r *GoMLRewrite) RewriteIteration(i int) { fmt.Printf("%s: iter %d\n", r.f.pass.name, i) }
func (r *GoMLRewrite) RewriteTraceBlock(b *Block, before bool) {
	if before {
		fmt.Printf("%s: start block\n", r.f.pass.name)
		copy := *b
		copy.Succs = append([]Edge{}, b.Succs...)
		r.beforeBlock = &copy
		return
	}
	fmt.Printf("rewriting %s  ->  %s\n", r.beforeBlock.LongString(), b.LongString())
}
func (r *GoMLRewrite) RewriteTraceValue(v *Value, before bool) {
	if before {
		fmt.Printf("%s: consider %v\n", r.f.pass.name, v.LongString())
		copy := *v
		copy.Args = append([]*Value{}, v.Args...)
		r.beforeValue = &copy
		return
	}
	fmt.Printf("rewriting %s  ->  %s\n", r.beforeValue.LongString(), v.LongString())
}

func (v *Value) RewriteIsStmt() bool { return v.Pos.IsStmt() == src.PosIsStmt }
func (v *Value) RewriteTakeStmt(from *Value) bool {
	if v.Block != from.Block || v.Pos.Line() != from.Pos.Line() || v.Pos.IsStmt() == src.PosNotStmt {
		return false
	}
	v.Pos = v.Pos.WithIsStmt()
	from.Pos = from.Pos.WithNotStmt()
	return true
}
func (v *Value) RewriteDeferStmt() {
	v.Block.Func.cachedLineStarts.set(v.Pos, int32(v.Block.ID))
	v.Pos = v.Pos.WithNotStmt()
}
func (v *Value) RewriteNextStmt(j int, b *Block) {
	if k := nextGoodStatementIndex(v, j, b); k != j {
		v.Pos = v.Pos.WithNotStmt()
		b.Values[k].Pos = b.Values[k].Pos.WithIsStmt()
	}
}
func (b *Block) RewriteFree(v *Value) {
	if v.Pos.IsStmt() == src.PosIsStmt {
		b.Func.cachedLineStarts.set(v.Pos, int32(b.ID))
	}
	b.Func.freeValue(v)
}
func (b *Block) RewriteRestoreStmt(v *Value) {
	if v.Pos.IsStmt() != src.PosNotStmt && !notStmtBoundary(v.Op) {
		lines := b.Func.cachedLineStarts
		if pl, ok := lines.get(v.Pos); ok && pl == int32(b.ID) {
			lines.remove(v.Pos)
			v.Pos = v.Pos.WithIsStmt()
		}
	}
}
func (b *Block) RewriteTruncate(n int) {
	lines := b.Func.cachedLineStarts
	if pl, ok := lines.get(b.Pos); ok && pl == int32(b.ID) {
		b.Pos = b.Pos.WithIsStmt()
		lines.remove(b.Pos)
	}
	b.truncateValues(n)
}

func (v *Value) RewriteNotLowered() {
	s := "not lowered: " + v.String() + ", " + v.Op.String() + " " + v.Type.SimpleString()
	for _, a := range v.Args {
		s += " " + a.Type.SimpleString()
	}
	v.Block.Func.Fatalf("%s", s)
}

func (r *GoMLRewrite) ruleValues() []*Value     { return r.values[:] }
func (r *GoMLRewrite) ruleNums() []int64        { return r.nums[:] }
func (r *GoMLRewrite) ruleAuxes() []Aux         { return r.aux[:] }
func (r *GoMLRewrite) ruleTypes() []*types.Type { return r.types[:] }
func (r *GoMLRewrite) ruleChoices() []int       { return r.choices[:] }
