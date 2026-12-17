// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"internal/goarch"
)

func (h *GoMLHost) RewriteCPUConfig() (bool, int, int, uint32, uint32) {
	f := h.f
	return f.Config.Ctxt().Arch.Family == goarch.AMD64, f.pass.debug, f.NumBlocks() + 1, uint32(CPUavx), uint32(CPUavx | CPUavx2 | CPUavx512)
}
func (h *GoMLHost) RewriteSignature() []*types.Type {
	if h.f.Type == nil {
		return nil
	}
	params := h.f.Type.RecvParamsResults()
	result := make([]*types.Type, len(params))
	for i, p := range params {
		result[i] = p.Type
	}
	return result
}

// Reuse the native pattern for loads from internal/cpu.X86. The GoML
// pass computes and propagates the feature facts along individual edges.
func (b *Block) RewriteBranchFeatures() (uint32, int) {
	effect, taken := ifEffect(b)
	return uint32(effect), taken
}
func (b *Block) RewriteSetFeatures(bits uint32, initial bool) {
	f := b.Func
	b.CPUfeatures = CPUfeatures(bits)
	if initial {
		f.maxCPUFeatures |= b.CPUfeatures
		if f.pass.debug > 1 {
			b.RewriteFeatureSummary()
		}
	} else if f.pass.debug > 1 {
		f.Warnl(b.Pos, "%s, block b%v has new features %v", f.Name, b.ID, b.CPUfeatures)
	}
}
func (b *Block) RewriteFeatureSummary() {
	if b.CPUfeatures != CPUNone {
		b.Func.Warnl(b.Pos, "%s, block b%v has features %v", b.Func.Name, b.ID, b.CPUfeatures)
	}
}
func (b *Block) RewriteFeatureChange() {
	b.Func.Warnl(b.Pos, "%s, block b%v saw predecessor feature change", b.Func.Name, b.ID)
}

// Keep the generated classifier and target opcode mapping in sync with
// tern_helpers.go. Tree traversal and truth tables are defined in GoML.
func (h *GoMLHost) RewriteTernConfig() (bool, bool, int, int, int, int, int, int) {
	f := h.f
	enabled := f.maxCPUFeatures != CPUNone && f.Config.Ctxt().Arch.Family == goarch.AMD64
	return enabled, f.pass.debug > 1, int(sloInterior), int(sloAnd), int(sloOr), int(sloAndNot), int(sloXor), int(sloNot)
}
func (h *GoMLHost) RewriteTernNode(i int) *Value { return h.value(i) }
func (v *Value) RewriteLogical() int             { return int(classifyBooleanSIMD(v)) }
func (v *Value) RewriteCanTern() bool            { return v.Block.CPUfeatures.hasFeature(CPUavx512) }
func (v *Value) RewriteTruthTable(vars []*Value, table uint8) {
	f := v.Block.Func
	op := ternOpForLogical(v.Op)
	if op == v.Op {
		if f.pass.debug > 0 {
			f.Warnl(v.Pos, "Skipping rewrite for %s, op=%v", v.LongString(), op)
		}
		return
	}
	if f.pass.debug > 0 {
		f.Warnl(v.Pos, "Rewriting %s into %v of 0b%b %v %v %v", v.LongString(), op, table, vars[0], vars[1], vars[2])
	}
	v.reset(op)
	v.SetArgs3(vars[0], vars[1], vars[2])
	v.AuxInt = int64(int8(table))
}
func (v *Value) RewriteTraceTern(tag int, root bool) {
	if root {
		v.Block.Func.Warnl(v.Pos, "SLO root %s", v.LongString())
	} else {
		v.Block.Func.Warnl(v.Pos, "%s has SLO %v", v.LongString(), SIMDLogicalOP(tag))
	}
}
func (v *Value) RewriteTraceCombine(a, b, c []*Value, ok bool) {
	var x, y, z [3]*Value
	copy(x[:], a)
	copy(y[:], b)
	copy(z[:], c)
	v.Block.Func.Warnl(v.Pos, "combine(%v, %v) -> %v, %v", x, y, z, ok)
}
