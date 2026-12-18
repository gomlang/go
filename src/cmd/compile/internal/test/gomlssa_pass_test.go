// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"bytes"
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var goMLSSACrossTargets = []string{
	"linux/386", "linux/amd64", "linux/arm", "linux/arm64", "linux/loong64",
	"linux/mips", "linux/mipsle", "linux/mips64", "linux/mips64le",
	"linux/ppc64", "linux/ppc64le", "linux/riscv64", "linux/s390x", "js/wasm",
}

// Compare every pass in order. A subsequent rewrite can erase an earlier
// mismatch, so checking the object alone would miss some divergences.
func TestGoMLSSAPasses(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	if os.Getenv("GOMLSSA_CROSS") == "1" {
		compiler := goMLCompilerWithoutMatchers(t)
		for _, target := range goMLSSACrossTargets {
			t.Run(target, func(t *testing.T) {
				goos, goarch, _ := strings.Cut(target, "/")
				testGoMLSSAPasses(t, compiler, "GOOS="+goos, "GOARCH="+goarch)
			})
		}
		return
	}
	testGoMLSSAPasses(t, "")
}

func testGoMLSSAPasses(t *testing.T, isolated string, env ...string) {
	tool := testenv.GoToolPath(t)
	const skipCopy = "-d=ssa/early_phielim_and_copyelim/off"

	// typedir.go exercises large aggregate calls, write barriers, loops
	// and short circuits. gomlssa.go adds aliasing and nil-check cases.
	for _, tc := range []struct {
		name, file, flag string
		optimized        bool
	}{
		{"default", "typedir.go", "", false},
		{"noopt", "typedir.go", "-N", false},
		{"skipcopy", "typedir.go", skipCopy, false},
		{"typedir", "typedir.go", "-d=typedir=1", false},
		{"memory", "gomlssa.go", "", false},
		{"fields", "gomlssa_memory/main.go", "-d=typedir=1", true},
		{"bounds", "gomlssa_bounds/main.go", "-d=typedir=1", true},
		{"objects", "typedir_objects/main.go", "-d=typedir=1", true},
		{"specialize", "typedir_specialize/main.go", "-d=typedir=1", true},
		{"vector", "gomlssa_vector/main.go", "-d=typedir=1", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			compile := func(mode, compiler string) ([]string, []byte) {
				t.Helper()
				obj := filepath.Join(dir, mode+".o")
				// One worker keeps functions in the same order on both paths.
				args := []string{"-p=main", "-c=1", "-l", "-d=ssa/check/on,gomlssa=" + mode, "-o", obj}
				if tc.flag != "" {
					args = append(args, tc.flag)
				}
				args = append(args, filepath.Join("testdata", tc.file))
				if compiler == "" {
					compiler = tool
					args = append([]string{"tool", "compile"}, args...)
				}
				cmd := testenv.Command(t, compiler, args...)
				cmd.Env = append(cmd.Environ(), env...)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("compile %v: %v\n%s", args, err, out)
				}
				data, err := os.ReadFile(obj)
				if err != nil {
					t.Fatal(err)
				}
				var trace []string
				for line := range strings.Lines(string(out)) {
					if strings.HasPrefix(line, "SSA-PASS\t") {
						trace = append(trace, line)
					}
				}
				return trace, data
			}
			left, right := "32", "54"
			if tc.optimized {
				left, right = "33", "119"
			}
			want, native := compile(left, "")
			got, goml := compile(right, isolated)
			if len(got) != len(want) {
				t.Fatalf("pass trace length: GoML %d, native %d", len(got), len(want))
			}
			seen := make(map[string]bool)
			for i, line := range want {
				if got[i] != line {
					t.Fatalf("pass trace line %d differs\nnative: %sGoML:   %s", i+1, line, got[i])
				}
				fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
				if len(fields) != 5 || len(fields[4]) != 64 {
					t.Fatalf("malformed pass trace: %q", line)
				}
				seen[fields[3]] = true
			}
			for _, pass := range []string{"number lines", "expand calls", "writebarrier", "lower", "schedule", "regalloc"} {
				if !seen[pass] {
					t.Errorf("missing pass %q", pass)
				}
			}
			if seen["early phielim and copyelim"] != (tc.flag != skipCopy && tc.flag != "-N") || seen["short circuit"] != (tc.flag != "-N") {
				t.Errorf("unexpected optional passes with %q: %v", tc.flag, seen)
			}
			t.Logf("%d pass fingerprints", len(got))
			if !bytes.Equal(native, goml) {
				t.Error("GoML passes changed the object despite identical traces")
			}
		})
	}
}
