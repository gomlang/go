// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/typecheck"
	"cmd/compile/internal/types"
)

// TypedObjects runs while field selectors, literals and returns are still
// explicit. Escape analysis must see the allocations at the new sites.
func TypedObjects(funcs []*ir.Func) {
	if base.Debug.TypedIR == 0 || base.Flag.N != 0 || base.Flag.Cfg.Instrumenting {
		return
	}
	for _, fn := range funcs {
		var objects []*TypedObject
		for i, n := range fn.Body {
			as, ok := n.(*ir.AssignStmt)
			if !ok || !as.Def || as.Y == nil || as.Y.Op() != ir.OPTRLIT && as.Y.Op() != ir.ONEW {
				continue
			}
			p, ok := as.X.(*ir.Name)
			if !ok || p.Class != ir.PAUTO || p.Addrtaken() || p.IsClosureVar() || p.AutoTemp() || p.Defn != as ||
				!p.Type().IsPtr() || !p.Type().Elem().IsStruct() || p.Type().HasShape() || len(as.Y.Init()) != 0 {
				continue
			}
			obj := &TypedObject{fn: fn, def: as, at: i, name: p, typ: p.Type().Elem()}
			if obj.inputs() {
				objects = append(objects, obj)
			}
		}
		if len(objects) == 0 {
			continue
		}
		collectObjectUses(fn, objects)
		// Work in declaration order. Apply edits only after GoML has checked
		// the complete use list, including closure captures and hidden operands.
		var replacements map[ir.Node]ir.Node
		for _, o := range objects {
			if o.invalid || len(o.uses) == 0 {
				continue
			}
			if replacements == nil {
				replacements = make(map[ir.Node]ir.Node)
			}
			o.replacements = replacements
			optimizeTypedObject(o)
		}
		if len(replacements) == 0 {
			continue
		}
		var edit func(ir.Node) ir.Node
		edit = func(n ir.Node) ir.Node {
			if r := replacements[n]; r != nil {
				n = r
			}
			ir.EditChildrenWithHidden(n, edit)
			return n
		}
		for i, n := range fn.Body {
			fn.Body[i] = edit(n)
		}
	}
}

// TypedObject owns the compiler nodes referenced by the early IR's site
// numbers. None of these nodes survive in the GoML object representation.
type TypedObject struct {
	fn           *ir.Func
	def          *ir.AssignStmt
	at           int
	name         *ir.Name
	typ          *types.Type
	keys         []*ir.StructKeyExpr
	uses         []objectUse
	exits        int // number of explicit returns following the definition
	invalid      bool
	slots        []*ir.Name
	replacements map[ir.Node]ir.Node
}

type objectUse struct {
	parent ir.Node
	top    int
}

func (o *TypedObject) field(f *types.Field) int {
	for i, t := range o.typ.Fields() {
		if t == f {
			return i
		}
	}
	return -1
}

func (o *TypedObject) inputs() bool {
	if o.typ.NumFields() == 0 || o.typ.NumFields() > 8 {
		return false
	}
	for _, f := range o.typ.Fields() {
		if f.Sym == nil || f.Sym.IsBlank() {
			return false
		}
	}
	switch n := o.def.Y.(type) {
	case *ir.AddrExpr:
		lit, ok := n.X.(*ir.CompLitExpr)
		if !ok || lit.Op() != ir.OSTRUCTLIT || lit.Type() != o.typ || lit.Prealloc != nil || n.Prealloc != nil || len(lit.Init()) != 0 {
			return false
		}
		for _, entry := range lit.List {
			k, ok := entry.(*ir.StructKeyExpr)
			if !ok || o.field(k.Field) < 0 || len(k.Init()) != 0 {
				return false
			}
			o.keys = append(o.keys, k)
		}
	case *ir.UnaryExpr:
		if n.X == nil || n.X.Op() != ir.OTYPE {
			return false
		}
	default:
		return false
	}
	return true
}

// Inspect every occurrence of a candidate exactly once. In particular,
// taking the address of a field must never turn into &scalarTemp.
func collectObjectUses(fn *ir.Func, objects []*TypedObject) {
	byName := make(map[*ir.Name]*TypedObject, len(objects))
	for _, o := range objects {
		byName[o.name] = o
	}
	var parent ir.Node
	var top, returns int
	var address bool
	var visit func(ir.Node) bool
	visit = func(n ir.Node) bool {
		switch v := n.(type) {
		case *ir.Name:
			if o := byName[v]; o != nil && parent != o.def && (parent == nil || parent.Op() != ir.ODCL) {
				if address || top <= o.at || parent == nil {
					o.invalid = true
				}
				o.uses = append(o.uses, objectUse{parent, top})
			}
			return false
		case *ir.ReturnStmt:
			returns++
		case *ir.ClosureExpr:
			for _, cv := range v.Func.ClosureVars {
				if o := byName[cv.Canonical()]; o != nil {
					o.invalid = true
				}
			}
		}
		prev, addr := parent, address
		parent = n
		address = address || n.Op() == ir.OADDR
		ir.DoChildrenWithHidden(n, visit)
		parent, address = prev, addr
		return false
	}
	next := 0
	for i, n := range fn.Body {
		top = i
		visit(n)
		if next < len(objects) && objects[next].at == i {
			objects[next].exits = returns
			next++
		}
	}
	for _, o := range objects {
		o.exits = returns - o.exits
	}
}

func (o *TypedObject) ObjectType() *types.Type     { return o.typ }
func (o *TypedObject) FieldType(i int) *types.Type { return o.typ.Field(i).Type }
func (o *TypedObject) Counts() (int, int)          { return len(o.uses), o.exits }

// UseInfo returns a typed field number, a direct return result number,
// or the enclosing top-level statement of a global store. Unrecognized
// uses have no valid index.
func (o *TypedObject) UseInfo(i int) (ir.Op, int, *types.Type) {
	u := o.uses[i]
	switch n := u.parent.(type) {
	case *ir.SelectorExpr:
		if n.Op() == ir.ODOTPTR && n.X == o.name && len(n.Init()) == 0 && n.Prealloc == nil {
			return n.Op(), o.field(n.Selection), n.Type()
		}
	case *ir.ReturnStmt:
		slot := -1
		for j, x := range n.Results {
			if x == o.name {
				if slot != -1 {
					return n.Op(), -1, nil
				}
				slot = j
			}
		}
		return n.Op(), slot, o.typ
	case *ir.AssignStmt:
		if dst, ok := n.X.(*ir.Name); ok && n.Y == o.name && dst.Class == ir.PEXTERN && len(n.Init()) == 0 {
			return n.Op(), u.top, o.typ
		}
	}
	return u.parent.Op(), -1, nil
}

func (o *TypedObject) Body() []ir.Node { return o.fn.Body }

func (o *TypedObject) AtUse(site int, n ir.Node) bool { return o.uses[site].parent == n }

func (o *TypedObject) OwnField(n ir.Node) bool { return n.(*ir.SelectorExpr).X == o.name }

func (o *TypedObject) PlainLocal(n ir.Node) bool {
	v := n.(*ir.Name)
	return v != o.name && (v.Class == ir.PAUTO || v.Class == ir.PPARAM) && !v.Addrtaken() && !v.IsClosureVar()
}

// StartFields splits the initializer at its original position. Assign
// explicit fields together in source order so order and walk still see
// all the original argument evaluations. Omitted fields start at zero.
func (o *TypedObject) StartFields() {
	pos := o.def.Pos()
	var init ir.Nodes
	for _, f := range o.typ.Fields() {
		t := typecheck.TempAt(pos, o.fn, f.Type)
		o.slots = append(o.slots, t)
		init = append(init, ir.NewDecl(pos, ir.ODCL, t))
	}
	var lhs, rhs ir.Nodes
	var set uint
	for _, k := range o.keys {
		i := o.field(k.Field)
		lhs = append(lhs, o.slots[i])
		rhs = append(rhs, k.Value)
		set |= 1 << i
	}
	for i, t := range o.slots {
		if set&(1<<i) == 0 {
			as := ir.NewAssignStmt(pos, t, nil)
			as.SetTypecheck(1)
			init = append(init, as)
		}
	}
	if len(lhs) > 0 {
		as := ir.NewAssignListStmt(pos, ir.OAS2, lhs, rhs)
		as.SetTypecheck(1)
		init = append(init, as)
	}
	block := ir.NewBlockStmt(pos, init)
	block.SetInit(o.def.Init())
	block.SetTypecheck(1)
	o.name.Defn = nil
	o.replacements[o.def] = block
}

func (o *TypedObject) UseField(site, index int) {
	o.replacements[o.uses[site].parent] = o.slots[index]
}

func (o *TypedObject) Materialize(site, index int) {
	n := o.uses[site].parent
	pos := n.Pos()
	var entries ir.Nodes
	for i, t := range o.slots {
		entries = append(entries, ir.NewStructKeyExpr(pos, o.typ.Field(i), t))
	}
	lit := ir.NewCompLitExpr(pos, ir.OSTRUCTLIT, o.typ, entries)
	lit.SetTypecheck(1)
	value := ir.NewAddrExpr(pos, lit)
	switch n := n.(type) {
	case *ir.ReturnStmt:
		n.Results[index] = value
	case *ir.AssignStmt:
		n.Y = value
	default:
		base.FatalfAt(pos, "invalid typed object materialization")
	}
}
