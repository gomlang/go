// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Exercise the generated projections directly, including instructions for
// other architectures and passes disabled in the current experiment set.
// These checks detect stale GoML bindings when the native tables change.
func TestGoMLInstructionSet(t *testing.T) {
	f := testConfig(t).Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil), Exit("mem")))
	h := &GoMLHost{f: f.f}
	graph := gssa_ir_p_import__graph(h, gssa_ir_p_empty__graph())
	v := graph.values.items[f.values["mem"].ID]
	arches := []string{"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "ppc64", "riscv64", "s390x", "wasm"}
	for _, invalid := range []int{-1, 0, len(opcodeTable)} {
		v.opcode = invalid
		if _, ok := gssa_ir_p_decode__operation(h, v).(gssa_InvalidOp); !ok {
			t.Fatalf("decoded invalid opcode %d", invalid)
		}
	}
	for code, info := range opcodeTable {
		if code == int(OpInvalid) {
			continue
		}
		n := int(info.argLen)
		if n < 0 {
			n = 4
		}
		v.opcode = code
		v.args.items = make([]gssa_ir_p_ValueId, n)
		for j := range v.args.items {
			v.args.items[j].index = j + 1
		}
		op := gssa_ir_p_decode__operation(h, v)
		if gssa_ir_p_operation__opcode(op) != code || gssa_ir_p_operation__arity(op) != n {
			t.Fatalf("projection lost opcode or arity for %d (%s)", code, info.name)
		}
		m, machine := op.(gssa_MachineOp)
		if machine == info.generic {
			t.Fatalf("wrong classification for %d (%s)", code, info.name)
		}
		if !machine {
			continue
		}
		if m._0 < 1 || int(m._0) > len(arches) {
			t.Fatalf("unknown instruction family for %s", info.name)
		}
		arch := arches[m._0-1]
		r := gssa_ir_p_target__ranges(arch)
		if code < r._0 || code >= r._1 {
			t.Fatalf("%d (%s) outside %s range", code, info.name, arch)
		}
		i := m._1
		if auxType(i.aux_kind) != info.auxType || i.call != info.call || i.tail_call != info.tailCall ||
			i.side_effects != info.hasSideEffects || i.commutative != info.commutative || i.args != v.args {
			t.Fatalf("instruction metadata mismatch for %d (%s)", code, info.name)
		}
	}
	next := 1
	for _, arch := range arches {
		r := gssa_ir_p_target__ranges(arch)
		if r._2 == 0 && r._3 == 0 {
			continue
		}
		if r._2 != next {
			t.Fatalf("unexpected block range for %s", arch)
		}
		for kind := r._2; kind < r._3; kind++ {
			if n := gssa_ir_p_expected__controls(kind); n < 1 || n > 2 {
				t.Fatalf("wrong machine control count %d for %s", n, blockString[kind])
			}
		}
		next = r._3
	}
	if next != int(BlockPlain) {
		t.Fatalf("target block ranges end at %d, want %d", next, BlockPlain)
	}
}

// Exercise the phase decoders separately from graph verification. The same
// slot stands in for each native opcode, including all target architectures.
// inspect checks that every accepted instruction encodes back to its input.
func TestGoMLPhaseInstructionSets(t *testing.T) {
	c := testConfig(t)
	c.config.hasGReg = true
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil), Exit("mem")))
	h := &GoMLHost{f: f.f}
	g := gssa_ir_p_import__graph(h, gssa_ir_p_empty__graph())
	v := &g.values.items[f.values["mem"].ID]
	// A selector reads the producer's physical home. Give it a valid ID.
	v.args.items = []gssa_ir_p_ValueId{v.id}
	const (
		initial = 1 << iota
		expanded
		mixed
		lowered
		allocated
		all = initial | expanded | mixed | lowered | allocated
	)
	allowed := func(op Op) int {
		if !opcodeTable[op].generic {
			return all
		}
		switch op {
		case OpStaticLECall, OpTailLECall, OpClosureLECall, OpInterLECall, OpSelectNAddr:
			return initial
		case OpStoreWB, OpMoveWB, OpZeroWB:
			return initial | expanded
		case OpStoreReg, OpLoadReg, OpClobberReg:
			return allocated
		case OpCopy:
			return initial | expanded | mixed | allocated
		// See checkLower. The synthetic slot controls its own block and
		// this test configuration has a dedicated g register.
		case OpSP, OpSPanchored, OpSB, OpInitMem, OpArg, OpArgIntReg, OpArgFloatReg,
			OpPhi, OpVarDef, OpVarLive, OpKeepAlive, OpSelect0, OpSelect1, OpSelectN,
			OpConvert, OpInlMark, OpWBend, OpMakeResult, OpGetG:
			return all
		}
		return initial | expanded | mixed
	}
	for i, phase := range []string{"generic", "expanded", "lowering", "lowered", "allocated"} {
		facts := gssa_ir_p_stage__facts(h, phase)
		check := func() (failure any) {
			defer func() { failure = recover() }()
			if phase == "allocated" {
				f.values["mem"].Op = Op(v.opcode)
				if got := goMLAllocatedOpcode(h, int(f.values["mem"].ID)); got != v.opcode {
					t.Fatalf("allocated opcode %d decoded as %d", v.opcode, got)
				}
				return nil
			}
			gssa_ir_p_inspect(g, facts)
			return nil
		}
		for code := 1; code < len(opcodeTable); code++ {
			v.opcode = code
			err := check()
			mask := allowed(Op(code))
			if mask&(1<<i) != 0 {
				if err != nil {
					t.Fatalf("%s rejected %s: %v", phase, Op(code), err)
				}
				continue
			}
			want := "unlowered operation"
			if 1<<i < lowered {
				switch mask {
				case initial:
					want = "unexpanded ABI call"
				case initial | expanded:
					want = "unexpanded write barrier"
				case allocated:
					want = "before register allocation"
				}
			}
			if err == nil || !strings.Contains(fmt.Sprint(err), want) {
				t.Fatalf("%s %s: got %v, want %q", phase, Op(code), err, want)
			}
		}
	}
}

func TestGoMLPassContracts(t *testing.T) {
	h := &GoMLHost{f: &Func{Name: "contracts"}}
	for _, requiredOnly := range []bool{false, true} {
		facts := gssa_ir_p_stage__facts(h, "generic")
		for _, p := range passes {
			if requiredOnly && !p.required {
				continue
			}
			h.step = p.name
			c := gssa_ir_p_contract(h, p.name)
			if facts&c.requires != c.requires {
				t.Fatalf("unmet precondition for %q", p.name)
			}
			if c.invalidates&^facts != 0 || c.establishes&facts != 0 {
				t.Fatalf("inconsistent transition for %q", p.name)
			}
			facts = (facts | c.establishes) &^ c.invalidates
		}
		final := gssa_ir_p_stage__facts(h, "final")
		if facts&final != final {
			t.Fatalf("incomplete final phase with requiredOnly=%v", requiredOnly)
		}
	}
}

// IDs need not be dense or in layout order. A visitor must follow the
// layout, skip holes and invalidate borrowed operands after a transition.
func TestGoMLInstructionWalk(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	fn := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("hole", OpAMD64MOVQconst, i, 0, nil),
			Valu("src", OpAMD64MOVQconst, i, 7, nil), Goto("body")),
		Bloc("end", Valu("reload", OpLoadReg, i, 0, nil, "spill"), Exit("mem")),
		Bloc("body", Valu("spill", OpStoreReg, i, 0, nil, "src"), Goto("end")))
	f := fn.f
	f.Blocks = []*Block{fn.blocks["entry"], fn.blocks["body"], fn.blocks["end"]}
	f.Entry.Values = slices.Delete(f.Entry.Values, 1, 2)
	f.freeValue(fn.values["hole"])
	f.setHome(fn.values["src"], &f.Config.registers[0])
	f.setHome(fn.values["spill"], LocalSlot{Type: i})
	f.setHome(fn.values["reload"], &f.Config.registers[1])
	h := &GoMLHost{f: f}
	g := gssa_ir_p_import__graph(h, gssa_ir_p_empty__graph())
	ops := gssa_ir_p_allocated__instructions(g)
	var sites []gssa_ir_p_InstructionSite
	gssa_ir_p_walk__allocated(g, ops, func(site gssa_ir_p_InstructionSite, op gssa_ir_p_AllocatedInstruction) struct{} {
		sites = append(sites, site)
		v := h.value(site.index)
		if site.block != int(v.Block.ID) || site.arity != len(v.Args) || gssa_ir_p_allocated__code(op) != int(v.Op) {
			t.Fatalf("wrong instruction for %s", v.LongString())
		}
		missing := gssa_ir_p_operand(site, -1)
		if missing != gssa_ir_p_operand(site, site.arity) {
			t.Fatal("out-of-range operand returned a value")
		}
		for j, arg := range v.Args {
			if got := gssa_ir_p_operand(site, j); got == missing || got._p0 != int(arg.ID) {
				t.Fatalf("wrong operand %d for %s", j, v.LongString())
			}
		}
		return struct{}{}
	})
	want := []string{"mem", "src", "spill", "reload"}
	if len(sites) != len(want) {
		t.Fatalf("visited %d sites, want %d", len(sites), len(want))
	}
	for i, name := range want {
		if sites[i].index != int(fn.values[name].ID) {
			t.Fatalf("site %d is v%d, want %s", i, sites[i].index, name)
		}
	}
	h.generation++
	defer func() {
		if err := recover(); err == nil || !strings.Contains(fmt.Sprint(err), "stale graph generation") {
			t.Fatalf("stale operand lookup returned %v", err)
		}
	}()
	gssa_ir_p_operand(sites[2], 0)
}
