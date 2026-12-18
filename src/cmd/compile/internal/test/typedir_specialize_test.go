package test

import (
	"bytes"
	"internal/testenv"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIRSpecialization(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	const dir = "typedir_specialize"
	raw, opt := typedDump(t, dir, "-N"), typedDump(t, dir)
	for _, tc := range []struct{ caller, callee, result string }{
		{"partial", "adjusted", "const 5 <int>"},
		{"whole", "adjusted", "const 33 <int>"},
		{"propagated", "adjusted", "const 11 <int>"},
		{"chained", "adjusted", "const 4 <int>"},
		{"inverted", "matched", "SUB <int>"},
		{"wrapped", "narrow", "const -119 <int>"},
		{"overflow", "modular", "const 1 <uint64>"},
		{"safeRatio", "ratio", "DIV <int>"},
		{"wide", "shift", "const 128 <int>"},
		{"bypass", "guarded", "name x <int>"},
	} {
		before := typedFunctionDump(t, raw, tc.caller)
		after := typedFunctionDump(t, opt, tc.caller)
		if !bytes.Contains(before, []byte("call "+tc.callee+" ")) || bytes.Contains(after, []byte("call ")) || !bytes.Contains(after, []byte(tc.result)) {
			t.Errorf("%s expected specialization to %s\nbefore:\n%s\nafter:\n%s", tc.caller, tc.result, before, after)
		}
	}
	for _, tc := range []struct{ caller, callee string }{
		{"dynamic", "adjusted"}, {"recurse", "recursive"}, {"negative", "shift"},
		{"zeroRatio", "ratio"}, {"unknown", "ratio"}, {"variable", "ratio"},
		{"indirect", "f"}, {"bounded", "expanding"}, {"effect", "tick"},
		{"global", "state"}, {"delayed", "deferred"}, {"earlyPanic", "early"},
		{"side", "sideEffect"}, {"originalEvaluation", "tick"}, {"trap", "guarded"},
	} {
		body := typedFunctionDump(t, opt, tc.caller)
		if !bytes.Contains(body, []byte("call "+tc.callee+" ")) {
			t.Errorf("%s lost %s:\n%s", tc.caller, tc.callee, body)
		}
	}
	if body := typedFunctionDump(t, opt, "originalEvaluation"); bytes.Contains(body, []byte("call ignore ")) || !bytes.Contains(body, []byte("const 6 <int>")) {
		t.Errorf("expected to fold the result after argument evaluation:\n%s", body)
	}
	if body := typedFunctionDump(t, typedDump(t, dir, "-race"), "partial"); !bytes.Contains(body, []byte("call adjusted ")) {
		t.Errorf("specialized instrumented code:\n%s", body)
	}
}

func TestTypedIRSpecializationCodegen(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	src := filepath.Join("testdata", "typedir_specialize", "main.go")
	obj := filepath.Join(t.TempDir(), "specialize.o")
	compile := func(mode, count string) ([]byte, []byte) {
		t.Helper()
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-S", "-l", "-p=main", "-c="+count, "-d=ssa/check/on,typedir="+mode, "-o", obj, src)
		cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=amd64")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
		data, err := os.ReadFile(obj)
		if err != nil {
			t.Fatal(err)
		}
		_, tail, ok := bytes.Cut(out, []byte("main.partial STEXT"))
		if !ok {
			t.Fatalf("missing partial in assembly:\n%s", out)
		}
		body, _, _ := bytes.Cut(tail, []byte("\nmain."))
		return data, body
	}
	_, before := compile("0", "1")
	serial, after := compile("1", "1")
	parallel, _ := compile("1", "4")
	if !bytes.Equal(serial, parallel) {
		t.Error("specialization changed object contents with compiler concurrency")
	}
	call := []byte("CALL\tmain.adjusted(SB)")
	if !bytes.Contains(before, call) || bytes.Contains(after, call) {
		t.Errorf("expected call elimination with inlining disabled\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestTypedIRSpecializationRun(t *testing.T) {
	testenv.MustHaveGoRun(t)
	t.Parallel()
	for _, mode := range []string{"0", "1"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-l -d=typedir="+mode+",ssa/check/on", filepath.Join("testdata", "typedir_specialize", "main.go"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
}
