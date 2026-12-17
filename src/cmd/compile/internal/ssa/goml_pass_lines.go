// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"fmt"
)

type GoMLLines struct {
	f      *Func
	ends   []src.XPos
	ranges map[int]lineRange
}

func (h *GoMLHost) PassLines() *GoMLLines {
	return &GoMLLines{h.f, make([]src.XPos, h.f.NumBlocks()), make(map[int]lineRange)}
}
func (b *Block) PassPosition() src.XPos      { return b.Pos }
func (v *Value) PassPosition() src.XPos      { return v.Pos }
func (s *GoMLLines) NoPos() src.XPos         { return src.NoXPos }
func (s *GoMLLines) Missing(p src.XPos) bool { return p == src.NoXPos }
func (s *GoMLLines) Note(p src.XPos) bool {
	if p.IsStmt() == src.PosNotStmt {
		return false
	}
	i, n := int(p.FileIndex()), uint32(p.Line())
	r, ok := s.ranges[i]
	if !ok || n < r.first {
		r.first = n
	}
	r.last = max(n, r.last)
	s.ranges[i] = r
	return true
}
func (s *GoMLLines) End(b *Block) src.XPos { return s.ends[b.ID] }
func (s *GoMLLines) Save(b *Block, p src.XPos, inherit bool) {
	if inherit {
		b.Pos = p
	}
	s.ends[b.ID] = p
}
func (s *GoMLLines) MarkBlock(b *Block, prev src.XPos, empty bool) src.XPos {
	b.Pos = b.Pos.WithIsStmt()
	if s.f.pass.debug > 0 {
		if empty {
			fmt.Printf("Mark stmt effectively-empty-block %s %s %s\n", s.f.Name, b, flc(b.Pos))
		} else {
			fmt.Printf("Mark stmt end of block differs %s %s %s prev pos = %s\n", s.f.Name, b, flc(b.Pos), flc(prev))
		}
	}
	return b.Pos
}
func (s *GoMLLines) MarkValue(v *Value, prev src.XPos, p *Block, first bool) {
	if s.f.pass.debug > 0 {
		switch {
		case !first:
			fmt.Printf("Mark stmt new line %s %s %s %s prev pos = %s\n", s.f.Name, v.Block, v, flc(v.Pos), flc(prev))
		case p == nil:
			fmt.Printf("Mark stmt entry-block %s %s %s %s\n", s.f.Name, v.Block, v, flc(prev))
		default:
			fmt.Printf("Mark stmt differing-pred %s %s %s %s, different=%s ending %s\n", s.f.Name, v.Block, v, flc(prev), p, flc(s.ends[p.ID]))
		}
	}
	v.Pos = v.Pos.WithIsStmt()
}
func (v *Value) PassDefault()       { v.Pos = v.Pos.WithDefaultStmt() }
func (b *Block) PassNext(i int) int { return nextGoodStatementIndex(b.Values[i], i, b) }
func (s *GoMLLines) Finish()        { finishNumberLines(s.f, s.ranges) }
