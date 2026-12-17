// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"bytes"
	"internal/testenv"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Compare code generated for the same target. The native backend executes
// the entire function, including runtime calls and target-specific ops.
// Use a single worker per compilation to make failures reproducible.
func TestGoMLSSAExecution(t *testing.T) {
	testenv.MustHaveGoRun(t)
	targets := []string{runtime.GOOS + "/" + runtime.GOARCH}
	if os.Getenv("GOMLSSA_CROSS") == "1" {
		targets = []string{
			"linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64",
			"linux/mips", "linux/mipsle", "linux/mips64", "linux/mips64le",
			"linux/ppc64", "linux/ppc64le", "linux/riscv64", "linux/s390x", "js/wasm",
		}
	}
	tool := filepath.Join(t.TempDir(), "ssadiff.exe")
	build := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", tool, "cmd/compile/internal/ssa/_goml/ssadiff")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build ssadiff: %v\n%s", err, out)
	}
	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			run := func(extra ...string) []byte {
				t.Helper()
				args := append([]string{"-show", "-target", target}, extra...)
				cmd := testenv.Command(t, tool, append(args, "testdata/gomlssa_execute.go")...)
				out, err := cmd.CombinedOutput()
				if err != nil || bytes.Count(out, []byte{'\n'}) != 128 {
					t.Fatalf("expected two matching lines per iteration: %v\n%s", err, out)
				}
				return out
			}
			want := run()
			// Exercise the physical register and stack operations inserted
			// after the generic interpreter's phase, including dead slots.
			if strings.HasSuffix(target, "/amd64") {
				if got := run("-clobber"); !bytes.Equal(got, want) {
					t.Fatal("overwriting dead registers or slots changed program output")
				}
			}
		})
	}
}
