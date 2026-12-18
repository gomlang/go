package ssa

import (
	"cmd/compile/internal/types"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestGoMLRewriteRules(t *testing.T) {
	src, err := os.ReadFile("_goml/ir/rules_generated.goml")
	if err != nil {
		t.Fatal(err)
	}
	code := string(src)
	files, err := filepath.Glob("_gen/*.rules")
	if err != nil {
		t.Fatal(err)
	}
	candidate := regexp.MustCompile(`\brw_(pattern_[0-9]+|change_op|word|invert_branch)\(`)
	sets, total := 0, 0
	for _, source := range files {
		suffix := strings.TrimSuffix(filepath.Base(source), ".rules")
		if strings.HasPrefix(suffix, "simd") {
			continue
		}
		name := "rewrite" + suffix + ".go"
		tree, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(code, `"`+suffix+`" => Some(`) {
			t.Fatalf("missing GoML dispatch for %q", suffix)
		}
		for _, kind := range []string{"Block", "Value"} {
			want := 0
			for _, decl := range tree.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || !strings.HasPrefix(fn.Name.Name, "rewrite"+kind+suffix) {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
						if id, ok := ret.Results[0].(*ast.Ident); ok && id.Name == "true" {
							want++
						}
					}
					return true
				})
			}
			fn := "rw_" + strings.ToLower(suffix+"_"+kind) + "s"
			_, rest, present := strings.Cut(code, "fn "+fn+"(")
			got := 0
			if present {
				body, _, _ := strings.Cut(rest, "\n}")
				got = len(candidate.FindAllStringIndex(body, -1))
			}
			if got != want {
				t.Errorf("%s: %d GoML candidates, %d native success paths in %s", fn, got, want, name)
			}
			total += got
		}
		sets++
	}
	if sets == 0 || total == 0 || strings.Count(code, "rw_word(") != 4*21 {
		t.Fatal("missing generated or typed rewrite rules")
	}
	t.Logf("%d rule sets, %d compiled candidates", sets, total)
}

func TestGoMLRewriteWordRules(t *testing.T) {
	c := testConfig(t)
	for _, w := range []struct {
		typ                                        *types.Type
		lit, add, sub, mul, and, or, xor, neg, com Op
		min, max                                   int64
	}{
		{c.config.Types.Int8, OpConst8, OpAdd8, OpSub8, OpMul8, OpAnd8, OpOr8, OpXor8, OpNeg8, OpCom8, math.MinInt8, math.MaxInt8},
		{c.config.Types.Int16, OpConst16, OpAdd16, OpSub16, OpMul16, OpAnd16, OpOr16, OpXor16, OpNeg16, OpCom16, math.MinInt16, math.MaxInt16},
		{c.config.Types.Int32, OpConst32, OpAdd32, OpSub32, OpMul32, OpAnd32, OpOr32, OpXor32, OpNeg32, OpCom32, math.MinInt32, math.MaxInt32},
		{c.config.Types.Int64, OpConst64, OpAdd64, OpSub64, OpMul64, OpAnd64, OpOr64, OpXor64, OpNeg64, OpCom64, math.MinInt64, math.MaxInt64},
	} {
		for _, tc := range []struct {
			op         Op
			x, y, want int64
		}{
			{w.add, w.max, 1, w.min},
			{w.sub, w.min, 1, w.max},
			{w.mul, w.max, 2, -2},
			{w.and, w.min, w.max, 0},
			{w.or, w.min, w.max, -1},
			{w.xor, w.max, -1, w.min},
			{w.neg, w.min, 0, w.min},
			{w.com, w.min, 0, w.max},
		} {
			build := func() fun {
				args := []string{"x", "y"}
				if tc.op == w.neg || tc.op == w.com {
					args = args[:1]
				}
				return c.Fun("entry", Bloc("entry",
					Valu("m", OpInitMem, types.TypeMem, 0, nil),
					Valu("x", w.lit, w.typ, tc.x, nil),
					Valu("y", w.lit, w.typ, tc.y, nil),
					Valu("z", tc.op, w.typ, 0, nil, args...),
					Valu("out", OpMakeResult, types.NewResults([]*types.Type{w.typ, types.TypeMem}), 0, nil, "z", "m"),
					Ret("out")))
			}
			got := checkRewritePasses(t, build, "opt").values["z"]
			if got.Op != w.lit || got.AuxInt != tc.want || len(got.Args) != 0 {
				t.Errorf("%s: got %s, want %s [%d]", tc.op, got.LongString(), w.lit, tc.want)
			}
		}
	}
}

func TestGoMLRewriteGuardBacktracking(t *testing.T) {
	c := testConfig(t)
	i, b := c.config.Types.Int32, c.config.Types.Bool
	for order := range 8 {
		for _, other := range []int64{5, 1} {
			build := func() fun {
				pair := func(bit int, x, y string) []string {
					if order&bit != 0 {
						return []string{y, x}
					}
					return []string{x, y}
				}
				return c.Fun("entry", Bloc("entry",
					Valu("m", OpInitMem, types.TypeMem, 0, nil),
					Valu("x", OpArg, i, 0, nil),
					Valu("c", OpConst32, i, 7, nil),
					Valu("d", OpConst32, i, other, nil),
					Valu("left", OpNeq32, b, 0, nil, pair(1, "x", "c")...),
					Valu("right", OpNeq32, b, 0, nil, pair(2, "x", "d")...),
					Valu("both", OpAndB, b, 0, nil, pair(4, "left", "right")...),
					Valu("out", OpMakeResult, types.NewResults([]*types.Type{b, types.TypeMem}), 0, nil, "both", "m"),
					Ret("out")))
			}
			f := checkRewritePasses(t, build, "opt")
			got := f.values["both"]
			if other == 5 {
				if got.Op != OpNeq32 || got.Args[0].Op != OpOr32 || got.Args[1] != f.values["c"] {
					t.Fatalf("order %d: expected (x | 2) != 7, got %s", order, f.f)
				}
			} else if got.Op != OpAndB {
				t.Fatalf("order %d: changed a two-bit difference: %s", order, f.f)
			}
		}
	}
}

func TestGoMLRewriteWordIdentities(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	for _, tc := range []struct {
		op             Op
		k              int64
		same, constant bool
	}{
		{OpAdd64, 0, false, false},
		{OpMul64, 1, false, false},
		{OpAnd64, -1, false, false},
		{OpOr64, 0, false, false},
		{OpXor64, 0, false, false},
		{OpMul64, 0, false, true},
		{OpAnd64, 0, false, true},
		{OpOr64, -1, false, true},
		{OpSub64, 0, true, true},
		{OpXor64, 0, true, true},
		{OpAnd64, 0, true, false},
		{OpOr64, 0, true, false},
	} {
		for _, reverse := range []bool{false, true} {
			x, y := "x", "k"
			if tc.same {
				y = "x"
			}
			if reverse {
				x, y = y, x
			}
			build := func() fun {
				return c.Fun("entry", Bloc("entry",
					Valu("m", OpInitMem, types.TypeMem, 0, nil),
					Valu("x", OpArg, i, 0, nil),
					Valu("k", OpConst64, i, tc.k, nil),
					Valu("z", tc.op, i, 0, nil, x, y),
					Valu("out", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "z", "m"),
					Ret("out")))
			}
			f := checkRewritePasses(t, build, "opt")
			got := f.values["out"].Args[0]
			if tc.constant {
				if got.Op != OpConst64 || got.AuxInt != tc.k {
					t.Errorf("%s %s %s: got %s, want %d", tc.op, x, y, got.LongString(), tc.k)
				}
			} else if got != f.values["x"] {
				t.Errorf("%s %s %s: got %s, want x", tc.op, x, y, got.LongString())
			}
		}
	}
}
