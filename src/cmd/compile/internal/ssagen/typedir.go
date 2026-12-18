// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"bytes"
	"fmt"
	"go/constant"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
)

//go:generate goml bind-go --project _typedir --in-package
//go:generate goml export-go --in-package _typedir

// typedBody translates the entire walked body before emitting any of its SSA.
func (s *state) typedBody(emit TypedBody) {
	var out *bytes.Buffer
	if s.f.PrintOrHtmlSSA || base.Debug.TypedIR >= 2 {
		out = new(bytes.Buffer)
		fmt.Fprintf(out, "typed IR for %s %v\n", s.f.Name, s.curfn.Type())
	}
	emit(s, out)
	if out != nil {
		if s.f.PrintOrHtmlSSA && ssaDumpStdout || base.Debug.TypedIR >= 2 {
			fmt.Print(out.String())
		}
		s.f.HTMLWriter.WriteAST("typedIR", out)
	}
}

// TypedLocal reports whether assignments to n are visible as explicit
// stores in the current function. Exclude globals and indirect writes.
func TypedLocal(n *ir.Name) bool {
	return n.Class == ir.PAUTO && n.OnStack() && !n.Addrtaken() && !n.IsClosureVar()
}

func TypedSameName(a, b *ir.Name) bool { return a == b }

func TypedCanSink() bool { return !base.Flag.Cfg.Instrumenting }

func TypedSliceInput(n *ir.Name) bool {
	return !base.Flag.Cfg.Instrumenting && (n.Class == ir.PPARAM || n.Class == ir.PAUTO) &&
		n.OnStack() && !n.Addrtaken() && !n.IsClosureVar() && !n.AutoTemp() &&
		n.Type().IsSlice() && n.Type().Elem().IsInteger()
}

// TypedRuntimeName identifies compiler-generated runtime calls by symbol
// identity, including the runtime package.
func TypedRuntimeName(n *ir.Name) string {
	if sym := n.Sym(); sym != nil && sym.Pkg == ir.Pkgs.Runtime {
		return sym.Name
	}
	return ""
}

// Split and its inlined implementation are the only accepted producers.
// Use symbol identity so a same-named function in another package cannot match.
func TypedSplitName(n *ir.Name) string {
	if sym := n.Sym(); !base.Flag.Cfg.Instrumenting && sym != nil && sym.Pkg != nil && sym.Pkg.Path == "strings" {
		return sym.Name
	}
	return ""
}

func TypedSameLabel(a, b *types.Sym) bool { return a == b }

// IndexByte uses the same search primitive as strings.IndexByte. The
// original call to strings.Split already requires internal/bytealg.
func (s *TypedBuilder) IndexByte(x *ssa.Value, sep constant.Value) *ssa.Value {
	c := s.constInt8(types.Types[types.TUINT8], int8(constant.StringVal(sep)[0]))
	fn := base.Ctxt.LookupABI("internal/bytealg.IndexByteString", obj.ABIInternal)
	return s.rtcall(fn, true, []*types.Type{types.Types[types.TINT]}, x, c)[0]
}

// SplitCount is len(strings.Split(x, sep)) for a nonempty separator.
func (s *TypedBuilder) SplitCount(x *ssa.Value, sep constant.Value) *ssa.Value {
	t := types.Types[types.TINT]
	fn := base.Ctxt.LookupABI("strings.Count", obj.ABIInternal)
	n := s.rtcall(fn, true, []*types.Type{t}, x, s.literal(types.Types[types.TSTRING], sep))[0]
	return s.binary(ir.OADD, t, t, n, s.constInt(t, 1))
}

// SplitField returns field 0 or 1. Run the bounds check at the use site,
// so a guard or an earlier return can still prevent the panic.
func (s *TypedBuilder) SplitField(x *ssa.Value, sep constant.Value, second bool) *ssa.Value {
	t := types.Types[types.TINT]
	end := s.IndexByte(x, sep)
	if second {
		// With no separator the only legal field is 0. Otherwise at least
		// two fields exist, and the exact count need not be computed.
		start := s.binary(ir.OADD, t, t, end, s.constInt(t, 1))
		limit := s.binary(ir.OADD, t, t, start, s.constInt(t, 1))
		s.boundsCheck(s.constInt(t, 1), limit, ssa.BoundsIndex, false)
		p, l, _ := s.slice(x, start, nil, nil, true)
		x = s.StringHeader(x.Type, p, l)
		end = s.IndexByte(x, sep)
	}
	missing, done := s.NewBlock(), s.NewBlock()
	s.branch(s.binary(ir.OLT, types.Types[types.TBOOL], t, end, s.constInt(t, 0)), missing, done, 0)
	s.startBlock(missing)
	length := s.newValue1(ssa.OpStringLen, t, x)
	s.Jump(done)
	s.startBlock(done)
	stop := s.newValue2(ssa.OpPhi, t, end, length)
	p, l, _ := s.slice(x, nil, stop, nil, true)
	return s.StringHeader(x.Type, p, l)
}

// TypedBuilder implements the GoML backend's operations on the current
// function. All edges and variable definitions share ssagen's phi insertion.
type TypedBuilder struct{ *state }

func (s *TypedBuilder) NewBlock() *ssa.Block { return s.f.NewBlock(ssa.BlockPlain) }

func (s *TypedBuilder) Jump(to *ssa.Block) {
	if b := s.endBlock(); b != nil {
		b.AddEdgeTo(to)
	}
}

func (s *TypedBuilder) Return() {
	b := s.exit()
	b.Pos = s.lastPos.WithIsStmt()
}

func (s *TypedBuilder) Convert(key ValueID, pos src.XPos, from, to *types.Type, x *ssa.Value, nop, check bool, elem func() *ssa.Value) *ssa.Value {
	if nop {
		return s.convNop(from, to, x, check, elem)
	}
	return s.conv(conversionSite{key, pos}, x, from, to)
}

func (s *TypedBuilder) SetTemp(key ValueID, v *ssa.Value) { s.vars[valueVar(key)] = v }
func (s *TypedBuilder) Temp(key ValueID, t *types.Type) *ssa.Value {
	return s.variable(valueVar(key), t)
}

func (s *TypedBuilder) NilValue(t *types.Type) *ssa.Value {
	if t.IsSlice() {
		return s.constSlice(t)
	}
	if t.IsInterface() {
		return s.constInterface(t)
	}
	return s.constNil(t)
}

func (s *TypedBuilder) CheckAlignment(t *types.Type, v, k *ssa.Value, elem func() *ssa.Value) {
	s.checkPtrAlignment(t, v, s.conv(conversionSite{}, k, k.Type, types.Types[types.TUINTPTR]), elem)
}

func (s *TypedBuilder) SliceHeader(t *types.Type, p, l, c *ssa.Value) *ssa.Value {
	return s.newValue3(ssa.OpSliceMake, t, p, l, c)
}

func (s *TypedBuilder) StringHeader(t *types.Type, p, l *ssa.Value) *ssa.Value {
	return s.newValue2(ssa.OpStringMake, t, p, l)
}

func (s *TypedBuilder) Itab(t *types.Type, v *ssa.Value) *ssa.Value {
	return s.newValue1(ssa.OpITab, t, v)
}

func (s *TypedBuilder) InterfaceData(t *types.Type, v *ssa.Value) *ssa.Value {
	return s.newValue1(ssa.OpIData, t, v)
}

func (s *TypedBuilder) MakeInterface(t *types.Type, tab, data *ssa.Value) *ssa.Value {
	return s.newValue2(ssa.OpIMake, t, tab, data)
}

func (s *TypedBuilder) NewObject(t *types.Type, rt *ssa.Value) *ssa.Value {
	if rt != nil {
		return s.newObjectNonSpecialized(t.Elem(), rt)
	}
	return s.newObject(t.Elem())
}

func (s *TypedBuilder) UnsafeAdd(t *types.Type, p, n *ssa.Value) *ssa.Value {
	n = s.conv(conversionSite{}, n, n.Type, types.Types[types.TUINTPTR])
	return s.newValue2(ssa.OpAddPtr, t, p, n)
}

func (s *TypedBuilder) GetG(t *types.Type) *ssa.Value { return s.newValue1(ssa.OpGetG, t, s.mem()) }
func (s *TypedBuilder) CallerSP(t *types.Type) *ssa.Value {
	return s.newValue1(ssa.OpGetCallerSP, t, s.mem())
}

func TypedName(n *ir.Name) string { return fmt.Sprint(n) }

func TypedLine(out *bytes.Buffer, depth int, text string) {
	fmt.Fprintf(out, "%*s%s\n", 2*depth, "", text)
}
