// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

func (x *expandState) Exit(b *Block) {
	v := b.Controls[0]
	x.rewriteFuncResults(v, b, x.f.OwnAux)
	b.SetControl(v)
}
