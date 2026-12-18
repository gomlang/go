package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/obj/wasm"
	"testing"
)

func TestGoMLMachineOperandMasks(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpAMD64MOVQconst, i, 1, nil),
		Valu("y", OpCopy, i, 0, nil, "x"),
		Valu("sub", OpAMD64SUBQ, i, 0, nil, "x", "y"),
		Exit("mem")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	ax, cx, x0 := &f.Config.registers[0], &f.Config.registers[1], &f.Config.registers[16]
	f.setHome(fn.values["x"], ax)
	f.setHome(fn.values["y"], cx)
	f.setHome(fn.values["sub"], ax)
	gomlAudit(f, "allocated")
	gomlAudit(f, "final")
	h := &GoMLHost{f: f}
	g := gssa_ir_p_import__graph(h, gssa_ir_p_empty__graph())
	code := gssa_ir_p_allocated__instructions(g)
	sub, ok := code.items[fn.values["sub"].ID]._p0.(gssa_NativeOperation)
	if !ok || sub._1.constraint != gssa_TiedToFirst || sub._1.reads != 3 || sub._1.writes != 1 {
		t.Fatalf("incorrect SUBQ register effects: %+v", sub)
	}
	for i, operand := range sub._1.inputs {
		r, ok := operand.(gssa_RegisterInput)
		if !ok || r._0.number != i {
			t.Fatalf("operand %d of SUBQ: %+v", i, operand)
		}
	}
	f.setHome(fn.values["sub"], cx)
	expectGraphFailure(t, f, "allocated", "machine result must reuse input zero")
	f.setHome(fn.values["sub"], ax)
	f.setHome(fn.values["y"], x0)
	expectGraphFailure(t, f, "final", "machine input register violates operand mask")
	f.setHome(fn.values["y"], cx)
	f.setHome(fn.values["x"], x0)
	expectGraphFailure(t, f, "allocated", "machine output register violates result mask")
	f.setHome(fn.values["x"], ax)
	fn.values["y"].OnWasmStack = true
	expectGraphFailure(t, f, "final", "Wasm stack operand on another target")
}

func TestGoMLMachineTransfers(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpAMD64MOVQconst, i, 3, nil),
		Valu("spill", OpStoreReg, i, 0, nil, "x"),
		Valu("reload", OpLoadReg, i, 0, nil, "spill"),
		Exit("mem")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	ax, cx := &f.Config.registers[0], &f.Config.registers[1]
	slot := LocalSlot{Type: i}
	f.setHome(fn.values["x"], ax)
	f.setHome(fn.values["spill"], slot)
	f.setHome(fn.values["reload"], cx)
	gomlAudit(f, "allocated")
	gomlAudit(f, "final")
	f.setHome(fn.values["reload"], slot)
	expectGraphFailure(t, f, "final", "invalid machine transfer locations")
	f.setHome(fn.values["reload"], cx)
	f.setHome(fn.values["spill"], ax)
	expectGraphFailure(t, f, "allocated", "invalid machine transfer locations")
}

func TestGoMLMachineFixedRegister(t *testing.T) {
	for _, c := range []*Conf{testConfig(t), testConfigARM64(t), testConfigS390X(t)} {
		t.Run(c.config.arch, func(t *testing.T) {
			fn := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("sp", OpSP, c.config.Types.Uintptr, 0, nil),
				Exit("mem")))
			f := fn.f
			f.laidout, f.scheduled = true, true
			var sp, other *Register
			for i := range f.Config.registers {
				r := &f.Config.registers[i]
				if r.String() == "SP" {
					sp = r
				} else {
					other = r
				}
			}
			if sp == nil || other == nil {
				t.Fatal("bad register table")
			}
			f.setHome(fn.values["sp"], sp)
			gomlAudit(f, "allocated")
			f.setHome(fn.values["sp"], other)
			expectGraphFailure(t, f, "final", "machine output register violates result mask")
		})
	}
}

func TestGoMLMachineTemporary(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("addr", OpAMD64MOVQconst, c.config.Types.Uintptr, 1, nil),
		Valu("x", OpAMD64MOVQconst, i, 3, nil),
		Valu("atomic", OpAMD64LoweredAtomicAnd64, types.NewTuple(i, types.TypeMem), 0, nil, "addr", "x", "mem"),
		Valu("m", OpSelect1, types.TypeMem, 0, nil, "atomic"),
		Exit("m")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	regs := f.Config.registers
	f.setHome(fn.values["addr"], &regs[1])
	f.setHome(fn.values["x"], &regs[2])
	f.setHome(fn.values["atomic"], LocPair{&regs[0], nil})
	id := fn.values["atomic"].ID
	f.tempRegs = map[ID]*Register{id: &regs[3]}
	gomlAudit(f, "final")
	f.tempRegs[id] = &regs[1]
	expectGraphFailure(t, f, "allocated", "machine temporary overlaps an operand")
	f.tempRegs[id] = &regs[0]
	expectGraphFailure(t, f, "allocated", "machine temporary overlaps an operand")
	delete(f.tempRegs, id)
	expectGraphFailure(t, f, "final", "missing machine temporary register")
}

func TestGoMLMachineABIArgument(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("arg", OpArgIntReg, i, 0, &AuxNameOffset{Name: c.Temp(i)}),
		Exit("mem")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	arg := fn.values["arg"]
	params := f.Config.intParamRegs
	f.setHome(arg, &f.Config.registers[params[0]])
	gomlAudit(f, "allocated")
	f.setHome(arg, &f.Config.registers[params[1]])
	expectGraphFailure(t, f, "final", "machine output register violates result mask")
	arg.AuxInt = int64(len(params))
	expectGraphFailure(t, f, "final", "invalid ABI argument register index")
}

func TestGoMLMachineWasmStack(t *testing.T) {
	c := &Conf{config: NewConfig("wasm", testTypes, obj.Linknew(&wasm.Linkwasm), true, false), tb: t}
	ptr := c.config.Types.Uintptr
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("sp", OpSP, ptr, 0, nil),
		Valu("sb", OpSB, ptr, 0, nil),
		Valu("push", OpCopy, ptr, 0, nil, "sp"),
		Valu("addr", OpWasmLoweredAddr, ptr, 0, &obj.LSym{Name: "symbol"}, "sb"),
		Valu("move", OpWasmLoweredMove, types.TypeMem, 16, nil, "push", "addr", "mem"),
		Exit("move")))
	f := fn.f
	f.laidout, f.scheduled = true, true
	for i := range f.Config.registers {
		r := &f.Config.registers[i]
		switch r.String() {
		case "SP":
			f.setHome(fn.values["sp"], r)
		case "SB":
			f.setHome(fn.values["sb"], r)
		}
	}
	fn.values["push"].OnWasmStack = true
	fn.values["addr"].OnWasmStack = true
	gomlAudit(f, "allocated")
	gomlAudit(f, "final")
	h := &GoMLHost{f: f}
	g := gssa_ir_p_import__graph(h, gssa_ir_p_empty__graph())
	ops := gssa_ir_p_allocated__instructions(g)
	if _, ok := ops.items[fn.values["push"].ID]._p0.(gssa_PushWasm); !ok {
		t.Fatal("missing WebAssembly stack transfer")
	}
	addr := ops.items[fn.values["addr"].ID]._p0.(gssa_NativeOperation)
	if _, ok := addr._1.inputs[0].(gssa_SymbolBase); !ok || addr._1.reads != 0 {
		t.Fatalf("incorrect symbolic address input: %+v", addr)
	}
}
