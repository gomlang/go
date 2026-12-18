// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// Check the dispatch tables in the checked-in bindings, so adding a walked
// opcode to ssagen without updating GoML is caught even on builders without
// a GoML installation.
func TestTypedIROpcodes(t *testing.T) {
	parse := func(path string) *ast.File {
		t.Helper()
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	body := func(file *ast.File, name string) *ast.BlockStmt {
		t.Helper()
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name {
				return fn.Body
			}
		}
		t.Fatalf("missing function %s", name)
		return nil
	}
	backend := parse("ssa.go")
	generated := parse("typedir_generated.go")
	cases := func(name string) map[string]bool {
		t.Helper()
		for _, stmt := range body(backend, name).List {
			sw, ok := stmt.(*ast.SwitchStmt)
			if !ok {
				continue
			}
			ops := make(map[string]bool)
			for _, clause := range sw.Body.List {
				for _, expr := range clause.(*ast.CaseClause).List {
					sel, ok := expr.(*ast.SelectorExpr)
					if !ok {
						t.Fatalf("unexpected case in %s: %T", name, expr)
					}
					ops[strings.TrimPrefix(sel.Sel.Name, "O")] = true
				}
			}
			return ops
		}
		t.Fatalf("missing opcode switch in %s", name)
		return nil
	}
	bindings := make(map[string]string)
	for _, decl := range generated.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		for _, spec := range group.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Names) != 1 || len(v.Values) != 1 {
				continue
			}
			if sel, ok := v.Values[0].(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "O") {
				bindings[v.Names[0].Name] = sel.Sel.Name[1:]
			}
		}
	}
	matches := func(name string) map[string]bool {
		t.Helper()
		ops := make(map[string]bool)
		var subject string
		for node := range ast.Preorder(body(generated, name)) {
			switch n := node.(type) {
			case *ast.ValueSpec:
				if typ, ok := n.Type.(*ast.SelectorExpr); ok && typ.Sel.Name == "Op" && subject == "" {
					subject = n.Names[0].Name
				}
			case *ast.BinaryExpr:
				x, lhs := n.X.(*ast.Ident)
				y, rhs := n.Y.(*ast.Ident)
				if n.Op == token.EQL && lhs && rhs && x.Name == subject && bindings[y.Name] != "" {
					ops[bindings[y.Name]] = true
				}
			}
		}
		if len(ops) == 0 {
			t.Fatalf("missing typed opcode dispatch in %s", name)
		}
		return ops
	}
	for _, pair := range [][2]string{{"stmt", "tir_lower__stmt__kind"}, {"exprCheckPtr", "tir_lower__expr__kind"}, {"addr", "tir_lower__place"}} {
		want := cases(pair[0])
		got := matches(pair[1])
		for op := range want {
			if pair[0] == "addr" {
				// These produce addresses directly in emit_address.
				switch op {
				case "CONVNOP", "CALLFUNC", "CALLINTER", "DOTTYPE", "DYNAMICDOTTYPE":
					continue
				}
			}
			if !got[op] {
				t.Errorf("%s missing ir.O%s handled by %s", pair[1], op, pair[0])
			}
		}
		t.Logf("%s handles %d walked opcodes", pair[0], len(want))
	}
}

// The frontend may use AST nodes in its FFI return tuples and storage map.
// Neither may leak into the typed representation or SSA call metadata.
func TestTypedIRNoASTFields(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range []string{"typedir_generated.go", "typedir_ast.go", "typedir_ids.go", "typedir_calls.go"} {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		// GoML also generates tuples for pure IR pattern matches. Follow
		// their fields when reachable instead of rejecting every tuple.
		tuples := make(map[string]ast.Expr)
		for node := range ast.Preorder(file) {
			if typ, ok := node.(*ast.TypeSpec); ok && strings.HasPrefix(typ.Name.Name, "tir_Tuple") {
				tuples[typ.Name.Name] = typ.Type
			}
		}
		for node := range ast.Preorder(file) {
			typ, ok := node.(*ast.TypeSpec)
			if !ok {
				continue
			}
			name := typ.Name.Name
			if name == "ASTIDs" || strings.HasPrefix(name, "tir_Tuple") {
				continue
			}
			var check func(ast.Node) bool
			check = func(node ast.Node) bool {
				switch x := node.(type) {
				case *ast.Ident:
					if tuple := tuples[x.Name]; tuple != nil {
						ast.Inspect(tuple, check)
					} else if x.Name == "ASTIDs" || strings.HasPrefix(x.Name, "tir_Tuple") {
						t.Errorf("%v: %s retains %s", fset.Position(x.Pos()), name, x.Name)
					}
				case *ast.SelectorExpr:
					if pkg, ok := x.X.(*ast.Ident); ok && pkg.Name == "ir" && x.Sel.Name != "Name" && x.Sel.Name != "Op" {
						t.Errorf("%v: %s retains ir.%s", fset.Position(x.Pos()), name, x.Sel.Name)
					}
				}
				return true
			}
			ast.Inspect(typ.Type, check)
		}
	}
}

func TestTypedIRDetachedCall(t *testing.T) {
	pos := src.NoXPos
	sig := types.NewSignature(nil, nil, nil)
	fn := ir.NewNameAt(pos, &types.Sym{Name: "f"}, sig)
	// Like GenIntrinsicBody, pass the receiver as an explicit argument.
	recv := types.NewField(pos, nil, sig)
	targetSig := types.NewSignature(recv, nil, nil)
	target := ir.NewNameAt(pos, &types.Sym{Name: "g"}, targetSig)
	target.Class = ir.PFUNC
	live := ir.NewNameAt(pos, &types.Sym{Name: "live"}, sig)
	arg := ir.NewNilExpr(pos, sig)
	call := ir.NewCallExpr(pos, ir.OCALLFUNC, target, []ir.Node{arg})
	call.KeepAlive = []*ir.Name{live}
	body := ir.Nodes{call}

	f := lowerTypedFunction(fn, []*ir.Name{live}, body)
	// Invalidate all source operands, including the backing slices.
	clear(body)
	clear(call.KeepAlive)
	clear(call.Args)
	*call = ir.CallExpr{}
	*arg = ir.NilExpr{}

	simplifyTypedFunction(f)
	tir_verify(f)
	c := f.body.items[0].kind.value.(tir_Invoke)._0
	if c.info.id == 0 || c.info.signature != targetSig || c.callee.(tir_Direct)._0 != target {
		t.Fatal("lost direct call metadata")
	}
	if len(c.info.keep_alive) != 1 || c.info.keep_alive[0] != live {
		t.Fatal("lost keep-alive metadata")
	}
	x := c.args.items[0]
	if _, ok := x.kind.value.(tir_Nil); !ok || x.ty != sig {
		t.Fatal("lost typed argument")
	}
}

func TestTypedIRIDs(t *testing.T) {
	ids := NewASTIDs()
	a, b := new(ir.Name), new(ir.Name)
	store := ids.StorageInfo(a).id
	if store == 0 || ids.StorageInfo(a).id != store || ids.StorageInfo(b).id == store {
		t.Fatal("storage IDs must identify a shared backing store within a function")
	}
	x, y := ids.FreshValue(), ids.FreshValue()
	if x == 0 || y == 0 || valueVar(x) == valueVar(y) || valueVar(x) == namedVar(a) {
		t.Fatal("temporary variable keys must be unique and distinct from names")
	}
	other := NewASTIDs()
	if other.FreshValue() != x || other.StorageInfo(b).id != store {
		t.Fatal("IDs must be function-local")
	}
}

// Change a condition after lowering and check that the GoML pass sees the
// replacement, including the initializer that must run before the chosen arm.
func TestTypedIRRewrite(t *testing.T) {
	pos := src.NoXPos
	fn := ir.NewNameAt(pos, &types.Sym{Name: "f"}, types.NewSignature(nil, nil, nil))
	mark := func(i int64) ir.Nodes { return ir.Nodes{ir.NewInlineMarkStmt(pos, i)} }
	cond := ir.NewBool(pos, true).(*ir.BasicLit)
	cond.SetInit(mark(1))
	branch := ir.NewIfStmt(pos, cond, mark(2), mark(3))
	f := lowerTypedFunction(fn, nil, ir.Nodes{branch})
	stmt := f.body.items[0]
	test := stmt.kind.value.(tir_If)._0
	test.kind.value = tir_Literal{constant.MakeBool(false)}
	simplifyTypedFunction(f)
	tir_verify(f)
	body := stmt.kind.value.(tir_Block)._0.items
	if len(body) != 2 || body[0].kind.value != (tir_InlineMark{1}) || body[1].kind.value != (tir_InlineMark{3}) {
		t.Fatal("expected the condition initializer followed by the else branch")
	}
	if !constant.BoolVal(cond.Val()) || branch.Cond != cond {
		t.Fatal("typed rewrite modified the compiler AST")
	}
}

func TestTypedIRShortCircuit(t *testing.T) {
	pos := src.NoXPos
	fn := ir.NewNameAt(pos, &types.Sym{Name: "f"}, types.NewSignature(nil, nil, nil))
	mark := func(i int64) ir.Nodes { return ir.Nodes{ir.NewInlineMarkStmt(pos, i)} }
	for _, op := range []ir.Op{ir.OANDAND, ir.OOROR} {
		for _, skip := range []bool{false, true} {
			rhs := ir.NewBool(pos, true).(*ir.BasicLit)
			rhs.SetInit(mark(1))
			left := op == ir.OANDAND
			if skip {
				left = !left
			}
			test := ir.NewLogicalExpr(pos, op, ir.NewBool(pos, left), rhs)
			test.SetType(types.UntypedBool)
			stmt := ir.NewIfStmt(pos, test, mark(2), mark(3))
			f := lowerTypedFunction(fn, nil, ir.Nodes{stmt})
			simplifyTypedFunction(f)
			tir_verify(f)
			kind := f.body.items[0].kind.value
			if !skip {
				// The RHS initializer must still execute.
				right := kind.(tir_If)._0.kind.value.(tir_Logical)._3
				if right.init.items[0].kind.value != (tir_InlineMark{1}) {
					t.Fatalf("%v lost RHS initializer", op)
				}
				continue
			}
			want := int64(3)
			if op == ir.OOROR {
				want = 2
			}
			items := kind.(tir_Block)._0.items
			if len(items) != 1 || items[0].kind.value != (tir_InlineMark{want}) {
				t.Fatalf("%v did not skip the RHS", op)
			}
		}
	}
}

func TestTypedIRControlFlow(t *testing.T) {
	pos := src.NoXPos
	fn := ir.NewNameAt(pos, &types.Sym{Name: "f"}, types.NewSignature(nil, nil, nil))
	mark := func(i int64) ir.Nodes { return ir.Nodes{ir.NewInlineMarkStmt(pos, i)} }
	cond := ir.NewBool(pos, false).(*ir.BasicLit)
	cond.SetInit(mark(1))
	loop := ir.NewForStmt(pos, nil, cond, nil, mark(2), false)
	label := ir.NewLabelStmt(pos, &types.Sym{Name: "target"})
	branch := ir.NewIfStmt(pos, ir.NewBool(pos, false), ir.Nodes{label}, nil)
	f := lowerTypedFunction(fn, nil, ir.Nodes{loop, branch})
	simplifyTypedFunction(f)
	tir_verify(f)
	body := f.body.items
	if len(body) != 2 {
		t.Fatalf("expected a condition initializer and a labelled branch, got %d statements", len(body))
	}
	init := body[0].kind.value.(tir_Block)._0.items
	if len(init) != 1 || init[0].kind.value != (tir_InlineMark{1}) {
		t.Fatal("a zero-trip loop should run only the condition initializer")
	}
	if _, ok := body[1].kind.value.(tir_If); !ok {
		t.Fatal("folded a branch containing a jump target")
	}
}
