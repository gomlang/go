// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"fmt"
)

func (r *GoMLRegAllocator) TraceInstruction(v *Value) {
	if r.s.f.pass.debug > regDebug {
		fmt.Printf("  processing %s\n", v.LongString())
	}
}
func (r *GoMLRegAllocator) TraceChoices(v *Value, idx int) {
	s := &r.s
	if s.f.pass.debug <= regDebug {
		return
	}
	fmt.Printf("value %s\n", v.LongString())
	printRegs := func(regs [4]register) {
		for _, n := range regs {
			if n != noRegister {
				fmt.Printf(" %s", &s.registers[n])
			}
		}
		fmt.Println()
	}
	fmt.Printf("  out:")
	printRegs(r.prefs[idx].out)
	for i := 0; i < len(v.Args) && i < 3; i++ {
		fmt.Printf("  in%d:", i)
		printRegs(r.prefs[idx].in[i])
	}
}
func (r *GoMLRegAllocator) NoteSP(v *Value)  { r.s.sp = v.ID }
func (r *GoMLRegAllocator) NoteSB(v *Value)  { r.s.sb = v.ID }
func (r *GoMLRegAllocator) BasePointer() int { return int(r.s.SBReg) }
func (r *GoMLRegAllocator) Zero() int        { return int(r.s.ZeroIntReg) }
func (v *Value) RegPair(i int) int {
	return int(v.Block.Func.getHome(v.ID).(LocPair)[i].(*Register).num)
}
func (v *Value) RegResult(i int) int {
	return int(v.Block.Func.getHome(v.ID).(LocResults)[i].(*Register).num)
}
func (r *GoMLRegAllocator) StackArg(v *Value) { r.s.values[v.ID].spill = v }
func (v *Value) RegNamed() bool               { _, ok := v.Aux.(*ir.Name); return ok }
func (v *Value) RegVarLive(a *Value)          { v.Op = OpVarLive; v.SetArgs1(v.Args[1]); v.Aux = a.Aux }
func (v *Value) RegMemoryCopy()               { v.Op = OpCopy; v.SetArgs1(v.Args[1]) }
func (v *Value) RegUnuse()                    { v.Uses-- }
func (v *Value) RegOther() (bool, bool) {
	op := &opcodeTable[v.Op]
	return op.needIntTemp, op.resultNotInArgs
}
func (r *GoMLRegAllocator) Clobber(mask uint64) {
	if r.s.doClobber {
		r.s.clobberRegs(regMask(mask))
	}
}
func (r *GoMLRegAllocator) Arguments(n int) []*Value {
	if cap(r.args) < n {
		r.args = make([]*Value, n)
	} else {
		r.args = r.args[:n]
		clear(r.args)
	}
	return r.args
}
func (r *GoMLRegAllocator) LiveAfter(v *Value) bool { return r.s.liveAfterCurrentInstruction(v) }
func (r *GoMLRegAllocator) IntegerRegs() uint64     { return uint64(r.s.f.Config.gpRegMask) }
func (r *GoMLRegAllocator) TempValue() *Value       { return &tmpVal }
func (r *GoMLRegAllocator) ClearOutputs()           { r.outputs = noRegisters }
func (r *GoMLRegAllocator) ResultAt(i int) int      { return int(r.outputs[i]) }
func (r *GoMLRegAllocator) Result(i, n int)         { r.outputs[i] = register(n) }
func (r *GoMLRegAllocator) OutputLocation(i int) Location {
	if n := r.outputs[i]; n != noRegister {
		return &r.s.registers[n]
	}
	return nil
}
func (r *GoMLRegAllocator) SetPair(v *Value) {
	r.s.f.setHome(v, LocPair{r.OutputLocation(0), r.OutputLocation(1)})
}
func (r *GoMLRegAllocator) SetResults(v *Value, count int) {
	locs := make(LocResults, count)
	for i := range locs {
		locs[i] = r.OutputLocation(i)
	}
	r.s.f.setHome(v, locs)
}
func (r *GoMLRegAllocator) SetTemp(v *Value, n int) {
	f := r.s.f
	if f.tempRegs == nil {
		f.tempRegs = map[ID]*Register{}
	}
	f.tempRegs[v.ID] = &r.s.registers[n]
}
