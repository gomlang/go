// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"go/constant"
	"slices"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
)

// The GoML frontend uses these accessors for fields of opaque Go types.
func typedInitializers(n ir.Node) []ir.Node { return n.Init() }

func TypedList(n ir.Node) []ir.Node {
	if n.Op() == ir.OBLOCK {
		return n.(*ir.BlockStmt).List
	}
	if c, ok := n.(*ir.CallExpr); ok {
		return c.Args
	}
	return n.(*ir.ReturnStmt).Results
}

func TypedDecl(n ir.Node) *ir.Name { return n.(*ir.Decl).X }

func TypedLabel(n ir.Node) *types.Sym {
	if l, ok := n.(*ir.LabelStmt); ok {
		return l.Label
	}
	return n.(*ir.BranchStmt).Label
}

func CompiledCases(n ir.Node) (*types.Sym, []ir.Node) {
	if sw, ok := n.(*ir.SwitchStmt); ok {
		return sw.Label, sw.Compiled
	}
	sel := n.(*ir.SelectStmt)
	return sel.Label, sel.Compiled
}

func TypedMissing(n ir.Node) bool { return n == nil }

// WriteFlags records the decisions that require comparing the original
// operands. The typed backend never needs to walk those trees again.
type WriteFlags struct {
	valueType                       *types.Type
	deref, mayOverlap, appendToSelf bool
	skip                            skipMask
}

func (flags WriteFlags) InPlace(pos src.XPos, promoted bool) bool {
	if !flags.appendToSelf {
		return false
	}
	// If the slice can be SSA'd, it'll be on the stack,
	// so there will be no write barriers,
	// so there's no need to attempt to prevent them.
	if promoted {
		if base.Debug.Append > 0 { // replicating old diagnostic message
			base.WarnfAt(pos, "append: len-only update (in local slice)")
		}
		return false
	}
	if base.Debug.Append > 0 {
		base.WarnfAt(pos, "append: len-only update")
	}

	return true
}

// TypedAssignment is shared with the original backend. A nil destination
// means evaluate only for effects. A nil source denotes zero initialization.
func TypedAssignment(node ir.Node) (dst, rhs ir.Node, flags WriteFlags) {
	n := node.(*ir.AssignStmt)
	if n.X == n.Y && n.X.Op() == ir.ONAME {
		// An x=x copy can make the source appear dead before VARDEF (#14904).
		return nil, nil, flags
	}
	// mayOverlap keeps track of whether the LHS and RHS might
	// refer to partially overlapping memory. Partial overlapping can
	// only happen for arrays, see the comment in moveWhichMayOverlap.
	//
	// If both sides of the assignment are not dereferences, then partial
	// overlap can't happen. Partial overlap can only occur only when the
	// arrays referenced are strictly smaller parts of the same base array.
	// If one side of the assignment is a full array, then partial overlap
	// can't happen. (The arrays are either disjoint or identical.)
	ny := peelConvNop(n.Y)
	mayOverlap := n.X.Op() == ir.ODEREF && (n.Y != nil && ny.Op() == ir.ODEREF)
	if ny != nil && ny.Op() == ir.ODEREF {
		p := peelConvNop(ny.(*ir.StarExpr).X)
		if p.Op() == ir.OSPTR && p.(*ir.UnaryExpr).X.Type().IsString() {
			// Pointer fields of strings point to unmodifiable memory.
			// That memory can't overlap with the memory being written.
			mayOverlap = false
		}
	}

	rhs = n.Y
	if rhs != nil {
		switch rhs.Op() {
		case ir.OSTRUCTLIT, ir.OARRAYLIT, ir.OSLICELIT:
			TypedZero(rhs)
			rhs = nil
		case ir.OAPPEND:
			flags.appendToSelf = base.Flag.N == 0 && ir.SameSafeExpr(n.X, rhs.(*ir.CallExpr).Args[0])
		}
	}
	if ir.IsBlank(n.X) {
		return nil, rhs, flags
	}
	t := n.X.Type()
	if n.Y != nil {
		t = n.Y.Type()
	}
	flags.valueType = t
	flags.deref = !ssa.CanSSA(t)
	flags.mayOverlap = mayOverlap
	var skip skipMask
	if rhs != nil && (rhs.Op() == ir.OSLICE || rhs.Op() == ir.OSLICE3 || rhs.Op() == ir.OSLICESTR) && ir.SameSafeExpr(rhs.(*ir.SliceExpr).X, n.X) {
		// We're assigning a slicing operation back to its source.
		// Don't write back fields we aren't changing. See issue #14855.
		rhs := rhs.(*ir.SliceExpr)
		i, j, k := rhs.Low, rhs.High, rhs.Max
		if i != nil && (i.Op() == ir.OLITERAL && i.Val().Kind() == constant.Int && ir.Int64Val(i) == 0) {
			// [0:...] is the same as [:...]
			i = nil
		}
		// TODO: detect defaults for len/cap also.
		// Currently doesn't really work because (*p)[:len(*p)] appears here as:
		//    tmp = len(*p)
		//    (*p)[:tmp]
		// if j != nil && (j.Op == OLEN && SameSafeExpr(j.Left, n.Left)) {
		//      j = nil
		// }
		// if k != nil && (k.Op == OCAP && SameSafeExpr(k.Left, n.Left)) {
		//      k = nil
		// }
		if i == nil {
			skip |= skipPtr
			if j == nil {
				skip |= skipLen
			}
			if k == nil {
				skip |= skipCap
			}
		}
	}

	flags.skip = skip
	return n.X, rhs, flags
}

func TypedIf(n ir.Node) (ir.Node, []ir.Node, []ir.Node, int8) {
	i := n.(*ir.IfStmt)
	var likely int8
	if i.Likely {
		likely = 1
	}
	return i.Cond, i.Body, i.Else, likely
}

func TypedLoop(n ir.Node) (*types.Sym, ir.Node, []ir.Node, ir.Node) {
	f := n.(*ir.ForStmt)
	base.Assert(!f.DistinctVars)
	return f.Label, f.Cond, f.Body, f.Post
}

func TypedOperand(n ir.Node) ir.Node {
	switch x := n.(type) {
	case *ir.ConvExpr:
		return x.X
	case *ir.AddrExpr:
		return x.X
	case *ir.StarExpr:
		return x.X
	case *ir.TailCallStmt:
		return x.Call
	case *ir.UnaryExpr:
		if n.Op() == ir.ONEW {
			if d, ok := x.X.(*ir.DynamicType); ok {
				return d.RType
			}
			return nil
		}
		return x.X
	}
	base.FatalfAt(n.Pos(), "invalid unary operand %v", n.Op())
	return nil
}

func TypedOperands(n ir.Node) (ir.Node, ir.Node) {
	switch x := n.(type) {
	case *ir.LogicalExpr:
		return x.X, x.Y
	case *ir.IndexExpr:
		return x.X, x.Index
	}
	x := n.(*ir.BinaryExpr)
	return x.X, x.Y
}

// ASTIDs is owned by one invocation of the frontend. The map preserves
// identity for shared slice operands while the AST is being translated.
// Neither the map nor its keys are stored in the resulting typed function.
type ASTIDs struct {
	next   ValueID
	stores map[ir.Node]StorageID
}

func NewASTIDs() *ASTIDs { return new(ASTIDs) }

func (ids *ASTIDs) FreshValue() ValueID {
	ids.next++
	return ids.next
}

func (ids *ASTIDs) StorageInfo(n ir.Node) StorageInfo {
	if ids.stores == nil {
		ids.stores = make(map[ir.Node]StorageID)
	}
	id := ids.stores[n]
	if id == 0 {
		id = StorageID(len(ids.stores) + 1)
		ids.stores[n] = id
	}
	name, _ := n.(*ir.Name)
	return StorageInfo{id, n.Pos(), n.Type(), name}
}

// Storage describes a place without retaining its operand tree. root is the
// variable to test for SSA promotion. clobber is set for whole-variable writes.
type Storage struct {
	root, clobber                      *ir.Name
	addressable, headerData, temporary bool
}

func TypedStorage(n ir.Node) Storage {
	root, _ := ssaBase(n).(*ir.Name)
	clobber, _ := clobberBase(n).(*ir.Name)
	return Storage{root, clobber, ir.IsAddressable(n), ir.IsReflectHeaderDataField(n), ir.IsAutoTmp(n)}
}

func TypedPair(n ir.Node) (ir.Node, ir.Node, ir.Node) {
	a := n.(*ir.AssignListStmt)
	return a.Lhs[0], a.Lhs[1], a.Rhs[0]
}

func TypedCall(n ir.Node) (*types.Type, ir.Node, []ir.Node, bool, bool, int64, *types.Sym) {
	c := n.(*ir.CallExpr)
	signature := c.Fun.Type()
	if c.Op() == ir.OCALLINTER {
		sel := c.Fun.(*ir.SelectorExpr)
		return signature, sel.X, c.Args, false, false, sel.Offset(), sel.Sel
	}
	intrinsic := ir.IsIntrinsicCall(c)
	if c.Fun.Op() == ir.OMETHEXPR && intrinsic {
		return signature, ir.MethodExprName(c.Fun), c.Args, true, true, 0, nil
	}
	fn, ok := c.Fun.(*ir.Name)
	return signature, c.Fun, c.Args, ok && fn.Class == ir.PFUNC, intrinsic, 0, nil
}

func TypedKeepAlive(n ir.Node) []*ir.Name {
	return slices.Clone(n.(*ir.CallExpr).KeepAlive)
}

func TypedAsync(n ir.Node) (ir.Node, bool, ir.Node) {
	d := n.(*ir.GoDeferStmt)
	return d.Call, d.Esc() == ir.EscNever, d.DeferAt
}

func TypedNumber(n ir.Node) int64 {
	if x, ok := n.(*ir.InlineMarkStmt); ok {
		return x.Index
	}
	return n.(*ir.ResultExpr).Index
}

func TypedTable(n ir.Node) (ir.Node, []constant.Value, []*types.Sym) {
	t := n.(*ir.JumpTableStmt)
	return t.Idx, slices.Clone(t.Cases), slices.Clone(t.Targets)
}

func TypedSwitch(n ir.Node) (ir.Node, ir.Node, *ir.Name, *ir.Name, *obj.LSym) {
	sw := n.(*ir.InterfaceSwitchStmt)
	return sw.RuntimeType, sw.Hash, sw.Case.(*ir.Name), sw.Itab.(*ir.Name), sw.Descriptor
}

func TypedGlobal(n ir.Node) (*obj.LSym, int64) {
	g := n.(*ir.LinksymOffsetExpr)
	return g.Linksym, g.Offset_
}

func TypedField(n ir.Node) (ir.Node, int, int64) {
	f := n.(*ir.SelectorExpr)
	idx := -1
	if f.Op() == ir.ODOT && isStructNotSIMD(f.X.Type()) {
		idx = fieldIdx(f)
	}
	return f.X, idx, f.Offset()
}

func TypedBounded(n ir.Node) bool {
	switch v := n.(type) {
	case *ir.StarExpr:
		return v.Bounded() || v.X.NonNil()
	case *ir.SelectorExpr:
		return v.Bounded() || v.X.NonNil()
	}
	return n.(interface{ Bounded() bool }).Bounded()
}

func TypedConversion(n ir.Node) (ir.Node, ir.Node, ir.Node) {
	c := n.(*ir.ConvExpr)
	return c.X, c.ElemRType, c.ElemElemRType
}

func TypedAssertion(n ir.Node) (ir.Node, ir.Node, *obj.LSym, bool) {
	a := n.(*ir.TypeAssertExpr)
	return a.X, a.ITab, a.Descriptor, a.UseNilPanic
}

func TypedDynamicAssertion(n ir.Node) (ir.Node, ir.Node, ir.Node, ir.Node) {
	a := n.(*ir.DynamicTypeAssertExpr)
	return a.X, a.SrcRType, a.RType, a.ITab
}

func TypedSlice(n ir.Node) (ir.Node, ir.Node, ir.Node, ir.Node, bool) {
	s := n.(*ir.SliceExpr)
	check := s.Op() == ir.OSLICE3ARR && s.X.Op() == ir.OCONVNOP && s.X.(*ir.ConvExpr).X.Type().IsUnsafePtr()
	return s.X, s.Low, s.High, s.Max, check
}

func TypedHeader(n ir.Node) (ir.Node, ir.Node, ir.Node) {
	if h, ok := n.(*ir.SliceHeaderExpr); ok {
		return h.Ptr, h.Len, h.Cap
	}
	h := n.(*ir.StringHeaderExpr)
	return h.Ptr, h.Len, nil
}

func (ids *ASTIDs) appendInfo(c *ir.CallExpr) AppendInfo {
	return AppendInfo{ids.StorageInfo(c.Args[0]), c.Pos(), c.Type(), c.Esc() != ir.EscNone, c.UseBuf, c.AppendNoAlias}
}

func (ids *ASTIDs) AppendParts(n ir.Node) (AppendInfo, ir.Node, ir.Node, []ir.Node) {
	c := n.(*ir.CallExpr)
	return ids.appendInfo(c), c.Args[0], c.Fun, c.Args[1:]
}

func TypedMove(n ir.Node) (bool, ir.Node, ir.Node) {
	m := n.(*ir.MoveToHeapExpr)
	return m.PreserveCapacity, m.Slice, m.RType
}

func TypedZero(n ir.Node) {
	if !ir.IsZero(n) {
		base.FatalfAt(n.Pos(), "nonzero composite literal after walk: %v", n)
	}
}

func TypedUnsupported(n ir.Node, context string) {
	base.FatalfAt(n.Pos(), "typed IR: unsupported %s %v", context, n.Op())
}

func TypedFunctionType(t *types.Type) bool { return t != nil && t.Kind() == types.TFUNC }
func TypedBlank(n *ir.Name) bool           { return ir.IsBlank(n) }

// TypedChildren exposes only captured closures owned by this function.
// gc prepares the entire closure tree before scheduling the parent, and
// schedules its children only after the parent has finished. In particular
// a function obtained from an arbitrary function value is not safe to read.
func TypedChildren(owner *ir.Name) []*ir.Name {
	fn := owner.Func
	if fn == nil || fn.Nname != owner || base.Flag.N != 0 || base.Flag.Cfg.Instrumenting || fn.HasDefer() {
		return nil
	}
	var children []*ir.Name
	for _, child := range fn.Closures {
		if child.ClosureParent != fn || !child.IsClosure() || child.OClosure.Esc() != ir.EscNone ||
			child.HasDefer() || child.Pragma != 0 || len(child.Closures) != 0 ||
			child.Type().NumResults() != 1 || child.Type().IsVariadic() {
			continue
		}
		children = append(children, child.Nname)
	}
	return children
}

func TypedChildBody(n *ir.Name) ([]*ir.Name, []*ir.Name, []ir.Node) {
	return n.Func.Dcl, n.Func.ClosureVars, n.Func.Body
}

func TypedScalarLocal(n *ir.Name) bool {
	return (n.Class == ir.PPARAM || n.Class == ir.PPARAMOUT || n.Class == ir.PAUTO) &&
		n.OnStack() && !n.Addrtaken() && !n.IsClosureVar()
}
