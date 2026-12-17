// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"fmt"
)

// The generated matchers work on live nodes. Expose the current slice
// header for each scan, including nodes created since the last IndexGraph.
func (h *GoMLHost) RewriteNames() []*LocalSlot         { return h.f.Names }
func (h *GoMLHost) RewriteNamed(s *LocalSlot) []*Value { return h.f.NamedValues[*s] }
func (b *Block) RewriteValues() []*Value               { return b.Values }
func (v *Value) RewriteRemovable() bool                { return v.removeable() }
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

// GoMLRewrite holds the Go matchers selected once per invocation. Iteration,
// cycle detection, operand rewriting and compaction are owned by GoML.
type GoMLRewrite struct {
	f           *Func
	block       blockRewriter
	value       valueRewriter
	beforeBlock *Block
	beforeValue *Value
}

func (h *GoMLHost) RewriteStart(name string) (*GoMLRewrite, int, int) {
	f := h.f
	r := &GoMLRewrite{f: f}
	switch name {
	case "generic":
		r.block, r.value = rewriteBlockgeneric, rewriteValuegeneric
	case "divisible":
		r.block, r.value = rewriteBlockdivisible, rewriteValuedivisible
	case "divmod":
		r.block, r.value = rewriteBlockdivmod, rewriteValuedivmod
	case "lower":
		r.block, r.value = f.Config.lowerBlock, f.Config.lowerValue
	case "late lower":
		r.block, r.value = f.Config.lateLowerBlock, f.Config.lateLowerValue
		if r.value == nil {
			return nil, 0, 0
		}
	case "dec":
		r.block, r.value = rewriteBlockdec, rewriteValuedec
	case "dec64":
		r.block, r.value = rewriteBlockdec64, rewriteValuedec64
	default:
		f.Fatalf("unknown GoML rewrite rules %s", name)
	}
	f.cachedLineStarts.clear()
	if f.pass.debug > 1 {
		fmt.Printf("%s: rewriting for %s\n", f.pass.name, f.Name)
	}
	return r, f.pass.debug, f.NumBlocks()
}
func (r *GoMLRewrite) RewriteBlock(b *Block) bool { return r.block(b) }
func (r *GoMLRewrite) RewriteValue(v *Value) bool { return r.value(v) }
func (r *GoMLRewrite) RewriteHash() string        { return r.f.rewriteHash() }
func (r *GoMLRewrite) RewriteCycle()              { r.f.Fatalf("rewrite cycle detected") }
func (r *GoMLRewrite) RewriteIteration(i int)     { fmt.Printf("%s: iter %d\n", r.f.pass.name, i) }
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
