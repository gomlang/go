// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "cmd/compile/internal/logopt"

func (b *Block) PassFuseIf() bool          { return fuseBlockIf(b) }
func (b *Block) PassFuseRange() bool       { return fuseIntInRange(b) }
func (b *Block) PassFuseBit() bool         { return fuseSingleBitDifference(b) }
func (b *Block) PassFuseNan() bool         { return fuseNanCheck(b) }
func (b *Block) PassFusePlain() bool       { return fuseBlockPlain(b) }
func (b *Block) PassShort() bool           { return shortcircuitBlock(b) }
func (h *GoMLHost) PassRedirect() bool     { return fuseBranchRedirect(h.f) }
func (h *GoMLHost) PassBool(t bool) *Value { return h.f.ConstBool(h.f.Config.Types.Bool, t) }

type GoMLLoadSet struct {
	f   *Func
	set *sparseSet
}

func (h *GoMLHost) PassLoadSet() *GoMLLoadSet {
	if !h.f.Config.haveCondSelect {
		return nil
	}
	return &GoMLLoadSet{h.f, h.f.newSparseSet(h.f.NumValues())}
}
func (s *GoMLLoadSet) Put(v *Value)             { s.set.add(v.ID) }
func (s *GoMLLoadSet) Contains(v *Value) bool   { return s.set.contains(v.ID) }
func (s *GoMLLoadSet) Size() int                { return s.set.size() }
func (s *GoMLLoadSet) ElimIf(b *Block) bool     { return elimIf(s.f, s.set, b) }
func (s *GoMLLoadSet) ElimIfElse(b *Block) bool { return elimIfElse(s.f, s.set, b) }
func (s *GoMLLoadSet) Release()                 { s.f.retSparseSet(s.set) }

func (h *GoMLHost) PassCheckBCE() bool { return h.f.pass.debug > 0 || logopt.Enabled() }
func (v *Value) PassReportBCE(slice bool) {
	f := v.Block.Func
	if f.pass.debug > 0 {
		f.Warnl(v.Pos, "Found %v", v.Op)
	}
	if logopt.Enabled() {
		code := "isInBounds"
		if slice {
			code = "isSliceInBounds"
		}
		logopt.LogOpt(v.Pos, code, "checkbce", f.Name)
	}
}

func (b *Block) PassSuccessors() int              { return len(b.Succs) }
func (b *Block) PassSucc(i int) *Block            { return b.Succs[i].b }
func (v *Value) PassPhiInt(p *Block, reverse int) { phioptint(v, p, reverse) }
func (v *Value) PassPhiBool(op int, x, y *Value) {
	v.reset(Op(op))
	if y == nil {
		v.AddArg(x)
	} else {
		v.SetArgs2(x, y)
	}
	if f := v.Block.Func; f.pass.debug > 0 {
		f.Warnl(v.Block.Pos, "converted OpPhi to %v", v.Op)
	}
}
func (v *Value) PassConvert(b *Block, rev int) { convertPhi(b, v, rev) }
func (b *Block) PassParent(p *Block) bool      { return b.Func.Sdom().Parent(b) == p }

type GoMLPhiLCA = lcaRange

func (h *GoMLHost) PassLCA() *GoMLPhiLCA    { return makeLCArange(h.f) }
func (l *lcaRange) Find(a, b *Block) *Block { return l.find(a, b) }
