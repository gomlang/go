// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// Construct the state just before the edge transfers. Limiting the register
// file here forces cycles and emergency spills independently of which home
// the preceding allocation pass happens to prefer.
func regEdgeFixture(t *testing.T, phis ...valu) (*GoMLRegAllocator, fun) {
	t.Helper()
	c := testConfig(t)
	i := c.config.Types.Int64
	join := []any{Exit("mem")}
	for _, v := range phis {
		join = append(join, v)
	}
	g := c.Fun("entry",
		Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("cond", OpConstBool, c.config.Types.Bool, 1, nil),
			Valu("x", OpArg, i, 0, c.Temp(i)),
			Valu("y", OpArg, i, 0, c.Temp(i)),
			Valu("z", OpAMD64MOVQconst, i, 10, nil),
			If("cond", "left", "right")),
		Bloc("left", Goto("join")),
		Bloc("right", Goto("join")),
		Bloc("join", join...))
	r := &GoMLRegAllocator{}
	r.s.initRegisters(g.f)
	r.s.initBlocks()
	t.Cleanup(r.s.close)
	r.stack = make([][]ID, g.f.NumBlocks())
	return r, g
}

func checkRegEdgeOps(t *testing.T, b *Block, want ...Op) {
	t.Helper()
	var got []Op
	for _, v := range b.Values {
		got = append(got, v.Op)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s emitted %v, want %v\n%s", b, got, want, b.Func)
	}
}

func TestGoMLRegEdgeCycle(t *testing.T) {
	for _, spill := range []bool{false, true} {
		i := testConfig(t).config.Types.Int64
		r, g := regEdgeFixture(t,
			Valu("a", OpPhi, i, 0, nil, "y", "y"),
			Valu("b", OpPhi, i, 0, nil, "x", "x"))
		s := &r.s
		s.allocatable = 7
		if spill {
			s.allocatable = 3
		}
		x, y := g.values["x"], g.values["y"]
		a, b := g.values["a"], g.values["b"]
		g.f.setHome(a, &s.registers[0])
		g.f.setHome(b, &s.registers[1])
		for _, p := range g.blocks["join"].Preds {
			s.endRegs[p.b.ID] = []endReg{{0, x, x}, {1, y, y}}
		}
		gssa_ir_p_reg__edges(r)
		for k, p := range g.blocks["join"].Preds {
			if spill {
				checkRegEdgeOps(t, p.b, OpStoreReg, OpCopy, OpCopy, OpLoadReg)
			} else {
				checkRegEdgeOps(t, p.b, OpCopy, OpCopy, OpCopy)
			}
			vs := p.b.Values
			// A swap must save x before overwriting its register with y.
			if a.Args[k] != vs[len(vs)-2] || b.Args[k] != vs[len(vs)-1] ||
				a.Args[k].Args[0] != y || b.Args[k].Args[0] != vs[0] || vs[0].Args[0] != x {
				t.Fatalf("incorrect cycle or phi splice on %s\n%s", p.b, g.f)
			}
		}
		wantX := int32(2)
		if spill {
			wantX = 4
		}
		if x.Uses != wantX || y.Uses != 2 {
			t.Fatalf("bad source use counts x=%d y=%d", x.Uses, y.Uses)
		}
	}
}

func TestGoMLRegEdgeStack(t *testing.T) {
	c := testConfig(t)
	wide, narrow := c.config.Types.Int64, c.config.Types.Int32
	r, g := regEdgeFixture(t, Valu("a", OpPhi, narrow, 0, nil, "x", "x"))
	s := &r.s
	s.allocatable = 1
	x, z, a := g.values["x"], g.values["z"], g.values["a"]
	join := g.blocks["join"]
	// The sole register holds a rematerializable live-in. Its initial
	// destination is satisfied, then the stack copy displaces it.
	s.startRegs[join.ID] = []startReg{{r: 0, v: z, pos: src.NoXPos}}
	s.copies[z] = false
	g.f.setHome(a, LocalSlot{N: c.Temp(narrow), Type: narrow})
	g.f.setHome(x, LocalSlot{N: c.Temp(wide), Type: wide})
	s.values[x.ID].spill = x
	for _, p := range join.Preds {
		s.endRegs[p.b.ID] = []endReg{{0, z, z}}
		r.stack[p.b.ID] = []ID{x.ID}
	}
	gssa_ir_p_reg__edges(r)
	for k, p := range join.Preds {
		checkRegEdgeOps(t, p.b, OpLoadReg, OpStoreReg, OpAMD64MOVQconst)
		load, store, restore := p.b.Values[0], p.b.Values[1], p.b.Values[2]
		if load.Args[0] != x || load.Type != wide || store.Args[0] != load || store.Type != narrow ||
			a.Args[k] != store || restore.AuxInt != z.AuxInt || g.f.getHome(restore.ID) != &s.registers[0] {
			t.Fatalf("bad stack transfer on %s\n%s", p.b, g.f)
		}
	}
	if !s.copies[z] {
		t.Fatal("copy satisfying a live-in was not retained")
	}
}

func TestGoMLRegEdgeIncompatibleOutput(t *testing.T) {
	i := testConfig(t).config.Types.Int64
	r, g := regEdgeFixture(t, Valu("a", OpPhi, i, 0, nil, "z", "z"))
	s := &r.s
	z, a := g.values["z"], g.values["a"]
	left, right := g.blocks["left"], g.blocks["right"]
	// MOVQconst cannot write the requested vector register. Only the
	// left edge already has a usable register source.
	dst := pickReg(g.f.Config.fpRegMask)
	g.f.setHome(a, &s.registers[dst])
	s.endRegs[left.ID] = []endReg{{0, z, z}}
	gssa_ir_p_reg__edges(r)
	checkRegEdgeOps(t, left, OpCopy)
	checkRegEdgeOps(t, right, OpAMD64MOVQconst, OpCopy)
	if a.Args[0] != left.Values[0] || a.Args[0].Args[0] != z ||
		a.Args[1] != right.Values[1] || a.Args[1].Args[0] != right.Values[0] {
		t.Fatalf("incorrect rematerialization\n%s", g.f)
	}
	for _, v := range a.Args {
		if g.f.getHome(v.ID) != &s.registers[dst] {
			t.Fatalf("copy %s has wrong destination %s", v, g.f.getHome(v.ID))
		}
	}
}

func TestGoMLRegEdgeSpillDominance(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	r, g := regEdgeFixture(t, Valu("a", OpPhi, i, 0, nil, "x", "x"))
	s := &r.s
	x, a := g.values["x"], g.values["a"]
	left, right := g.blocks["left"], g.blocks["right"]
	// The spill dominates the left edge only, even though stack liveness
	// mentions the same slot at both predecessors.
	spill := left.NewValue1(src.NoXPos, OpStoreReg, i, x)
	s.setOrig(spill, x)
	s.values[x.ID].spill = spill
	slot := LocalSlot{N: c.Temp(i), Type: i}
	g.f.setHome(a, slot)
	g.f.setHome(spill, slot)
	s.endRegs[right.ID] = []endReg{{0, x, x}}
	r.stack[left.ID] = []ID{spill.ID}
	r.stack[right.ID] = []ID{spill.ID}
	gssa_ir_p_reg__edges(r)
	checkRegEdgeOps(t, left, OpStoreReg)
	checkRegEdgeOps(t, right, OpStoreReg)
	if a.Args[0] != spill || a.Args[1] != right.Values[0] || a.Args[1].Args[0] != x {
		t.Fatalf("spill used outside its dominance region\n%s", g.f)
	}
}

// Permute the loop phis on the backedge. Vary the live set from a simple
// two-register exchange through cycles spanning registers and spill slots.
// Each allocation needs its own frontend function so the compiler assigns
// identical temporary names when comparing newly allocated stack slots.
func TestGoMLRegEdgePermutations(t *testing.T) {
	r := rand.New(rand.NewPCG(316, 641))
	for n := 2; n <= 26; n++ {
		perm := r.Perm(n)
		if n == 2 {
			perm[0], perm[1] = 1, 0
		}
		t.Run(fmt.Sprintf("arity%d", n), func(t *testing.T) {
			i := testConfig(t).config.Types.Int64
			entry := []any{Valu("m", OpInitMem, types.TypeMem, 0, nil), Goto("loop")}
			var phis []any
			for j, k := range perm {
				in := fmt.Sprintf("v%d", j)
				entry = append(entry, Valu(in, OpAMD64MOVQconst, i, int64(j+1), nil))
				phis = append(phis, Valu(fmt.Sprintf("p%d", j), OpPhi, i, 0, nil, in, fmt.Sprintf("p%d", k)))
			}
			phis = append(phis, Valu("cond", OpAMD64CMPQ, types.TypeFlags, 0, nil, "p0", "p1"),
				Eq("cond", "exit", "back"))
			build := func() *Func {
				return testConfig(t).Fun("entry",
					Bloc("entry", entry...), Bloc("loop", phis...),
					Bloc("back", Goto("loop")), Bloc("exit", Exit("m"))).f
			}
			want, got := build(), build()
			regalloc(want)
			h := &GoMLHost{f: got}
			h.IndexGraph()
			goMLRunPass(h, "regalloc")
			if !bytes.Equal(goMLPassHash(got), goMLPassHash(want)) {
				t.Fatalf("permutation %v\nGoML:\n%s\nGo:\n%s", perm, got, want)
			}
			CheckFunc(got)
		})
	}
}
