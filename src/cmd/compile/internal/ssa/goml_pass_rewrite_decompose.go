// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"math"
)

func (h *GoMLHost) RewriteTypes() (*types.Type, *types.Type, *types.Type, *types.Type, *types.Type, *types.Type, *types.Type, *types.Type) {
	t := &h.f.Config.Types
	return t.UInt32, t.UInt64, t.Int32, t.Float32, t.Float64, t.Int, t.BytePtr, t.Uintptr
}
func (v *Value) RewriteBadType(message string) {
	switch message {
	case "complex":
		v.Fatalf("decomposeComplexPhi: bad complex size %d", v.Type.Size())
	case "float":
		v.Fatalf("bad float type with size %d", v.Aux.(*types.Type).Size())
	case "undecomposed":
		v.Fatalf("%v undecomposed type %v", v, v.Type)
	default:
		v.Fatalf("%s", message)
	}
}
func (v *Value) RewriteNewPhi(t *types.Type) *Value {
	return v.Block.NewValue0(v.Pos, OpPhi, t)
}
func (v *Value) RewriteProject(a *Value, op int, t *types.Type, aux int64) *Value {
	return a.Block.NewValue1I(v.Pos, Op(op), t, aux, a)
}
func (s *LocalSlot) RewriteSlotType() *types.Type                    { return s.Type }
func (h *GoMLHost) RewriteSplitField(s *LocalSlot, i int) *LocalSlot { return h.f.SplitStruct(s, i) }
func (h *GoMLHost) RewriteSplitArray(s *LocalSlot) *LocalSlot        { return h.f.SplitArray(s) }
func (h *GoMLHost) RewriteSplitBuiltin(s *LocalSlot, op int) []*LocalSlot {
	var a, b *LocalSlot
	switch Op(op) {
	case OpInt64Make:
		a, b = h.f.SplitInt64(s)
	case OpComplexMake:
		a, b = h.f.SplitComplex(s)
	case OpStringMake:
		a, b = h.f.SplitString(s)
	case OpIMake:
		a, b = h.f.SplitInterface(s)
	case OpSliceMake:
		p, n, c := h.f.SplitSlice(s)
		return []*LocalSlot{p, n, c}
	default:
		h.f.Fatalf("unexpected constructor %s", Op(op))
	}
	return []*LocalSlot{a, b}
}

func (h *GoMLHost) RewriteEnsureSlot(s *LocalSlot) bool {
	if _, ok := h.f.NamedValues[*s]; ok {
		return false
	}
	h.f.NamedValues[*s] = nil
	return true
}
func (h *GoMLHost) RewriteAppendNamed(s *LocalSlot, v *Value) {
	h.f.NamedValues[*s] = append(h.f.NamedValues[*s], v)
}
func (h *GoMLHost) RewriteSetNamed(s *LocalSlot, vs []*Value) { h.f.NamedValues[*s] = vs }
func (h *GoMLHost) RewriteDropName(s *LocalSlot)              { delete(h.f.NamedValues, *s) }
func (h *GoMLHost) RewriteKeepNamed(s *LocalSlot, n int) {
	h.f.NamedValues[*s] = h.f.NamedValues[*s][:n]
}
func (h *GoMLHost) RewriteFinishNames(n int, extra []*LocalSlot) {
	h.f.Names = append(h.f.Names[:n], extra...)
}
func (h *GoMLHost) RewriteBadSlot(s *LocalSlot, array bool) {
	if array {
		h.f.Fatalf("array not of size 1")
	}
	h.f.Fatalf("undecomposed named type %s %v", s, s.Type)
}

func (h *GoMLHost) RewriteSoftFloat() bool          { return h.f.Config.SoftFloat }
func (v *Value) RewriteUncache()                    { v.Block.Func.unCache(v) }
func (v *Value) RewriteRetag(op int, t *types.Type) { v.Op, v.Type = Op(op), t }
func (v *Value) RewriteFloatBits()                  { v.AuxInt = int64(int32(math.Float32bits(auxTo32F(v.AuxInt)))) }
func (v *Value) RewriteConstant(op int, t *types.Type, bits int64) *Value {
	return v.Block.NewValue0I(v.Pos, Op(op), t, bits)
}
func (v *Value) RewriteAuxType() *types.Type     { return v.Aux.(*types.Type) }
func (v *Value) RewriteSetAuxType(t *types.Type) { v.Aux = t }
