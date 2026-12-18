# Value and phase types for Go SSA

The experimental GoML driver runs inside [ssa.Compile](../compile.go).
It starts after phi insertion and returns the same native function to the
machine code emitter. It accepts generic SSA from either the standard Go
frontend or the [GoML typed IR](../../ssagen/_typedir/README.md).

## Running it

Run these commands at the root of this Go tree. The generated Go files
are sufficient to build and run the compiler.

```sh
./bin/go install cmd/compile
example=src/cmd/compile/internal/test/testdata/typedir_opt.go
./bin/go run -gcflags='-d=typedir=1,gomlssa=23,ssa/check/on' "$example"
./bin/go tool compile -p main -l -c=1 -d=gomlssa=31 -o /dev/null "$example" |
    grep '^GoML SSA for foldChain '
```

`-d=gomlssa` accepts a bit mask. The default value 0 retains the native
driver. Bit 32 alone traces that same driver. All other combinations enable
the GoML driver and verification at each typed boundary.

| Bit | Effect |
| --- | --- |
| 1 | Enable extra integer, memory and bounds rewrites and the AMD64 vectorizer. |
| 2 | Import and check the graph after every enabled pass. |
| 4 | Rebuild the native graph from each checked snapshot. |
| 8 | Print each checked snapshot with its phase, pass, generation and cumulative edit count. |
| 16 | Use the GoML implementations of all enabled SSA passes. |
| 32 | Write one SSA-PASS fingerprint per pass to stderr. |
| 64 | Check register allocation against the scheduled function using symbolic values. |

Use 16 for GoML passes, 22 to check and replay each graph, or 23 to add
the extra optimizations. Compare 32 and 54 to test pass equivalence
with identical optimization settings.

Use 6 for a pass-by-pass round trip with no GoML edits, 7 for the same
checks with the extra optimizations, and 15 for a complete trace. The independent
`-d=ssa/check/on` flag enables Go's own checks and order randomization.
`-N` and pass-specific disabling still work. Checking every snapshot costs
time proportional to the total size of the graphs inspected. Use a
package pattern with `-gcflags` to limit that cost.

## Running passes

[passes.goml](ir/passes.goml) maps all 57 entries in the compiler's
[pass list](../compile.go) to GoML transformations. Repeated passes such
as dead code elimination share an implementation. Bit 16 replaces the
function in a local copy of the pass, preserving selection, instrumentation
and native checks. Missing implementations fail closed.
[TestGoMLPassCoverage](../goml_pass_test.go) covers experimental passes
even when they are disabled on the test host.

The private [live views](ir/bindings_generated.goml) support creating and moving
nodes during a pass. Across passes the typed snapshots retain their
generation checks. [Rewriting](ir/pass_rewrite.goml) runs the
[GoML matcher](ir/rewrite_rules.goml) to a fixed point. [CSE](ir/pass_cse.goml) refines partitions,
[SCCP](ir/pass_propagate.goml) propagates constants on executable edges,
and [prove](ir/pass_prove.goml) walks the dominator tree using the Go facts
table. The [barrier pass](ir/pass_wb.goml) selects and groups writes before
invoking the runtime sequence emitter. The Go ABI, machine constraints and
shared helpers can have bugs common to both paths.

Only the IR package declares the fields it uses on live Go objects.
`Value.Args` is a read-only slice of pointers. Replace operands through
`SetArg` to maintain use counts. The [manifest](goml.toml) selects the
Go fields, methods, functions and constants for `goml bind-go`.
[genops.go](genops.go) emits the numeric opcode and block tables used by
snapshot encoding and replay.

### Rewrite rules

With bit 16 set, GoML selects and applies the rules for generic
optimization, divisibility, division, decomposition, lowering, late
lowering and load splitting. SCCP rewrites a temporary value with the
same generic rules. Addressing modes and flag allocation use the split
rules directly. The default compiler still supplies the native reference.

Both paths read the same [rule files](../_gen/generic.rules).
The [generator](../_gen/gomlrules.go) compiles the expanded rules into
[GoML functions](ir/rules_generated.goml). Each pass selects a pair of
functions for values and blocks. The functions dispatch on the tags assigned
while generating `opGen.go` and try candidates in source order.
A target without late lowering skips that pass.

Rules with the same sequence of tests and graph edits share a function.
Its parameters distinguish `LiveOp`, `LiveBlockKind` and expression IDs.
Nested loops try both operand orders for commutative operations. A failed
test continues the innermost loop or returns false to the caller.
Each host reuses a private frame for captured SSA values, types and payloads.
Captures survive a reset of the root node. [Go adapters](../goml_rules_generated.go)
evaluate embedded Go expressions, including conditions, type computations
and target-specific helpers.

[Handwritten GoML rules](ir/rewrite_word.goml) handle integer constant
folding, identities, absorbing elements, repeated operands, common factors
and branch inversion. For example, `FoldBinary(IntAdd)` computes the sum
and sign-extends its low bits to the operation width. `FactorProducts`
finds the same SSA value in both products before constructing the sum.
The generator substitutes a handwritten rule only for an exact expanded
pattern and result with no guard, at the original position in the group.
Instruction renames such as `Add64` to `AMD64ADDQ` use [rw_change_op](ir/rewrite_rules.goml)
and preserve the original operands.

[Rule tests](../goml_rewrite_rules_test.go) count candidates separately for
blocks and values in each rule set and compare them with the native success
paths. They also check integer overflow and backtracking through a guard.

### Register allocation

The allocator uses Go's `register`, `regMask` and `ID` types for register
numbers, masks and SSA indices. `RegNone` binds the Go constant
`noRegister`. The allocator reads the register file and value state
directly, then calls `assignReg` and `freeReg` on the same `*regAllocState`
that the Go backend uses.

With `-d=gomlssa=16`, the [GoML allocator](ir/pass_regalloc.goml) runs a
linear scan on the scheduled graph. The default path keeps the
[Go allocator](../regalloc.go) available for differential testing.

1. [Global liveness](ir/pass_regflow.goml) propagates next-use distances
   across edges and loops. The global and block-local backwards walks share
   the same [preference rules](ir/pass_regprefs.goml).
2. [Phi merges](ir/pass_merge.goml) select incoming locations.
   [Instruction allocation](ir/pass_regassign.goml) pins constrained inputs,
   handles tied operands, reserves temporaries and assigns outputs.
   [Register selection](ir/pass_regcore.goml) prefers free registers and
   evicts the value whose next use is furthest away. Use lists refer to
   original values even when a copy, reload or rematerialization supplies
   the actual operand.
3. [Spill placement](ir/pass_regspill.goml) chooses a store that dominates
   every restore. [Stack liveness and interference](ir/pass_regspill_live.goml)
   determine which values may [share slots](ir/pass_regspill_slots.goml).
4. [Edge moves](ir/pass_regedge.goml) reconcile predecessor locations with
   the merge, breaking cycles with a spare register or an emergency spill.
   The final sweep deletes unused copies.

The Go bindings expose target masks and ABI constraints, dominator and loop
trees, register and location tables, and individual SSA mutations.
[Allocator regressions](../regalloc_test.go) run both allocators on fresh
graphs and compare fingerprints. Separate tests check [liveness](../goml_pass_regflow_test.go),
[stack slots](../goml_pass_regspill_test.go) and [edge transfers](../goml_pass_regedge_test.go).
The [execution fixture](../../test/testdata/gomlssa_execute.go) keeps integer
and floating-point values live across calls and permutes them around a loop.

## Writing a typed pass

[main.goml](main.goml) composes the phase transitions. The driver and
[optimizer](optimize.goml) are clients of a separate GoML package,
`gssa::ir`. Only that package can read the backing graph, access raw
operands or construct handles. [value.goml](ir/value.goml) defines the concrete
value types. In the initial, target-independent phase, `lookup(f, index)`
returns `Option[Value]`. Matching `Integer(Int32(x))` gives you an `I32`.

This GoML function tries to replace `dst` with `src`.

```goml
use module::ir;

pub fn forward(f: ir::GenericFunction, dst: ir::I32, src: ir::I32) -> () {
    ir::replace(f, ir::IntPair::Pair32(dst, src))
}
```

Both arguments of `Pair32` must be `I32`. Passing an `I64`, `F32` or
`Mem` is a GoML type error. Both `IntExpr::Binary` and `replace` accept
`IntPair`. When the widths are known, construct a pair directly. For
two `IntValue` operands, `ir::pair(x, y)` returns `None` if they differ
in width.

The optimizer collects all integers in one scan and uses one worklist
for all four widths. Each integer phi has a single input type. For example,
`Phi32` takes a `Vec[(EdgeId, I32)]`. The optimizer waits for convergence
before recording edits so a late backedge can invalidate a constant.

| Operation | Static guarantee | Checked at the graph boundary |
| --- | --- | --- |
| `lookup(f, index)` | Accepts a `GenericFunction`. Each variant carries a concrete value type. | ID exists, value is live and its representation is supported. |
| [Integer expressions](ir/integer.goml) | Binary operands are integers of the same width. | Native opcode width agrees with the result and operands. |
| `phi(f, value)` | Each `IntPhi` variant takes inputs of one width. | Result and input widths, predecessor slots, dominance and unresolved inputs. |
| [Load and store](ir/memory.goml) | For example, `Write32` takes `Mem, Ptr32, I32, Mem` and `Read32` takes `I32, Ptr32, Mem`. | Native pointer element, data type and store metadata agree. |
| `replace(f, pair)` | Requires generic SSA and a same-width integer pair, destination first. | Function owner, generation, exact Go type and dominance. |
| [Physical locations](ir/locations.goml) | `location` requires an `AllocatedFunction` and an `AllocatedValue`. `final_location` takes a `FinalFunction` and a `FinalValue`. | Register bounds, stack metadata and selector assignments. |

The concrete types cover integer widths, floating-point widths, booleans,
flags, memory and typed pointers. An integer width groups signed, unsigned
and named types of the same size. The optimizer only performs arithmetic
valid for the entire class. Forwarding a definition still requires exact
Go type identity. Unsupported projections, including integer addresses,
unsafe pointers and phis with unresolved inputs, remain opaque to the pass.
The raw graph retains all native instructions for validation and replay.

### Additional optimizations

With bit 1, [integer rewrites](ir/rewrite_integer.goml) feed the sparse
worklist before early copy elimination. Cancellation, complement and
mask rules use matching widths and modular arithmetic. The [range
analysis](ir/bound_facts.goml) tracks unsigned intervals and bits known
to be zero or one. The [bounds proof](ir/bound_prove.goml) also uses
dominating comparisons. It walks up to 32 dominators and limits each
local query to 128 facts. A proof can replace `IsInBounds` or
`IsSliceInBounds` with true. Unresolved checks proceed to the normal
passes. The [bounds cases](../../test/testdata/gomlssa_bounds/main.go)
cover successful proofs and required panics. Disabling early copy
elimination skips these generic rewrites.

[Memory forwarding](ir/memory.goml) traces up to 64 input memory
operations per integer load. It normalizes typed copies, nil checks and
constant pointer offsets with a separate 32-node address budget.
Stores to disjoint byte ranges on the same base are transparent. All
incoming paths of a memory Phi must agree on one available definition.
At initial memory the pass can reuse a matching load in a strictly
dominating block among the first 64 value IDs. It retains stores and nil
checks. Uncertain aliases, partial overlap, calls, atomics, memory
backedges or budget exhaustion stop the search. [Examples](../../test/testdata/gomlssa_memory/main.go)
exercise both the long store chain and the branch join.

Before `lower` the [vectorizer](ir/pass_autovec.goml) recognizes
zero-based unit-stride loops with two integer loads and one store.
On AMD64, [emission](../goml_pass_autovec.go) processes 16 bytes per
iteration for integer XOR, OR, AND, addition and subtraction. The baseline
uses SSE2. At `GOAMD64=v3` or higher, AND, addition and subtraction
use three-operand VEX encodings. Length, nil and overlap guards keep the
original scalar loop as a fallback and tail. Unsupported shapes, other
targets, instrumentation, `-spectre=index` and `-N` keep scalar code.

### Machine instructions and validation

[MachineInstruction](ir/machine.goml) represents physical inputs,
outputs, moves, spills, reloads, clobbers and Wasm stack operations.
`allocated_machine` and `final_machine` take a function and a value
from the matching phase. The importer checks ABI and fixed registers,
tied results, register masks and temporary conflicts. The existing
instruction visitors retain their opcode views.

Use `gomlssa=64` for the native allocator or `80` for the GoML allocator.
The [independent checker](../goml_validate.go) records symbolic operands
before allocation, tracks register and stack contents through loops, and
checks each incoming Phi edge after allocation. [Differential tests](../goml_validate_test.go)
also interpret seeded programs before and after each enabled generic
pass preceding `lower`. This covers a finite corpus and checks for
specific corruptions. It does not prove all programs equivalent.

## Instruction sets by phase

Each function stores a [typed instruction table](ir/instructions.goml)
indexed by SSA value ID. Phases that share an instruction set can share
analyses while retaining distinct function types for transitions.

| Phases | Instruction type | Available operations |
| --- | --- | --- |
| `Generic` | `GenericInstruction` | Includes late ABI calls and `SelectNAddr`. |
| `CallsExpanded`, `Expanded` | `ExpandedInstruction` | Late calls and result addresses are gone. Pending write barriers are still representable. |
| `Barriered`, `Lowering` | `MixedInstruction` | Portable operations, virtual copies and selected instructions can coexist. Pending write barriers are gone. |
| `Lowered` through `Flagged` | `LoweredInstruction` | Target instructions and the structural operations permitted by `checkLower`, including phis and result selectors. |
| `Allocated`, `Final` | `AllocatedInstruction` | Lowered instructions plus register copies, spills, reloads and register clobbers. |

For example, an early `OpCopy` is a `VirtualCopy`. The instruction set
between `checkLower` and register allocation has no copy variant. A copy
introduced by register allocation is a `RegisterCopy`. Frontend intrinsics
can emit target instructions early, so `Selected` is legal before lowering.
Import still checks the target architecture, the control slot for
`MakeResult` and availability of a dedicated register for `GetG`.

### Visiting allocated instructions

The [visitors](ir/visit.goml) follow block layout and the order of values
within each block. This example collects the source value ID of each spill.
A value can appear more than once.

```goml
use module::ir;

pub fn spilled_values(f: ir::AllocatedFunction) -> Vec[isize] {
    let ids: Vec[isize] = Vec::new();
    ir::visit_allocated(f, |site, op| {
        if let ir::AllocatedInstruction::Spill = op {
            if let Some(id) = ir::operand(site, 0) {
                ids.push(id);
            }
        }
    });
    ids
}
```

Passing the same callback to `visit_scheduled` is a GoML type error.
That visitor supplies a `LoweredInstruction`. To look up one value, use
`allocated_instruction(f, id)`. A hole or an out-of-range ID returns
`None`. The callback can use `opcode_info(site)` to read the native name
and effects and `operand(site, slot)` to get a source value ID. Borrowed
operand lists expire when the graph generation changes.

The importer builds the phase table and checks that every instruction
encodes to the original opcode before replay. The [writer](ir/to_ssa.goml)
obtains opcodes from that phase's encoder. The backing graph retains
operands, types, positions and auxiliary data. Target operations and
unclassified portable operations have opaque opcode types with private
constructors.

## What a phase guarantees

[model.goml](ir/model.goml) defines a distinct function type for each of the
12 phases. Each transition in [pipeline.goml](ir/pipeline.goml) takes one
phase and returns the next.
For example, `reg_alloc` requires a `FlaggedFunction`. Passing the result
of `schedule`, a `ScheduledFunction`, directly to it is a GoML type error.

The host supplies the ordered list of enabled passes and performs
the existing logging, timing, debugging and native checks. Each pass has
a contract specifying the facts it requires, establishes and invalidates.
The driver checks the facts at each transition and rejects an unknown
pass. The graph imported at a boundary must also satisfy its verifier.

| Function type | Established by | Key properties |
| --- | --- | --- |
| `GenericFunction` | SSA construction | Block and value identities, inverse edges, phi slots, use counts, dominance, memory operands and opcode metadata. |
| `CallsExpandedFunction` | expand calls | Late ABI calls have been eliminated. |
| `ExpandedFunction` | decompose builtin | Built-in aggregate phis have been split, including wide integers on 32-bit targets. |
| `BarrieredFunction` | writebarrier | No pending StoreWB, MoveWB or ZeroWB. |
| `LoweringFunction` | lower | Target instructions can coexist with generic operations pending cleanup. |
| `LoweredFunction` | checkLower | Target operations and the permitted structural operations remain. |
| `PreparedFunction` | critical | No critical edges. |
| `LaidOutFunction` | layout | Every non-entry block has a predecessor earlier in layout order. |
| `ScheduledFunction` | schedule | Phis lead the block and local definitions precede ordinary uses. |
| `FlaggedFunction` | flagalloc | Flags must be available at use and live exits. Recomputed flags can retain the original virtual references. |
| `AllocatedFunction` | regalloc | Physical locations and selector outputs are checked. Strict SSA dominance is no longer required. |
| `FinalFunction` | end of enabled passes | Physical locations remain valid. Optional trim may reintroduce critical edges. |

The phase signatures enforce order. Dynamic checks cover graph facts
that depend on the input function or the architecture. The compiler owns
the mutable graph. Every pass and successful edit batch advances
its generation. A stale handle cannot drive a transition or commit edits.
Vector capacities are reused, so retaining a snapshot across a transition
requires a separate arena.

## Representation and edits

* [from_ssa.goml](ir/from_ssa.goml) imports sparse ID arenas and keeps block
  layout separate. A phi input names its destination predecessor slot.
  This preserves distinct edges even if their endpoints coincide.
* [operation.goml](ir/operation.goml) projects frequent operations such as
  integer arithmetic, loads, stores, static calls and phis into variants
  with named operands. Other instructions carry their opcode, exact
  arguments, auxiliary data and effects. Target classification and block
  metadata come from [genops.go](genops.go) and the compiler tables.
* [graphcheck.goml](ir/graphcheck.goml) and [verify.goml](ir/verify.goml) check
  control flow, operands, types, scheduling and phase properties. The
  full memory-chain check waits for cleanup when unused memory, copies
  or orphaned blocks obscure the outgoing chain. Local checks still run.
  Before checkLower a discarded OpInvalid may have dead users. The host
  checks those users with Go SSA's own liveness analysis.
* [locations.goml](ir/locations.goml) distinguishes registers, stack slots,
  tuple outputs, result lists and values without a physical home. A
  register-valued selector must agree with the producer's output.
* [to_ssa.goml](ir/to_ssa.goml) replays a checked graph into its original
  function. Reusing block and value objects preserves identity in named
  values, caches and side tables. Native types, symbols, source positions,
  ABI payloads and locations retain their Go identities. A snapshot is
  local to that compiler invocation.
* [optimize.goml](optimize.goml) runs a worklist over integer facts, copy
  chains and phi inputs, including loop backedges. It uses target widths
  and only forwards definitions available at the replacement point.
  [goml_write.go](../goml_write.go) validates the batch before changing
  the graph. Native reset and copy operations maintain uses and caches.
  The current edit interface supports integer constants and copies.
  CFG rewrites and instruction selection use the pass-local live views.

## Executing SSA before and after optimization

The [GoML interpreter](ir/interpreter.goml) imports and verifies generic SSA.
It selects phi inputs by predecessor slot, updates the phis simultaneously
and evaluates unscheduled instructions in dependency order. Nested calls
share a default budget of 128 block visits. The [driver](../goml_interpreter_test.go)
compares return values, every observable byte and the stop reason, including
writes before a panic. Unbound calls, unsupported operations, unresolved
cycles and exhausted budgets fail the comparison. The [generated interpreter](../goml_generated_test.go)
is compiled only in tests.

The [coverage test](../goml_interpreter_coverage_test.go) checks actual
execution against the compiler's opcode table. The current suite executes
1,773 generic operations, nine early AMD64 intrinsics and all eight generic
block kinds. The remaining six generic entries have distinct roles.
`FwdRef` and `Unknown` have no defined observable value. Register allocation
and liveness introduce `StoreReg`, `LoadReg`, `ClobberReg` and `Clobber`,
which are handled by the native backend.

| Semantics | Implementation and limits |
| --- | --- |
| [Scalars](ir/interpreter_scalar.goml) | Integers are truncated to their width. Floats use IEEE bit patterns. Out-of-range conversions to integers use the Go test host's behavior. |
| [Aggregates and calls](ir/interpreter_values.goml) | Tuples and aggregates use immutable field lists. The [execution environment](../goml_interpreter_env_test.go) binds symbols and code addresses to other SSA functions or Go callbacks. It supplies runtime registers, symbol addresses, stack result addresses and recovery decisions. |
| [Memory](ir/interpreter_memory.goml) | Byte addresses start at one with zero reserved for nil. Each write creates a new target-endian image. Atomics use sequential, single-threaded semantics. Barriers do not simulate GC or scheduling. |
| [SIMD](../goml_interpreter_simd_test.go) | GoML marshals typed operands to lane operations in Go test code for 1,368 opcodes. Hardware comparisons allow estimate errors for reciprocal and reciprocal square root and accept equivalent NaNs. |

The [differential tests](../goml_differential_test.go) use 48 fixed seeds,
three graphs per seed and 1,056 input cases in total. Loops exercise parallel
edges, phi swaps and loop-carried memory. Branches test aliasing, overlapping
stores and panics. A mixed graph connects SIMD, floating-point conversion,
an atomic update, an array and a call. Each graph is checked against an
independent Go calculation, optimized once by `gomlOptimize` and imported
again for comparison on every input. Separate tests cover individual opcodes
and deliberately change observable results.

From the checkout root, run the suite, replay a seed or start fuzzing.
To reproduce a failure, use the `-run=FuzzGoMLDifferential/...` command
printed by Go.

```sh
./bin/go test -count=1 -run '^TestGoML(Interpreter|Vector|Differential)' cmd/compile/internal/ssa
./bin/go test -count=1 -run '^TestGoMLDifferential$/^seed17$' cmd/compile/internal/ssa
./bin/go test -run '^$' -fuzz '^FuzzGoMLDifferential$' -fuzztime=30s -parallel=4 cmd/compile/internal/ssa
```

## Whole-program execution with native backends

[ssadiff](ssadiff/main.go) builds the same program three times with
`-c=1` and `ssa/check/on`. First it traces the native pass loop (32).
Then it compares the GoML passes with verification and replay (54),
reporting the first difference by package, function and pass. The third
build (23) also enables the extra optimizations and can have different intermediate
graphs. Use `-passes=false` to run the original 0/6/7 replay comparison.
Release toolchains can reuse cached builds after a local compiler change.
Use `GOFLAGS=-a` to force a rebuild.

The [fingerprints](../goml_trace.go) include block and value order, edge
slots, instructions, types, auxiliary data, use counts, source positions,
named values and register assignments. The [integration test](../../test/gomlssa_pass_test.go)
also compares entire object files using direct compiler invocations.

Each run must succeed. The tool compares stdout and
stderr separately, byte for byte. Use programs with deterministic output
that are safe to execute three times, including any external effects. To
compare panics, recover in the program and print a stable observation.

```sh
./bin/go install cmd/compile
./bin/go build -o /tmp/ssadiff cmd/compile/internal/ssa/_goml/ssadiff
/tmp/ssadiff src/cmd/compile/internal/test/testdata/gomlssa_execute.go
./bin/go test -count=1 -run '^TestGoMLSSAExecution$' cmd/compile/internal/test
```

In another module, run `/tmp/ssadiff -stdin input.txt ./cmd/example arg1`.
Compiler flags apply to the main package by default. Use
`-pattern 'example.com/project/...'` to cover more packages.
Use `-clobber` to overwrite dead registers and stack slots in every build.
Use `-target linux/arm64` to cross-compile and `-runner` to supply a runner.

`GOMLSSA_CROSS=1` selects 13 Linux architectures and `js/wasm` for both
`TestGoMLSSAPasses` and `TestGoMLSSAExecution`. The former compares
fingerprints and object bytes without executing target code. It checks
32 against 54 for the baseline and 33 against 119 with optimizations
enabled on both sides and symbolic validation on the GoML side.
In cross mode the [isolation test](../../test/gomlssa_rewrite_test.go)
builds a second compiler with traps in place of every native matcher.
A native control compilation must hit a trap. All GoML comparisons use
this isolated compiler.
Only the execution test needs Linux QEMU user emulators and Node.js on PATH.
The optional [hardware test](../goml_interpreter_hardware_amd64_test.go)
uses a temporary Go overlay to invoke `archsimd` on AMD64 machines with
the required AVX-512 extensions and skips unsupported hosts.

```sh
GOMLSSA_CROSS=1 ./bin/go test -count=1 -v -run '^TestGoMLSSAExecution$' cmd/compile/internal/test
GOMLSSA_SIMD=1 ./bin/go test -count=1 -v -run '^TestGoMLVectorHardware$' cmd/compile/internal/ssa
```

## Regeneration and tests

After bootstrapping this tree, put Go 1.26 and GoML 0.1.69 on PATH.
The [build script](../../../build.goml) runs the checkout's Go tool.
From `src/cmd/compile`, run `goml build --list` to discover tasks.
`goml build` checks formatting, generated rules and both binding sets.
`goml build generate` regenerates the rules before the GoML bindings
and in-package Go files. `goml build test` rebuilds the compiler
and runs the native tests. `goml build cross` runs the compile-only matrix,
`goml build ci` runs both, and `goml build execute` runs target binaries.

`goml build bench` measures direct single-worker, non-inlined compiler
invocations on Linux and macOS. It reports elapsed time, peak RSS and
summed text symbol bytes. Separate single-CPU Go benchmarks compare
runtime, bytes and allocations for `typedir=0,gomlssa=0` and
`typedir=1,gomlssa=17` with inlining disabled. Compare the same CPU
and target feature level. The one-in-100 benchmarks measure batches.

Use the checkout's Go toolchain and a GoML build supporting in-package
exports and binding generation. The first generator reads opGen.go and
the architecture definitions. Then `goml bind-go` updates the declarations
in [bindings_generated.goml](ir/bindings_generated.goml) before
`goml export-go` builds the host package. Edit the [binding selection](goml.toml)
when a pass needs more of the Go API. After editing the rules or opcode
tables in `_gen`, run `go generate cmd/compile/internal/ssa` without a
filter so that Go refreshes `opGen.go` and both rule engines before the GoML bindings.
Production roots in [main.goml](main.goml)
use `go_local`. The interpreter and pass coverage probe use
`go_local_test` so their private dependencies stay in
`goml_generated_test.go`. Keep both files and the ownership manifest
together when regenerating.

```sh
export GOROOT="$PWD" GOTOOLCHAIN=local
export PATH="$GOROOT/bin:$HOME/.goml/bin:$PATH"
go generate cmd/compile/internal/ssa
goml bind-go --project src/cmd/compile/internal/ssa/_goml --in-package --check
(cd src/cmd/compile/internal/ssa/_goml && goml check --verify-go)
go install cmd/compile
go test -count=1 -run '^TestGoML' cmd/compile/internal/ssa cmd/compile/internal/test
go test cmd/compile/internal/ssa/_goml/ssadiff
```

When adding a pass, record its contract in `ir/pipeline.goml` and register
its implementation in `ir/passes.goml`. If the pass
establishes a new boundary, give it a phase type, a transition and a
verifier. Keep optional passes out of required boundaries.
[TestGoMLTypeErrors](../goml_value_test.go) compiles both valid and invalid
clients of the IR package when `goml` is on PATH. The integration
tests compare entire object files with and without graph replay and check
the order of emitted phases with normal and disabled optimizations.
