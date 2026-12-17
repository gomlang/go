// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"sync/atomic"
	"testing"
)

// Count only executed instructions. Seeing a value during import or
// encountering an unsupported opcode does not count as executing it.
type interpreterCoverage struct {
	ops    [len(opcodeTable)]bool
	blocks [len(blockString)]bool
}

var interpreterAudit atomic.Pointer[interpreterCoverage]

func (x *GoMLExecution) EnterBlock(block int) bool {
	if *x.remaining <= 0 {
		return false
	}
	(*x.remaining)--
	if c := interpreterAudit.Load(); c != nil {
		c.blocks[x.host.block(block).Kind] = true
	}
	return true
}

func (x *GoMLExecution) Executed(id int) {
	if c := interpreterAudit.Load(); c != nil {
		c.ops[x.host.value(id).Op] = true
	}
}

// Run a self-contained audit, independent of test order, -shuffle and the
// process-wide test filter. All participating tests run synchronously.
func TestGoMLInterpreterCoverage(t *testing.T) {
	c := new(interpreterCoverage)
	interpreterAudit.Store(c)
	defer interpreterAudit.Store(nil)
	complete := true
	for _, group := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"scalar", TestGoMLInterpreterScalar},
		{"atomic", TestGoMLInterpreterAtomic},
		{"memory", TestGoMLInterpreterMemoryVersions},
		{"aggregate", TestGoMLInterpreterMemoryAggregate},
		{"masked", TestGoMLInterpreterMaskedLanes},
		{"wide-mask", TestGoMLInterpreterMaskedVector},
		{"simd", TestGoMLVectorCoverage},
		{"calls", TestGoMLInterpreterCalls},
		{"dispatch", TestGoMLInterpreterDispatch},
		{"stack", TestGoMLInterpreterStackResult},
		{"values", TestGoMLInterpreterValues},
		{"pointers", TestGoMLInterpreterPointers},
		{"bounds", TestGoMLInterpreterBounds},
		{"runtime", TestGoMLInterpreterRuntime},
		{"intrinsics", TestGoMLInterpreterIntrinsics},
		{"random", TestGoMLDifferential},
	} {
		ran := false
		t.Run(group.name, func(t *testing.T) {
			ran = true
			group.run(t)
		})
		complete = complete && ran
	}
	if !complete {
		t.Log("partial subtest selection, omitting full opcode audit")
		return
	}
	generic, machine, blocks := 0, 0, 0
	for i, info := range opcodeTable {
		if !info.generic {
			if c.ops[i] {
				machine++
			}
			continue
		}
		switch Op(i) {
		case OpFwdRef, OpUnknown: // No defined runtime value.
			continue
		case OpLoadReg, OpStoreReg, OpClobberReg, OpClobber: // Register allocation and liveness.
			continue
		}
		if !c.ops[i] {
			t.Errorf("unexecuted generic operation %s", info.name)
			continue
		}
		generic++
	}
	for k := range blockString {
		if k >= int(BlockPlain) {
			if !c.blocks[k] {
				t.Errorf("unexecuted block %v", BlockKind(k))
				continue
			}
			blocks++
		}
	}
	t.Logf("executed %d generic operations, %d frontend target intrinsics and %d generic block kinds", generic, machine, blocks)
}
