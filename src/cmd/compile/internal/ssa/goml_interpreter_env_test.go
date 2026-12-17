// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"encoding/binary"
	"fmt"
	"slices"
)

// The parts of the process that cannot be inferred from one SSA function
// are explicit inputs. Binding by symbol or code pointer keeps changes to
// the call destination observable. Addresses use the same space as Load.
type executionEnv struct {
	registers map[Op]int64
	symbols   map[Aux]int64
	static    map[*obj.LSym]executionCall
	indirect  map[int64]executionCall
}

type executionCall func(caller *GoMLExecution, args []int64, memory []byte) callOutcome

type callOutcome struct {
	values    []int64
	addresses map[int]int64 // stack results, for SelectNAddr
	trap      string
	recovered bool // successor of a BlockDefer
}

// A callee gets independent SSA slots and the caller's memory image.
// Share the block budget across the call tree, including recursion.
func (x *GoMLExecution) call(f *Func, in executionCase, memory []byte) callOutcome {
	in.env, in.initial = x.input.env, memory
	run := interpretFrame(f, in, x.remaining)
	copy(memory, run.out.memory)
	switch run.out.stop {
	case "return":
		return callOutcome{values: run.out.returns}
	case "step limit", "unsupported instruction", "unsupported terminator", "cyclic operands":
		x.failure = run.out.stop
		return callOutcome{}
	}
	return callOutcome{trap: run.out.stop}
}

func (x *GoMLExecution) BigEndian() bool { return x.host.f.Config.BigEndian }

// Lay out literal bytes once, before creating memory version zero. Stable
// ordering makes addresses independent of scheduling and map iteration.
func (x *GoMLExecution) prepareLiterals() {
	var names []string
	for _, b := range x.host.f.Blocks {
		for _, v := range b.Values {
			if v.Op == OpConstString {
				names = append(names, string(v.Aux.(stringAux)))
			}
		}
	}
	if len(names) == 0 {
		return
	}
	slices.Sort(names)
	x.literals = make(map[string]int64)
	for _, name := range slices.Compact(names) {
		if name != "" {
			x.literals[name] = int64(len(x.initial)) + 1
			x.initial = append(x.initial, name...)
		}
	}
}

func (x *GoMLExecution) Inputs(id int) []int64 {
	v := x.host.value(id)
	switch v.Op {
	case OpConstString:
		lit := string(v.Aux.(stringAux))
		return []int64{x.literals[lit], int64(len(lit))}
	case OpArg, OpArgIntReg, OpArgFloatReg:
		if a, ok := x.input.args[v.ID]; ok {
			return []int64{a}
		}
		if a, ok := x.input.parts[v.ID]; ok {
			return a
		}
		panic(fmt.Sprintf("missing interpreter argument v%d", id))
	}
	env := x.input.env
	if env == nil {
		return nil
	}
	switch v.Op {
	case OpAddr, OpLocalAddr, OpHasCPUFeature:
		if value, ok := env.symbols[v.Aux]; ok {
			return []int64{value}
		}
	default:
		if value, ok := env.registers[v.Op]; ok {
			return []int64{value}
		}
	}
	return nil
}

func (x *GoMLExecution) BoundsFailure(id int, index, limit int64) string {
	v := x.host.value(id)
	return fmt.Sprintf("panic: %s[%d](%d,%d)", v.Op, v.AuxInt, index, limit)
}

// Inputs are flattened Go values (including the closure context, if any).
// No opaque or unbound call is allowed to succeed without being executed.
func (x *GoMLExecution) Invoke(id int, args, image []int64, version int) ([]int64, string, bool) {
	v := x.host.value(id)
	env := x.input.env
	if env == nil {
		return nil, "", false
	}
	var fn executionCall
	switch v.Op {
	case OpInterCall, OpInterLECall, OpClosureCall, OpClosureLECall:
		if args[0] == 0 {
			return nil, "nil pointer", true
		}
		fn = env.indirect[args[0]]
		args = args[1:]
	default:
		fn = env.static[v.Aux.(*AuxCall).Fn]
	}
	if fn == nil {
		return nil, "", false
	}
	mem := make([]byte, len(image))
	for i, b := range image {
		mem[i] = byte(b)
	}
	out := fn(x, args, mem)
	if x.failure != "" {
		return nil, "", false
	}
	for i, b := range mem {
		image[i] = int64(b)
	}
	if out.trap != "" {
		return nil, out.trap, true
	}
	if x.calls == nil {
		x.calls = make(map[int]callOutcome)
	}
	x.calls[version] = out
	return out.values, "", true
}

func (x *GoMLExecution) Recovered(version int) bool { return x.calls[version].recovered }

func (x *GoMLExecution) ResultAddress(version, index int) int64 {
	addr, ok := x.calls[version].addresses[index]
	if !ok {
		panic(fmt.Sprintf("missing stack result %d for memory %d", index, version))
	}
	return addr
}

func GoMLVectorType(t *types.Type) bool {
	return t == types.TypeInt128 || t.IsSIMD() && t.Size() > 8
}

func (x *GoMLExecution) Vector(id int, flat []int64) []int64 {
	v := x.host.value(id)
	var args [][]byte
	for _, a := range v.Args {
		var b []byte
		if GoMLVectorType(a.Type) {
			b = make([]byte, a.Type.Size())
			for i := range b {
				b[i] = byte(flat[i])
			}
			flat = flat[len(b):]
		} else {
			b = binary.LittleEndian.AppendUint64(nil, uint64(flat[0]))
			flat = flat[1:]
		}
		args = append(args, b)
	}
	var data []byte
	if v.Op >= OpZeroSIMD {
		data = goMLVectorStep(int(v.Op), v.AuxInt, args, int(v.Type.Size()))
	} else {
		data = goMLGroupIntrinsic(v.Op, v.AuxInt, args)
	}
	if data == nil {
		return nil
	}
	if GoMLVectorType(v.Type) {
		if len(data) != int(v.Type.Size()) {
			panic(fmt.Sprintf("bad %v result width %d", v.Op, len(data)))
		}
		out := make([]int64, len(data))
		for i, b := range data {
			out[i] = int64(b)
		}
		return out
	}
	var buf [8]byte
	if len(data) > len(buf) {
		panic(fmt.Sprintf("expected scalar result from %v", v.Op))
	}
	copy(buf[:], data)
	return []int64{int64(binary.LittleEndian.Uint64(buf[:]))}
}

// Map-group intrinsics can already be present before generic lowering.
// The source register for MOVQi2f occupies only the low eight bytes.
func goMLGroupIntrinsic(op Op, aux int64, args [][]byte) []byte {
	dst := make([]byte, 16)
	a := args[0]
	switch op {
	case OpAMD64MOVQi2f:
		copy(dst, a)
	case OpAMD64VPBROADCASTB, OpAMD64PSHUFBbroadcast:
		for i := range dst {
			dst[i] = a[0]
		}
	case OpAMD64PUNPCKLBW:
		for i := range 8 {
			dst[2*i], dst[2*i+1] = a[i], args[1][i]
		}
	case OpAMD64PSHUFLW:
		copy(dst, a)
		for i := range 4 {
			j := 2 * (int(aux) >> (2 * i) & 3)
			copy(dst[2*i:2*i+2], a[j:j+2])
		}
	case OpAMD64PCMPEQB:
		for i, b := range a {
			if b == args[1][i] {
				dst[i] = 255
			}
		}
	case OpAMD64PSIGNB:
		for i, b := range args[1] {
			if int8(b) < 0 {
				dst[i] = -a[i]
			} else if b != 0 {
				dst[i] = a[i]
			}
		}
	case OpAMD64PMOVMSKB:
		var mask uint16
		for i, b := range a {
			mask |= uint16(b>>7) << i
		}
		return binary.LittleEndian.AppendUint16(nil, mask)
	default:
		return nil
	}
	return dst
}
