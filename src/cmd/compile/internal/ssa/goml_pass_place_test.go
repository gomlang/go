// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"fmt"
	"math/rand/v2"
	"testing"
)

// Compare fresh functions including exact block/value order, use counts,
// predecessor slots, positions and branch hints. Every fixture must cause
// a change on the original path so a pass omitted from dispatch cannot pass.
func checkGoMLPlacement(t *testing.T, c *Conf, name string, native func(*Func), blocks ...bloc) {
	t.Helper()
	want := c.Fun("entry", blocks...).f
	got := c.Fun("entry", blocks...).f
	CheckFunc(want)
	before := goMLPassHash(want)
	native(want)
	h := &GoMLHost{f: got, step: name}
	h.IndexGraph()
	goMLRunPass(h, name)
	if bytes.Equal(before, goMLPassHash(want)) {
		t.Fatalf("%s test did not exercise the native transformation", name)
	}
	if !bytes.Equal(goMLPassHash(got), goMLPassHash(want)) {
		t.Fatalf("%s differs\nGoML:\n%s\nGo:\n%s", name, got, want)
	}
	CheckFunc(got)
}

func TestGoMLPlaceOrder(t *testing.T) {
	c := testConfig(t)
	blocks := []bloc{
		Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil), Goto("outer")),
		Bloc("outer", If("cond", "inner", "exit")),
		Bloc("inner", If("cond", "body", "next")),
		Bloc("body", Goto("innerTop")),
		Bloc("innerTop", Goto("inner")),
		Bloc("next", Goto("outerTop")),
		Bloc("outerTop", Goto("outer")),
		Bloc("exit", Exit("mem")),
	}
	checkGoMLPlacement(t, c, "likelyadjust", likelyadjust, blocks...)
	checkGoMLPlacement(t, c, "layout", layout, blocks...)
	checkGoMLPlacement(t, c, "loop rotate", loopRotate, blocks...)
}

func TestGoMLPlaceEdges(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	entry := Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
		Valu("x", OpAMD64MOVQconst, i, 42, nil), Valu("y", OpAMD64MOVQconst, i, 10, nil),
		If("cond", "merge", "test"))
	// The first two incoming edges have the same phi argument. Their new
	// shared block will itself have two incoming critical edges.
	checkGoMLPlacement(t, c, "critical", critical, entry,
		Bloc("test", If("cond", "merge", "other")),
		Bloc("other", Goto("merge")),
		Bloc("merge", Valu("v", OpPhi, i, 0, nil, "x", "x", "y"), Exit("mem")))
	// Exercise both a live moved phi and a phi consumed by flattening.
	entry.control = Goto("test")
	checkGoMLPlacement(t, c, "trim", trim, entry,
		Bloc("test", If("cond", "mid", "other")),
		Bloc("other", Goto("mid")),
		Bloc("mid", Valu("a", OpPhi, i, 0, nil, "x", "y"),
			Valu("b", OpPhi, i, 0, nil, "y", "x"), Goto("merge")),
		Bloc("merge", Valu("v", OpPhi, i, 0, nil, "a", "x"),
			Valu("w", OpPhi, i, 0, nil, "y", "x"),
			Valu("use", OpAdd64, i, 0, nil, "v", "b"), If("cond", "merge", "exit")),
		Bloc("exit", Exit("mem")))
}

func TestGoMLPlaceValues(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	entry := Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
		Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
		Valu("x", OpAMD64MOVQconst, i, 42, nil), Valu("y", OpAMD64MOVQconst, i, 10, nil),
		Valu("z", OpNeg64, i, 0, nil, "x"), If("cond", "left", "right"))
	diamond := []bloc{entry, Bloc("left", Goto("merge")), Bloc("right", Goto("merge")),
		Bloc("merge", Valu("v", OpPhi, i, 0, nil, "z", "y"), Exit("mem"))}
	checkGoMLPlacement(t, c, "phi tighten", phiTighten, diamond...)
	checkGoMLPlacement(t, c, "tighten", tighten, diamond...)
	entry.control = Goto("right")
	checkGoMLPlacement(t, c, "tighten tuple selectors", tightenTupleSelectors, entry,
		Bloc("left", Valu("a", OpSelect0, i, 0, nil, "tuple"),
			Valu("b", OpSelect0, i, 0, nil, "tuple"), Exit("mem")),
		Bloc("right", Valu("tuple", OpMul64uhilo, types.NewTuple(i, i), 0, nil, "x", "y"),
			Valu("c", OpSelect0, i, 0, nil, "tuple"), Goto("left")))
}

func TestGoMLPlaceMemory(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	// Both loads see m. The phi uses "leftLoad" on the left edge, where m
	// still reaches the block. "beforeStore" cannot move to merge because
	// that block starts with the phi of the old and updated memory states.
	checkGoMLPlacement(t, c, "tighten", tighten,
		Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("p", OpSP, c.config.Types.Uintptr, 0, nil),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
			Valu("x", OpAMD64MOVQconst, i, 11, nil),
			Valu("leftLoad", OpAMD64MOVQload, i, 16, nil, "p", "m"),
			Valu("beforeStore", OpAMD64MOVQload, i, 24, nil, "p", "m"),
			If("cond", "left", "right")),
		Bloc("left", Valu("store", OpAMD64MOVQstore, types.TypeMem, 24, nil, "p", "x", "m"),
			Goto("merge")),
		Bloc("right", Goto("merge")),
		Bloc("merge", Valu("mem", OpPhi, types.TypeMem, 0, nil, "store", "m"),
			Valu("v", OpPhi, i, 0, nil, "leftLoad", "x"),
			Valu("w", OpAdd64, i, 0, nil, "v", "beforeStore"), Exit("mem")))
}

// Each graph has a path through every block and randomly placed extra
// edges. This covers parallel edges, reducible and irreducible loops, and
// hints that conflict with a later prediction. Scramble the initial block
// order to make sparse-set and predecessor tie breaks observable.
func TestGoMLPlaceGeneratedCFG(t *testing.T) {
	c := testConfig(t)
	r := rand.New(rand.NewPCG(59, 73))
	name := func(i int) string { return fmt.Sprintf("b%d", i) }
	trials := 192
	if testing.Short() {
		trials = 16
	}
	for trial := range trials {
		n := r.IntN(48) + 2
		blocks := []bloc{Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
			Valu("c", OpConstBool, c.config.Types.Bool, 1, nil), Goto(name(1)))}
		for i := 1; i < n; i++ {
			end := Goto(name(i + 1))
			if r.IntN(5) < 3 {
				end = If("c", name(i+1), name(r.IntN(n)+1))
				if r.IntN(2) == 0 {
					end.succs[0], end.succs[1] = end.succs[1], end.succs[0]
				}
			}
			blocks = append(blocks, Bloc(name(i), end))
		}
		blocks = append(blocks, Bloc(name(n), Exit("m")))
		r.Shuffle(n, func(x, y int) { blocks[x+1], blocks[y+1] = blocks[y+1], blocks[x+1] })
		want := c.Fun("entry", blocks...).f
		got := c.Fun("entry", blocks...).f
		for i, b := range want.Blocks {
			if len(b.Succs) == 2 && r.IntN(6) == 0 {
				b.Likely = []BranchPrediction{BranchUnlikely, BranchLikely}[r.IntN(2)]
				got.Blocks[i].Likely = b.Likely
			}
		}
		h := &GoMLHost{f: got}
		for _, p := range []pass{
			{name: "critical", fn: critical},
			{name: "likelyadjust", fn: likelyadjust},
			{name: "layout", fn: layout},
			{name: "loop rotate", fn: loopRotate},
			{name: "trim", fn: trim},
		} {
			want.pass, got.pass = &p, &p
			p.fn(want)
			h.IndexGraph()
			goMLRunPass(h, p.name)
			CheckFunc(got)
			if !bytes.Equal(goMLPassHash(got), goMLPassHash(want)) {
				t.Fatalf("trial %d after %s\nGoML:\n%s\nGo:\n%s", trial, p.name, got, want)
			}
		}
	}
}
