// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ir"
	"cmd/compile/internal/types"
)

// GraphDominates reuses Go SSA's cached dominator tree. The GoML verifier
// checks all edge links before querying it. domCheck treats unreachable
// uses in the same way as the native SSA checker.
func (h *GoMLHost) GraphDominates(def, use int) bool {
	return domCheck(h.f, h.f.Sdom(), h.block(def), h.block(use))
}

func (h *GoMLHost) GraphWordType(t *types.Type) bool { return t == h.f.Config.Types.Uintptr }
func (h *GoMLHost) GraphIntType(t *types.Type) bool  { return t == h.f.Config.Types.Int }
func (h *GoMLHost) GraphSoftFloat() bool             { return h.f.Config.SoftFloat }

func (h *GoMLHost) GraphVarDef(aux Aux) bool {
	n, ok := aux.(*ir.Name)
	return ok && n != nil && n.Type() != nil && (n.Type().HasPointers() || IsMergeCandidate(n))
}
