// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

type GoMLExpansion = expandState

func (h *GoMLHost) PassExpansion() *GoMLExpansion { return newExpandState(h.f) }
func (x *expandState) Wide(v *Value)              { x.noteWideSelect(v) }
func (x *expandState) MemResult(v *Value)         { x.noteMemoryResult(v) }
func (x *expandState) ResultAddress(v *Value)     { x.resultAddress(v) }
func (b *Block) PassMultiExit() bool              { return isBlockMultiValueExit(b) }
func (x *expandState) Argument(v, m *Value)       { x.expandArgument(v, m) }
func (x *expandState) Result(v *Value)            { x.expandResult(v) }
func (x *expandState) Call(v *Value, op, i int)   { x.expandCall(v, Op(op), i) }
func (x *expandState) Exit(b *Block) {
	v := b.Controls[0]
	x.rewriteFuncResults(v, b, x.f.OwnAux)
	b.SetControl(v)
}
