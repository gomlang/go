// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssagen

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
	"cmd/internal/src"
)

// ValueID identifies a temporary that can have definitions in multiple SSA
// blocks. StorageID identifies a slice backing store. Both are local to a
// function. Zero is reserved in both namespaces.
type ValueID uint32
type StorageID uint32

// A variable is either a named Go object (including ssagen's marker names)
// or an anonymous value. Only the former contributes debug variable names.
type variableKey struct {
	name *ir.Name
	id   ValueID
}

func namedVar(n *ir.Name) variableKey { return variableKey{name: n} }
func valueVar(id ValueID) variableKey {
	if id == 0 {
		panic("missing SSA temporary ID")
	}
	return variableKey{id: id}
}

// Conversions that need multiple blocks use the original position for
// conversion bisecting and a temporary for merging the resulting values.
type conversionSite struct {
	id  ValueID
	pos src.XPos
}

// StorageInfo is shared by the append and move-to-heap lowerings. A named
// slice also carries its symbol for in-place updates.
type StorageInfo struct {
	id   StorageID
	pos  src.XPos
	typ  *types.Type
	name *ir.Name
}

type AppendInfo struct {
	base                     StorageInfo
	pos                      src.XPos
	typ                      *types.Type
	escapes, useBuf, noAlias bool
}

// Number is used for comparing and printing function-local temporaries.
func (v ValueID) Number() int { return int(v) }

func TypedEmptyStorage() Storage { return Storage{} }
