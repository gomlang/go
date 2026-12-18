// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"encoding/binary"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// Each row gives a family of SSA instructions and an independent Go
// evaluation on bit patterns. Only operands of the chosen width enter
// the pool. A new node can only refer to an earlier definition.
type integerOp struct {
	ops  [4]Op
	eval func(uint64, uint64) uint64
}

// The binary operations are also used for the loop accumulator.
const (
	programAdd = iota
	programSub
	programMul
	programAnd
	programOr
	programXor
	binaryOpCount
)

var interpreterOps = [...]integerOp{
	programAdd: {[4]Op{OpAdd8, OpAdd16, OpAdd32, OpAdd64}, func(x, y uint64) uint64 { return x + y }},
	programSub: {[4]Op{OpSub8, OpSub16, OpSub32, OpSub64}, func(x, y uint64) uint64 { return x - y }},
	programMul: {[4]Op{OpMul8, OpMul16, OpMul32, OpMul64}, func(x, y uint64) uint64 { return x * y }},
	programAnd: {[4]Op{OpAnd8, OpAnd16, OpAnd32, OpAnd64}, func(x, y uint64) uint64 { return x & y }},
	programOr:  {[4]Op{OpOr8, OpOr16, OpOr32, OpOr64}, func(x, y uint64) uint64 { return x | y }},
	programXor: {[4]Op{OpXor8, OpXor16, OpXor32, OpXor64}, func(x, y uint64) uint64 { return x ^ y }},
	{[4]Op{OpNeg8, OpNeg16, OpNeg32, OpNeg64}, func(x, _ uint64) uint64 { return -x }},
	{[4]Op{OpCom8, OpCom16, OpCom32, OpCom64}, func(x, _ uint64) uint64 { return ^x }},
	{[4]Op{OpCopy, OpCopy, OpCopy, OpCopy}, func(x, _ uint64) uint64 { return x }},
}

type expressionNode struct {
	op   integerOp
	x, y int
}

type integerProgram struct {
	width    int
	typ      *types.Type
	constant Op
	k        int64
	nodes    []expressionNode
}

func newIntegerProgram(c *Conf, seed uint64, r *rand.Rand) integerProgram {
	ty := c.config.Types
	p := integerProgram{width: int(seed & 3)}
	p.typ = [...]*types.Type{ty.Int8, ty.Int16, ty.Int32, ty.Int64, ty.UInt8, ty.UInt16, ty.UInt32, ty.UInt64}[seed&7]
	p.constant = [...]Op{OpConst8, OpConst16, OpConst32, OpConst64}[p.width]
	p.k = p.bits(r.Uint64())
	// x, y, zero, one, all bits set, k. The first node always folds.
	p.nodes = append(p.nodes, expressionNode{interpreterOps[programAdd], 5, 3})
	for range 3 + r.IntN(14) {
		n := 6 + len(p.nodes)
		x := n - 1
		if r.IntN(4) == 0 {
			x = r.IntN(n)
		}
		y := r.IntN(n)
		if r.IntN(3) == 0 {
			y = 2 + r.IntN(3)
		}
		p.nodes = append(p.nodes, expressionNode{interpreterOps[r.IntN(len(interpreterOps))], x, y})
	}
	return p
}

func (p integerProgram) bits(x uint64) int64 {
	switch p.width {
	case 0:
		return int64(int8(x))
	case 1:
		return int64(int16(x))
	case 2:
		return int64(int32(x))
	default:
		return int64(x)
	}
}

func (p integerProgram) eval(x, y int64) int64 {
	values := []uint64{uint64(x), uint64(y), 0, 1, ^uint64(0), uint64(p.k)}
	for _, node := range p.nodes {
		// These operations commute with truncation modulo 2^width.
		values = append(values, node.op.eval(values[node.x], values[node.y]))
	}
	return p.bits(values[len(values)-1])
}

func (p integerProgram) emit(b *bloc) string {
	names := []string{"x", "y", "zero", "one", "mask", "k"}
	b.valus = append(b.valus, Valu("x", OpArg, p.typ, 0, nil), Valu("y", OpArg, p.typ, 0, nil),
		Valu("zero", p.constant, p.typ, 0, nil), Valu("one", p.constant, p.typ, 1, nil),
		Valu("mask", p.constant, p.typ, -1, nil), Valu("k", p.constant, p.typ, p.k, nil))
	for i, node := range p.nodes {
		name := fmt.Sprintf("expr%d", i)
		op := node.op.ops[p.width]
		args := []string{names[node.x], names[node.y]}
		b.valus = append(b.valus, Valu(name, op, p.typ, 0, nil, args[:opcodeTable[op].argLen]...))
		names = append(names, name)
	}
	return names[len(names)-1]
}

// Randomize the storage order, independently of dominance and layout.
// No pass in generic SSA can assume values are in dependency order.
func scrambleGoMLValues(f *Func, r *rand.Rand) {
	for _, b := range f.Blocks {
		r.Shuffle(len(b.Values), func(i, j int) { b.Values[i], b.Values[j] = b.Values[j], b.Values[i] })
	}
}

// Join one of two paths, then rotate two phis and update the accumulator.
// The loop invariant travels around a real backedge through an identity.
func (p integerProgram) loopProgram(c *Conf, r *rand.Rand) (fun, []executionCase) {
	ty := c.config.Types
	w := p.width
	start := Bloc("start",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("branch", OpArg, ty.Bool, 0, nil),
		Valu("limit", OpArg, ty.Int64, 0, nil),
		Valu("dst", OpArg, p.typ.PtrTo(), 0, nil),
		Valu("begin", OpConst64, ty.Int64, 0, nil),
		Valu("inc", OpConst64, ty.Int64, 1, nil),
		If("branch", "left", "right"))
	last := p.emit(&start)
	update := interpreterOps[r.IntN(binaryOpCount)]
	left := Bloc("left", Valu("l", interpreterOps[programAdd].ops[w], p.typ, 0, nil, last, "zero"), Goto("join"))
	right := Bloc("right", Valu("r", interpreterOps[programMul].ops[w], p.typ, 0, nil, "x", "one"), Goto("join"))
	join := Bloc("join", Valu("choice", OpPhi, p.typ, 0, nil, "l", "r"), Goto("loop"))
	blocks := []bloc{start, left, right, join}
	if r.IntN(2) == 0 {
		// Parallel edges can select distinct operands of the same phi.
		start.control = If("branch", "join", "join")
		join.valus[0].args = []string{last, "x"}
		blocks = []bloc{start, join}
	}
	blocks = append(blocks,
		Bloc("loop",
			Valu("i", OpPhi, ty.Int64, 0, nil, "begin", "next"),
			Valu("a", OpPhi, p.typ, 0, nil, "choice", "b"),
			Valu("b", OpPhi, p.typ, 0, nil, "y", "a"),
			Valu("acc", OpPhi, p.typ, 0, nil, "choice", "step"),
			Valu("state", OpPhi, types.TypeMem, 0, nil, "mem", "write"),
			Valu("fixed", OpPhi, p.typ, 0, nil, "expr0", "same"),
			Valu("more", OpLess64, ty.Bool, 0, nil, "i", "limit"),
			If("more", "body", "done")),
		Bloc("body",
			Valu("next", OpAdd64, ty.Int64, 0, nil, "i", "inc"),
			Valu("checked", OpNilCheck, p.typ.PtrTo(), 0, nil, "dst", "state"),
			Valu("write", OpStore, types.TypeMem, 0, p.typ, "checked", "acc", "state"),
			Valu("read", OpLoad, p.typ, 0, nil, "checked", "write"),
			Valu("step", update.ops[w], p.typ, 0, nil, "read", "b"),
			Valu("same", interpreterOps[programAnd].ops[w], p.typ, 0, nil, "fixed", "mask"), Goto("loop")),
		Bloc("done",
			Valu("res", OpMakeResult, types.NewResults([]*types.Type{p.typ, p.typ, p.typ, p.typ, types.TypeMem}), 0, nil, "a", "b", "acc", "fixed", "state"),
			Ret("res")))
	fn := c.Fun("start", blocks...)
	scrambleGoMLValues(fn.f, r)
	var inputs []executionCase
	for j, n := range []int{0, 0, 1, 1, 2, 3, 5, 8} {
		x, y := int64(r.Uint64()), int64(r.Uint64())
		if j < 2 {
			x, y = int64(1)<<((8<<w)-1), -1
		}
		branch := int64(j & 1)
		a, b := p.bits(uint64(x)), p.bits(uint64(y))
		if branch != 0 {
			a = p.eval(x, y)
		}
		acc := a
		initial := []byte{1, 2, 3, 4, 5, 6, 7, 8}
		final := slices.Clone(initial)
		for range n {
			p.put(final, acc)
			acc = p.bits(update.eval(uint64(acc), uint64(b)))
			a, b = b, a
		}
		dst := int64(1)
		if n == 0 {
			dst = 0 // A zero-trip loop must not check its pointer.
		}
		inputs = append(inputs, executionCase{
			args: map[ID]int64{fn.values["x"].ID: x, fn.values["y"].ID: y, fn.values["branch"].ID: branch,
				fn.values["limit"].ID: int64(n), fn.values["dst"].ID: dst},
			initial: initial,
			want:    observation{stop: "return", returns: []int64{a, b, acc, p.bits(uint64(p.k) + 1)}, memory: final},
		})
	}
	return fn, inputs
}

func (p integerProgram) loop(t *testing.T, c *Conf, r *rand.Rand) {
	fn, inputs := p.loopProgram(c, r)
	if checkDifferential(t, fn.f, inputs) == 0 || fn.values["fixed"].Op != p.constant || fn.values["read"].Op == OpLoad {
		t.Fatalf("missing loop folding or forwarding\n%s", fn.f)
	}
}

// In both arms the store feeds a load through a fresh NilCheck of the
// same pointer. At the join a second pointer may alias all, part or none
// of the first store. Preserve both the old load and the final byte image.
func (p integerProgram) memory(t *testing.T, c *Conf, r *rand.Rand) {
	ty := c.config.Types
	ptr := p.typ.PtrTo()
	start := Bloc("start",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("p", OpArg, ptr, 0, nil),
		Valu("q", OpArg, ptr, 0, nil),
		Valu("branch", OpArg, ty.Bool, 0, nil),
		Valu("divisor", OpArg, ty.Int64, 0, nil),
		Valu("min", OpConst64, ty.Int64, -1<<63, nil),
		If("branch", "left", "right"))
	last := p.emit(&start)
	arm := func(name, value string) bloc {
		return Bloc(name,
			Valu(name+"addr", OpNilCheck, ptr, 0, nil, "p", "mem"),
			Valu(name+"store", OpStore, types.TypeMem, 0, p.typ, name+"addr", value, "mem"),
			Valu(name+"check", OpNilCheck, ptr, 0, nil, "p", name+"store"),
			Valu(name+"read", OpLoad, p.typ, 0, nil, name+"check", name+"store"),
			Goto("join"))
	}
	fn := c.Fun("start", start, arm("left", last), arm("right", "x"),
		Bloc("join",
			Valu("saved", OpPhi, p.typ, 0, nil, "leftread", "rightread"),
			Valu("m", OpPhi, types.TypeMem, 0, nil, "leftstore", "rightstore"),
			Valu("before", OpLoad, p.typ, 0, nil, "p", "m"),
			Valu("checked", OpNilCheck, ptr, 0, nil, "q", "m"),
			Valu("write", OpStore, types.TypeMem, 0, p.typ, "checked", "y", "m"),
			Valu("after", OpLoad, p.typ, 0, nil, "p", "write"),
			Goto("done")),
		// Keep the potentially trapping divide in its own successor so
		// every store has completed, independently of evaluation order.
		Bloc("done",
			Valu("div", OpDiv64, ty.Int64, 0, nil, "min", "divisor"),
			Valu("res", OpMakeResult, types.NewResults([]*types.Type{p.typ, p.typ, p.typ, ty.Int64, types.TypeMem}), 0, nil,
				"saved", "before", "after", "div", "write"), Ret("res")))
	scrambleGoMLValues(fn.f, r)
	var inputs []executionCase
	for n, pair := range [][2]int64{{1, 1}, {1, 1}, {1, 9}, {9, 1}, {1, 2}, {2, 1}, {0, 1}, {1, 0}, {1, 9}, {1, 1}} {
		x, y := int64(r.Uint64()), int64(r.Uint64())
		branch := int64(n & 1)
		first, second := pair[0], pair[1]
		divisor := int64(n + 1)
		if n == 1 {
			divisor = -1
		}
		if n >= 8 {
			divisor = 0
		}
		initial := make([]byte, 24)
		for i := range initial {
			initial[i] = byte(r.Uint32())
		}
		want := p.memoryResult(initial, first, second, x, y, branch, divisor)
		inputs = append(inputs, executionCase{
			args: map[ID]int64{fn.values["x"].ID: x, fn.values["y"].ID: y, fn.values["branch"].ID: branch,
				fn.values["p"].ID: first, fn.values["q"].ID: second, fn.values["divisor"].ID: divisor},
			initial: initial, want: want,
		})
	}
	edits := checkDifferential(t, fn.f, inputs)
	if edits == 0 || fn.values["leftread"].Op == OpLoad || fn.values["rightread"].Op == OpLoad || fn.values["after"].Op != OpLoad {
		t.Fatalf("unexpected load forwarding (%d edits)\n%s", edits, fn.f)
	}
}

// Compute the expected result in source order, independently of the
// evaluation order of the SSA values and their memory dependencies.
func (p integerProgram) memoryResult(initial []byte, first, second, x, y, branch, divisor int64) observation {
	image := slices.Clone(initial)
	if first == 0 {
		return observation{stop: "nil pointer", memory: image}
	}
	saved := p.bits(uint64(x))
	if branch != 0 {
		saved = p.eval(x, y)
	}
	p.put(image[first-1:], saved)
	if second == 0 {
		return observation{stop: "nil pointer", memory: image}
	}
	p.put(image[second-1:], y)
	if divisor == 0 {
		return observation{stop: "integer divide by zero", memory: image}
	}
	return observation{
		stop:    "return",
		returns: []int64{saved, saved, p.get(image[first-1:]), int64(-1<<63) / divisor},
		memory:  image,
	}
}

func (p integerProgram) put(dst []byte, x int64) {
	var bits [8]byte
	binary.LittleEndian.PutUint64(bits[:], uint64(x))
	copy(dst, bits[:1<<p.width])
}

func (p integerProgram) get(src []byte) int64 {
	var bits [8]byte
	copy(bits[:], src[:1<<p.width])
	return p.bits(binary.LittleEndian.Uint64(bits[:]))
}

// Combine operations from different families in one dataflow chain.
// A folded lane mask feeds a float, an atomic and an external call. The
// call must see the updated memory even on the path where it panics.
func mixedProgram(t *testing.T, c *Conf, r *rand.Rand) {
	ty := c.config.Types
	u := ty.UInt32
	vec := ty.Vec128
	ops := [...]Op{OpAddUint32x4, OpSubUint32x4, OpMulUint32x4, OpAndUint32x4, OpOrUint32x4, OpXorUint32x4}
	op := r.IntN(len(ops))
	lane := r.IntN(4)
	target := &obj.LSym{Name: "test.observe"}
	arr := types.NewArray(u, 1)
	results := types.NewResults([]*types.Type{ty.Float64, arr, types.TypeMem})
	fn := c.Fun("start", Bloc("start",
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpArg, vec, 0, nil), Valu("y", OpArg, vec, 0, nil),
		Valu("ptr", OpArg, ty.UInt32Ptr, 0, nil),
		Valu("fail", OpArg, ty.Bool, 0, nil),
		Valu("z", ops[op], vec, 0, nil, "x", "y"),
		Valu("lane", OpGetElemUint32x4, u, int64(lane), nil, "z"),
		Valu("all", OpConst32, u, -1, nil),
		Valu("word", OpAnd32, u, 0, nil, "lane", "all"),
		Valu("wide", OpZeroExt32to64, ty.UInt64, 0, nil, "word"),
		Valu("number", OpCvt64Uto64F, ty.Float64, 0, nil, "wide"),
		Valu("half", OpConst64F, ty.Float64, int64(math.Float64bits(0.5)), nil),
		Valu("float", OpMul64F, ty.Float64, 0, nil, "number", "half"),
		Valu("atomic", OpAtomicAdd32, types.NewTuple(u, types.TypeMem), 0, nil, "ptr", "word", "m"),
		Valu("sum", OpSelect0, u, 0, nil, "atomic"),
		Valu("written", OpSelect1, types.TypeMem, 0, nil, "atomic"),
		Valu("array", OpArrayMake1, arr, 0, nil, "sum"),
		Valu("call", OpStaticLECall, results, 0, &AuxCall{Fn: target}, "float", "array", "fail", "written"),
		Valu("d", OpSelectN, ty.Float64, 0, nil, "call"),
		Valu("a", OpSelectN, arr, 1, nil, "call"),
		Valu("end", OpSelectN, types.TypeMem, 2, nil, "call"),
		Valu("ret", OpMakeResult, results, 0, nil, "d", "a", "end"), Ret("ret")))
	scrambleGoMLValues(fn.f, r)
	env := &executionEnv{static: map[*obj.LSym]executionCall{
		target: func(_ *GoMLExecution, args []int64, mem []byte) callOutcome {
			sum := binary.LittleEndian.Uint32(mem)
			if sum != uint32(args[1]) {
				t.Fatalf("call sees %d, atomic result %d", sum, args[1])
			}
			mem[4] ^= byte(sum)
			if args[2] != 0 {
				return callOutcome{trap: "panic: mixed"}
			}
			return callOutcome{values: []int64{args[0], int64(^sum)}}
		},
	}}
	randomVector := func() ([]int64, uint32) {
		x := make([]byte, 16)
		parts := make([]int64, 16)
		for i := range x {
			x[i] = byte(r.Uint32())
			parts[i] = int64(x[i])
		}
		return parts, binary.LittleEndian.Uint32(x[4*lane:])
	}
	var inputs []executionCase
	for i := range 4 {
		x, a := randomVector()
		y, b := randomVector()
		word := [...]uint32{a + b, a - b, a * b, a & b, a | b, a ^ b}[op]
		old := r.Uint32()
		initial := binary.LittleEndian.AppendUint32(nil, old)
		initial = append(initial, 0x42)
		want := observation{memory: slices.Clone(initial)}
		ptr, fail := int64(1), int64(0)
		if i == 0 {
			ptr = 0
			want.stop = "nil pointer"
		} else {
			sum := old + word
			binary.LittleEndian.PutUint32(want.memory, sum)
			want.memory[4] ^= byte(sum)
			if i == 1 {
				fail = 1
				want.stop = "panic: mixed"
			} else {
				want.stop = "return"
				want.returns = []int64{int64(math.Float64bits(float64(word) / 2)), int64(int32(^sum))}
			}
		}
		inputs = append(inputs, executionCase{args: map[ID]int64{fn.values["ptr"].ID: ptr, fn.values["fail"].ID: fail},
			parts: map[ID][]int64{fn.values["x"].ID: x, fn.values["y"].ID: y}, env: env, initial: initial, want: want})
	}
	if checkDifferential(t, fn.f, inputs) == 0 || fn.values["word"].Op != OpCopy {
		t.Fatal("lane mask was not simplified")
	}
}

func exerciseGoML(t *testing.T, seed uint64) {
	c := testConfig(t)
	r := rand.New(rand.NewPCG(seed, 0x3c5c2897))
	p := newIntegerProgram(c, seed, r)
	p.loop(t, c, r)
	p.memory(t, c, r)
	mixedProgram(t, c, r)
}

func TestGoMLDifferential(t *testing.T) {
	for seed := range uint64(48) {
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) { exerciseGoML(t, seed) })
	}
}

func FuzzGoMLDifferential(f *testing.F) {
	for seed := range uint64(8) {
		f.Add(seed)
	}
	f.Fuzz(exerciseGoML)
}
