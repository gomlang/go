package ssa

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/types"
	"internal/buildcfg"
)

func (h *GoMLHost) vectorizeLoops() {
	cfg := h.f.Config
	if cfg.optimize && cfg.arch == "amd64" && !cfg.SoftFloat && !base.Flag.Cfg.Instrumenting && !base.Flag.Cfg.SpectreIndex {
		goMLAutoVector(h, buildcfg.GOAMD64 >= 3)
	}
}

func goMLVectorBound(ptr, limit *Value, width int64) (*Value, bool) {
	if !ptr.Type.IsPtr() {
		return nil, false
	}
	elem := ptr.Type.Elem()
	if elem.IsArray() {
		return nil, elem.Elem().IsInteger() && elem.Elem().Size() == width &&
			limit.Op == OpConst64 && limit.AuxInt <= elem.NumElem()
	}
	if ptr.Op != OpArgIntReg || !elem.IsInteger() || elem.Size() != width {
		return nil, false
	}
	name, ok := ptr.Aux.(*AuxNameOffset)
	if !ok || name.Name == nil || name.Offset != 0 || !name.Name.Type().IsSlice() {
		return nil, false
	}
	if element := name.Name.Type().Elem(); !element.IsInteger() || element.Size() != width {
		return nil, false
	}
	for _, v := range ptr.Block.Values {
		if v.Op == OpArgIntReg {
			if a, ok := v.Aux.(*AuxNameOffset); ok && a.Name == name.Name && a.Offset == 8 && v.Type.IsInteger() && v.Type.Size() == 8 {
				return v, true
			}
		}
	}
	return nil, false
}

func goMLEmitVectorLoop(index, memory, limit *Value, entry int, shift int64, vector Op, vex bool) {
	header := index.Block
	f := header.Func
	pre := header.Preds[entry].b
	store := memory.Args[1-entry]
	op := store.Args[1]
	typ := types.TypeInt128
	if vex {
		typ = types.TypeVec128
	}
	addrs := [3]*Value{store.Args[0], op.Args[0].Args[0], op.Args[1].Args[0]}
	var ptrs, lengths [3]*Value
	for i, addr := range addrs {
		ptr := addr.Args[0]
		if ptr.Op == OpNilCheck && ptr.Block == store.Block {
			ptr = ptr.Args[0]
		}
		n, ok := goMLVectorBound(ptr, limit, 1<<shift)
		if !ok {
			return
		}
		ptrs[i], lengths[i] = ptr, n
	}

	for b := header.Succs[0].b; b != store.Block; b = b.Succs[0].b {
		bound := b.Controls[0].Args[1]
		if bound != lengths[0] && bound != lengths[1] && bound != lengths[2] {
			return
		}
	}

	pos := store.Pos.WithNotStmt()
	t := &f.Config.Types
	var guard *Value
	require := func(cond *Value) {
		if guard == nil {
			guard = cond
		} else {
			guard = pre.NewValue2(pos, OpAndB, t.Bool, guard, cond)
		}
	}
	for i, ptr := range ptrs {
		if i > 0 && ptr == ptrs[0] || i == 2 && ptr == ptrs[1] {
			continue
		}
		if n := lengths[i]; n != nil {
			if limit != n {
				require(pre.NewValue2(pos, OpLeq64U, t.Bool, limit, n))
			}
		} else if ptr.Op != OpLocalAddr && ptr.Op != OpAddr {
			require(pre.NewValue1(pos, OpIsNonNil, t.Bool, ptr))
		}
		if i > 0 {
			delta := pre.NewValue2(pos, OpSubPtr, t.UInt64, ptrs[0], ptr)
			offset := pre.NewValue2(pos, OpSub64, t.UInt64, delta, f.ConstInt64(t.UInt64, 1))
			require(pre.NewValue2(pos, OpLeq64U, t.Bool, f.ConstInt64(t.UInt64, 15), offset))
		}
	}

	step := int64(16) >> shift
	zero := index.Args[entry]
	end := pre.NewValue2(pos, OpAnd64, index.Type, limit, f.ConstInt64(index.Type, -step))
	if guard != nil {
		end = pre.NewValue3(pos, OpCondSelect, index.Type, end, zero, guard)
	}

	head := f.NewBlock(BlockIf)
	body := f.NewBlock(BlockPlain)
	head.Pos, body.Pos = header.Pos, store.Pos
	head.Likely = BranchLikely
	head.CPUfeatures, body.CPUfeatures = header.CPUfeatures, store.Block.CPUfeatures
	pre.Succs[0] = Edge{head, 0}
	head.Preds = append(head.Preds, Edge{pre, 0})
	head.AddEdgeTo(body)
	head.Succs = append(head.Succs, Edge{header, entry})
	header.Preds[entry] = Edge{head, 1}
	body.AddEdgeTo(head)

	i := head.NewValue1(pos, OpPhi, index.Type, zero)
	mem := head.NewValue1(pos, OpPhi, types.TypeMem, memory.Args[entry])
	head.SetControl(head.NewValue2(pos, OpLess64, t.Bool, i, end))
	offset := i
	if shift != 0 {
		offset = body.NewValue2I(pos, OpLsh64x64, i.Type, 1, i, f.ConstInt64(t.UInt64, shift))
	}
	for j, ptr := range ptrs {
		addrs[j] = body.NewValue2(pos, OpAddPtr, addrs[j].Type, ptr, offset)
	}
	x := body.NewValue2(pos, OpAMD64MOVOload, typ, addrs[1], mem)
	y := body.NewValue2(pos, OpAMD64MOVOload, typ, addrs[2], mem)
	z := body.NewValue2(pos, vector, typ, x, y)
	mem.AddArg(body.NewValue3(store.Pos, OpAMD64MOVOstore, types.TypeMem, addrs[0], z, mem))
	i.AddArg(body.NewValue2(pos, OpAdd64, i.Type, i, f.ConstInt64(i.Type, step)))
	index.SetArg(entry, i)
	memory.SetArg(entry, mem)
	if f.Log() {
		f.Logf("GoML vectorized %s %v with %v, %d lanes\n", header, op.Op, vector, step)
	}
}
