package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"fmt"
	"maps"
	"math/rand/v2"
	"strings"
	"testing"
)

func TestGoMLValidateAllocators(t *testing.T) {
	for _, run := range []func(*testing.T, func(*Func)){
		testLiveControlOps, testNoGetgLoadReg, testSpillWithLoop, testSpillMove1, testSpillMove2,
		testClobbersArg0, testClobbersArg1, testNoRematerializeDeadConstant, testRematerializeableRegCompatible,
	} {
		for _, native := range []bool{true, false} {
			run(t, func(f *Func) {
				critical(f)
				before := goMLBeforeAllocation(f)
				if native {
					regalloc(f)
				} else {
					h := &GoMLHost{f: f}
					h.IndexGraph()
					goMLRunPass(h, "regalloc")
				}
				if err := before.check(f); err != nil {
					t.Fatalf("native=%v: %v\n%s", native, err, f)
				}
			})
		}
	}
}

func TestGoMLValidateTransfers(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"valid", ""},
		{"overwrite-register", "ArgIntReg:"},
		{"missing-instruction", "missing operand"},
		{"overwrite-spill", "LoadReg operand"},
		{"missing-spill", "invalid StoreReg"},
		{"malformed-reload", "invalid LoadReg"},
		{"missing-copy", "invalid Copy"},
		{"wrong-reload", "operand 0 has"},
		{"wrong-copy", "operand 0 has"},
		{"clobber", "Copy operand"},
		{"temporary", "Copy operand"},
		{"cycle", "cyclic transfer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testConfig(t)
			i := c.config.Types.Int64
			g := c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArgIntReg, i, 0, c.Temp(i)),
				Valu("y", OpArgIntReg, i, 1, c.Temp(i)),
				Valu("use", OpAMD64SUBQ, i, 0, nil, "x", "y"),
				Exit("m")))
			f, b := g.f, g.f.Entry
			before := goMLBeforeAllocation(f)
			reg := func(n int) *Register { return &f.Config.registers[n] }
			x, y, use := g.values["x"], g.values["y"], g.values["use"]
			f.setHome(x, reg(0))
			f.setHome(y, reg(1))
			b.Values = b.Values[:len(b.Values)-1]
			spillX, spillY := LocalSlot{N: c.Temp(i), Type: i}, LocalSlot{N: c.Temp(i), Type: i}
			if tc.name == "overwrite-register" {
				f.setHome(y, reg(0))
			}
			if tc.name == "overwrite-spill" {
				spillY = spillX
			}
			store := b.NewValue1(src.NoXPos, OpStoreReg, i, x)
			f.setHome(store, spillX)
			other := b.NewValue1(src.NoXPos, OpStoreReg, i, y)
			f.setHome(other, spillY)
			reload := b.NewValue1(src.NoXPos, OpLoadReg, i, store)
			f.setHome(reload, reg(2))
			if tc.name == "wrong-reload" {
				reload.SetArg(0, other)
			}
			if tc.name == "clobber" {
				f.setHome(b.NewValue0(src.NoXPos, OpClobberReg, types.TypeVoid), reg(2))
			}
			if tc.name == "temporary" {
				temp := b.NewValue1(src.NoXPos, OpCopy, i, y)
				f.setHome(temp, reg(5))
				f.tempRegs = map[ID]*Register{temp.ID: reg(2)}
			}
			copyX := b.NewValue1(src.NoXPos, OpCopy, i, reload)
			f.setHome(copyX, reg(3))
			if tc.name == "wrong-copy" {
				copyX.SetArg(0, y)
			}
			if tc.name == "missing-spill" {
				f.setHome(store, nil)
			}
			if tc.name == "malformed-reload" {
				f.setHome(reload, spillX)
			}
			if tc.name == "missing-copy" {
				f.setHome(copyX, nil)
			}
			if tc.name == "cycle" {
				copyX.SetArg(0, copyX)
			}
			if tc.name == "missing-instruction" {
				b.Values = b.Values[:len(b.Values)-1]
			}
			b.Values = append(b.Values, use)
			use.SetArg(0, copyX)
			f.setHome(use, reg(3))
			err := before.check(f)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestGoMLValidatePhi(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"cycle", ""}, {"emergency-spill", ""},
		{"wrong-input", "Phi: operand"},
		{"wrong-destination", "wrong location"},
		{"overwritten-edge", "->"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := testConfig(t).config.Types.Int64
			r, g := regEdgeFixture(t, Valu("a", OpPhi, i, 0, nil, "y", "y"), Valu("b", OpPhi, i, 0, nil, "x", "x"))
			before := goMLBeforeAllocation(g.f)
			s := r.s
			s.allocatable = 7
			if tc.name == "emergency-spill" {
				s.allocatable = 3
			}
			x, y := g.values["x"], g.values["y"]
			a, b := g.values["a"], g.values["b"]
			g.f.setHome(x, &s.registers[0])
			g.f.setHome(y, &s.registers[1])
			g.f.setHome(a, &s.registers[0])
			g.f.setHome(b, &s.registers[1])
			for _, p := range g.blocks["join"].Preds {
				s.endRegs[p.b.ID] = []endReg{{0, x, x}, {1, y, y}}
			}
			gssa_ir_p_reg__edges(r)
			switch tc.name {
			case "wrong-input":
				a.SetArg(1, b.Args[1])
			case "wrong-destination":
				g.f.setHome(a, &s.registers[3])
			case "overwritten-edge":
				pred := a.Block.Preds[1].b
				g.f.setHome(pred.NewValue1(src.NoXPos, OpCopy, i, b.Args[1]), &s.registers[0])
			}
			err := before.check(g.f)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q\n%s", err, tc.want, g.f)
			}
		})
	}
}

func TestGoMLValidateBackedge(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	g := c.Fun("entry",
		Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil), Valu("x", OpArgIntReg, i, 0, c.Temp(i)),
			Valu("y", OpArgIntReg, i, 1, c.Temp(i)), Goto("loop")),
		Bloc("loop", Valu("cmp", OpAMD64TESTQ, types.TypeFlags, 0, nil, "x", "x"), Eq("cmp", "exit", "latch")),
		Bloc("latch", Goto("loop")), Bloc("exit", Exit("m")))
	before := goMLBeforeAllocation(g.f)
	regs := g.f.Config.registers
	g.f.setHome(g.values["x"], &regs[0])
	g.f.setHome(g.values["y"], &regs[1])
	transfer := g.blocks["latch"].NewValue1(src.NoXPos, OpCopy, i, g.values["y"])
	g.f.setHome(transfer, &regs[2])
	if err := before.check(g.f); err != nil {
		t.Fatal(err)
	}
	g.f.setHome(transfer, &regs[0])
	if err := before.check(g.f); err == nil || !strings.Contains(err.Error(), "TESTQ operand") {
		t.Fatalf("missed overwritten loop input: %v", err)
	}
}

func TestGoMLValidateResults(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	g := c.Fun("entry", Bloc("entry",
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpArgIntReg, i, 0, c.Temp(i)),
		Valu("factor", OpAMD64MOVQconst, i, 5, nil),
		Valu("mul", OpAMD64MULQU2, types.NewTuple(i, i), 0, nil, "x", "factor"),
		Valu("hi", OpSelect0, i, 0, nil, "mul"),
		Valu("lo", OpSelect1, i, 0, nil, "mul"),
		Exit("m")))
	before := goMLBeforeAllocation(g.f)
	regalloc(g.f)
	if err := before.check(g.f); err != nil {
		t.Fatal(err)
	}
	hi, lo := g.values["hi"], g.values["lo"]
	original := g.f.getHome(hi.ID)
	g.f.setHome(hi, g.f.getHome(lo.ID))
	if err := before.check(g.f); err == nil || !strings.Contains(err.Error(), "Select0:") {
		t.Fatalf("missed swapped tuple result: %v", err)
	}
	g.f.setHome(hi, original)
	mul := g.values["mul"]
	factor := mul.Args[1]
	if factor.Op != OpAMD64MOVQconst {
		t.Fatalf("expected rematerialized constant: %s", factor.LongString())
	}
	factor.AuxInt++
	if err := before.check(g.f); err == nil || !strings.Contains(err.Error(), "rematerialization") {
		t.Fatalf("missed incorrect rematerialization: %v", err)
	}
}

func goMLCheckPass(t *testing.T, f *Func, inputs []executionCase, p pass) error {
	t.Helper()
	before := make([]observation, len(inputs))
	for i, input := range inputs {
		before[i] = runObserved(t, f, input)
		if !before[i].equal(input.want) {
			return fmt.Errorf("before %s input %d: observed %+v, oracle %+v", p.name, i, before[i], input.want)
		}
	}
	f.pass = &p
	p.fn(f)
	for i, input := range inputs {
		after := runObserved(t, f, input)
		if !after.equal(before[i]) {
			return fmt.Errorf("after %s input %d: observed %+v, before %+v", p.name, i, after, before[i])
		}
	}
	return nil
}

func TestGoMLValidatePasses(t *testing.T) {
	for seed := range uint64(8) {
		for _, driver := range []string{"native", "GoML"} {
			t.Run(fmt.Sprintf("%d/%s", seed, driver), func(t *testing.T) {
				c := testConfig(t)
				r := rand.New(rand.NewPCG(seed, 0x7755))
				program := newIntegerProgram(c, seed, r)
				g, inputs := program.loopProgram(c, r)
				params := []string{"branch", "limit", "dst", "x", "y"}
				var args []*types.Type
				for _, name := range params {
					args = append(args, g.values[name].Type)
				}
				i := program.typ
				info := g.f.Config.ABI1.ABIAnalyzeTypes(args, []*types.Type{i, i, i, i})
				for j, name := range params {
					arg := g.values[name]
					n := c.Temp(arg.Type)
					arg.Aux = n
					info.InParams()[j].Name = n
				}
				env := &executionEnv{registers: map[Op]int64{OpSP: 1, OpSB: 2}, symbols: make(map[Aux]int64)}
				for j := range info.OutParams() {
					name := c.Temp(i)
					info.OutParams()[j].Name = name
					env.symbols[name] = int64(16 + 8*j)
				}
				g.f.OwnAux = OwnAuxCall(nil, info)
				trap := inputs[2]
				trap.args = maps.Clone(trap.args)
				trap.args[g.values["dst"].ID] = 0
				trap.want = observation{stop: "nil pointer", memory: trap.initial}
				inputs = append(inputs, trap)
				for j := range inputs {
					inputs[j].env = env
				}
				for _, p := range passes {
					if p.name == "lower" {
						break
					}
					if p.disabled {
						continue
					}
					if driver == "GoML" {
						p.fn = func(f *Func) {
							h := &GoMLHost{f: f}
							h.IndexGraph()
							goMLRunPass(h, p.name)
						}
					}
					if err := goMLCheckPass(t, g.f, inputs, p); err != nil {
						t.Fatalf("%v\n%s", err, g.f)
					}
				}
			})
		}
	}
}

func TestGoMLValidateBadPass(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	g := c.Fun("entry", Bloc("entry",
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpArg, i, 0, nil),
		Valu("one", OpConst64, i, 1, nil),
		Valu("sum", OpAdd64, i, 0, nil, "x", "one"),
		Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "sum", "m"),
		Ret("res")))
	inputs := []executionCase{{args: map[ID]int64{g.values["x"].ID: 10}, want: observation{stop: "return", returns: []int64{11}}}}
	p := pass{name: "bad fold", fn: func(f *Func) { g.values["sum"].Op = OpSub64 }}
	if err := goMLCheckPass(t, g.f, inputs, p); err == nil || !strings.Contains(err.Error(), "after bad fold") {
		t.Fatalf("undetected invalid rewrite: %v", err)
	}
}
