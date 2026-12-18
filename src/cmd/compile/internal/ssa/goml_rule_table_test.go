package ssa

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoMLRewriteTables(t *testing.T) {
	files, err := filepath.Glob("_gen/*.rules")
	if err != nil {
		t.Fatal(err)
	}
	sets, total := 0, 0
	for _, source := range files {
		suffix := strings.TrimSuffix(filepath.Base(source), ".rules")
		if strings.HasPrefix(suffix, "simd") {
			continue
		}
		name := "rewrite" + suffix + ".go"
		rules := goMLRuleTable(suffix)
		if rules == nil {
			t.Fatalf("no GoML table for %s", name)
		}
		tree, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		ast.Inspect(tree, func(n ast.Node) bool {
			if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
				if id, ok := ret.Results[0].(*ast.Ident); ok && id.Name == "true" {
					want++
				}
			}
			return true
		})
		got := checkGoMLRuleTable(t, name, rules)
		if got != want {
			t.Errorf("%s: %d reachable rules, native matcher has %d success paths", name, got, want)
		}
		total += got
		sets++
	}
	if sets == 0 || total == 0 {
		t.Fatal("missing generated rule sets")
	}
	t.Logf("%d rule sets, %d reachable rules", sets, total)
}

func checkGoMLRuleTable(t *testing.T, name string, rules *goMLRuleSet) int {
	t.Helper()
	seen := make([]bool, len(rules.code))
	got := 0
	for kind, starts := range [][]uint32{rules.values, rules.blocks} {
		for op, first := range starts {
			for pc := int(first); pc != 0; {
				if pc >= len(seen) || seen[pc] || rules.code[pc].kind != rwTry {
					t.Fatalf("%s: invalid or shared rule at %d", name, pc)
				}
				header := rules.code[pc]
				end := pc + 1
				depth := 0
				for end < len(seen) && rules.code[end].kind != rwDone {
					switch rules.code[end].kind {
					case rwTry:
						t.Fatalf("%s: unterminated rule at %d", name, pc)
					case rwCommute:
						depth++
					}
					end++
				}
				if end >= len(seen) || depth > goMLRuleChoices {
					t.Fatalf("%s: invalid rule bounds at %d", name, pc)
				}
				if header.a != 0 {
					probe := pc + int(header.b)
					if kind != 0 || header.a > 3 || int32(header.a>>1)+1 > opcodeTable[op].argLen || probe >= end || rules.code[probe].kind != rwOp {
						t.Fatalf("%s: invalid operand filter at %d", name, pc)
					}
				}
				for i := pc; i <= end; i++ {
					seen[i] = true
				}
				got++
				if header.arg == 0 {
					break
				}
				pc += int(header.arg)
				if pc != end+1 {
					t.Fatalf("%s: bad retry offset from %d to %d", name, end, pc)
				}
			}
		}
	}
	for pc := 1; pc < len(seen); pc++ {
		if !seen[pc] {
			t.Fatalf("%s: unreachable instruction %d", name, pc)
		}
	}

	return got
}
