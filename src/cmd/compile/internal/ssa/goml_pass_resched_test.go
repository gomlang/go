// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"testing"
)

func TestGoMLPassResched(t *testing.T) {
	c := testConfig(t)
	i := c.config.Types.Int64
	// The entry can bypass the loop, so memory also needs a phi at its
	// exit. The integer phi must gain an input on the slow backedge.
	build := func() *Func {
		fn := c.Fun("entry",
			Bloc("entry", Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("one", OpConst64, i, 1, nil), Valu("cond", OpArg, c.config.Types.Bool, 0, nil),
				If("cond", "head", "exit")),
			Bloc("head", Valu("i", OpPhi, i, 0, nil, "one", "inc"), If("cond", "body", "exit")),
			Bloc("body", Valu("inc", OpAdd64, i, 0, nil, "i", "one"), Goto("head")),
			Bloc("exit", Valu("ret", OpMakeResult, types.TypeResultMem, 0, nil, "m"), Ret("ret")))
		fn.f.ABIDefault = c.config.ABI1
		return fn.f
	}
	want, got := build(), build()
	insertLoopReschedChecks(want)
	h := &GoMLHost{f: got, step: "insert resched checks"}
	h.IndexGraph()
	goMLRunPass(h, h.step)
	CheckFunc(got)
	if len(got.Blocks) != 6 || !bytes.Equal(goMLPassHash(want), goMLPassHash(got)) {
		t.Fatalf("reschedule checks differ\nGoML:\n%s\nGo:\n%s", got, want)
	}
}
