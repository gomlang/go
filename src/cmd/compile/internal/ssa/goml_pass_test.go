// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"testing"
)

// A host's default pipeline skips experimental passes. Check all entries,
// even when the current architecture or experiment cannot execute them.
func TestGoMLPassCoverage(t *testing.T) {
	for _, p := range passes {
		if !goMLHasPass(p.name) {
			t.Errorf("no GoML implementation for %q", p.name)
		}
	}
	if goMLHasPass("unknown pass") {
		t.Fatal("unrecognized pass resolved to a transformation")
	}
}

func TestGoMLPassHash(t *testing.T) {
	c := testConfig(t)
	build := func() fun {
		return c.Fun("entry", Bloc("entry", Valu("mem", OpInitMem, types.TypeMem, 0, nil),
			Valu("x", OpConst64, c.config.Types.Int64, 44, nil),
			Valu("y", OpConst64, c.config.Types.Int64, 45, nil),
			Valu("p", OpLess64, c.config.Types.Bool, 0, nil, "x", "y"), If("p", "exit", "exit")),
			Bloc("exit", Exit("mem")))
	}
	ref := goMLPassHash(build().f)
	for _, test := range []struct {
		name   string
		change func(fun)
	}{
		{"payload", func(f fun) { f.values["x"].AuxInt++ }},
		{"use count", func(f fun) { f.values["x"].Uses++ }},
		{"arguments", func(f fun) { v := f.values["p"]; v.Args[0], v.Args[1] = v.Args[1], v.Args[0] }},
		{"order", func(f fun) { vs := f.f.Entry.Values; vs[0], vs[1] = vs[1], vs[0] }},
		{"edge slot", func(f fun) { f.f.Entry.swapSuccessors() }},
		{"branch", func(f fun) { f.f.Entry.Likely = BranchUnlikely }},
		{"allocation", func(f fun) {
			f.f.RegAlloc = make([]Location, f.f.NumValues())
			f.f.RegAlloc[f.values["x"].ID] = &Register{name: "R0"}
		}},
	} {
		f := build()
		if !bytes.Equal(ref, goMLPassHash(f.f)) {
			t.Fatal("fingerprint depends on object identity")
		}
		test.change(f)
		if bytes.Equal(ref, goMLPassHash(f.f)) {
			t.Errorf("%s change went undetected", test.name)
		}
	}
}

func TestGoMLPassCSE(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	build := func() fun {
		return c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("x", OpArg, i, 0, nil), Valu("a", OpConst64, i, 10, nil), Goto("ret")),
			Bloc("ret", Valu("b", OpConst64, i, 10, nil),
				Valu("u", OpAdd64, i, 0, nil, "x", "a"),
				Valu("v", OpAdd64, i, 0, nil, "b", "x"),
				Valu("w", OpSub64, i, 0, nil, "u", "v"),
				Valu("r", OpMakeResult, types.NewResults([]*types.Type{i, types.TypeMem}), 0, nil, "w", "m"), Ret("r")))
	}
	got := checkRewritePasses(t, build, "zero arg cse", "generic cse")
	if w := got.values["w"]; w.Args[0] != w.Args[1] {
		t.Fatal("commutative expressions were not merged")
	}
}
