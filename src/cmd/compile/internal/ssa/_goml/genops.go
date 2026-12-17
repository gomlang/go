// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// genops exposes the existing SSA instruction set to GoML. Run from
// cmd/compile/internal/ssa after regenerating opGen.go.
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const out = "_goml/ir/ops_generated.goml"

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func parse(file string) *ast.File {
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	check(err)
	return f
}

// Both Op and BlockKind are generated dense iota sequences. Never infer
// their numbering from line numbers, blank lines, or architecture names.
func names(f *ast.File, typ string) []string {
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.CONST || len(d.Specs) == 0 {
			continue
		}
		first := d.Specs[0].(*ast.ValueSpec)
		t, ok := first.Type.(*ast.Ident)
		if !ok || t.Name != typ {
			continue
		}
		if len(first.Values) != 1 {
			log.Fatalf("expected a dense %s enumeration", typ)
		}
		if id, ok := first.Values[0].(*ast.Ident); !ok || id.Name != "iota" {
			log.Fatalf("expected %s enumeration to start at iota", typ)
		}
		var ns []string
		for i, spec := range d.Specs {
			v := spec.(*ast.ValueSpec)
			if len(v.Names) != 1 || i != 0 && len(v.Values) != 0 {
				log.Fatalf("expected a dense %s enumeration", typ)
			}
			ns = append(ns, v.Names[0].Name)
		}
		return ns
	}
	log.Fatalf("missing %s enumeration", typ)
	return nil
}

func field(lit *ast.CompositeLit, name string) string {
	for _, elem := range lit.Elts {
		kv := elem.(*ast.KeyValueExpr)
		if kv.Key.(*ast.Ident).Name == name {
			return strings.Trim(kv.Value.(*ast.BasicLit).Value, `"`)
		}
	}
	return ""
}

// Generated Go opcode names always have the form Op + arch + mnemonic.
// The mnemonic alone need not be unique across architectures.
func families(f *ast.File, ops []string) []string {
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.VAR || len(d.Specs) == 0 {
			continue
		}
		v := d.Specs[0].(*ast.ValueSpec)
		if v.Names[0].Name != "opcodeTable" {
			continue
		}
		elts := v.Values[0].(*ast.CompositeLit).Elts
		if len(elts) != len(ops) {
			log.Fatal("inconsistent opcode table")
		}
		arch := make([]string, len(ops))
		for i := 1; i < len(ops); i++ {
			name := field(elts[i].(*ast.CompositeLit), "name")
			prefix, ok := strings.CutSuffix(ops[i], name)
			if !ok || name == "" {
				log.Fatal("cannot determine architecture of ", ops[i])
			}
			arch[i] = strings.TrimPrefix(prefix, "Op")
			if arch[i] == "" {
				arch[i] = "Generic"
			}
		}
		return arch
	}
	log.Fatal("missing opcodeTable")
	return nil
}

// BlockKind doesn't store its control arity. Read it from the declarations
// used to generate the rewrite rules, including two-control target branches.
type block struct {
	arch     string
	controls int
	aux      string
}

func blockInfo() map[string]block {
	m := make(map[string]block)
	files, err := filepath.Glob("_gen/*Ops.go")
	check(err)
	for _, file := range files {
		arch := strings.TrimSuffix(filepath.Base(file), "Ops.go")
		if arch == "generic" {
			arch = ""
		}
		ast.Inspect(parse(file), func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			arr, ok := lit.Type.(*ast.ArrayType)
			if !ok {
				return true
			}
			elt, ok := arr.Elt.(*ast.Ident)
			if !ok || elt.Name != "blockData" {
				return true
			}
			for _, e := range lit.Elts {
				item := e.(*ast.CompositeLit)
				arity, err := strconv.Atoi("0" + field(item, "controls"))
				check(err)
				m["Block"+arch+field(item, "name")] = block{arch, arity, field(item, "aux")}
			}
			return false
		})
	}
	return m
}

func main() {
	f := parse("opGen.go")
	ops, blocks := names(f, "Op"), names(f, "BlockKind")
	auxKinds := names(parse("op.go"), "auxType")
	arch := families(f, ops)
	info := blockInfo()
	type interval struct{ first, limit int }
	blockRange := make(map[string]interval)
	blockAux := make(map[string][]string)
	var zero, two, tables []string
	for i := 1; i < len(blocks); i++ {
		name := blocks[i]
		b, ok := info[name]
		if !ok || b.controls < 0 || b.controls > 2 {
			log.Fatalf("unknown control count for %s", name)
		}
		r := blockRange[b.arch]
		if r.first == 0 {
			r.first = i
		} else if r.limit != i {
			log.Fatalf("noncontiguous %s blocks", b.arch)
		}
		r.limit = i + 1
		blockRange[b.arch] = r
		if b.aux != "" {
			key := "aux" + b.aux
			blockAux[key] = append(blockAux[key], name)
		}
		switch b.controls {
		case 0:
			zero = append(zero, name)
		case 2:
			two = append(two, name)
		}
		if strings.HasSuffix(strings.ToUpper(name), "JUMPTABLE") {
			tables = append(tables, name)
		}
	}

	var body, auxCases bytes.Buffer
	for _, key := range auxKinds {
		if names := blockAux[key]; len(names) > 0 {
			fmt.Fprintf(&auxCases, "        %s => %s,\n", strings.Join(names, " | "), key)
			delete(blockAux, key)
		}
	}
	if len(blockAux) != 0 {
		log.Fatalf("unknown block auxiliary kinds: %v", blockAux)
	}
	generic := blockRange[""]
	fmt.Fprintf(&body, `fn valid_opcode(opcode: isize) -> bool {
    opcode > OpInvalid && opcode < %d
}

fn valid_block_kind(kind: isize) -> bool {
    kind > BlockInvalid && kind < %d
}

fn is_generic_block(kind: isize) -> bool {
    kind >= %s && kind < %d
}

fn expected_controls(kind: isize) -> isize {
    match kind {
        %s => 0,
        %s => 2,
        _ => 1,
    }
}

fn expected_successors(kind: isize) -> isize {
    match kind {
        BlockRet | BlockRetJmp | BlockExit => 0,
        BlockPlain => 1,
        %s => -1,
        _ => 2,
    }
}

fn block_aux_kind(kind: isize) -> isize {
    match kind {
%s        _ => auxNone,
    }
}

enum OpcodeFamily {
    OpsInvalid,
`, len(ops), len(blocks), blocks[generic.first], generic.limit,
		strings.Join(zero, " | "), strings.Join(two, " | "), strings.Join(tables, " | "), &auxCases)
	var ranges, targets bytes.Buffer
	first := 1
	for i, name := range arch {
		if i == 0 || name == arch[i-1] {
			continue
		}
		fmt.Fprintf(&body, "    Ops%s,\n", name)
		if i > 1 {
			a := arch[i-1]
			r := blockRange[a]
			fmt.Fprintf(&ranges, "        _ if opcode < %s => Ops%s,\n", ops[i], a)
			fmt.Fprintf(&targets, "        %q => (%d, %d, %d, %d),\n", strings.ToLower(a), first, i, r.first, r.limit)
			first = i
		}
	}
	if arch[len(ops)-1] != "Generic" {
		log.Fatal("generic operations must follow target operations")
	}
	fmt.Fprintf(&body, `}

fn opcode_family(opcode: isize) -> OpcodeFamily {
    match opcode {
        _ if !valid_opcode(opcode) => OpsInvalid,
%s        _ => OpsGeneric,
    }
}

fn target_ranges(arch: string) -> (isize, isize, isize, isize) {
    match arch {
%s        _ => (0, 0, 0, 0),
    }
}
`, &ranges, &targets)

	// The full metadata is available through opcodeTable. Materialize
	// symbolic constants only for opcodes named by a GoML consumer.
	used := make(map[string]bool)
	re := regexp.MustCompile(`\b((Live)?(Op|Block)|aux)[a-zA-Z0-9_]+\b`)
	scan := func(text []byte) {
		for _, s := range re.FindAllString(string(text), -1) {
			used[s] = true
		}
	}
	files, err := filepath.Glob("_goml/ir/*.goml")
	check(err)
	for _, file := range files {
		if file != out {
			src, err := os.ReadFile(file)
			check(err)
			scan(src)
		}
	}
	scan(body.Bytes())
	var buf bytes.Buffer
	fmt.Fprint(&buf, "// Code generated by _goml/genops.go; DO NOT EDIT.\npackage ir;\n\n")
	for _, group := range [][]string{blocks, ops, auxKinds} {
		for i, name := range group {
			if used[name] {
				fmt.Fprintf(&buf, "const %s: isize = %d;\n\n", name, i)
			}
		}
	}
	for _, group := range []struct {
		names []string
		typ   string
	}{{ops, "LiveOp"}, {blocks, "LiveBlockKind"}} {
		for _, name := range group.names {
			if used["Live"+name] {
				fmt.Fprintf(&buf, "#[go_const(\"cmd/compile/internal/ssa\", %q)]\nextern const Live%s: %s;\n\n", name, name, group.typ)
			}
		}
	}
	buf.Write(body.Bytes())
	check(os.WriteFile(out, buf.Bytes(), 0666))
}
