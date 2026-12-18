package ssa

import "cmd/internal/obj"

func (h *GoMLHost) machineRules(id int) (regInfo, int, bool, bool, bool, bool) {
	v := h.value(id)
	op, c := &opcodeTable[v.Op], h.f.Config
	temp := -1
	if r := h.f.tempRegs[v.ID]; r != nil {
		temp = int(r.num)
	}
	spec := op.reg
	switch v.Op {
	case OpSP, OpSB, OpGetG, OpARM64ZERO, OpMIPS64ZERO, OpLOONG64ZERO:
		name := "ZERO"
		switch v.Op {
		case OpSP:
			name = "SP"
		case OpSB:
			name = "SB"
		case OpGetG:
			name = "g"
		}
		var mask regMask
		for _, reg := range c.registers {
			if reg.String() == name {
				mask = 1 << reg.num
				break
			}
		}
		if mask == 0 {
			h.Reject(int(v.Block.ID), id, "missing fixed machine register "+name)
		}
		spec.outputs = []outputInfo{{regs: mask}}
	case OpArgIntReg, OpArgFloatReg, OpConvert:
		if v.Op == OpArgIntReg && uint64(v.AuxInt) >= uint64(len(c.intParamRegs)) ||
			v.Op == OpArgFloatReg && uint64(v.AuxInt) >= uint64(len(c.floatParamRegs)) {
			h.Reject(int(v.Block.ID), id, "invalid ABI argument register index")
		}
		state := regAllocState{f: h.f, allocatable: c.gpRegMask}
		spec = state.regspec(v)
	case OpMakeResult:
		if ac := h.f.OwnAux; ac != nil && ac.reg != nil {
			spec = *ac.reg
		}
	default:
		if op.call {
			if ac, ok := v.Aux.(*AuxCall); ok && ac != nil && ac.reg != nil {
				spec = *ac.reg
			}
		}
	}
	symbolic := false
	if v.Op == OpWasmLoweredAddr && len(v.Args) == 1 && v.Args[0].Op == OpSB {
		_, symbolic = v.Aux.(*obj.LSym)
	}
	return spec, temp, op.resultInArg0, op.resultNotInArgs, op.needIntTemp, symbolic
}
