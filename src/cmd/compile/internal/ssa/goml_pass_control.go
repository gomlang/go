// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "cmd/compile/internal/logopt"

func (h *GoMLHost) PassBool(t bool) *Value { return h.f.ConstBool(h.f.Config.Types.Bool, t) }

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

func (v *Value) PassPhiBool(op Op, x, y *Value) {
	v.reset(op)
	if y == nil {
		v.AddArg(x)
	} else {
		v.SetArgs2(x, y)
	}
	if f := v.Block.Func; f.pass.debug > 0 {
		f.Warnl(v.Block.Pos, "converted OpPhi to %v", v.Op)
	}
}
func (b *Block) PassParent(p *Block) bool { return b.Func.Sdom().Parent(b) == p }
