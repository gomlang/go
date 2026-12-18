package ssa

import (
	"cmd/compile/internal/types"
	"testing"
)

func runGoMLBounds(f fun, mode int) {
	CheckFunc(f.f)
	goMLOptimizeOnly(&GoMLHost{f: f.f, mode: mode})
	CheckFunc(f.f)
}

func checkGoMLBounds(t *testing.T, v *Value, op Op, proved bool) {
	t.Helper()
	if proved {
		if v.Op != OpConstBool || v.AuxInt != 1 || len(v.Args) != 0 {
			t.Errorf("wanted true, got %s", v.LongString())
		}
	} else if v.Op != op || len(v.Args) != 2 {
		t.Errorf("wanted unchanged %s, got %s", op, v.LongString())
	}
}

func TestGoMLBoundsKnownBits(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	for _, tc := range []struct {
		op     Op
		n      int64
		mode   int
		proved bool
	}{
		{OpIsInBounds, 113, 1, true},
		{OpIsInBounds, 112, 1, false},
		{OpIsSliceInBounds, 112, 1, true},
		{OpIsSliceInBounds, 111, 1, false},
		{OpIsInBounds, 113, 16, false},
		{OpIsInBounds, 113, 23, true},
	} {
		f := c.Fun("entry", Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpArg, i, 0, nil),
			Valu("y", OpArg, i, 0, nil),
			Valu("mask", OpConst64, i, 112, nil),
			Valu("a", OpAnd64, i, 0, nil, "x", "mask"),
			Valu("b", OpAnd64, i, 0, nil, "y", "mask"),
			Valu("index", OpXor64, i, 0, nil, "a", "b"),
			Valu("n", OpConst64, i, tc.n, nil),
			Valu("ok", tc.op, c.config.Types.Bool, 0, nil, "index", "n"),
			If("ok", "yes", "no")),
			Bloc("yes", Exit("mem")), Bloc("no", Exit("mem")))
		runGoMLBounds(f, tc.mode)
		checkGoMLBounds(t, f.values["ok"], tc.op, tc.proved)
		if got := f.values["index"].Uses; (got == 0) != tc.proved {
			t.Errorf("index uses after %v: %d", tc, got)
		}
	}
}

func TestGoMLBoundsGuardScope(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	b := c.config.Types.Bool
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("s", OpArg, types.NewSlice(i), 0, nil),
		Valu("x", OpArg, i, 0, nil),
		Valu("mask", OpConst64, i, 63, nil),
		Valu("n", OpConst64, i, 64, nil),
		Valu("len", OpSliceLen, i, 0, nil, "s"),
		Valu("index", OpAnd64, i, 0, nil, "x", "mask"),
		Valu("short", OpLess64, b, 0, nil, "len", "n"),
		If("short", "shortpath", "longpath")),
		Bloc("longpath",
			Valu("copy", OpCopy, types.NewSlice(i), 0, nil, "s"),
			Valu("size", OpSliceLen, i, 0, nil, "copy"),
			Valu("ok1", OpIsInBounds, b, 0, nil, "index", "size"),
			If("ok1", "join", "fail")),
		Bloc("shortpath",
			Valu("ok2", OpIsInBounds, b, 0, nil, "index", "len"),
			If("ok2", "join", "fail")),
		Bloc("join",
			Valu("ok3", OpIsInBounds, b, 0, nil, "index", "len"),
			If("ok3", "done", "fail")),
		Bloc("fail", Exit("mem")), Bloc("done", Exit("mem")))
	runGoMLBounds(f, 1)
	checkGoMLBounds(t, f.values["ok1"], OpIsInBounds, true)
	checkGoMLBounds(t, f.values["ok2"], OpIsInBounds, false)
	checkGoMLBounds(t, f.values["ok3"], OpIsInBounds, false)
}

func TestGoMLBoundsLoopAndSignedExtension(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	b := c.config.Types.Bool
	f := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("arg", OpArg, c.config.Types.Int8, 0, nil),
		Valu("neg", OpSignExt8to64, i, 0, nil, "arg"),
		Valu("n", OpConst64, i, 256, nil),
		Valu("zero", OpConst64, i, 0, nil),
		Valu("one", OpConst64, i, 1, nil),
		Valu("sign", OpIsInBounds, b, 0, nil, "neg", "n"),
		If("sign", "loop", "done")),
		Bloc("loop",
			Valu("index", OpPhi, i, 0, nil, "zero", "next"),
			Valu("next", OpAdd64, i, 0, nil, "index", "one"),
			Valu("ok", OpIsInBounds, b, 0, nil, "index", "n"),
			If("ok", "loop", "done")),
		Bloc("done", Exit("mem")))
	runGoMLBounds(f, 1)
	checkGoMLBounds(t, f.values["sign"], OpIsInBounds, false)
	checkGoMLBounds(t, f.values["ok"], OpIsInBounds, false)
}

func TestGoMLBoundsShortCircuit(t *testing.T) {
	c := testConfig(t)
	i, b := c.config.Types.UInt64, c.config.Types.Bool
	for _, side := range []string{"y", "z"} {
		f := c.Fun("entry", Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpArg, i, 0, nil),
			Valu("y", OpArg, i, 0, nil),
			Valu("z", OpArg, i, 0, nil),
			Valu("four", OpConst64, i, 4, nil),
			Valu("scale", OpConst64, i, 32, nil),
			Valu("n", OpConst64, i, 97, nil),
			Valu("lhs", OpLeq64U, b, 0, nil, "four", "x"),
			If("lhs", "join", "right")),
			Bloc("right",
				Valu("rhs", OpLeq64U, b, 0, nil, "four", "y"),
				Goto("join")),
			Bloc("join",
				Valu("cond", OpPhi, b, 0, nil, "lhs", "rhs"),
				Valu("v", OpPhi, i, 0, nil, "y", side),
				If("cond", "other", "use")),
			Bloc("use",
				Valu("a", OpMul64, i, 0, nil, "x", "scale"),
				Valu("b", OpMul64, i, 0, nil, "v", "scale"),
				Valu("index", OpXor64, i, 0, nil, "a", "b"),
				Valu("ok", OpIsInBounds, b, 0, nil, "index", "n"),
				If("ok", "yes", "no")),
			Bloc("other",
				Valu("keep", OpIsInBounds, b, 0, nil, "x", "n"),
				If("keep", "yes", "no")),
			Bloc("yes", Exit("mem")), Bloc("no", Exit("mem")))
		runGoMLBounds(f, 1)
		checkGoMLBounds(t, f.values["ok"], OpIsInBounds, side == "y")
		checkGoMLBounds(t, f.values["keep"], OpIsInBounds, false)
	}
}

func TestGoMLBoundsByteWrap(t *testing.T) {
	c := testConfig(t)
	u, i := c.config.Types.UInt8, c.config.Types.Int64
	for _, tc := range []struct {
		op   Op
		k    uint8
		eval func(uint8, uint8) uint8
	}{
		{OpAdd8, 250, func(x, y uint8) uint8 { return x + y }},
		{OpSub8, 7, func(x, y uint8) uint8 { return x - y }},
		{OpMul8, 20, func(x, y uint8) uint8 { return x * y }},
		{OpXor8, 170, func(x, y uint8) uint8 { return x ^ y }},
		{OpLsh8x8, 5, func(x, y uint8) uint8 { return x << y }},
		{OpRsh8Ux8, 10, func(x, y uint8) uint8 { return x >> y }},
	} {
		var maximum uint8
		for x := range 256 {
			maximum = max(maximum, tc.eval(uint8(x)&15, tc.k))
		}
		for _, n := range []int64{int64(maximum), 256} {
			f := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("raw", OpArg, u, 0, nil),
				Valu("mask", OpConst8, u, 15, nil),
				Valu("x", OpAnd8, u, 0, nil, "raw", "mask"),
				Valu("y", OpConst8, u, int64(int8(tc.k)), nil),
				Valu("small", tc.op, u, 0, nil, "x", "y"),
				Valu("index", OpZeroExt8to64, i, 0, nil, "small"),
				Valu("n", OpConst64, i, n, nil),
				Valu("ok", OpIsInBounds, c.config.Types.Bool, 0, nil, "index", "n"),
				If("ok", "yes", "no")),
				Bloc("yes", Exit("mem")), Bloc("no", Exit("mem")))
			runGoMLBounds(f, 1)
			checkGoMLBounds(t, f.values["ok"], OpIsInBounds, n > int64(maximum))
		}
	}
}
