package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"log"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

type ruleSource struct {
	arch           arch
	suffix         string
	values, blocks map[string][]Rule
}

type ruleCompiler struct {
	imports        map[string]bool
	exprs          map[string]map[string]int
	slots, choices int
}

type ruleProgram struct {
	*ruleCompiler
	*ruleSource
	code []string
}

type rulePattern struct {
	*ruleProgram
	loc                    string
	names                  map[string]string
	values                 map[string]int
	common                 map[string]int
	counts                 map[string]int
	next, depth            int
	first, operands, check int
}

func genGoMLRules(sets [][3]*ruleSource) {
	c := &ruleCompiler{imports: make(map[string]bool), exprs: make(map[string]map[string]int)}
	var out, tables, lookup bytes.Buffer
	fmt.Fprintln(&out, "// Code generated from _gen/*.rules using 'go generate'; DO NOT EDIT.")
	fmt.Fprintln(&out, "package ssa")
	fmt.Fprintln(&lookup, "func goMLRuleTable(name string) *goMLRuleSet { switch name {")
	for _, group := range sets {
		for _, src := range group {
			if src == nil {
				continue
			}
			name := src.arch.name + src.suffix
			fmt.Fprintf(&lookup, "case %q: return &goMLRules%s\n", name, name)
			fmt.Fprintf(&tables, "var goMLRules%s = goMLRuleSet{\n", name)
			p := ruleProgram{c, src, []string{"{}"}}
			p.groups(&tables, "values", src.values)
			p.groups(&tables, "blocks", src.blocks)
			fmt.Fprintln(&tables, "code: []goMLRuleStep{")
			for _, inst := range p.code {
				fmt.Fprint(&tables, inst+",")
				if strings.HasPrefix(inst, "{rwDone,") || inst == "{}" {
					fmt.Fprintln(&tables)
				}
			}
			fmt.Fprintln(&tables, "}, }")
		}
	}
	fmt.Fprintln(&lookup, "}; return nil }")
	results := map[string]string{"Test": "bool", "Type": "*types.Type", "Int": "int64", "Aux": "Aux", "Block": "*Block", "Value": "*Value"}
	var adapters bytes.Buffer
	for _, kind := range slices.Sorted(maps.Keys(results)) {
		fmt.Fprintf(&adapters, "func (r *GoMLRewrite) rule%s(id uint16) %s { switch id {\n", kind, results[kind])
		ids := c.exprs[kind]
		expressions := make([]string, len(ids))
		for expr, i := range ids {
			expressions[i] = expr
		}
		for i, expr := range expressions {
			fmt.Fprintf(&adapters, "case %d: return %s\n", i, expr)
		}
		fmt.Fprintln(&adapters, "}; panic(\"invalid GoML rule expression\") }")
	}
	for _, imp := range slices.Sorted(maps.Keys(c.imports)) {
		fmt.Fprintf(&out, "import %q\n", imp)
	}
	fmt.Fprintf(&out, "const goMLRuleSlots = %d\nconst goMLRuleChoices = %d\n", c.slots, c.choices)
	out.Write(lookup.Bytes())
	out.Write(adapters.Bytes())
	out.Write(tables.Bytes())
	data, err := format.Source(out.Bytes())
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(outFile("goml_rules_generated.go"), data, 0644); err != nil {
		log.Fatal(err)
	}
}

func (p *ruleProgram) groups(out *bytes.Buffer, field string, groups map[string][]Rule) {
	fmt.Fprintf(out, "%s: []uint32{\n", field)
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		rules := groups[key]
		tag := key
		if field == "blocks" {
			tag, _ = getBlockInfo(key, p.arch)
		}
		fmt.Fprintf(out, "%s:%d,\n", tag, len(p.code))
		for i, src := range rules {
			r := rulePattern{ruleProgram: p, loc: src.Loc, names: map[string]string{
				"v": "r.values[0]", "b": "r.block", "typ": "(&r.f.Config.Types)", "config": "r.f.Config", "fe": "r.f.fe",
			}, values: map[string]int{"v": 0}, next: 1}
			r.first = len(p.code)
			p.code = append(p.code, "")
			m, cond, result := src.parse()
			if field == "blocks" {
				r.block(m, cond, result)
			} else if op, ok := parseEllipsisRules(rules, p.arch); ok {
				r.emit("Retag", 0, 0, op)
			} else {
				r.counts = varCount(&RuleRewrite{Loc: r.loc, Match: m, Cond: cond})
				pos := r.match(m, 0, true)
				r.guard(cond)
				move := strings.HasPrefix(result, "@")
				if move {
					var dst string
					dst, result, _ = strings.Cut(result[1:], " ")
					r.emit("Move", 0, 0, r.expr("Block", dst))
				}
				if strings.HasPrefix(result, "{") {
					result = result[1 : len(result)-1]
				}
				r.common = make(map[string]int)
				r.result(result, pos, true, move)
			}
			r.emit("Done", 0, 0, 0)
			skip := 0
			if i+1 < len(rules) {
				skip = len(p.code) - r.first
			}
			p.code[r.first] = fmt.Sprintf("{rwTry,%d,%d,%d}", r.operands, r.check, skip)
			p.slots = max(p.slots, r.next)
			p.choices = max(p.choices, r.depth)
		}
	}
	fmt.Fprintln(out, "},")
}

func (r *rulePattern) emit(kind string, a, b int, arg any) {
	if tag, ok := arg.(string); ok {
		arg = "uint16(" + tag + ")"
	}
	r.code = append(r.code, fmt.Sprintf("{rw%s,%d,%d,%v}", kind, a, b, arg))
}

func (r *rulePattern) alloc() int {
	i := r.next
	r.next++
	return i
}

func (r *rulePattern) bind(name string, slot int) {
	if name == "" || name == "_" {
		return
	}
	if _, ok := r.names[name]; ok {
		log.Fatalf("%s: duplicate name %q", r.loc, name)
	}
	r.values[name] = slot
	r.names[name] = fmt.Sprintf("r.values[%d]", slot)
}

func (r *rulePattern) subst(text string) ast.Expr {
	x := exprf("%s", text)
	x = astutil.Apply(x, func(c *astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok {
			return true
		}
		if kv, ok := c.Parent().(*ast.KeyValueExpr); ok && kv.Key == id {
			return false
		}
		if s, ok := c.Parent().(*ast.SelectorExpr); ok && s.Sel == id {
			return false
		}
		if replacement, ok := r.names[id.Name]; ok {
			c.Replace(exprf("%s", replacement))
		}
		return false
	}, nil).(ast.Expr)
	return x
}

func (r *rulePattern) expr(kind, text string) int {
	return r.intern(kind, r.subst(text))
}

func (r *rulePattern) intern(kind string, x ast.Expr) int {
	ast.Inspect(x, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if name, ok := sel.X.(*ast.Ident); ok && name.Name != "r" {
				for _, imp := range ruleImports(r.arch) {
					if path.Base(imp) == name.Name {
						r.imports[imp] = true
					}
				}
			}
		}
		return true
	})
	var buf bytes.Buffer
	fprint(&buf, x)
	key := buf.String()
	ids := r.exprs[kind]
	if ids == nil {
		ids = map[string]int{}
		r.exprs[kind] = ids
	}
	if id, ok := ids[key]; ok {
		return id
	}
	id := len(ids)
	ids[key] = id
	return id
}

func (r *rulePattern) guard(cond string) {
	if cond != "" {
		r.emit("Test", 0, 0, r.expr("Test", cond))
	}
}

func (r *rulePattern) capture(slot int, field, name, conv string) {
	if name == "" || name == "_" {
		return
	}
	r.emit("Save"+field, slot, 0, 0)
	col := map[string]string{"Type": "types", "Int": "nums", "Aux": "aux"}[field]
	val := fmt.Sprintf("r.%s[%d]", col, slot)
	if conv != "" {
		val = conv + "(" + val + ")"
	}
	if token.IsIdentifier(name) && !predeclared[name] && r.names[name] == "" {
		r.names[name] = val
		return
	}
	check := &ast.BinaryExpr{X: exprf("%s", val), Op: token.EQL, Y: &ast.ParenExpr{X: r.subst(name)}}
	r.emit("Test", 0, 0, r.intern("Test", check))
}

func (r *rulePattern) match(pattern string, slot int, root bool) int {
	op, arch, t, n, aux, args := parseValue(pattern, r.arch, r.loc)
	if !root {
		r.emit("Op", slot, 0, "Op"+arch+op.name)
	}
	pos := 0
	if op.faultOnNilArg0 || op.faultOnNilArg1 {
		pos = slot
	}
	if op.argLength < 0 {
		if len(args) > 0 && args[len(args)-1] == "___" {
			args = args[:len(args)-1]
			if len(args) > 0 {
				r.emit("AtLeast", slot, len(args), 0)
			}
		} else {
			r.emit("Arity", slot, len(args), 0)
		}
	}
	r.capture(slot, "Type", t, "")
	r.capture(slot, "Int", n, "auxIntTo"+title(op.auxIntType()))
	r.capture(slot, "Aux", aux, "auxTo"+title(op.auxType()))
	commute := op.commutative && args[0] != args[1] && (r.counts[args[0]] != 1 || r.counts[args[1]] != 1)
	var pair [2]int
	if commute {
		for i := range pair {
			pair[i] = r.alloc()
			r.emit("Arg", pair[i], slot, i)
		}
		r.emit("Commute", pair[0], pair[1], 0)
		r.depth++
	}
	for i, arg := range args {
		if arg == "_" {
			continue
		}
		var child int
		if commute && i < 2 {
			child = pair[i]
		} else {
			child = r.alloc()
			r.emit("Arg", child, slot, i)
		}
		if prev, ok := r.values[arg]; ok {
			r.emit("Same", prev, child, 0)
			continue
		}
		if token.IsIdentifier(arg) {
			r.bind(arg, child)
			continue
		}
		name, expr := splitNameExpr(arg)
		r.bind(name, child)
		if root && op.argLength >= 0 && i < 2 && r.check == 0 && len(r.code)-r.first <= 255 {
			r.check = len(r.code) - r.first
			r.operands = 1 << i
			if commute {
				r.operands = 3
			}
		}
		if from := r.match(expr, child, false); from != 0 {
			pos = from
		}
	}
	return pos
}

func (r *rulePattern) result(text string, pos int, top, move bool) int {
	name, expr := splitNameExpr(text)
	if !strings.HasPrefix(expr, "(") {
		slot, ok := r.values[expr]
		if !ok {
			slot = r.alloc()
			r.emit("Eval", slot, 0, r.expr("Value", expr))
		}
		if top {
			r.emit("Copy", slot, 0, 0)
		}
		return slot
	}
	key := normalizeWhitespace(expr)
	if prev, ok := r.common[key]; ok {
		return prev
	}
	op, arch, t, n, aux, args := parseValue(expr, r.arch, r.loc)
	tag := "Op" + arch + op.name
	slot := 0
	if top && !move {
		r.emit("Reset", 0, 0, tag)
		if t != "" {
			r.emit("SetType", 0, 0, r.expr("Type", t))
		}
	} else {
		slot = r.alloc()
		if t == "" {
			t = typeName(op.typ)
		}
		r.emit("Type", slot, 0, r.expr("Type", t))
		r.emit("New", slot, pos, tag)
		r.bind(name, slot)
		if top {
			r.emit("Copy", slot, 0, 0)
		}
	}
	r.attributes(slot, n, aux, op.auxIntType(), op.auxType())
	operands := make([]int, len(args))
	for i, arg := range args {
		if _, term := splitNameExpr(arg); strings.HasPrefix(term, "(") {
			operands[i] = r.result(arg, pos, false, move)
		} else {
			operands[i] = -1
		}
	}
	for i, arg := range operands {
		if arg < 0 {
			operands[i] = r.result(args[i], pos, false, move)
		}
	}
	for _, arg := range operands {
		r.emit("Add", slot, arg, 0)
	}
	if r.common != nil {
		r.common[key] = slot
	}
	return slot
}

func (r *rulePattern) attributes(slot int, n, aux, nt, at string) {
	if n != "" {
		r.emit("SetInt", slot, 0, r.expr("Int", unTitle(nt)+"ToAuxInt("+n+")"))
	}
	if aux != "" {
		r.emit("SetAux", slot, 0, r.expr("Aux", unTitle(at)+"ToAux("+aux+")"))
	}
}

func (r *rulePattern) block(m, cond, result string) {
	op, _, n, aux, args := extract(m)
	_, in := getBlockInfo(op, r.arch)
	var pos, controls [2]int
	for i, arg := range args[:in.controls] {
		slot := r.alloc()
		r.emit("Control", slot, i, 0)
		pos[i] = slot
		if token.IsIdentifier(arg) {
			r.bind(arg, slot)
			continue
		}
		name, expr := splitNameExpr(arg)
		r.bind(name, slot)
		if p := r.match(expr, slot, false); p != 0 {
			pos[i] = p
		}
	}
	r.capture(0, "Int", n, "auxIntTo"+title(in.auxIntType()))
	r.capture(0, "Aux", aux, "auxTo"+title(in.auxType()))
	r.guard(cond)
	op, _, n, aux, args2 := extract(result)
	tag, out := getBlockInfo(op, r.arch)
	for i, arg := range args2[:out.controls] {
		controls[i] = r.result(arg, pos[i], false, false)
	}
	r.emit("Block", controls[0], controls[1], tag)
	r.attributes(0, n, aux, out.auxIntType(), out.auxType())
	if !slices.Equal(args[in.controls:], args2[out.controls:]) {
		r.emit("Swap", 0, 0, 0)
	}
}
