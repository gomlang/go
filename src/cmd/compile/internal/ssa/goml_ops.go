// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/obj/s390x"
	"math"
	"strings"
)

// The little-endian variants share their instruction sets with their
// big-endian counterparts.
func (h *GoMLHost) TargetArch() string {
	return strings.TrimSuffix(h.f.Config.arch, "le")
}

// Use the SSA tables directly for properties that do not require a
// pattern match. Only GoML's named constants need generating.
func GoMLOpName(op int) string  { return Op(op).String() }
func GoMLOpArity(op int) int    { return int(opcodeTable[op].argLen) }
func GoMLOpGeneric(op int) bool { return opcodeTable[op].generic }
func GoMLOpAux(op int) int      { return int(opcodeTable[op].auxType) }
func GoMLOpEffects(op int) (bool, bool, bool, bool) {
	info := &opcodeTable[op]
	return info.hasSideEffects, info.call, info.tailCall, info.commutative
}

func GoMLStoreType(aux Aux) *types.Type {
	t, _ := aux.(*types.Type)
	return t
}

func GoMLCallInfo(aux Aux) *AuxCall {
	c, _ := aux.(*AuxCall)
	return c
}

func GoMLBlockAuxDataOK(kind int, aux Aux) bool {
	switch auxType(kind) {
	case auxSym:
		// All target jump tables are lowered with makeJumpTableSym.
		s, ok := aux.(*obj.LSym)
		return ok && s != nil
	case auxS390XCCMask, auxS390XCCMaskInt8, auxS390XCCMaskUint8:
		_, ok := aux.(s390x.CCMask)
		return ok
	default:
		return aux == nil
	}
}

// GoML treats Aux as opaque. Check the Go dynamic types here and the
// opcode-specific AuxInt encoding in operation.goml. Symbols may be nil,
// and their concrete types depend on the phase and on the architecture.
func GoMLAuxDataOK(op int, aux Aux, bits int64) bool {
	switch opcodeTable[op].auxType {
	case auxString:
		_, ok := aux.(stringAux)
		return ok
	case auxNameOffsetInt8:
		a, ok := aux.(*AuxNameOffset)
		return ok && a != nil
	case auxTyp, auxTypSize:
		return aux == nil || GoMLStoreType(aux) != nil
	case auxCall, auxCallOff:
		c := GoMLCallInfo(aux)
		return c != nil && (Op(op) != OpStaticCall || c.Fn != nil)
	case auxSym, auxSymOff, auxSymValAndOff:
		return true
	case auxPanicBoundsC:
		_, ok := aux.(PanicBoundsC)
		return ok
	case auxPanicBoundsCC:
		_, ok := aux.(PanicBoundsCC)
		return ok
	case auxS390XCCMask, auxS390XCCMaskInt8, auxS390XCCMaskUint8:
		_, ok := aux.(s390x.CCMask)
		return ok
	case auxS390XRotateParams:
		_, ok := aux.(s390x.RotateParams)
		return ok
	case auxSizeAndAlign:
		_, ok := aux.(int64Aux)
		return ok
	case auxFloat32, auxFloat64:
		x := math.Float64frombits(uint64(bits))
		return aux == nil && !math.IsNaN(x) && (opcodeTable[op].auxType == auxFloat64 || isExactFloat32(x))
	default:
		return aux == nil
	}
}

func GoMLSameType(a, b *types.Type) bool { return a != nil && a == b }
