// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/internal/src"
	"fmt"
	"slices"
)

type GoMLZeroTable map[vkey]*Value

func (h *GoMLHost) PassZeroTable() *GoMLZeroTable { return &GoMLZeroTable{} }
func (s *GoMLZeroTable) Find(v *Value, create bool) *Value {
	key := vkey{v.Op, keyFor(v), v.Aux, v.Type}
	prev := (*s)[key]
	if prev == nil && create {
		(*s)[key] = v
	}
	return prev
}
func (b *Block) PassMoveToEntry(i int) {
	v := b.Values[i]
	v.Block = b.Func.Entry
	v.Block.Values = append(v.Block.Values, v)
	last := len(b.Values) - 1
	b.Values[i], b.Values[last] = b.Values[last], nil
	b.Values = b.Values[:last]
}

type GoMLClasses struct {
	f      *Func
	values []*Value
	groups []eqclass
	order  []int32
}

func (h *GoMLHost) PassClasses() *GoMLClasses {
	f := h.f
	if f.auxmap == nil {
		f.auxmap = auxmap{}
	}
	return &GoMLClasses{f: f, values: f.Cache.allocValueSlice(f.NumValues())[:0], order: f.Cache.allocInt32Slice(f.NumValues())}
}
func (s *GoMLClasses) Include(v *Value) {
	m := s.f.auxmap
	if m[v.Aux] == 0 {
		m[v.Aux] = int32(len(m)) + 1
	}
	s.values = append(s.values, v)
}
func (s *GoMLClasses) Partition() int {
	f := s.f
	s.groups = partitionValues(s.values, f.auxmap)
	if f.pass.debug > 1 {
		for i, e := range s.groups {
			if len(e) > 500 {
				fmt.Printf("CSE.large partition (%d): ", len(e))
				for _, v := range e[:3] {
					fmt.Printf("%s ", v.LongString())
				}
				fmt.Println()
			}
			if f.pass.debug > 2 && len(e) > 1 {
				fmt.Printf("CSE.partition #%d:", i+1)
				for _, v := range e {
					fmt.Printf(" %s", v.String())
				}
				fmt.Println()
			}
		}
	}
	return len(s.groups)
}
func (s *GoMLClasses) Group(i int) []*Value { return s.groups[i] }
func (s *GoMLClasses) Reorder(i int, ids []int) {
	slices.SortFunc(s.groups[i], func(v, w *Value) int {
		for j, a := range v.Args {
			if d := ids[a.ID] - ids[w.Args[j].ID]; d != 0 {
				return d
			}
		}
		return 0
	})
}
func (s *GoMLClasses) Remove(i int) {
	end := len(s.groups) - 1
	s.groups[i] = s.groups[end]
	s.groups = s.groups[:end]
}
func (s *GoMLClasses) Append(e []*Value, lo, hi int) { s.groups = append(s.groups, e[lo:hi]) }
func (s *GoMLClasses) DomOrder(i int)                { sortCSEDominators(s.f, s.f.Sdom(), s.groups[i], s.order) }
func (s *GoMLClasses) Finish(n int64) {
	if s.f.pass.stats > 0 {
		s.f.LogStat("CSE REWRITES", n)
	}
	s.f.Cache.freeInt32Slice(s.order)
	s.f.Cache.freeValueSlice(s.values)
}
func (b *Block) PassAncestor(other *Block) bool { return b.Func.Sdom().IsAncestorEq(b, other) }
func (v *Value) PassSwap()                      { v.Args[0], v.Args[1] = v.Args[1], v.Args[0] }
func (v *Value) PassRelink(i int, x *Value) {
	w := v.Args[i]
	if w.Pos.IsStmt() == src.PosIsStmt && w.Block == v.Block && w.Pos.Line() == v.Pos.Line() {
		v.Pos = v.Pos.WithIsStmt()
		w.Pos = w.Pos.WithNotStmt()
	}
	v.SetArg(i, x)
}
