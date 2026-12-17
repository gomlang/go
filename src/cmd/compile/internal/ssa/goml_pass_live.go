// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import "cmd/compile/internal/types"

// These views are valid only inside one GoML transformation. Unlike the
// immutable, generation-checked snapshots, they track in-pass mutations.
func (h *GoMLHost) PassBlocks() []*Block      { return h.f.Blocks }
func (h *GoMLHost) PassEntry() *Block         { return h.f.Entry }
func (h *GoMLHost) PassPostorder() []*Block   { return h.f.postorder() }
func (h *GoMLHost) PassInvalidate()           { h.f.invalidateCFG() }
func (h *GoMLHost) PassArch() string          { return h.f.Config.arch }
func (h *GoMLHost) PassCount() int            { return h.f.NumValues() }
func (h *GoMLHost) PassBlock(id int) *Block   { return h.block(id) }
func (b *Block) PassID() int                  { return int(b.ID) }
func (v *Value) PassID() int                  { return int(v.ID) }
func (b *Block) PassValues() []*Value         { return b.Values }
func (v *Value) PassArgs() []*Value           { return v.Args }
func (b *Block) PassKind() int                { return int(b.Kind) }
func (v *Value) PassCode() int                { return int(v.Op) }
func (v *Value) PassBlock() *Block            { return v.Block }
func (v *Value) PassType() *types.Type        { return v.Type }
func (v *Value) PassBits() int64              { return v.AuxInt }
func (v *Value) PassUses() int                { return int(v.Uses) }
func (b *Block) PassPred(i int) (*Block, int) { e := b.Preds[i]; return e.b, e.i }
func (b *Block) PassPredCount() int           { return len(b.Preds) }
