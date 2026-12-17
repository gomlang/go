// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"slices"
)

// Keep the machine opcode and addressing tables in pair.go and
// addressingmodes.go as the single source of target information.
func (v *Value) PairInfo(load bool) (width int64, op int, ok bool) {
	if load {
		info := pairableLoads[v.Op]
		width, op = info.width, int(info.pair)
	} else {
		info := pairableStores[v.Op]
		width, op = info.width, int(info.pair)
	}
	return width, op, width != 0 && offsetOk(v.Aux, v.AuxInt, width)
}

func (v *Value) PairAux() (Aux, bool)      { return v.Aux, v.Aux != nil }
func (v *Value) PairSameAux(w *Value) bool { return v.Aux == w.Aux }

// The compiler assigns symbol IDs on first comparison. Its unstable sort,
// including the order of comparisons, determines which pairs are formed.
// GoML's Vec.sort_by is stable and FFI callbacks cannot carry this closure.
func (h *GoMLHost) PairSort(loads []*Value) {
	symbols := make(map[Aux]int)
	id := func(a Aux) int {
		if a == nil {
			return -1
		}
		if i, ok := symbols[a]; ok {
			return i
		}
		i := len(symbols)
		symbols[a] = i
		return i
	}
	slices.SortFunc(loads, func(x, y *Value) int {
		if x.Op != y.Op {
			return int(x.Op - y.Op)
		}
		for i := range 2 {
			if d := x.Args[i].ID - y.Args[i].ID; d != 0 {
				return int(d)
			}
		}
		if x.Aux != nil && y.Aux == nil {
			return 1
		}
		if x.Aux == nil && y.Aux != nil {
			return -1
		}
		if d := id(x.Aux) - id(y.Aux); d != 0 {
			return d
		}
		return int(x.AuxInt - y.AuxInt)
	})
}
func (v *Value) PairLoad(w *Value, op int) *Value {
	return v.Block.NewValue2IA(v.Pos, Op(op), types.NewTuple(v.Type, w.Type), v.AuxInt, v.Aux, v.Args[0], v.Args[1])
}

func (v *Value) PairSelect(op int, a *Value) {
	v.reset(Op(op))
	v.SetArgs1(a)
}

func (v *Value) PairStoreWidth() int64 {
	switch v.Op {
	case OpARM64MOVHstore:
		return 2
	case OpARM64MOVBstore:
		return 1
	}
	return pairableStores[v.Op].width
}

func (v *Value) PairStore(op int, offset int64, low, high, earlier *Value) {
	ptr, mem, aux := v.Args[0], v.Args[2], v.Aux
	v.reset(Op(op))
	v.AddArgs(ptr, low, high, mem)
	v.Aux, v.AuxInt, v.Pos = aux, offset, earlier.Pos
}

func (v *Value) PairPointerIndex() int {
	if !combineFirst[v.Op] {
		return -1
	}
	if opcodeTable[v.Op].resultInArg0 {
		return 1
	}
	return 0
}

func (v *Value) PairCombinedOp(ptr *Value) (int, bool, bool) {
	op, ok := combine[[2]Op{v.Op, ptr.Op}]
	return int(op), ok, needSplit[op]
}

func (v *Value) PairOffset(delta int64) (int64, bool) {
	vo := ValAndOff(v.AuxInt)
	if !vo.canAdd64(delta) {
		return 0, false
	}
	return int64(vo.addOffset64(delta)), true
}

func (v *Value) PairRecode(op int, bits int64, fromPtr bool, ptr *Value, args []*Value) {
	if fromPtr {
		v.Aux = ptr.Aux
	}
	v.AuxInt = bits
	v.resetArgs()
	v.Op = Op(op)
	v.AddArgs(args...)
}

func (v *Value) PairSplit() { v.Block.Func.Config.splitLoad(v) }
