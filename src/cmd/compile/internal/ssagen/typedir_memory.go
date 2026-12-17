// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"go/constant"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
)

func (s *TypedBuilder) Promoted(st Storage) bool { return st.root != nil && s.canSSA(st.root) }
func (st Storage) Addressable() bool             { return st.addressable }
func (flags WriteFlags) ByAddress() bool         { return flags.deref }
func (flags WriteFlags) ValueType() *types.Type  { return flags.valueType }
func TypedWrite(deref bool) WriteFlags           { return WriteFlags{deref: deref} }
func (s *TypedBuilder) StoreName(n *ir.Name, v *ssa.Value, flags WriteFlags) {
	s.assignWhichMayOverlap(n, v, flags.deref, flags.skip, flags.mayOverlap)
}

func (s *TypedBuilder) BeforeStore(t *types.Type, st Storage, flags WriteFlags) {
	types.CalcSize(t)
	s.beforeStore(t, st.clobber, flags.skip)
}

func (s *TypedBuilder) Store(t *types.Type, st Storage, addr, v *ssa.Value, flags WriteFlags) {
	s.finishStore(t, addr, v, flags.deref, flags.skip, flags.mayOverlap, st.headerData, st.temporary)
}

func (s *TypedBuilder) UpdateField(t *types.Type, idx int, old, v *ssa.Value) *ssa.Value {
	return s.updateField(t, idx, old, v)
}

func (s *TypedBuilder) UpdateElement(t *types.Type, i, v *ssa.Value) *ssa.Value {
	return s.updateElement(t, i, v)
}

func (s *TypedBuilder) SelectField(t *types.Type, idx int, v *ssa.Value) *ssa.Value {
	return s.newValue1I(ssa.OpStructSelect, t, int64(idx), v)
}

func (s *TypedBuilder) Load(t *types.Type, addr *ssa.Value) *ssa.Value { return s.load(t, addr) }
func (s *TypedBuilder) Result(t *types.Type, i int64, addr bool) *ssa.Value {
	if addr {
		return s.resultAddrOfCall(s.prevCall, i, t)
	}
	return s.resultOfCall(s.prevCall, i, t)
}

func (s *TypedBuilder) LocalAddress(n *ir.Name) *ssa.Value { return s.addr(n) }
func (s *TypedBuilder) GlobalAddress(t *types.Type, l *obj.LSym, off int64) *ssa.Value {
	return s.linkAddress(types.NewPtr(t), l, off)
}

func (s *TypedBuilder) UnreachableAddress(t *types.Type) *ssa.Value {
	return s.newValue1A(ssa.OpAddr, t.PtrTo(), ir.Syms.Zerobase, s.sb)
}

func (s *TypedBuilder) ConvertedAddress(t, from *types.Type, p *ssa.Value) *ssa.Value {
	if t == from {
		return p
	}
	return s.newValue1(ssa.OpCopy, types.NewPtr(t), p)
}

func (s *TypedBuilder) CheckedPointer(p *ssa.Value, bounded bool, pos src.XPos) *ssa.Value {
	return s.checkedPointer(p, bounded, pos)
}

func (s *TypedBuilder) Offset(t *types.Type, p *ssa.Value, off int64) *ssa.Value {
	return s.newValue1I(ssa.OpOffPtr, types.NewPtr(t), off, p)
}

func (s *TypedBuilder) IndexAddress(t, result *types.Type, x, i *ssa.Value, bounded bool) *ssa.Value {
	return s.indexAddress(t, result, x, i, bounded)
}

func (s *TypedBuilder) IndexArray(t, result *types.Type, x, i *ssa.Value, bounded bool) *ssa.Value {
	return s.indexArray(t, result, x, i, bounded)
}

func (s *TypedBuilder) IndexString(x, i *ssa.Value, bounded bool) *ssa.Value {
	return s.indexString(x, i, bounded, nil)
}

func (s *TypedBuilder) IndexStringConst(x, i *ssa.Value, bounded bool, idx constant.Value) *ssa.Value {
	return s.indexString(x, i, bounded, idx)
}

func (s *TypedBuilder) IndexLiteral(x, i constant.Value) *ssa.Value {
	idx, _ := constant.Int64Val(i)
	return s.newValue0I(ssa.OpConst8, types.Types[types.TUINT8], int64(int8(constant.StringVal(x)[idx])))
}

func (s *TypedBuilder) AssertionAddress(v *ssa.Value) *ssa.Value {
	if v.Op != ssa.OpLoad || v.Args[1] != s.mem() {
		s.Fatalf("expected live type assertion load")
	}
	return v.Args[0]
}

func (s *TypedBuilder) SelectPair(v *ssa.Value, first, second *types.Type) (*ssa.Value, *ssa.Value) {
	return s.newValue1(ssa.OpSelect0, first, v), s.newValue1(ssa.OpSelect1, second, v)
}

func TypedInvalid(pos src.XPos, message string) { base.FatalfAt(pos, "invalid typed IR: %s", message) }
