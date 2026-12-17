// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

// CanForwardInteger checks the final alias, not just a phi's incoming edge.
// A replacement must be available in the block that will hold the copy.
func (h *GoMLHost) CanForwardInteger(dst, src int) bool {
	v, x := h.value(dst), h.value(src)
	if x == v || x.Type != v.Type || !v.Type.IsInteger() {
		return false
	}
	dom := h.f.Sdom()
	return dom.IsAncestorEq(h.f.Entry, v.Block) && dom.IsAncestorEq(x.Block, v.Block)
}
