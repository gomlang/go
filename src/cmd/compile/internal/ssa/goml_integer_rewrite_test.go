package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"testing"
)

func TestGoMLIntegerRewriteWidths(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	for _, tc := range []struct {
		typ                                             *types.Type
		add, sub, mul, and, or, xor, neg, com, constant Op
		min                                             int64
	}{
		{ty.Int8, OpAdd8, OpSub8, OpMul8, OpAnd8, OpOr8, OpXor8, OpNeg8, OpCom8, OpConst8, -1 << 7},
		{ty.Int16, OpAdd16, OpSub16, OpMul16, OpAnd16, OpOr16, OpXor16, OpNeg16, OpCom16, OpConst16, -1 << 15},
		{ty.Int32, OpAdd32, OpSub32, OpMul32, OpAnd32, OpOr32, OpXor32, OpNeg32, OpCom32, OpConst32, -1 << 31},
		{ty.Int64, OpAdd64, OpSub64, OpMul64, OpAnd64, OpOr64, OpXor64, OpNeg64, OpCom64, OpConst64, -1 << 63},
	} {
		t.Run(tc.add.String(), func(t *testing.T) {
			i := tc.typ
			fn := c.Fun("entry", Bloc("entry",
				Valu("mem", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArg, i, 0, nil),
				Valu("y", OpArg, i, 0, nil),
				Valu("zero", tc.constant, i, 0, nil),
				Valu("min", tc.constant, i, tc.min, nil),
				Valu("plus", tc.add, i, 0, nil, "y", "x"),
				Valu("minus", tc.sub, i, 0, nil, "x", "y"),
				Valu("cancel", tc.sub, i, 0, nil, "plus", "x"),
				Valu("reverse", tc.sub, i, 0, nil, "x", "minus"),
				Valu("restore", tc.add, i, 0, nil, "y", "minus"),
				Valu("toggle", tc.xor, i, 0, nil, "x", "y"),
				Valu("untoggle", tc.xor, i, 0, nil, "y", "toggle"),
				Valu("masked", tc.and, i, 0, nil, "x", "y"),
				Valu("absorb", tc.or, i, 0, nil, "y", "masked"),
				Valu("negative", tc.neg, i, 0, nil, "x"),
				Valu("twice", tc.neg, i, 0, nil, "negative"),
				Valu("not", tc.com, i, 0, nil, "y"),
				Valu("original", tc.com, i, 0, nil, "not"),
				Valu("inverted", tc.add, i, 0, nil, "min", "x"),
				Valu("overflow", tc.add, i, 0, nil, "inverted", "min"),
				Valu("opposite", tc.add, i, 0, nil, "x", "negative"),
				Valu("ones", tc.or, i, 0, nil, "y", "not"),
				Valu("none", tc.and, i, 0, nil, "not", "y"),
				Valu("self", tc.xor, i, 0, nil, "x", "x"),
				Valu("product", tc.mul, i, 0, nil, "zero", "x"),
				Valu("after", tc.add, i, 0, nil, "ones", "none"),
				Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, i, i, i, i, i, i, i, i, i, i, i, i, i, types.TypeMem}), 0, nil,
					"cancel", "reverse", "restore", "untoggle", "absorb", "twice", "original", "overflow", "opposite", "ones", "none", "self", "product", "after", "mem"),
				Ret("res")))
			var inputs []executionCase
			for _, x := range []int64{tc.min, -1, 0, 1, ^tc.min} {
				for _, y := range []int64{tc.min, -1, 0, 1, ^tc.min} {
					inputs = append(inputs, executionCase{
						args: map[ID]int64{fn.values["x"].ID: x, fn.values["y"].ID: y},
						want: scalarReturns(y, y, x, x, y, x, y, x, 0, -1, 0, 0, 0, -1),
					})
				}
			}
			if edits := checkDifferential(t, fn.f, inputs); edits != 14 {
				t.Fatalf("got %d edits, want 14\n%s", edits, fn.f)
			}
			for name, target := range map[string]string{"cancel": "y", "reverse": "y", "restore": "x", "untoggle": "x", "absorb": "y", "twice": "x", "original": "y", "overflow": "x"} {
				if v := fn.values[name]; v.Op != OpCopy || v.Args[0] != fn.values[target] || v.Type != i {
					t.Errorf("%s should forward %s", v.LongString(), target)
				}
			}
			for name, bits := range map[string]int64{"opposite": 0, "ones": -1, "none": 0, "self": 0, "product": 0, "after": -1} {
				if v := fn.values[name]; v.Op != tc.constant || v.AuxInt != bits || v.Type != i {
					t.Errorf("%s should be %v [%d]", v.LongString(), tc.constant, bits)
				}
			}
			if edits := gomlOptimize(fn.f); edits != 0 {
				t.Errorf("second pass made %d edits", edits)
			}
		})
	}
}

func TestGoMLIntegerRewriteMasks(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int8
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpArg, i, 0, nil),
		Valu("low", OpConst8, i, 85, nil),
		Valu("high", OpConst8, i, -86, nil),
		Valu("three", OpConst8, i, 3, nil),
		Valu("inverse", OpConst8, i, -85, nil),
		Valu("sixteen", OpConst8, i, 16, nil),
		Valu("left", OpAnd8, i, 0, nil, "x", "low"),
		Valu("right", OpAnd8, i, 0, nil, "high", "x"),
		Valu("forced", OpOr8, i, 0, nil, "x", "high"),
		Valu("knownHigh", OpAnd8, i, 0, nil, "forced", "high"),
		Valu("knownLow", OpOr8, i, 0, nil, "low", "left"),
		Valu("join", OpOr8, i, 0, nil, "left", "right"),
		Valu("sum", OpAdd8, i, 0, nil, "right", "left"),
		Valu("xor", OpXor8, i, 0, nil, "left", "right"),
		Valu("disjoint", OpAnd8, i, 0, nil, "right", "left"),
		Valu("nested", OpAnd8, i, 0, nil, "high", "left"),
		Valu("triple", OpMul8, i, 0, nil, "three", "x"),
		Valu("undo", OpMul8, i, 0, nil, "triple", "inverse"),
		Valu("shift", OpMul8, i, 0, nil, "sixteen", "x"),
		Valu("wrap", OpMul8, i, 0, nil, "shift", "sixteen"),
		Valu("res", OpMakeResult, types.NewResults([]*types.Type{i, i, i, i, i, i, i, i, i, types.TypeMem}), 0, nil,
			"join", "sum", "xor", "disjoint", "nested", "undo", "wrap", "knownHigh", "knownLow", "mem"), Ret("res")))
	var inputs []executionCase
	for x := int64(-128); x < 128; x++ {
		inputs = append(inputs, executionCase{args: map[ID]int64{fn.values["x"].ID: x}, want: scalarReturns(x, x, x, 0, 0, x, 0, -86, 85)})
	}
	if edits := checkDifferential(t, fn.f, inputs); edits != 9 {
		t.Fatalf("got %d edits, want 9\n%s", edits, fn.f)
	}
}

func TestGoMLIntegerRewriteGuards(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.UInt32
	name := ir.NewDeclNameAt(src.NoXPos, ir.OTYPE, types.NewPkg("test/rewrite", "rewrite").Lookup("Counter"))
	counter := types.NewNamed(name)
	name.SetType(counter)
	name.SetTypecheck(1)
	counter.SetUnderlying(i)
	fn := c.Fun("entry", Bloc("entry",
		Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("x", OpArg, i, 0, nil),
		Valu("y", OpArg, i, 0, nil),
		Valu("sum", OpAdd32, i, 0, nil, "x", "y"),
		Valu("difference", OpSub32, i, 0, nil, "x", "y"),
		Valu("wrongSub", OpSub32, i, 0, nil, "x", "sum"),
		Valu("wrongAdd", OpAdd32, i, 0, nil, "x", "difference"),
		Valu("wrongName", OpSub32, counter, 0, nil, "sum", "x"),
		Valu("wrongType", OpSub32, c.config.Types.Int32, 0, nil, "sum", "x"),
		Valu("low", OpConst32, i, 15, nil),
		Valu("high", OpConst32, i, -16, nil),
		Valu("left", OpAnd32, i, 0, nil, "x", "low"),
		Valu("other", OpAnd32, i, 0, nil, "y", "high"),
		Valu("wrongMask", OpOr32, i, 0, nil, "left", "other"),
		Valu("unsafe", OpDiv32u, i, 0, nil, "x", "x"),
		Exit("mem")))
	CheckFunc(fn.f)
	if edits := gomlOptimize(fn.f); edits != 0 {
		t.Fatalf("unsafe rewrite, %d edits\n%s", edits, fn.f)
	}
	for _, foreign := range []*types.Type{c.config.Types.Int64, c.config.Types.Float32, types.TypeMem, i.PtrTo()} {
		bad := c.Fun("entry", Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpArg, foreign, 0, nil),
			Valu("self", OpXor32, i, 0, nil, "x", "x"),
			Exit("mem")))
		if gomlOptimize(bad.f) != 0 || bad.values["self"].Op != OpXor32 {
			t.Errorf("accepted %v as input of Xor32", foreign)
		}
	}
}

func TestGoMLIntegerRewriteLoop(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int32
	fn := c.Fun("entry",
		Bloc("entry",
			Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("zero", OpConst32, i, 0, nil),
			Valu("one", OpConst32, i, 1, nil),
			Valu("x", OpArg, i, 0, nil),
			Valu("again", OpArg, c.config.Types.Bool, 0, nil),
			Goto("loop")),
		Bloc("loop",
			Valu("index", OpPhi, i, 0, nil, "zero", "next"),
			Valu("stable", OpPhi, i, 0, nil, "one", "same"),
			Valu("shifted", OpAdd32, i, 0, nil, "index", "x"),
			Valu("back", OpSub32, i, 0, nil, "shifted", "x"),
			Valu("next", OpAdd32, i, 0, nil, "back", "one"),
			Valu("flipped", OpXor32, i, 0, nil, "stable", "x"),
			Valu("same", OpXor32, i, 0, nil, "x", "flipped"),
			If("again", "loop", "done")),
		Bloc("done", Exit("mem")))
	CheckFunc(fn.f)
	gomlOptimize(fn.f)
	CheckFunc(fn.f)
	for _, name := range []string{"stable", "same"} {
		if v := fn.values[name]; v.Op != OpConst32 || v.AuxInt != 1 {
			t.Fatalf("expected invariant constant, got %s", v.LongString())
		}
	}
	back := fn.values["back"]
	if fn.values["index"].Op != OpPhi || fn.values["next"].Op != OpAdd32 || back.Op != OpCopy || back.Args[0] != fn.values["index"] {
		t.Fatalf("lost varying loop value\n%s", fn.f)
	}
}
