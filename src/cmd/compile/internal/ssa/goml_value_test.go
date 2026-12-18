// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"fmt"
	"internal/testenv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoMLTypedLoad(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	ptr := i.PtrTo()
	for _, tc := range []struct {
		name                    string
		address, input          string
		result, stored, pointer *types.Type
		want                    Op
	}{
		{"forward", "p", "write", i, i, ptr, OpCopy},
		{"constant", "p", "constant", i, i, ptr, OpConst32},
		{"other address", "q", "write", i, i, ptr, OpLoad},
		{"intervening store", "p", "next", i, i, ptr, OpLoad},
		{"different element", "p", "write", i, i, c.config.Types.UInt32.PtrTo(), OpLoad},
		{"different result", "p", "write", c.config.Types.UInt32, i, ptr, OpLoad},
		{"different storage", "p", "write", i, c.config.Types.UInt32, ptr, OpLoad},
		{"integer address", "p", "write", i, i, c.config.Types.Uintptr, OpLoad},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fn := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("p", OpArg, tc.pointer, 0, nil),
				Valu("q", OpArg, ptr, 0, nil),
				Valu("data", OpArg, i, 0, nil),
				Valu("bits", OpConst32, i, 12, nil),
				Valu("write", OpStore, types.TypeMem, 0, tc.stored, "p", "data", "mem"),
				Valu("next", OpStore, types.TypeMem, 0, i, "q", "bits", "write"),
				Valu("constant", OpStore, types.TypeMem, 0, i, "p", "bits", "next"),
				Valu("read", OpLoad, tc.result, 0, nil, tc.address, tc.input),
				Exit("constant")))
			gomlOptimize(fn.f)
			read := fn.values["read"]
			if read.Op != tc.want || read.Type != tc.result ||
				(tc.want == OpCopy && read.Args[0] != fn.values["data"]) ||
				(tc.want == OpConst32 && read.AuxInt != 12) {
				t.Fatalf("unexpected load rewrite %s", read.LongString())
			}
			if fn.values["write"].Op != OpStore || fn.values["constant"].Op != OpStore {
				t.Fatal("forwarding dropped a store")
			}
		})
	}
}

// Keep the four widths in one function. A phi with matching bit patterns
// but a foreign width must remain opaque even on the shared worklist.
func TestGoMLTypedPhi(t *testing.T) {
	c := testConfig(t)
	typ := c.config.Types
	f := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("a", OpConst8, typ.Int8, 1, nil),
			Valu("b", OpConst16, typ.Int16, 1, nil),
			Valu("c", OpConst32, typ.Int32, 1, nil),
			Valu("d", OpConst64, typ.Int64, 1, nil),
			Valu("condition", OpArg, typ.Bool, 0, nil),
			If("condition", "left", "right")),
		Bloc("left", Goto("join")),
		Bloc("right", Goto("join")),
		Bloc("join",
			Valu("p8", OpPhi, typ.Int8, 0, nil, "a", "a"),
			Valu("p16", OpPhi, typ.Int16, 0, nil, "b", "b"),
			Valu("p32", OpPhi, typ.Int32, 0, nil, "c", "c"),
			Valu("p64", OpPhi, typ.Int64, 0, nil, "d", "d"),
			Valu("mixed", OpPhi, typ.Int32, 0, nil, "c", "d"),
			Exit("mem")))
	if got := gomlOptimize(f.f); got != 4 {
		t.Fatalf("got %d edits, want 4", got)
	}
	for name, want := range map[string]Op{"p8": OpConst8, "p16": OpConst16, "p32": OpConst32, "p64": OpConst64} {
		if v := f.values[name]; v.Op != want || v.AuxInt != 1 {
			t.Errorf("%s = %s, want %s [1]", name, v.LongString(), want)
		}
	}
	if v := f.values["mixed"]; v.Op != OpPhi {
		t.Errorf("optimized a mixed-width phi to %s", v.LongString())
	}
}

func TestGoMLValueTypeBoundary(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpConst32, i, 7, nil),
		Valu("y", OpConst64, c.config.Types.Int64, 11, nil),
		Valu("add", OpAdd32, i, 0, nil, "x", "y"),
		Exit("mem")))
	expectGraphFailure(t, fn.f, "generic", "invalid integer operand type")
	if gomlOptimize(fn.f) != 0 || fn.values["add"].Op != OpAdd32 {
		t.Fatal("optimizer accepted a mixed-width input")
	}
	fn.values["y"].Type = c.config.Types.Float32
	fn.values["y"].reset(OpConst32F)
	expectGraphFailure(t, fn.f, "generic", "invalid integer operand type")
	fn.values["add"].reset(OpLoad)
	fn.values["add"].AddArg2(fn.values["y"], fn.values["mem"])
	expectGraphFailure(t, fn.f, "generic", "invalid memory address type")
}

func TestGoMLValueOwner(t *testing.T) {
	h := &GoMLHost{f: &Func{Name: "owner"}}
	other := &GoMLHost{f: &Func{Name: "foreign"}}
	h.CheckValueOwner(h, 0, 1)
	defer func() {
		if err := recover(); err == nil || !strings.Contains(fmt.Sprint(err), "foreign typed value") {
			t.Fatalf("got %v", err)
		}
	}()
	h.CheckValueOwner(other, 0, 1)
}

// Compile each probe as a client of the actual IR package. None of the
// rejected programs run. A normal Go bootstrap needs no GoML installation.
func TestGoMLTypeErrors(t *testing.T) {
	testenv.MustHaveExec(t)
	goml, err := exec.LookPath("goml")
	if err != nil {
		t.Skip("goml not installed")
	}
	dir := t.TempDir()
	if err := os.CopyFS(filepath.Join(dir, "ir"), os.DirFS("_goml/ir")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "goml.toml"), []byte("[module]\npath = \"gssa\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	const header = `package main;
use module::ir;
use ir::{GenericFunction,Mem,Ptr32,Ptr64,I32,I64,F32,Boolean,IntValue,IntPair};
fn main() {}
`
	for _, tc := range []struct{ name, probe, diagnostic string }{
		{"valid", `pub fn ok(f:GenericFunction, x:I32, y:I32, m:Mem, p:Ptr32) -> () {
    let args = IntPair::Pair32(x,y);
    let _ = ir::IntExpr::Binary(ir::IntOperator::IntAdd,args);
    let _ = ir::Write::Write32(m,p,x,m);
    let _ = ir::Read::Read32(y,p,m);
    ir::replace(f,args)
}`, ""},
		{"valid integer rewrite", `pub fn ok(f:GenericFunction, x:I32) -> ir::IntExpr {
    ir::rewrite_integer(f,IntValue::Int32(x))
}`, ""},
		{"rewrite after lowering", `pub fn bad(f:ir::LoweredFunction, x:I32) -> ir::IntExpr {
    ir::rewrite_integer(f,IntValue::Int32(x))
}`, "Type mismatch"},
		{"rewrite memory", `pub fn bad(f:GenericFunction, m:Mem) -> ir::IntExpr {
    ir::rewrite_integer(f,m)
}`, "Type mismatch"},
		{"rewrite floating point", `pub fn bad(f:GenericFunction, x:F32) -> ir::IntExpr {
    ir::rewrite_integer(f,IntValue::Int32(x))
}`, "Type mismatch"},
		{"valid phi", `pub fn ok(e:ir::EdgeId,x:I32) -> ir::IntPhi {
    let args:Vec[(ir::EdgeId,I32)] = Vec::new();
    args.push((e,x));
    ir::IntPhi::Phi32(args)
}`, ""},
		{"valid location", `pub fn ok(f:ir::ScheduledFunction,i:isize) -> () {
    let allocated = ir::reg_alloc(ir::flag_alloc(f));
    if let Some(x) = ir::allocated_value(allocated,i) {
        let _ = ir::location(allocated,x);
        let _:ir::MachineInstruction = ir::allocated_machine(allocated,x);
    }
    let final_graph = ir::finish(allocated);
    if let Some(x) = ir::final_value(final_graph,i) {
        let _ = ir::final_location(final_graph,x);
        if let ir::MachineInstruction::NativeOperation(_,effects) = ir::final_machine(final_graph,x) {
            let _:u64 = effects.clobbers;
            let _:Slice[ir::MachineOperand] = effects.inputs;
        }
    }
}`, ""},
		{"instruction sets", `pub fn inspect(
    a:ir::GenericFunction,b:ir::CallsExpandedFunction,c:ir::ExpandedFunction,
    d:ir::BarrieredFunction,e:ir::LoweringFunction,f:ir::LoweredFunction,
    g:ir::PreparedFunction,h:ir::LaidOutFunction,i:ir::ScheduledFunction,
    j:ir::FlaggedFunction,k:ir::AllocatedFunction,l:ir::FinalFunction,
) -> () {
    let _:Option[ir::GenericInstruction] = ir::generic_instruction(a,0);
    let _:Option[ir::ExpandedInstruction] = ir::calls_expanded_instruction(b,0);
    let _:Option[ir::ExpandedInstruction] = ir::expanded_instruction(c,0);
    let _:Option[ir::MixedInstruction] = ir::barriered_instruction(d,0);
    let _:Option[ir::MixedInstruction] = ir::lowering_instruction(e,0);
    let _:Option[ir::LoweredInstruction] = ir::lowered_instruction(f,0);
    let _:Option[ir::LoweredInstruction] = ir::prepared_instruction(g,0);
    let _:Option[ir::LoweredInstruction] = ir::laid_out_instruction(h,0);
    let _:Option[ir::LoweredInstruction] = ir::scheduled_instruction(i,0);
    let _:Option[ir::LoweredInstruction] = ir::flagged_instruction(j,0);
    let _:Option[ir::AllocatedInstruction] = ir::allocated_instruction(k,0);
    let _:Option[ir::AllocatedInstruction] = ir::final_instruction(l,0);
}`, ""},
		{"visit allocated", `pub fn ok(f:ir::AllocatedFunction) -> () {
    ir::visit_allocated(f, |site,op| {
        if let ir::AllocatedInstruction::Reload = op {
            let _ = ir::operand(site,0);
            let _ = ir::opcode_info(site).name;
        }
    })
}`, ""},
		{"wrong visitor", `fn allocated(s:ir::InstructionSite,op:ir::AllocatedInstruction) -> () {}
pub fn bad(f:ir::ScheduledFunction) -> () {
    ir::visit_scheduled(f,allocated)
}`, "Type mismatch"},
		{"late call after expansion", `pub fn bad() -> ir::ExpandedInstruction {
    ir::GenericInstruction::BeforeABI(ir::LateOperation::LateStaticCall)
}`, "Type mismatch"},
		{"late write barrier", `pub fn bad() -> ir::MixedInstruction {
    ir::ExpandedInstruction::PendingBarrier(ir::BarrierOperation::BarrierStore)
}`, "Type mismatch"},
		{"portable after lowering", `pub fn bad() -> ir::LoweredInstruction {
    ir::MixedInstruction::BinaryBits(ir::IntWidth::W32,ir::IntOperator::IntAdd)
}`, "Type mismatch"},
		{"virtual copy after allocation", `pub fn bad() -> ir::AllocatedInstruction {
    ir::AllocatedInstruction::Assigned(ir::MixedInstruction::VirtualCopy)
}`, "Type mismatch"},
		{"spill before allocation", `pub fn bad() -> ir::LoweredInstruction {
    ir::AllocatedInstruction::Spill
}`, "Type mismatch"},
		{"forged target", `pub fn bad() -> ir::LoweredInstruction {
    ir::LoweredInstruction::Target(ir::TargetOpcode(1))
}`, "has private fields"},
		{"private instructions", `pub fn bad(f:ir::LoweredFunction) -> isize {
    f.instructions.len()
}`, "has no field instructions"},
		{"memory add", `pub fn bad(m:Mem) -> ir::IntExpr {
    ir::IntExpr::Binary(ir::IntOperator::IntAdd,IntPair::Pair32(m,m))
}`, "Type mismatch"},
		{"mixed add", `pub fn bad(x:I32,y:I64) -> ir::IntExpr {
    ir::IntExpr::Binary(ir::IntOperator::IntAdd,IntPair::Pair32(x,y))
}`, "Type mismatch"},
		{"float store", `pub fn bad(m:Mem,p:Ptr32,x:F32) -> ir::Write {
    ir::Write::Write32(m,p,x,m)
}`, "Type mismatch"},
		{"load address", `pub fn bad(m:Mem,x:I32) -> ir::Read {
    ir::Read::Read32(x,m,m)
}`, "Type mismatch"},
		{"pointer width", `pub fn bad(m:Mem,p:Ptr64,x:I32) -> ir::Read {
    ir::Read::Read32(x,p,m)
}`, "Type mismatch"},
		{"phi", `pub fn bad(f:GenericFunction,x:F32) -> () {
    let _ = ir::phi(f,IntValue::Int32(x));
}`, "Type mismatch"},
		{"mixed phi", `pub fn bad(e:ir::EdgeId,x:I32,y:I64) -> ir::IntPhi {
    let args:Vec[(ir::EdgeId,IntValue)] = Vec::new();
    args.push((e,IntValue::Int32(x)));
    args.push((e,IntValue::Int64(y)));
    ir::IntPhi::Phi32(args)
}`, "Type mismatch"},
		{"replace", `pub fn bad(f:GenericFunction,x:I32,y:Boolean) -> () {
    ir::replace(f,IntPair::Pair32(x,y))
}`, "Type mismatch"},
		{"late edit", `pub fn bad(f:ir::LoweredFunction,x:I32) -> () {
    ir::replace_constant(f,IntValue::Int32(x),1)
}`, "Type mismatch"},
		{"early location", `pub fn bad(f:GenericFunction,x:I32) -> () {
    let _ = ir::location(f,x);
}`, "Type mismatch"},
		{"final value before trim", `pub fn bad(f:ir::AllocatedFunction,x:ir::FinalValue) -> () {
    let _ = ir::location(f,x);
}`, "Type mismatch"},
		{"machine before allocation", `pub fn bad(f:ir::FlaggedFunction,x:ir::AllocatedValue) -> () {
    let _ = ir::allocated_machine(f,x);
}`, "Type mismatch"},
		{"machine after trim", `pub fn bad(f:ir::FinalFunction,x:ir::AllocatedValue) -> () {
    let _ = ir::final_machine(f,x);
}`, "Type mismatch"},
		{"machine reversed spill", `pub fn bad(slot:ir::StackSlot,r:ir::RegisterId) -> ir::MachineInstruction {
    ir::MachineInstruction::SpillRegister(slot,r)
}`, "Type mismatch"},
		{"skip flags", `pub fn bad(f:ir::ScheduledFunction) -> () {
    let _ = ir::reg_alloc(f);
}`, "Type mismatch"},
		{"private handle", `pub fn bad(m:Mem) -> I32 {I32(m.0)}`, "has private fields"},
		{"private host view", `pub fn bad(h:ir::Host) -> isize {h.mode}`, "Cannot access field mode"},
		{"private graph", `pub fn bad(f:GenericFunction) -> isize {f.graph.generation}`, "has no field graph"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(dir, "main.goml"), []byte(header+tc.probe+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
			cmd := testenv.Command(t, goml, "check")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if (err == nil) != (tc.diagnostic == "") || !strings.Contains(string(out), tc.diagnostic) {
				t.Fatalf("goml check returned %v, want %q\n%s", err, tc.diagnostic, out)
			}
		})
	}
}
