// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"math"
	"strconv"
	"testing"
)

// These FFI primitives preserve Go's conversion and min/max semantics
// (including NaN and signed zero). Opcode dispatch stays in the interpreter.
func GoMLInt64ToFloat32(x int64) float32     { return float32(x) }
func GoMLUint64ToFloat32(x uint64) float32   { return float32(x) }
func GoMLInt64ToFloat64(x int64) float64     { return float64(x) }
func GoMLUint64ToFloat64(x uint64) float64   { return float64(x) }
func GoMLFloat64ToFloat32(x float64) float32 { return float32(x) }
func GoMLFloat32ToFloat64(x float32) float64 { return float64(x) }
func GoMLFloat64ToInt32(x float64) int32     { return int32(x) }
func GoMLFloat64ToInt64(x float64) int64     { return int64(x) }
func GoMLFloat64ToUint32(x float64) uint32   { return uint32(x) }
func GoMLFloat64ToUint64(x float64) uint64   { return uint64(x) }
func GoMLFloat32Min(x, y float32) float32    { return min(x, y) }
func GoMLFloat64Min(x, y float64) float64    { return min(x, y) }
func GoMLFloat32Max(x, y float32) float32    { return max(x, y) }
func GoMLFloat64Max(x, y float64) float64    { return max(x, y) }

// Build a function around a single operation. Pass input patterns as Arg
// values so the same harness exercises narrowing, NaNs, and tuple selection.
type scalarArg struct {
	typ  *types.Type
	bits int64
}

type scalarSuite struct {
	*Conf
	seen map[Op]bool
}

func checkScalar(t *testing.T, c *scalarSuite, op Op, result *types.Type, aux int64, want observation, args ...scalarArg) {
	t.Helper()
	inputs := []string{"x", "y", "z"}[:len(args)]
	entries := []any{Valu("mem", OpInitMem, types.TypeMem, 0, nil)}
	for i, arg := range args {
		entries = append(entries, Valu(inputs[i], OpArg, arg.typ, 0, nil))
	}
	// On 32-bit targets the incoming carry flag is the selected second
	// result of a previous add/subtract, never a standalone argument.
	if op == OpAdd32withcarry || op == OpAdd32carrywithcarry || op == OpSub32withcarry {
		low, first := OpAdd32carry, int64(-1)
		if op == OpSub32withcarry {
			low, first = OpSub32carry, 0
		}
		u := c.config.Types.UInt32
		entries = append(entries, Valu("lo1", OpConst32, u, first, nil), Valu("lo2", OpConst32, u, 1, nil),
			Valu("low", low, types.NewTuple(u, types.TypeFlags), 0, nil, "lo1", "lo2"),
			Valu("carry", OpSelect1, types.TypeFlags, 0, nil, "low"))
		inputs = append(inputs, "carry")
	}
	entries = append(entries, Valu("v", op, result, aux, nil, inputs...))
	outputs := []string{"v", "mem"}
	fields := []*types.Type{result, types.TypeMem}
	if result.IsTuple() {
		outputs = []string{"first", "second", "mem"}
		fields = []*types.Type{result.FieldType(0), result.FieldType(1), types.TypeMem}
		entries = append(entries, Valu("first", OpSelect0, fields[0], 0, nil, "v"),
			Valu("second", OpSelect1, fields[1], 0, nil, "v"))
		if fields[1].IsFlags() {
			use := OpAdd32withcarry
			if op == OpSub32carry {
				use = OpSub32withcarry
			}
			fields[1], outputs[1] = c.config.Types.UInt32, "hi"
			entries = append(entries, Valu("zero", OpConst32, fields[1], 0, nil), Valu("hi", use, fields[1], 0, nil, "zero", "zero", "second"))
		}
	}
	entries = append(entries, Valu("res", OpMakeResult, types.NewResults(fields), 0, nil, outputs...), Ret("res"))
	fn := c.Fun("entry", Bloc("entry", entries...))
	in := executionCase{args: make(map[ID]int64)}
	for i, arg := range args {
		in.args[fn.values[inputs[i]].ID] = arg.bits
	}
	in.want = want
	checkDifferential(t, fn.f, []executionCase{in})
	c.seen[op] = true
}

func scalarReturns(values ...int64) observation { return observation{stop: "return", returns: values} }

func TestGoMLInterpreterScalar(t *testing.T) {
	c := &scalarSuite{testConfig(t), make(map[Op]bool)}
	testScalarInteger(t, c)
	testScalarWide(t, c)
	testScalarFloat(t, c)

	// These contiguous groups in genericOps.go exclude the pointer,
	// aggregate, and already decoded BinaryBits families. Only count
	// operations after observing both runs of the interpreter.
	for _, span := range [][2]Op{
		{OpAdd32F, OpAdd64F}, {OpSub32F, OpSub64F}, {OpMul32F, OpMod64u},
		{OpLsh8x8, OpEq64}, {OpEq32F, OpNeq64}, {OpNeq32F, OpNot},
		{OpNeg32F, OpNeg64F}, {OpCtz8, OpFMA}, {OpConstBool, OpConstBool},
		{OpConst32F, OpConst64F}, {OpSignExt8to16, OpRound64F},
		{OpInt64Make, OpSlicemask}, {OpCvt32Uto32F, OpCvt64Fto64U},
	} {
		for op := span[0]; op <= span[1]; op++ {
			if !c.seen[op] {
				t.Errorf("missing scalar execution for %s", op)
			}
		}
	}
	t.Logf("%d distinct scalar opcodes", len(c.seen))
}

func testScalarInteger(t *testing.T, c *scalarSuite) {
	typ := c.config.Types
	u8, u16, u32, u64 := typ.UInt8, typ.UInt16, typ.UInt32, typ.UInt64
	i8, i16, i32, i64 := typ.Int8, typ.Int16, typ.Int32, typ.Int64
	check := func(op Op, result *types.Type, want int64, args ...scalarArg) {
		t.Helper()
		checkScalar(t, c, op, result, 0, scalarReturns(want), args...)
	}
	ops := make(map[string]Op)
	for id, info := range opcodeTable {
		if info.generic {
			ops[info.name] = Op(id)
		}
	}
	widths := []struct {
		n                int
		signed, unsigned *types.Type
	}{
		{8, i8, u8}, {16, i16, u16}, {32, i32, u32}, {64, i64, u64},
	}
	for _, w := range widths {
		n := strconv.Itoa(w.n)
		x, y := scalarArg{w.signed, -11}, scalarArg{w.signed, 3}
		u, v := scalarArg{w.unsigned, -1}, scalarArg{w.unsigned, 3}
		mask := uint64(1)<<w.n - 1
		check(ops["Div"+n], w.signed, x.bits/y.bits, x, y)
		check(ops["Mod"+n], w.signed, x.bits%y.bits, x, y)
		check(ops["Div"+n+"u"], w.unsigned, int64(mask/3), u, v)
		check(ops["Mod"+n+"u"], w.unsigned, int64(mask%3), u, v)
		check(ops["Eq"+n], typ.Bool, 1, x, x)
		check(ops["Neq"+n], typ.Bool, 1, x, y)
		check(ops["Less"+n], typ.Bool, 1, x, y)
		check(ops["Leq"+n], typ.Bool, 1, x, x)
		check(ops["Less"+n+"U"], typ.Bool, 0, u, v)
		check(ops["Leq"+n+"U"], typ.Bool, 1, u, u)
		check(ops["BitLen"+n], typ.Int, int64(w.n), u)
		check(ops["PopCount"+n], typ.Int, int64(w.n), u)
		check(ops["BitRev"+n], w.unsigned, -1<<(w.n-1), scalarArg{w.unsigned, 1})
		check(ops["Ctz"+n], typ.Int, int64(w.n), scalarArg{w.unsigned, 0})
		check(ops["Ctz"+n+"NonZero"], typ.Int, 3, scalarArg{w.unsigned, 24})
		check(ops["RotateLeft"+n], w.unsigned, 3, scalarArg{w.unsigned, (-1 << (w.n - 1)) | 1}, scalarArg{typ.Int, 1})
		for _, q := range widths {
			m := strconv.Itoa(q.n)
			count := scalarArg{q.unsigned, 1}
			check(ops["Lsh"+n+"x"+m], w.signed, x.bits<<1, x, count)
			check(ops["Rsh"+n+"x"+m], w.signed, x.bits>>1, x, count)
			check(ops["Rsh"+n+"Ux"+m], w.unsigned, int64(mask>>1), u, count)
			if w.n < q.n {
				check(ops["SignExt"+n+"to"+m], q.signed, x.bits, x)
				check(ops["ZeroExt"+n+"to"+m], q.unsigned, int64(mask), u)
				check(ops["Trunc"+m+"to"+n], w.unsigned, -1, scalarArg{q.unsigned, int64(mask)})
			}
		}
	}
	check(OpMod16u, u16, 1, scalarArg{u16, 65535}, scalarArg{u16, 65534})
	check(OpDiv32u, u32, 2147483647, scalarArg{u32, -1}, scalarArg{u32, 2})
	check(OpMod64u, u64, 5, scalarArg{u64, -1}, scalarArg{u64, 10})
	check(OpMod16, i16, -2, scalarArg{i16, -11}, scalarArg{i16, 3})
	check(OpDiv64, i64, math.MinInt64, scalarArg{i64, math.MinInt64}, scalarArg{i64, -1})
	checkScalar(t, c, OpMod8, i8, 0, observation{stop: "integer divide by zero"}, scalarArg{i8, 7}, scalarArg{i8, 0})
	check(OpRsh8Ux64, u8, 127, scalarArg{u8, -1}, scalarArg{u64, 1})
	check(OpRsh8x64, i8, -1, scalarArg{i8, -2}, scalarArg{u64, -1})
	check(OpRsh32Ux8, u32, 0, scalarArg{u32, -1}, scalarArg{u8, 128})
	check(OpLsh64x32, i64, 0, scalarArg{i64, 1}, scalarArg{u32, 64})
	check(OpRotateLeft16, u16, -32768, scalarArg{u16, 1}, scalarArg{i64, -1})
	check(OpBitRev8, u8, -127, scalarArg{u8, 129})
	check(OpBswap16, u16, -128, scalarArg{u16, 0x80ff})
	check(OpBswap32, u32, 0x1000080, scalarArg{u32, 0x80000001})
	check(OpBswap64, u64, math.MinInt64, scalarArg{u64, 128})
	check(OpBitLen16, typ.Int, 16, scalarArg{u16, 65535})
	check(OpPopCount8, typ.Int, 8, scalarArg{u8, 255})
	check(OpCtz32, typ.Int, 32, scalarArg{u32, 0})
	check(OpCtz64On32, typ.Int, 35, scalarArg{u32, 0}, scalarArg{u32, 8})
	check(OpInt64Make, u64, 0x7ffffffff, scalarArg{u32, 7}, scalarArg{u32, -1})
	check(OpInt64Hi, u32, -1, scalarArg{u64, -2})
	check(OpInt64Lo, u32, -2, scalarArg{u64, -2})
	check(OpSignExt8to64, i64, -1, scalarArg{i8, 255})
	check(OpZeroExt8to64, u64, 255, scalarArg{u8, -1})
	check(OpTrunc64to16, i16, -1, scalarArg{i64, 65535})
	check(OpSignmask, i32, -1, scalarArg{i32, 1 << 31})
	check(OpZeromask, u32, -1, scalarArg{u32, 7})
	check(OpSlicemask, typ.Int, 0, scalarArg{typ.Int, 0})
	check(OpMin64u, u64, 1, scalarArg{u64, -1}, scalarArg{u64, 1})
	check(OpMax64, i64, 1, scalarArg{i64, -1}, scalarArg{i64, 1})
	check(OpLess16U, typ.Bool, 0, scalarArg{u16, -1}, scalarArg{u16, 1})
	check(OpLeq8, typ.Bool, 1, scalarArg{i8, -1}, scalarArg{i8, 1})
	check(OpMin64, i64, -1, scalarArg{i64, -1}, scalarArg{i64, 2})
	check(OpMax64u, u64, -1, scalarArg{u64, -1}, scalarArg{u64, 2})
	yes, no := scalarArg{typ.Bool, 1}, scalarArg{typ.Bool, 0}
	checkScalar(t, c, OpConstBool, typ.Bool, 1, scalarReturns(1))
	check(OpCvtBoolToUint8, u8, 1, yes)
	check(OpEqB, typ.Bool, 0, yes, no)
	check(OpNot, typ.Bool, 1, no)
	check(OpOrB, typ.Bool, 1, no, yes)
	check(OpAndB, typ.Bool, 0, yes, no)
	check(OpNeqB, typ.Bool, 1, scalarArg{typ.Bool, 1}, scalarArg{typ.Bool, 0})
	check(OpCondSelect, i32, -9, scalarArg{i32, -9}, scalarArg{i32, 7}, scalarArg{typ.Bool, 1})
}

func testScalarWide(t *testing.T, c *scalarSuite) {
	typ := c.config.Types
	u32, u64 := typ.UInt32, typ.UInt64
	pair64 := types.NewTuple(u64, u64)
	check := func(op Op, result *types.Type, input *types.Type, want observation, values ...int64) {
		t.Helper()
		var args []scalarArg
		for _, v := range values {
			args = append(args, scalarArg{input, v})
		}
		checkScalar(t, c, op, result, 0, want, args...)
	}
	check(OpDiv128u, pair64, u64, scalarReturns(math.MinInt64, 1), 1, 1, 2)
	check(OpDiv128u, pair64, u64, observation{stop: "integer overflow"}, 3, 0, 3)
	check(OpDiv128u, pair64, u64, observation{stop: "integer divide by zero"}, 0, 1, 0)
	check(OpMul64uhilo, pair64, u64, scalarReturns(-2, 1), -1, -1)
	check(OpMul32uover, types.NewTuple(u32, typ.Bool), u32, scalarReturns(-2, 1), -1, 2)
	check(OpMul64uover, types.NewTuple(u64, typ.Bool), u64, scalarReturns(-1, 0), -1, 1)
	check(OpHmul64, typ.Int64, typ.Int64, scalarReturns(-1), -1, 123)
	check(OpHmul64, typ.Int64, typ.Int64, scalarReturns(1<<62), math.MinInt64, math.MinInt64)
	check(OpHmul32u, u32, u32, scalarReturns(-2), -1, -1)
	check(OpAvg64u, u64, u64, scalarReturns(-2), -1, -2)
	check(OpAdd64carry, pair64, u64, scalarReturns(0, 1), -1, 0, 1)
	check(OpSub64borrow, pair64, u64, scalarReturns(-1, 1), 0, 0, 1)
	check(OpAdd32carry, types.NewTuple(u32, types.TypeFlags), u32, scalarReturns(0, 1), -1, 1)
	check(OpSub32carry, types.NewTuple(u32, types.TypeFlags), u32, scalarReturns(-1, -1), 0, 1)
	check(OpAdd32carrywithcarry, types.NewTuple(u32, types.TypeFlags), u32, scalarReturns(0, 1), -1, 0)
	check(OpAdd32withcarry, u32, u32, scalarReturns(6), 2, 3)
	check(OpSub32withcarry, u32, u32, scalarReturns(-2), 2, 3)
	check(OpMul32uhilo, types.NewTuple(u32, u32), u32, scalarReturns(-2, 1), -1, -1)
	check(OpAvg32u, u32, u32, scalarReturns(-2), -1, -2)
	check(OpHmul32, typ.Int32, typ.Int32, scalarReturns(-1), -1, 123)
	check(OpHmul64u, u64, u64, scalarReturns(-2), -1, -1)
}

func testScalarFloat(t *testing.T, c *scalarSuite) {
	typ := c.config.Types
	f32, f64 := typ.Float32, typ.Float64
	single := func(x float32) int64 { return int64(math.Float32bits(x)) }
	double := func(x float64) int64 { return int64(math.Float64bits(x)) }
	a := func(x float32) scalarArg { return scalarArg{f32, single(x)} }
	b := func(x float64) scalarArg { return scalarArg{f64, double(x)} }
	check := func(op Op, result *types.Type, want int64, args ...scalarArg) {
		t.Helper()
		checkScalar(t, c, op, result, 0, scalarReturns(want), args...)
	}
	negZero := math.Copysign(0, -1)
	checkScalar(t, c, OpConst32F, f32, double(negZero), scalarReturns(single(float32(negZero))))
	checkScalar(t, c, OpConst64F, f64, double(-2.5), scalarReturns(double(-2.5)))
	check(OpAdd32F, f32, single(1<<24), a(1<<24), a(1))
	check(OpSub64F, f64, double(-3.25), b(-2), b(1.25))
	check(OpDiv32F, f32, single(float32(math.Inf(-1))), a(-1), a(0))
	check(OpMul64F, f64, double(negZero), b(-1), b(0))
	check(OpNeg32F, f32, single(float32(negZero)), a(0))
	check(OpSqrt32, f32, single(1.5), a(2.25))
	check(OpSqrt, f64, double(negZero), b(negZero))
	check(OpMin32F, f32, single(float32(negZero)), a(0), a(float32(negZero)))
	check(OpMax64F, f64, double(0), b(negZero), b(0))
	check(OpEq64F, typ.Bool, 1, b(negZero), b(0))
	check(OpNeq32F, typ.Bool, 1, a(float32(math.NaN())), a(float32(math.NaN())))
	check(OpLeq64F, typ.Bool, 0, b(math.NaN()), b(1))
	check(OpCopysign, f64, double(-3), b(3), b(negZero))
	check(OpRound, f64, double(-3), b(-2.5))
	check(OpRoundToEven, f64, double(-2), b(-2.5))
	// The unrounded product differs from 1 by less than half an ulp.
	check(OpFMA, f64, double(-0x1p-54), b(1+0x1p-27), b(1-0x1p-27), b(-1))
	check(OpCvt32Uto64F, f64, double(1<<32-1), scalarArg{typ.UInt32, -1})
	check(OpCvt64Uto32F, f32, single(1<<64), scalarArg{typ.UInt64, -1})
	check(OpCvt64to32F, f32, single(1<<62+1<<39), scalarArg{typ.Int64, 1<<62 + 1<<38 + 1})
	check(OpCvt64Fto64U, typ.UInt64, math.MinInt64, b(1<<63))
	check(OpCvt32Fto32, typ.Int32, -31, a(-31.75))
	check(OpCvt64Fto32F, f32, single(math.SmallestNonzeroFloat32), b(math.SmallestNonzeroFloat32))
	check(OpCvt32Fto64F, f64, double(math.SmallestNonzeroFloat32), a(math.SmallestNonzeroFloat32))
	nan32 := math.Float32frombits(0xffc12345)
	nan64 := math.Float64frombits(0xfffa1b2c3d4e5f60)
	check(OpCvt32Fto64F, f64, double(float64(nan32)), a(nan32))
	check(OpCvt64Fto32F, f32, single(float32(nan64)), b(nan64))
	check(OpAdd64F, f64, double(3.5), b(1.5), b(2))
	check(OpSub32F, f32, single(-0.5), a(1.5), a(2))
	check(OpMul32F, f32, single(3), a(1.5), a(2))
	check(OpDiv64F, f64, double(0.75), b(1.5), b(2))
	check(OpNeg64F, f64, double(negZero), b(0))
	check(OpEq32F, typ.Bool, 1, a(1), a(1))
	check(OpNeq64F, typ.Bool, 1, b(1), b(2))
	check(OpLeq32F, typ.Bool, 1, a(1), a(1))
	check(OpLess32F, typ.Bool, 0, a(2), a(1))
	check(OpLess64F, typ.Bool, 1, b(1), b(2))
	check(OpMin64F, f64, double(negZero), b(0), b(negZero))
	check(OpMax32F, f32, single(0), a(0), a(float32(negZero)))
	check(OpFloor, f64, double(-3), b(-2.25))
	check(OpCeil, f64, double(-2), b(-2.25))
	check(OpTrunc, f64, double(2), b(2.25))
	check(OpAbs, f64, double(0), b(negZero))
	check(OpRound32F, f32, single(1.5), a(1.5))
	check(OpRound64F, f64, double(1.5), b(1.5))
	check(OpCvt32to32F, f32, single(-19), scalarArg{typ.Int32, -19})
	check(OpCvt32to64F, f64, double(-19), scalarArg{typ.Int32, -19})
	check(OpCvt64to64F, f64, double(-19), scalarArg{typ.Int64, -19})
	check(OpCvt32Uto32F, f32, single(1<<32), scalarArg{typ.UInt32, -1})
	check(OpCvt64Uto64F, f64, double(1<<64), scalarArg{typ.UInt64, -1})
	check(OpCvt32Fto32U, typ.UInt32, math.MinInt32, a(1<<31))
	check(OpCvt32Fto64U, typ.UInt64, math.MinInt64, a(1<<63))
	check(OpCvt64Fto32U, typ.UInt32, math.MinInt32, b(1<<31))
	check(OpCvt64Fto32, typ.Int32, -31, b(-31.75))
	check(OpCvt32Fto64, typ.Int64, -31, a(-31.75))
	check(OpCvt64Fto64, typ.Int64, -31, b(-31.75))
}
