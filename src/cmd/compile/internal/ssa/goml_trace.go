// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/base"
	"cmd/internal/hash"
	"fmt"
	"os"
)

const (
	goMLPasses = 16
	goMLTrace  = 32
)

// Record the same boundary on both paths. With just goMLTrace enabled the
// compiler uses its ordinary pass loop, without importing or replaying SSA.
// Use compiler IDs and symbol names, never host addresses. Preserve slice
// order even before scheduling, as it can affect later tie breaks.
func goMLPassHash(f *Func) []byte {
	w := hash.New32()
	fmt.Fprintf(w, "%s %v entry=%d ids=%d,%d layout=%t scheduled=%t cpu=%d\n",
		f.Name, f.Type, f.Entry.ID, f.NumBlocks(), f.NumValues(), f.laidout, f.scheduled, f.maxCPUFeatures)
	for _, b := range f.Blocks {
		fmt.Fprintf(w, "b%d %d %v %d %v %d %t %d %d controls=%v", b.ID, b.Kind, b.Aux, b.AuxInt, b.Pos, b.Likely, b.FlagsLiveAtEnd, b.Hotness, b.CPUfeatures, b.ControlValues())
		for _, e := range b.Preds {
			fmt.Fprintf(w, " p%d.%d", e.b.ID, e.i)
		}
		for _, e := range b.Succs {
			fmt.Fprintf(w, " s%d.%d", e.b.ID, e.i)
		}
		fmt.Fprintln(w)
		for _, v := range b.Values {
			fmt.Fprintf(w, "v%d %d %s %T%s %d %v %d %t %v\n", v.ID, v.Op, v.Type.String(), v.Aux, v.auxString(), v.AuxInt, v.Pos, v.Uses, v.OnWasmStack, v.Args)
		}
	}
	for _, slot := range f.Names {
		fmt.Fprintf(w, "name %v %d %v\n", slot, slot.SplitOffset, f.NamedValues[*slot])
	}
	for i, loc := range f.RegAlloc {
		fmt.Fprintf(w, "home %d %v %v\n", i, loc, f.tempRegs[ID(i)])
	}
	fmt.Fprintf(w, "spills %v\n", f.RegArgs)
	return w.Sum(nil)
}

func traceGoMLPass(f *Func, name string) {
	fmt.Fprintf(os.Stderr, "SSA-PASS\t%q\t%q\t%s\t%x\n", base.Ctxt.Pkgpath, f.Name, name, goMLPassHash(f))
}
