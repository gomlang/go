// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"bytes"
	"internal/testenv"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIR(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	goTool := testenv.GoToolPath(t)
	src := filepath.Join("testdata", "typedir.go")
	obj := filepath.Join(t.TempDir(), "test.o")
	compile := func(mode string) ([]byte, []byte) {
		t.Helper()
		cmd := testenv.Command(t, goTool, "tool", "compile", "-p=main", "-c=2", "-l",
			"-d=ssa/check/on,typedir="+mode, "-o", obj, src)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("compile with typedir=%s: %v\n%s", mode, err, out)
		}
		data, err := os.ReadFile(obj)
		if err != nil {
			t.Fatal(err)
		}
		return data, out
	}
	want, _ := compile("0")
	got, dump := compile("2")
	for _, fragment := range []string{
		"typed IR for sum", "loop outer", "LT <bool>", "MUL <int>", "ADD <Count>", "BREAK outer",
		"call tick <int>", "call a.add <int>", "call f <int>", "call large <int>", "defer ", "go ", "closure",
		"interface method", "pointer field", "index <int>", "append <[]int>", "slice to array pointer",
		"copy", "result 0 <[32]int>", "static assertion <[32]int>", "dynamic assertion", "interface switch",
	} {
		if !bytes.Contains(dump, []byte(fragment)) {
			t.Errorf("missing %q in typed IR:\n%s", fragment, dump)
		}
	}
	if bytes.Contains(dump, []byte("native ")) {
		t.Error("unexpected AST fallback in typed IR")
	}
	if !bytes.Equal(got, want) {
		t.Error("typed IR changed the generated object")
	}
}

func TestTypedIRRun(t *testing.T) {
	testenv.MustHaveGoRun(t)
	t.Parallel()
	for _, name := range []string{"typedir.go", "typedir_opt.go", "typedir_fusion/main.go", "typedir_join/main.go", "typedir_contify/main.go", "typedir_alloc/main.go", "typedir_objects/main.go"} {
		for _, flags := range []string{"", "-N -l "} {
			cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags="+flags+"-d=typedir=1,ssa/check/on", filepath.Join("testdata", name))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", cmd, err, out)
			}
		}
	}
}

func TestTypedIRBuiltins(t *testing.T) {
	testenv.MustHaveGoRun(t)
	t.Parallel()
	cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-d=typedir=1,ssa/check/on,checkptr=2", filepath.Join("testdata", "typedir_builtins.go"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, out)
	}
}

// Inspect the typed function before SSA can fold the same operations.
func TestTypedIROptimize(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	obj := filepath.Join(t.TempDir(), "opt.o")
	compile := func(extra ...string) []byte {
		t.Helper()
		args := []string{"tool", "compile", "-p=main", "-l", "-d=ssa/check/on,typedir=2", "-o", obj}
		args = append(args, extra...)
		args = append(args, filepath.Join("testdata", "typedir_opt.go"))
		out, err := testenv.Command(t, testenv.GoToolPath(t), args...).CombinedOutput()
		if err != nil {
			t.Fatalf("compile: %v\n%s", err, out)
		}
		_, tail, ok := bytes.Cut(out, []byte("typed IR for foldChain "))
		if !ok {
			t.Fatalf("missing foldChain in typed dump:\n%s", out)
		}
		body, _, _ := bytes.Cut(tail, []byte("typed IR for "))
		return body
	}
	raw, optimized := compile("-N"), compile()
	for _, fragment := range []string{"ADD <int8>", "CONV <int>", "EQ <bool>", "  if\n", "MUL <int>", "XOR <int>", "const 101 <int>"} {
		if !bytes.Contains(raw, []byte(fragment)) || bytes.Contains(optimized, []byte(fragment)) {
			t.Errorf("expected optimization to remove %q\nbefore:\n%s\nafter:\n%s", fragment, raw, optimized)
		}
	}
	for _, fragment := range []string{"const -128 <int8>", "return", "name x <int>"} {
		if !bytes.Contains(optimized, []byte(fragment)) {
			t.Errorf("missing %q in optimized IR:\n%s", fragment, optimized)
		}
	}
}

// Check the typed body before SSA optimization. Use a target where walk
// lowers range over values with an index.
func typedDump(t *testing.T, dir string, extra ...string) []byte {
	t.Helper()
	return typedDumpFlags(t, dir, append([]string{"-l"}, extra...)...)
}

func typedDumpFlags(t *testing.T, dir string, extra ...string) []byte {
	t.Helper()
	obj := filepath.Join(t.TempDir(), "typed.o")
	args := []string{"tool", "compile", "-p=main", "-d=typedir=2,ssa/check/on", "-o", obj}
	args = append(args, extra...)
	args = append(args, filepath.Join("testdata", dir, "main.go"))
	cmd := testenv.Command(t, testenv.GoToolPath(t), args...)
	cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=amd64")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile: %v\n%s", err, out)
	}
	return out
}

func typedFunctionDump(t *testing.T, dump []byte, name string) []byte {
	t.Helper()
	_, tail, ok := bytes.Cut(dump, []byte("typed IR for "+name+" "))
	if !ok {
		t.Fatalf("missing %s in typed IR", name)
	}
	body, _, _ := bytes.Cut(tail, []byte("typed IR for "))
	return body
}

func TestTypedIRFusion(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	raw, opt := typedDump(t, "typedir_fusion", "-N"), typedDump(t, "typedir_fusion")
	check := func(dump []byte, name string, loops int) []byte {
		t.Helper()
		body := typedFunctionDump(t, dump, name)
		if got := bytes.Count(body, []byte("  loop\n")); got != loops {
			t.Errorf("%s has %d loops, want %d\n%s", name, got, loops, body)
		}
		return body
	}
	for _, name := range []string{"sumIndex", "sumRange", "subtract", "mapTwice", "equalLengths", "mix"} {
		check(raw, name, 2)
		body := check(opt, name, 1)
		if bytes.Contains(body, []byte("name tmp ")) || bytes.Count(body, []byte("call runtime.makeslice ")) != 1 {
			t.Errorf("%s retained a temporary or lost the required allocation check\n%s", name, body)
		}
		if name != "mapTwice" && name != "equalLengths" && !bytes.Contains(body, []byte("  then\n  else\n")) {
			t.Errorf("%s should skip allocation on the fast path\n%s", name, body)
		}
	}
	for _, name := range []string{"reuse", "otherValues", "reverse", "stride", "differentBound", "effects", "canPanic"} {
		check(opt, name, 2)
	}
}

func TestTypedIRJoins(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	raw, opt := typedDump(t, "typedir_join", "-N"), typedDump(t, "typedir_join")
	if bytes.Contains(raw, []byte("join group")) {
		t.Fatal("formed joins with -N")
	}
	check := func(name, part string, want int) {
		t.Helper()
		body := typedFunctionDump(t, opt, name)
		if got := bytes.Count(body, []byte(part)); got != want {
			t.Errorf("%s has %d occurrences of %q, want %d\n%s", name, got, part, want, body)
		}
	}
	// Four paths, two shared consumers and no final comparison.
	check("classify", "join group", 1)
	check("classify", "jump j", 4)
	check("classify", "(k <int>)", 2)
	check("classify", "call high ", 1)
	check("classify", "GT <bool>", 0)
	check("afterJoin", "join j", 2)
	check("afterJoin", "GE <bool>", 0)
	check("mixed", "call probe ", 1)
	check("mixed", "join j", 2)
	check("oneWay", "join j", 1)
	check("oneWay", "call low ", 0)
	for _, name := range []string{"search", "searchCalls", "searchFor"} {
		check(name, "jump j0", 2)
		check(name, "join j", 3)
		check(name, "name found ", 0)
		check(name, "  loop\n", 0)
	}
	check("searchCalls", "call probe ", 1)
	check("chain", "join j", 4)
	check("chain", "EQ <bool>", 1) // x == 0 only
	check("searchChain", "join j", 5)
	check("searchChain", "jump j0", 2)
	check("searchChain", "EQ <bool>", 1) // x[i] == 7 only
	check("partial", "join j", 2)
	check("partial", "EQ <bool>", 1)
	for _, name := range []string{"dynamic", "aliased", "initialized", "extraExit", "liveFlag"} {
		check(name, "join group", 0)
	}
}

func TestTypedIRContify(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	const dir = "typedir_contify"
	raw, opt := typedDump(t, dir, "-N"), typedDump(t, dir)
	if bytes.Contains(raw, []byte("join group")) {
		t.Fatal("contification with -N")
	}
	check := func(dump []byte, name string, edges int) {
		t.Helper()
		body := typedFunctionDump(t, dump, name)
		if bytes.Count(body, []byte("join j0(")) != 1 || bytes.Count(body, []byte("jump j0")) != edges ||
			!bytes.Contains(body, []byte("temp %")) || bytes.Contains(body, []byte("call f ")) ||
			bytes.Contains(body, []byte("code pointer ")) || bytes.Contains(body, []byte("name f ")) {
			t.Errorf("%s: expected one shared body with %d incoming jumps and no closure object\n%s", name, edges, body)
		}
	}
	// The larger example survives inlining with the normal compiler flags.
	check(typedDumpFlags(t, dir), "mix", 2)
	check(opt, "mix", 2)
	check(opt, "many", 4)
	check(opt, "shared", 2)
	check(opt, "noArgs", 2)
	check(opt, "single", 1)
	check(opt, "branched", 2)
	for _, name := range []string{"earlyValue", "byReference", "repeated", "panicBody", "callBody", "different", "escapes"} {
		body := typedFunctionDump(t, opt, name)
		if bytes.Contains(body, []byte("join group")) || !bytes.Contains(body, []byte("call f ")) {
			t.Errorf("%s: expected original closure call\n%s", name, body)
		}
	}
	testenv.MustHaveGoRun(t)
	cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-l -d=typedir=1,ssa/check/on", filepath.Join("testdata", dir, "main.go"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, out)
	}
}

func TestTypedIRAllocations(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	dump := func(flags string) []byte {
		t.Helper()
		// The example imports strings. Use the go command to supply the
		// target's standard library, including inline bodies.
		cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-gcflags="+flags+" -d=typedir=2,ssa/check/on", "-o", filepath.Join(t.TempDir(), "example"), filepath.Join("testdata", "typedir_alloc", "main.go"))
		cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v\n%s", cmd, err, out)
		}
		return out
	}
	check := func(out []byte, fn, have, avoid string) {
		t.Helper()
		body := typedFunctionDump(t, out, fn)
		if !bytes.Contains(body, []byte(have)) || bytes.Contains(body, []byte(avoid)) {
			t.Errorf("%s: want %q, unexpected %q\n%s", fn, have, avoid, body)
		}
	}
	opt := dump("")
	const copyCall = "call runtime.slicebytetostring "
	for _, fn := range []string{"checksum", "runes", "equal", "less", "clone"} {
		check(opt, fn, "temporary string", copyCall)
	}
	for _, fn := range []string{"snapshot", "acrossCall", "escape"} {
		check(opt, fn, copyCall, "temporary string")
	}
	const materialize = "call strings.genSplit "
	for _, fn := range []string{"match", "indexed", "once"} {
		check(opt, fn, "index byte", materialize)
	}
	for _, op := range []string{"split count", "split field 0", "split field 1"} {
		check(opt, "two", op, materialize)
	}
	check(opt, "second", "split field 1", materialize)
	check(opt, "size", "split count", materialize)
	for _, fn := range []string{"address", "keep", "mutate", "multiple", "unicodeFields", "repeated"} {
		check(opt, fn, materialize, "split field")
	}
	check(dump("-l"), "match", "index byte", "call strings.Split ")
	raw := dump("-N -l")
	check(raw, "match", "call strings.Split ", "index byte")
	check(raw, "checksum", copyCall, "temporary string")
	// The allocation must follow the last independent exit but precede
	// the first observable use. Check the position of every allocation.
	position := func(out []byte, fn string, guards, count int) {
		t.Helper()
		body := typedFunctionDump(t, out, fn)
		parts := bytes.Split(body, []byte("new <"))
		if len(parts) != count+1 || bytes.Count(parts[0], []byte(" if\n")) != guards {
			t.Errorf("%s: want %d allocations after %d guards\n%s", fn, count, guards, body)
		}
	}
	position(raw, "buildObject", 0, 1)
	position(opt, "buildObject", 2, 1)
	position(opt, "keepPositive", 1, 1)
	position(opt, "pair", 1, 2)
	position(opt, "observed", 0, 1)
	position(opt, "reassigned", 0, 1)
	position(opt, "earlyUse", 0, 1)
}

func TestTypedIRObjects(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	raw, opt := typedDump(t, "typedir_objects", "-N"), typedDump(t, "typedir_objects")
	check := func(out []byte, fn, typ string, after, count int) {
		t.Helper()
		body := typedFunctionDump(t, out, fn)
		parts := bytes.Split(body, []byte("new <*"+typ+">"))
		if len(parts) != count+1 || bytes.Count(parts[0], []byte(" then\n")) != after {
			t.Errorf("%s: want %d allocations with the first after %d branches\n%s", fn, count, after, body)
		}
	}
	check(raw, "build", "point", 0, 1)
	check(opt, "build", "point", 1, 1)
	check(opt, "filter", "point", 1, 1)
	check(opt, "pair", "point", 1, 2)
	check(opt, "effects", "point", 2, 2)
	check(opt, "boxed", "box", 1, 1)
	check(raw, "process", "point", 0, 1)
	check(opt, "process", "point", 2, 1)
	check(typedDumpFlags(t, "typedir_objects"), "process", "point", 2, 1)
	check(opt, "nested", "envelope", 2, 1)
	for _, fn := range []string{"mutate", "mutateTail", "merged", "reenter"} {
		check(opt, fn, "point", 1, 1)
	}
	for _, fn := range []string{"alias", "twice", "retry", "captured", "shared"} {
		check(opt, fn, "point", 0, 1)
	}
	for _, fragment := range []string{"address <*point>", "pointer field"} {
		before, after := typedFunctionDump(t, raw, "local"), typedFunctionDump(t, opt, "local")
		if !bytes.Contains(before, []byte(fragment)) || bytes.Contains(after, []byte(fragment)) {
			t.Errorf("local: expected scalar replacement to remove %q\nbefore:\n%s\nafter:\n%s", fragment, before, after)
		}
	}
}

func TestTypedIRObjectAllocations(t *testing.T) {
	testenv.MustHaveGoRun(t)
	t.Parallel()
	for _, flags := range []string{"", "-l "} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "test", "-count=1", "-run=^TestObjectAllocations$", "-gcflags="+flags+"-d=typedir=1,ssa/check/on", "./testdata/typedir_objects")
		cmd.Env = append(cmd.Environ(), "GO_TEST_TYPEDIR=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
}
