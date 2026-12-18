package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func goMLCompilerWithoutMatchers(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs("../ssa")
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(src, "rewrite*.go"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	replace := make(map[string]string)
	const trap = "native SSA matcher reached"
	for _, name := range files {
		contents, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(contents, []byte("// Code generated from _gen/")) {
			continue
		}
		file := filepath.Base(name)
		suffix := strings.TrimSuffix(strings.TrimPrefix(file, "rewrite"), ".go")
		var stub strings.Builder
		stub.WriteString("package ssa\n")
		for _, kind := range []string{"Block", "Value"} {
			fmt.Fprintf(&stub, "func rewrite%s%s(*%s) bool { panic(%q) }\n", kind, suffix, kind, trap)
		}
		replace[name] = filepath.Join(dir, file)
		if err := os.WriteFile(replace[name], []byte(stub.String()), 0666); err != nil {
			t.Fatal(err)
		}
	}
	data, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		t.Fatal(err)
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, data, 0666); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "compile.exe")
	cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-overlay", overlay, "-o", exe, "cmd/compile")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", cmd, err, out)
	}
	check := testenv.Command(t, exe, "-p=main", "-c=1", "-o", filepath.Join(dir, "test.o"), "testdata/typedir.go")
	if out, err := check.CombinedOutput(); err == nil || !bytes.Contains(out, []byte(trap)) {
		t.Fatalf("native control did not reach a disabled matcher: %v\n%s", err, out)
	}
	t.Logf("disabled native block and value matchers from %d rule sets", len(replace))
	return exe
}
