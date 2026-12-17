// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "cmd/compile/internal/types"

type GoMLBarrier struct {
	barrierState
	selectors []*Value
}

func (h *GoMLHost) PassBarrier() *GoMLBarrier {
	if !h.f.fe.UseWriteBarrier() {
		return nil
	}
	return &GoMLBarrier{barrierState{f: h.f}, h.f.Cache.allocValueSlice(h.f.NumValues())}
}
func (s *GoMLBarrier) Selector(v *Value) { s.selectors[v.Args[0].ID] = v }
func (s *GoMLBarrier) Compute()          { s.zeroes = s.f.computeZeroMap(s.selectors) }
func (s *GoMLBarrier) PointerWrite(v *Value) (bool, int64, int64) {
	t, ok := v.Aux.(*types.Type)
	if !ok {
		v.Fatalf("store aux is not a type: %s", v.LongString())
	}
	word := s.f.Config.PtrSize
	if t.HasPointers() && t.Size()%word != 0 {
		v.Fatalf("unaligned pointer write")
	}
	return t.HasPointers(), t.Size(), word
}
func (s *GoMLBarrier) ZeroMask(mem, base *Value) uint64 {
	z := s.zeroes[mem.ID]
	if z.base != base {
		return 0
	}
	return z.mask
}
func (s *GoMLBarrier) Mark(v *Value, op int)         { v.Op = Op(op) }
func (s *GoMLBarrier) Order(b *Block)                { s.order(b) }
func (s *GoMLBarrier) Emit(b *Block, start, end int) { s.expand(b, start, end) }
func (s *GoMLBarrier) Close() {
	s.release()
	s.f.Cache.freeValueSlice(s.selectors)
}
