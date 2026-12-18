// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/rttype"
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
)

// CallOperands delays evaluation until the ABI code needs each value.
type CallOperands struct {
	id            ValueID
	pos           src.XPos
	result        *types.Type
	keepAlive     []*ir.Name
	signature     *types.Type
	static        *ir.Name
	count         int
	inter         bool
	target, extra func() *ssa.Value
	offset        int64
	arg           func(int, bool) *ssa.Value
}

func TypedOperandsForCall(id ValueID, pos src.XPos, signature, result *types.Type, keepAlive []*ir.Name, static *ir.Name, count int, inter bool, target, extra func() *ssa.Value, offset int64, arg func(int, bool) *ssa.Value) *CallOperands {
	return &CallOperands{
		id: id, pos: pos, signature: signature, result: result, keepAlive: keepAlive,
		static: static, count: count, inter: inter, offset: offset, target: target, extra: extra, arg: arg,
	}
}

func (s *TypedBuilder) Call(c *CallOperands, addr bool) *ssa.Value {
	return s.callWithArgs(c, callNormal, addr)
}

func (s *TypedBuilder) TailCall(c *CallOperands) {
	s.callWithArgs(c, callTail, false)
	s.finishTail()
}

func (s *TypedBuilder) Spawn(c *CallOperands) { s.callWithArgs(c, callGo, false) }
func (s *TypedBuilder) Defer(c *CallOperands, pos src.XPos, stack, token bool) {
	s.logDefer(pos, stack)
	if s.hasOpenDefers {
		s.openDeferRecord(c)
		return
	}
	k := callDefer
	if stack && !token {
		k = callDeferStack
	}
	s.callWithArgs(c, k, false)
}

func (s *TypedBuilder) InlineMark(index int64) {
	s.newValue1I(ssa.OpInlMark, types.TypeVoid, index, s.mem())
}

func (s *TypedBuilder) InterfaceSwitch(t, h *ssa.Value, index, itab *ir.Name, d *obj.LSym) {
	s.interfaceSwitch(t, h, index, itab, d)
}

func (s *TypedBuilder) DynamicAssertion(pos src.XPos, from, to *types.Type, iface, source, target, itab *ssa.Value, ok bool) (*ssa.Value, *ssa.Value) {
	if itab != nil {
		p := s.f.Config.Types.BytePtr
		target = s.load(p, s.newValue1I(ssa.OpOffPtr, p, rttype.ITab.OffsetOf("Type"), itab))
	}
	return s.dottype1(pos, from, to, iface, source, target, itab, ok, nil)
}
