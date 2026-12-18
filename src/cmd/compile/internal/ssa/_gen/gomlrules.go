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
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

type ruleSource struct {
	arch           arch
	suffix         string
	values, blocks map[string][]Rule
}

type ruleCompiler struct {
	tags     map[string]int
	imports  map[string]bool
	exprs    map[string]map[string]int
	slots    int
	matchers map[string]string
	bodies   bytes.Buffer
}

type ruleProgram struct {
	*ruleCompiler
	*ruleSource
}

type rulePattern struct {
	*ruleProgram
	loc          string
	names        map[string]string
	values       map[string]int
	common       map[string]int
	counts       map[string]int
	next, depth  int
	isBlock      bool
	body         strings.Builder
	params, args []string
}

func genGoMLRules(sets [][3]*ruleSource, tags map[string]int) {
	c := &ruleCompiler{tags: tags, imports: make(map[string]bool), exprs: make(map[string]map[string]int), matchers: make(map[string]string)}
	var out, funcs, lookup bytes.Buffer
	fmt.Fprintln(&out, "// Code generated from _gen/*.rules using 'go generate'; DO NOT EDIT.")
	fmt.Fprintln(&out, "package ssa")
	fmt.Fprintln(&lookup, "// Code generated from _gen/*.rules using 'go generate'; DO NOT EDIT.")
	fmt.Fprintln(&lookup, "package ir;")
	fmt.Fprintln(&lookup, "\nfn rw_select(h: Host, key: string) -> Option[Rules] {\n    match key {")
	for _, group := range sets {
		for _, src := range group {
			if src == nil {
				continue
			}
			name := src.arch.name + src.suffix
			p := ruleProgram{c, src}
			values := p.groups(&funcs, name, "values", src.values)
			blocks := p.groups(&funcs, name, "blocks", src.blocks)
			fmt.Fprintf(&lookup, "        %q => Some(rw_make(h, %s, %s)),\n", name, values, blocks)
		}
	}
	fmt.Fprintln(&lookup, "        _ => None,\n    }\n}")
	lookup.Write(funcs.Bytes())
	lookup.Write(c.bodies.Bytes())
	if err := os.MkdirAll(outFile("_goml/ir"), 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(outFile("_goml/ir/rules_generated.goml"), lookup.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}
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
	fmt.Fprintf(&out, "const goMLRuleSlots = %d\n", c.slots)
	out.Write(adapters.Bytes())
	data, err := format.Source(out.Bytes())
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(outFile("goml_rules_generated.go"), data, 0644); err != nil {
		log.Fatal(err)
	}
}

func (c *ruleCompiler) tag(name string) string {
	n, ok := c.tags[name]
	if !ok {
		log.Fatalf("missing SSA tag for %s", name)
	}
	return strconv.Itoa(n)
}

func (p *ruleProgram) groups(out *bytes.Buffer, name, field string, groups map[string][]Rule) string {
	if len(groups) == 0 {
		return "rw_no_match"
	}
	fn := "rw_" + strings.ToLower(name) + "_" + field
	fmt.Fprintf(out, "\nfn %s(r: RuleFrame, op: isize) -> bool {\n    match op {\n", fn)
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		rules := groups[key]
		block := field == "blocks"
		tag := key
		if block {
			tag, _ = getBlockInfo(key, p.arch)
		}
		tag = p.tag(tag)
		var calls []string
		op := ""
		if !block {
			op, _ = parseEllipsisRules(rules, p.arch)
		}
		if op != "" {
			calls = append(calls, "rw_change_op(r, "+p.tag(op)+")")
		} else {
			for _, src := range rules {
				r := rulePattern{ruleProgram: p, loc: src.Loc, names: map[string]string{
					"v": "r.values[0]", "b": "r.block", "typ": "(&r.f.Config.Types)", "config": "r.f.Config", "fe": "r.f.fe",
				}, values: map[string]int{"v": 0}, next: 1, isBlock: block}
				calls = append(calls, r.compile(src))
				p.slots = max(p.slots, r.next)
			}
		}
		if len(calls) == 1 {
			fmt.Fprintf(out, "        %s => %s,\n", tag, calls[0])
		} else {
			fmt.Fprintf(out, "        %s => {\n", tag)
			for _, call := range calls[:len(calls)-1] {
				fmt.Fprintf(out, "            if %s {\n                return true\n            }\n", call)
			}
			fmt.Fprintf(out, "            %s\n        },\n", calls[len(calls)-1])
		}
	}
	fmt.Fprintln(out, "        _ => false,\n    }\n}")
	return fn
}

func (r *rulePattern) compile(src Rule) string {
	m, cond, result := src.parse()
	if r.arch.name == "generic" && cond == "" {
		if call := nativeRules[normalizeWhitespace(m+" => "+result)]; call != "" {
			return call
		}
	}
	if r.isBlock {
		r.block(m, cond, result)
	} else {
		r.counts = varCount(&RuleRewrite{Loc: r.loc, Match: m, Cond: cond})
		pos := r.match(m, 0, true)
		r.guard(cond)
		move := strings.HasPrefix(result, "@")
		if move {
			var dst string
			dst, result, _ = strings.Cut(result[1:], " ")
			r.line("r.block = %s;", r.expr("Block", dst))
		}
		if strings.HasPrefix(result, "{") {
			result = result[1 : len(result)-1]
		}
		r.common = make(map[string]int)
		r.result(result, pos, true, move)
	}
	if r.depth != 0 {
		r.line("return true")
		for r.depth > 0 {
			r.depth--
			r.line("}")
		}
		r.line("false")
	} else {
		r.line("true")
	}
	body := r.body.String()
	if strings.Contains(body, "s[") {
		body = "    let s = r.ruleValues();\n" + body
	}
	params := strings.Join(append([]string{"r: RuleFrame"}, r.params...), ", ")
	key := params + "\n" + body
	fn := r.matchers[key]
	if fn == "" {
		fn = fmt.Sprintf("rw_pattern_%d", len(r.matchers))
		r.matchers[key] = fn
		fmt.Fprintf(&r.bodies, "\nfn %s(%s) -> bool {\n%s}\n", fn, params, body)
	}
	return fn + "(" + strings.Join(append([]string{"r"}, r.args...), ", ") + ")"
}

func (r *rulePattern) param(typ, arg string) string {
	id := fmt.Sprintf("p%d", len(r.params))
	r.params = append(r.params, id+": "+typ)
	r.args = append(r.args, arg)
	return id
}

func (r *rulePattern) line(format string, args ...any) {
	r.body.WriteString(strings.Repeat("    ", 1+r.depth))
	fmt.Fprintf(&r.body, format+"\n", args...)
}

func (r *rulePattern) reject(format string, args ...any) {
	r.line("if "+format+" {", args...)
	if r.depth != 0 {
		r.line("    continue")
	} else {
		r.line("    return false")
	}
	r.line("}")
}

func (r *rulePattern) node(slot int) string {
	if slot == 0 && r.isBlock {
		return "r.block"
	}
	return fmt.Sprintf("s[%d]", slot)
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

func (r *rulePattern) expr(kind, text string) string {
	return r.intern(kind, r.subst(text))
}

func (r *rulePattern) intern(kind string, x ast.Expr) string {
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
	id, ok := ids[key]
	if !ok {
		id = len(ids)
		ids[key] = id
	}
	return "r.rule" + kind + "(" + r.param("u16", fmt.Sprint(id)) + ")"
}

func (r *rulePattern) guard(cond string) {
	if cond != "" {
		r.reject("!%s", r.expr("Test", cond))
	}
}

func (r *rulePattern) capture(slot int, field, name, conv string) {
	if name == "" || name == "_" {
		return
	}
	src := map[string]string{"Type": "Type", "Int": "AuxInt", "Aux": "Aux"}[field]
	store := map[string]string{"Type": "ruleTypes", "Int": "ruleNums", "Aux": "ruleAuxes"}[field]
	r.line("r.%s()[%d] = %s.%s;", store, slot, r.node(slot), src)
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
	r.reject("!%s", r.intern("Test", check))
}

func (r *rulePattern) match(pattern string, slot int, root bool) int {
	op, arch, t, n, aux, args := parseValue(pattern, r.arch, r.loc)
	if !root {
		r.reject("s[%d].Op != %s", slot, r.param("LiveOp", r.tag("Op"+arch+op.name)))
	}
	pos := 0
	if op.faultOnNilArg0 || op.faultOnNilArg1 {
		pos = slot
	}
	if op.argLength < 0 {
		if len(args) > 0 && args[len(args)-1] == "___" {
			args = args[:len(args)-1]
			if len(args) > 0 {
				r.reject("s[%d].Args.len() < %d", slot, len(args))
			}
		} else {
			r.reject("s[%d].Args.len() != %d", slot, len(args))
		}
	}
	r.capture(slot, "Type", t, "")
	r.capture(slot, "Int", n, "auxIntTo"+title(op.auxIntType()))
	r.capture(slot, "Aux", aux, "auxTo"+title(op.auxType()))
	commute := op.commutative && args[0] != args[1] && (r.counts[args[0]] != 1 || r.counts[args[1]] != 1)
	var pair [2]int
	if commute {
		pair = [2]int{r.alloc(), r.alloc()}
		index := fmt.Sprintf("i%d", r.depth)
		r.line("for %s in 0..2 {", index)
		r.depth++
		r.line("s[%d] = s[%d].Args[%s];", pair[0], slot, index)
		r.line("s[%d] = s[%d].Args[1 - %s];", pair[1], slot, index)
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
			r.line("s[%d] = s[%d].Args[%d];", child, slot, i)
		}
		if prev, ok := r.values[arg]; ok {
			r.reject("!rw_same(s[%d], s[%d])", prev, child)
			continue
		}
		if token.IsIdentifier(arg) {
			r.bind(arg, child)
			continue
		}
		name, expr := splitNameExpr(arg)
		r.bind(name, child)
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
			r.line("s[%d] = %s;", slot, r.expr("Value", expr))
		}
		if top {
			r.line("place_copy_of(s[0], s[%d]);", slot)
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
		r.line("rw_result_reset(s[0], %s);", r.param("LiveOp", r.tag(tag)))
		if t != "" {
			r.line("rw_result_type(s[0], %s);", r.expr("Type", t))
		}
	} else {
		slot = r.alloc()
		if t == "" {
			t = typeName(op.typ)
		}
		r.line("s[%d] = r.block.NewValue0(%s.Pos, %s, %s);", slot, r.node(pos), r.param("LiveOp", r.tag(tag)), r.expr("Type", t))
		r.bind(name, slot)
		if top {
			r.line("place_copy_of(s[0], s[%d]);", slot)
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
		r.line("rw_add_arg(s[%d], s[%d]);", slot, arg)
	}
	if r.common != nil {
		r.common[key] = slot
	}
	return slot
}

func (r *rulePattern) attributes(slot int, n, aux, nt, at string) {
	if n != "" {
		value := r.expr("Int", unTitle(nt)+"ToAuxInt("+n+")")
		if slot == 0 && r.isBlock {
			r.line("r.block.AuxInt = %s;", value)
		} else {
			r.line("rw_result_int(s[%d], %s);", slot, value)
		}
	}
	if aux != "" {
		value := r.expr("Aux", unTitle(at)+"ToAux("+aux+")")
		if slot == 0 && r.isBlock {
			r.line("r.block.Aux = %s;", value)
		} else {
			r.line("rw_result_aux(s[%d], %s);", slot, value)
		}
	}
}

func (r *rulePattern) block(m, cond, result string) {
	op, _, n, aux, args := extract(m)
	_, in := getBlockInfo(op, r.arch)
	var pos, controls [2]int
	for i, arg := range args[:in.controls] {
		slot := r.alloc()
		r.line("s[%d] = r.block.ControlValues()[%d];", slot, i)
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
	kind := r.param("LiveBlockKind", r.tag(tag))
	switch out.controls {
	case 0:
		r.line("r.block.Reset(%s);", kind)
	case 1:
		r.line("r.block.resetWithControl(%s, s[%d]);", kind, controls[0])
	case 2:
		r.line("r.block.resetWithControl2(%s, s[%d], s[%d]);", kind, controls[0], controls[1])
	}
	r.attributes(0, n, aux, out.auxIntType(), out.auxType())
	if !slices.Equal(args[in.controls:], args2[out.controls:]) {
		r.line("r.block.swapSuccessors();")
	}
}

var nativeRules = func() map[string]string {
	rules := map[string]string{
		"(If (Not cond) yes no) => (If cond no yes)": "rw_invert_branch(r)",
	}
	for _, width := range []string{"8", "16", "32", "64"} {
		define := func(pattern, action string) {
			key := strings.ReplaceAll(pattern, "#", width)
			rules[key] = "rw_word(r, W" + width + ", " + action + ")"
		}
		for op, symbol := range map[string]string{"Add": "+", "Sub": "-", "Mul": "*", "And": "&", "Or": "|", "Xor": "^"} {
			define("("+op+"# (Const# [c]) (Const# [d])) => (Const# [c"+symbol+"d])", "FoldBinary(Int"+op+")")
		}
		define("(Neg# (Const# [c])) => (Const# [-c])", "FoldNegation")
		define("(Com# (Const# [c])) => (Const# [^c])", "FoldComplement")
		define("(Add# <t> (Mul# x y) (Mul# x z)) => (Mul# x (Add# <t> y z))", "FactorProducts")
		define("(Mul# (Const# [1]) x) => x", "IdentityWord(1)")
		define("(Add# (Const# [0]) x) => x", "IdentityWord(0)")
		define("(And# (Const# [-1]) x) => x", "IdentityWord(-1)")
		define("(Or# (Const# [0]) x) => x", "IdentityWord(0)")
		define("(Xor# (Const# [0]) x) => x", "IdentityWord(0)")
		define("(Mul# (Const# [0]) _) => (Const# [0])", "AbsorbWord(0)")
		define("(And# (Const# [0]) _) => (Const# [0])", "AbsorbWord(0)")
		define("(Or# (Const# [-1]) _) => (Const# [-1])", "AbsorbWord(-1)")
		define("(Sub# x x) => (Const# [0])", "SelfZero")
		define("(Xor# x x) => (Const# [0])", "SelfZero")
		define("(And# x x) => x", "SelfIdentity")
		define("(Or# x x) => x", "SelfIdentity")
	}
	return rules
}()
