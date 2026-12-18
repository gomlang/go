# GoML typed IR in cmd/compile

The experimental path has two stages. Before escape analysis, GoML
analyzes a typed view of local objects and chooses where to allocate
them. After `walk`, `ssagen.buildssa` translates the complete walked
`ir.Func.Body` into a typed function, verifies it, runs GoML optimizations
when enabled and verifies it again before emitting Go SSA.
Both SSA paths share the same prologue, variable and memory tracking, phi
insertion, SSA optimizer and code generator.

## Try it

From the root of this Go tree, build the compiler and run the example.

```sh
./bin/go install cmd/compile
example=src/cmd/compile/internal/test/testdata/typedir.go
./bin/go run -gcflags='-d=typedir=1,ssa/check/on' "$example"
./bin/go tool compile -p main -l -d=typedir=2 -o /dev/null "$example"
```

The default is `-d=typedir=0`. Level 1 enables strict lowering. Level 2 also
prints the typed body of each function, including the result type of every
expression. The compiler's `-N` flag disables both stages of optimization.
To inspect a single function alongside the compiler AST and SSA
passes, use the `typedIR` column in the HTML produced by this command.

```sh
GOSSAFUNC=sum ./bin/go tool compile -p main -l -d=typedir=1 -o /dev/null "$example"
```

## Partial escape analysis and scalar replacement

[TypedObjects](../typedir_objects.go) runs after inlining and dead-local
elimination, before the compiler analyzes escapes. For each eligible
allocation, [objects.goml](objects.goml) builds a `VirtualObject` with
field types, indexed uses and a count of subsequent returns. Compiler
nodes stay in the frontend. GoML validates the complete use list before
requesting edits. The regular escape pass then analyzes the new sites
and any pointers stored in the fields.

```go
p := &Point{X: x, Y: x + 1}
if x > 0 {
    p.X *= 2
}
if save {
    publish(p)
}
return p.X + p.Y
```

The initializer computes the original fields once. The first branch
updates a local slot. Only the `save` arm allocates a `Point`. A call
can change its fields before returning, so the sum observes those writes.
After the branches rejoin, the pass uses either a field snapshot for a
read-only return or a reference to the local slot or published field for
code that can still observe aliasing. A direct pointer return can also
materialize the object from the current slots. A path returning `nil`
still evaluates the initializer, including calls and panics.

Eligible top-level definitions use `new(T)` or `&T{...}` with up to
eight scalar, pointer or string fields, including one level of nested
struct fields. One arm of a top-level `if` may publish the object once
through a global assignment or a single-argument call, including its
inlined form. The pass declines unsupported aliases, address-taking,
captures, repeated publication and unsafe control flow. It skips
instrumented builds. At most four sites may materialize one object.
A constructor returning the pointer on every exit stays intact.

Run the [examples](../../test/testdata/typedir_objects/main.go) and compare
allocations with the pass disabled and enabled. The `PublishOneIn100` cases
count allocations per batch of 100 calls.

```sh
pkg=cmd/compile/internal/test/testdata/typedir_objects
for mode in 0 1; do
    ./bin/go test -gcflags="-d=typedir=$mode" -bench 'Objects|Process' -benchmem -cpu 1 -count 5 "$pkg"
done
```

## Optimizations before SSA

[Call specialization](specialize.goml) summarizes small, pure integer
and boolean functions in the current compilation queue before parallel
SSA construction. A direct call needs one to six matching scalar
arguments, at least one constant, and a single result. Other arguments
must be side-effect-free local reads. A known guard can discard a branch,
including a trap on the untaken path. A remaining division or shift needs
a safe constant divisor or count. The pass limits summary collection to
48 nodes per candidate and expansion to 24 nodes per call. It leaves
recursive or effectful callees, wrappers, explicit pragmas, instrumented
builds and `-N` alone.

Compare the [specialization examples](../../test/testdata/typedir_specialize/main.go)
with ordinary inlining disabled.

```sh
for mode in 0 1; do
    ./bin/go test -gcflags="-l -d=typedir=$mode" -run '^$' -bench . -benchmem -cpu 1 \
        cmd/compile/internal/test/testdata/typedir_specialize
done
```

[Loop fusion](fusion.goml) looks for adjacent, full traversals of equal
length at the top level of a function. For example, given an integer slice
`x`, the following code can accumulate each computed value directly.

```go
tmp := make([]int, len(x))
for i, v := range x {
    tmp[i] = v*2 + 3
}
s := 0
for _, v := range tmp {
    s += v
}
```

The second loop may also transform each value into a fresh output slice.
The pass checks the lowered allocation, loop initializers, bounds, step,
index bindings and all references to the temporary. It accepts indexed
`range`, index-based lowering of `range` with values, and unit-stride
`for` loops starting at zero. It preserves the order of reduction and
requires side-effect-free integer expressions that cannot panic. It skips
instrumented code, functions containing labels and unrecognized shapes.

For a reduction, the fast path omits the backing store. Above 1 GiB it
retains the original `makeslice` so an invalid length can still panic.
For a second transform, the output allocation performs the same size check.
The [examples](../../test/testdata/typedir_fusion/main.go) include cases that
must retain both loops. Run the benchmarks from this Go tree's root.

```sh
pkg=cmd/compile/internal/test/testdata/typedir_fusion
for mode in 0 1; do
    ./bin/go test -gcflags="-d=typedir=$mode" -bench Fusion -benchmem -cpu 1 -count 5 "$pkg"
done
```

[Local simplification](simplify.goml) propagates integer, boolean and string
constants from explicit stores to stack locals whose addresses are never
taken. It discards this information at control-flow joins, loop headers
and labels. Conditional initializers cannot export assignments to the
enclosing block.

[Expression folding](fold.goml) runs after visiting operands, so a folded
child can simplify its parent in the same pass. Integer operations and
conversions use the target type's width and signedness. Division by zero
and negative shifts retain the runtime operation. The pass also simplifies
neutral operands such as `x + 0`, double negations, short-circuit conditions
and constant string lengths. It leaves floating-point arithmetic alone.

Constant conditions select the reachable branch and preserve any required
initializers. The pass keeps labelled branches intact. It removes empty
statements and unreachable code up to the next label after a return,
unconditional jump or tail call. Jump tables retain their default path.

To inspect the result, compare the `foldChain` function in the two dumps.

```sh
src=src/cmd/compile/internal/test/testdata/typedir_opt.go
./bin/go tool compile -p main -l -N -d=typedir=2 -o /dev/null "$src"
./bin/go tool compile -p main -l -d=typedir=2 -o /dev/null "$src"
```

In this example, adding one to a local `int8` holding 127 yields -128.
The next comparison folds to true and the chosen return simplifies to
`return x`. The typed dump is produced before the SSA optimizer runs.

## Avoiding allocations on early exits

[Allocation sinking](sink.goml) delays a fresh `new(T)` or `&T{}` until
after independent early exits in the same block. For example, the first
return below no longer needs to allocate a result.

```go
p := &Result{}
if len(items) == 0 {
    return nil
}
p.Value = items[0]
return p
```

The object may escape on the successful path. The pass checks both the
destination and the compiler temporary used to initialize a composite
literal. Reads, writes and call keep-alive operands all count as uses.
An independent call may cross the allocation, including a call that
computes the guard. Labels, nested loops, join groups, deferred calls
and goroutine launches stop the search. The pass examines up to twelve
following statements and keeps the allocation in the current loop
iteration. A `continue` can therefore skip the allocation without
sharing an object across iterations. Instrumented builds retain the
original order.

## Removing temporary strings and slices

[Read-only conversions](alloc.goml) can replace a nonescaping
`s := string(b)` with a temporary string backed by the bytes of `b`.
The pass validates the runtime conversion and accounts for every use of
the local string, including the header copy used by string range. Allowed
uses include length, indexing, comparisons, UTF-8 decoding and a conversion
back to an independent writable byte slice. An unknown call, a potential
write through another slice or pointer, or a use that could expose the
string keeps the original copy.

[Split consumers](split.goml) recognize the standard library's
`strings.Split` with a constant one-byte separator. Two common cases can
avoid allocating the slice of string headers.

* A direct range scans the remaining string with `IndexByte`. It visits
  the last field even if it is empty. The loop keeps its original index
  binding, label and user body, so an early exit stops the search.
* After inlining, a result used only by `len`, `[0]` or `[1]` can instead
  use `SplitCount` and `SplitField`. The input is evaluated once. Indexing
  the second field still checks for a missing separator at the original
  read, including the case where a length guard skips the read. To limit
  rescanning, the pass accepts at most three reads at the defining loop
  depth. Taking a field address, writing an element, returning the slice
  or using an unsupported index keeps the original allocation.

Both optimizations leave instrumented builds alone. Run the examples with
each setting of the experimental flag and compare bytes and allocations
per operation. The examples use the same input for both settings.

```sh
dir=src/cmd/compile/internal/test/testdata/typedir_alloc
for mode in 0 1; do
    ./bin/go test -gcflags="-d=typedir=$mode" -run='^$' -bench='Alloc|Sink' -benchmem \
        "$dir/main.go" "$dir/alloc_test.go"
done
```

## Join points and conditional consumers

[Join formation](joins.goml) adapts case-of-case, `jfloat` and `jfloatrec`
from Maurer et al., [Compiling without Continuations](https://simon.peytonjones.org/assets/pdfs/compiling-without-continuations.pdf)
(PLDI 2017, sections 2, 3 and 5). Ordinary Go statements and expressions
stay in direct style. A `Join` binds numbered points local to one group.
Only a `Tail` can jump to one of these points. A tail runs its initializer,
then makes a conditional choice or transfers control with typed arguments.
A point runs its body and optionally ends in another tail. Falling through
a point without a tail exits the group.

The optimizer runs after local simplification. It recognizes two patterns.

* A tree of branches assigns a scalar that the next `if` tests. Given a
  known value, the pass selects the destination immediately. A remaining
  dynamic boolean is evaluated once on its original path. Multiple paths
  can enter the same consumer with different arguments. Unused consumers
  disappear, and a private discriminant can be removed entirely.
* A complete indexed traversal sets a private boolean and breaks on a hit.
  A recursive point carries the index. The match and exhaustion edges
  enter separate consumers. The predicate initializer stays inside the
  loop after the range bindings.

For a further adjacent test the optimizer examines only exits from the
current group. It can move the test into those exits when all of them
supply the tested value. Existing jumps, including backedges, retain
their targets. The pass leaves functions with labels alone and requires
an unaliased SSA local. It skips consumer tests with initializers and
branches for which no result is known.

The verifier checks target scope, argument count, parameter uniqueness
and type identity. SSA emission allocates all target blocks first.
It evaluates jump arguments from left to right before rebinding the
parameters, using Go's normal variable and phi machinery. A parameterless
jump without an initializer can become a direct conditional edge.

Inspect `classify`, `chain` and `searchChain` in the [examples](../../test/testdata/typedir_join/main.go).

```sh
pkg=cmd/compile/internal/test/testdata/typedir_join
./bin/go tool compile -p main -l -d=typedir=2,ssa/check/on -o /dev/null "src/$pkg/main.go"
for mode in 0 1; do
    ./bin/go test -gcflags="-d=typedir=$mode" -bench . -benchmem -cpu 1 -count 5 "$pkg"
done
```

## Turning closure calls into jumps

[Contification](contify.goml) adapts the shared return context criterion
in section 4 of [Compiling without Continuations](https://simon.peytonjones.org/assets/pdfs/compiling-without-continuations.pdf).
It runs before the other simplifications. For example, both calls in
this Go function can jump to one point with a different argument.

```go
func adjust(x, bias int) int {
    f := func(y int) int { return y*y + bias }
    if x < 0 {
        return f(-x)
    }
    return f(x+1)
}
```

The ordinary Go inliner may already eliminate small examples like this
one. [The test program](../../test/testdata/typedir_contify/main.go) also
includes a larger function, `mix`, that reaches the pass with normal
inlining enabled.

* The frontend can lower the bodies of captured children in the parent's
  compilation queue. They have already passed through `walk`, and the Go
  compiler schedules their SSA compilation after the parent. Only this
  frontend step accesses the child AST.
* The pass matches the stack closure construction and checks all uses of
  its function variable, code pointer and environment. It saves by-value
  captures at the original definition. Each parameter, capture and local
  has its own typed virtual place with a fresh caller-local `ValueID`.
* Calls can return directly or assign to the same local before a common
  suffix. Arguments retain their evaluation order. A child return can
  exit the caller only in the direct-return case. A failed match leaves
  the complete original construction and calls in place.
* The current subset covers one scalar result, integers and booleans,
  local assignments, conditionals and non-panicking arithmetic. Escaping
  closures, reference captures, instrumented builds, labels, deferred
  calls and child bodies with calls are excluded. The separate child is
  still compiled. The linker can drop it when no references remain.

```sh
pkg=cmd/compile/internal/test/testdata/typedir_contify
./bin/go tool compile -p main -l -d=typedir=2,ssa/check/on -o /dev/null "src/$pkg/main.go"
for mode in 0 1; do
    ./bin/go test -gcflags="-d=typedir=$mode" -bench Mix -benchmem -cpu 1 -count 5 "$pkg"
done
```

## Representation and lowering

This IR covers the body operations accepted by `ssagen` after `walk`. By
this point, type checking, instantiation, escape analysis and the lowering
of constructs such as range, switch and select have already run. For example,
a switch can arrive as branches, a jump table or an interface switch.

1. [model.goml](model.goml) defines a function with a signature, locals and
   a structured body. Expressions have a Go type and an ordered initializer
   block. A `Place` represents a variable, symbol, dereference, field, index
   or call result. Loads, stores and address computations use those places.
   Symbols, names and types retain their compiler identities.
2. [from_ast.goml](from_ast.goml) reads the compiler AST through
   [typedir_ast.go](../typedir_ast.go). This frontend reads the walked
   expression and statement nodes. It translates the complete operand trees
   before returning the typed function.
3. [visit.goml](visit.goml) visits initializers before each statement or
   expression. Entry and exit callbacks can replace a node's `kind`
   through its GoML `Ref`. The exit callback for a block may compact its
   statements once traversal is complete.
   [verify.goml](verify.goml) checks boolean conditions, store modes, call arity
   and runtime type operands. [dump.goml](dump.goml) prints the optimized IR.
4. [to_ssa.goml](to_ssa.goml) emits control flow, including short-circuit
   expressions, labelled branches, loops and returns. It preserves source
   positions and the statement boundaries used for debugging.
5. [memory.goml](memory.goml) handles address and value contexts, aggregate
   reconstruction for promoted variables, and copies of large values.
   [values.goml](values.goml) handles conversions, slice bounds, delayed
   pointer checks, heap moves and append. [calls.goml](calls.goml) supplies
   targets and arguments to the shared ABI code on demand, including the
   ordinary-call branch of CPU-dependent intrinsics.

## Boundary with the Go compiler

[TypedObjects](../typedir_objects.go) invokes `optimizeTypedObject`
before escape analysis. After walk, [PrepareTypedBody](../typedir_specialize.go)
collects the shared read-only summaries. Each worker calls
`lowerTypedFunction` to consume the AST, `specializeTypedFunction` to
optimize the typed body and `emitTypedFunction` to emit into the existing
SSA builder. `simplifyTypedFunction` is available with an empty summary set. An unknown operation or entry into the AST statement,
expression or call evaluator in typed mode is a compiler error.

* [ValueID](../typedir_ids.go) identifies a temporary across basic blocks.
  Both phi insertion algorithms use the same key for its definitions and
  uses. Named variables retain their `*ir.Name` for liveness and debugging.
* `StorageID` identifies shared storage for slice operations. During lowering
  a function-local map gives repeated uses of the same AST operand the same
  ID. The map is discarded when lowering returns. A pass that creates a fresh
  temporary or backing store must give it a fresh ID. Zero is reserved.
* `CallInfo` records the ID, position, signature, result type and a copy of
  the keep-alive list. Targets and arguments are typed operands. The Go ABI
  helpers and CPU-dependent intrinsics can request those operands lazily,
  including on the ordinary call path.

The compiler still owns the function, its original body, symbol identities,
Go types and source positions. The typed body is independent of the operand
trees, but it shares compiler metadata. It is an in-process representation.
The original function remains available for compiler diagnostics and for
the other phases of compilation.

When adding a walked operation, update the model, frontend, visitor,
printer, verifier and SSA lowering together. `TestTypedIROpcodes` compares
the native `ir.Op` constants handled by the generated frontend with the switches in `ssa.go`.
The unit tests check ID allocation, detach calls from their source nodes,
and rewrite an expression before branch folding. End-to-end tests exercise
optimized and unoptimized builds, compare object files and run the SSA
and checkptr checks.

## Regenerate and test

The checked-in [generated Go file](../typedir_generated.go) lets the Go
toolchain bootstrap without GoML. To edit the passes, use a GoML build
supporting in-package exports and binding generation. Run these commands
from the Go tree root. With GoML 0.1.69, the shared
[build script](../../../build.goml) also provides `goml build generate`,
`goml build ci` and `goml build bench` from `src/cmd/compile`.

```sh
export GOROOT="$PWD" GOTOOLCHAIN=local
export PATH="$GOROOT/bin:$HOME/.goml/bin:$PATH"
./bin/go generate cmd/compile/internal/ssagen
goml bind-go --project src/cmd/compile/internal/ssagen/_typedir --in-package --check
(cd src/cmd/compile/internal/ssagen/_typedir && goml fmt --check && goml check --verify-go)
./bin/go install cmd/compile
./bin/go test -count=1 -run '^TestTypedIR' cmd/compile/internal/ssagen cmd/compile/internal/test
./bin/go build -a -gcflags=all=-d=typedir=1,ssa/check/on std cmd/compile
```

The [manifest](goml.toml) selects the host package and Go declarations.
`go generate` runs `goml bind-go` to refresh [bindings_generated.goml](bindings_generated.goml)
before `goml export-go`. The frontend uses the named `ir.Nodes` slice for
node lists, including the result of `Node.Init()`. The `go_local`
entry points pass the internal function representation between lowering,
simplification and emission within that package. Regenerate all entries
together and keep the output file with its ownership manifest.
