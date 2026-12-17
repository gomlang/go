// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Generate the in-package Go bindings for the GoML lowering passes.
package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type target struct {
	dir, pkg, module, file string
	roots, testRoots       map[string]string
}

func main() {
	var t target
	switch os.Getenv("GOPACKAGE") {
	case "ssa":
		t = target{"_goml", "ssa", "gssa", "goml_generated.go", map[string]string{
			"pipeline":       "goMLPipeline",
			"run__pass":      "goMLRunPass",
			"optimize__only": "goMLOptimizeOnly",
			"audit__only":    "goMLAuditOnly",
		}, map[string]string{
			"interpret": "goMLInterpret",
			"has__pass": "goMLHasPass",
		}}
	case "ssagen":
		t = target{"_typedir", "ssagen", "tir", "typedir_generated.go", map[string]string{
			"from__ast":        "lowerTypedFunction",
			"optimize__object": "optimizeTypedObject",
			"simplify":         "simplifyTypedFunction",
			"emit__function":   "emitTypedFunction",
		}, nil}
	default:
		log.Fatal("run with go generate in ssa or ssagen")
	}
	dir, err := os.MkdirTemp("", t.module)
	check(err)
	defer os.RemoveAll(dir)
	compiler, err := exec.LookPath("gomlc")
	check(err)
	compiler, err = filepath.EvalSymlinks(compiler)
	check(err)
	world := filepath.Join(filepath.Dir(compiler), "../lib/compiler/compiler-world.gaf")
	run := func(args ...string) {
		cmd := exec.Command(compiler, append(args, "--world", world)...)
		cmd.Dir = t.dir
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		check(cmd.Run())
	}
	base := filepath.Join(dir, t.module)
	build := func(subdir, pkg, output string, imports ...string) {
		files, err := filepath.Glob(filepath.Join(t.dir, subdir, "*.goml"))
		check(err)
		args := []string{"build", "--package", pkg, "--module", t.module, "--output", output}
		for _, file := range files {
			args = append(args, "--input", filepath.Join(subdir, filepath.Base(file)))
		}
		for _, path := range imports {
			args = append(args, "--interface-path", path+".interface")
		}
		run(args...)
	}
	link := []string{"link"}
	var imports []string
	if t.pkg == "ssa" {
		ir := filepath.Join(dir, "ir")
		build("ir", t.module+"::ir", ir)
		imports = append(imports, ir)
		link = append(link, "--input", ir+".core")
	}
	build("", t.module, base, imports...)
	run(append(link, "--input", base+".core", "--entry", t.module, "--output", base+".go")...)
	src, err := os.ReadFile(base + ".go")
	check(err)
	production, tests := t.bindings(src)
	check(os.WriteFile(t.file, production, 0666))
	if tests != nil {
		check(os.WriteFile(strings.TrimSuffix(t.file, ".go")+"_test.go", tests, 0666))
	}
}

// The GoML library ABI cannot export the compiler's internal types. Link
// the passes as roots of a GoML program, then keep their transitive
// declarations in the target package. Its own FFI calls become local calls.
func (t target) bindings(src []byte) ([]byte, []byte) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, t.module+".go", src, 0)
	check(err)
	// Rewrite only selectors that use an import alias. A byte substitution
	// over the entire source can change literals and unrelated identifiers.
	imports := make(map[string]string)
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		alias := filepath.Base(path)
		if imp.Name != nil {
			alias = imp.Name.Name
		}
		name := filepath.Base(path) + "."
		if path == "cmd/compile/internal/"+t.pkg {
			name = ""
		}
		imports[alias] = name
	}
	var local bytes.Buffer
	start := 0
	ast.Inspect(f, func(node ast.Node) bool {
		sel, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Obj != nil {
			return true
		}
		name, ok := imports[id.Name]
		if !ok {
			return true
		}
		file := fset.File(id.Pos())
		local.Write(src[start:file.Offset(id.Pos())])
		local.WriteString(name)
		start = file.Offset(sel.Sel.Pos())
		return false
	})
	local.Write(src[start:])
	f, err = parser.ParseFile(fset, t.module+".go", local.Bytes(), 0)
	check(err)
	f.Name.Name = t.pkg
	prefix := "_goml_m_" + t.module + "_p_"
	roots := make(map[string]string)
	for _, group := range []map[string]string{t.roots, t.testRoots} {
		for symbol, name := range group {
			roots[prefix+symbol] = name
		}
	}
	used := make(map[ast.Node]bool)
	var mark func(ast.Node)
	mark = func(n ast.Node) {
		if used[n] {
			return
		}
		used[n] = true
		ast.Inspect(n, func(node ast.Node) bool {
			if id, ok := node.(*ast.Ident); ok && id.Obj != nil && f.Scope.Lookup(id.Name) == id.Obj {
				mark(id.Obj.Decl.(ast.Node))
				if name, ok := roots[id.Name]; ok {
					id.Name = name
				} else {
					id.Name = t.module + "_" + strings.TrimPrefix(id.Name, prefix)
				}
			}
			return true
		})
	}
	// Keep the interpreter and its test host out of the compiler. Mark the
	// production roots first so both files use exactly the same IR types.
	emitted := make(map[ast.Node]bool)
	collect := func(group map[string]string) []ast.Decl {
		if len(group) == 0 {
			return nil
		}
		for symbol := range group {
			root := prefix + symbol
			obj := f.Scope.Lookup(root)
			if obj == nil {
				log.Fatalf("missing GoML root %s", root)
			}
			mark(obj.Decl.(ast.Node))
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
				recv := fn.Recv.List[0].Type.(*ast.Ident)
				if used[recv.Obj.Decl.(ast.Node)] {
					mark(fn)
				}
			}
		}
		var decls []ast.Decl
		for _, d := range f.Decls {
			var key ast.Node = d
			if gen, ok := d.(*ast.GenDecl); ok {
				if gen.Tok == token.IMPORT {
					continue
				}
				key = gen.Specs[0]
			}
			if used[key] && !emitted[key] {
				decls = append(decls, d)
				emitted[key] = true
			}
		}
		return decls
	}
	production := collect(t.roots)
	tests := collect(t.testRoots)
	return t.render(fset, f, production), t.render(fset, f, tests)
}

func (t target) render(fset *token.FileSet, f *ast.File, decls []ast.Decl) []byte {
	if len(decls) == 0 {
		return nil
	}
	// Each output file only imports packages used by its own declarations.
	needed := make(map[string]bool)
	for _, d := range decls {
		ast.Inspect(d, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
					needed[id.Name] = true
				}
			}
			return true
		})
	}
	var imports []ast.Spec
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		if path != "cmd/compile/internal/"+t.pkg && needed[filepath.Base(path)] {
			imp.Name = nil
			imports = append(imports, imp)
		}
	}
	if len(imports) > 0 {
		decls = append([]ast.Decl{&ast.GenDecl{Tok: token.IMPORT, Lparen: 1, Specs: imports}}, decls...)
	}
	file := &ast.File{Name: f.Name, Decls: decls}
	var out bytes.Buffer
	out.WriteString("// Code generated by go generate from " + t.dir + "/*.goml; DO NOT EDIT.\n\n")
	check(format.Node(&out, fset, file))
	return out.Bytes()
}
