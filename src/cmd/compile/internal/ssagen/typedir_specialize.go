package ssagen

import (
	"bytes"

	"cmd/compile/internal/base"
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
)

func TypedSpecializableCall(n ir.Node) bool {
	call := n.(*ir.CallExpr)
	return !call.NoInline && !call.GoDefer && call.RType == nil && call.DeferAt == nil && !call.IsCompilerVarLive
}

type TypedBody func(*state, *bytes.Buffer)

func PrepareTypedBody(queue []*ir.Func) TypedBody {
	summaries := newTypedSpecializations()
	if base.Flag.N == 0 && !base.Flag.Cfg.Instrumenting {
		for _, fn := range queue {
			if !typedSummaryCandidate(fn) {
				continue
			}
			count := fn.Type().NumParams()
			recordTypedSpecialization(summaries, fn.Nname, fn.Dcl[:count], fn.Dcl[count], fn.Body)
		}
	}
	return func(s *state, out *bytes.Buffer) {
		f := lowerTypedFunction(s.curfn.Nname, s.curfn.Dcl, s.curfn.Body)
		if base.Flag.N == 0 {
			specializeTypedFunction(f, summaries)
		}
		emitTypedFunction(&TypedBuilder{s}, f, out)
	}
}

func typedSummaryCandidate(fn *ir.Func) bool {
	if fn.Pragma != 0 || fn.ABI != obj.ABIInternal || fn.IsClosure() || fn.HasDefer() ||
		fn.Wrapper() || fn.ABIWrapper() || len(fn.Closures) != 0 || len(fn.Body) == 0 || len(fn.Body) > 10 {
		return false
	}
	if sym := fn.Sym(); sym == nil || sym.Pkg != types.LocalPkg || sym.Linkname != "" {
		return false
	}
	t := fn.Type()
	count := t.NumParams()
	if count == 0 || count > 6 || t.NumRecvs() != 0 || t.NumResults() != 1 || t.IsVariadic() ||
		t.HasShape() || len(fn.Dcl) < count+1 || len(fn.Dcl) > count+5 {
		return false
	}
	for i, n := range fn.Dcl {
		if !TypedScalarLocal(n) || !(n.Type().IsInteger() || n.Type().IsBoolean()) {
			return false
		}
		if i < count && n.Class != ir.PPARAM || i == count && n.Class != ir.PPARAMOUT {
			return false
		}
	}
	budget := 48
	return !ir.Any(fn, func(n ir.Node) bool {
		budget--
		return budget < 0 || n.Op() == ir.OCALLFUNC || n.Op() == ir.OCALLINTER
	})
}
