// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"bytes"
	"internal/testenv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoMLBindings(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	goml, err := exec.LookPath("goml")
	if err != nil {
		t.Skip("goml not installed")
	}
	for _, project := range []string{"ssa/_goml", "ssagen/_typedir"} {
		t.Run(project, func(t *testing.T) {
			for _, args := range [][]string{
				{"bind-go", "--in-package", "--check"},
				{"check", "--verify-go", "--target-dir", t.TempDir()},
			} {
				cmd := testenv.Command(t, goml, args...)
				cmd.Dir = filepath.Join("..", project)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("goml %s: %v\n%s", strings.Join(args, " "), err, out)
				}
			}
		})
	}
}

func TestGoMLSSA(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	obj := filepath.Join(t.TempDir(), "test.o")
	compile := func(file, debug string, extra ...string) ([]byte, string) {
		t.Helper()
		args := []string{"tool", "compile", "-p=main", "-c=1", "-l", "-d=ssa/check/on," + debug, "-o", obj}
		args = append(args, extra...)
		args = append(args, filepath.Join("testdata", file))
		out, err := testenv.Command(t, testenv.GoToolPath(t), args...).CombinedOutput()
		if err != nil {
			t.Fatalf("compile %v: %v\n%s", args, err, out)
		}
		data, err := os.ReadFile(obj)
		if err != nil {
			t.Fatal(err)
		}
		return data, string(out)
	}
	for _, flags := range [][]string{nil, {"-N"}} {
		for _, frontend := range []string{"typedir=0,", "typedir=1,"} {
			want, _ := compile("typedir.go", frontend+"gomlssa=0", flags...)
			got, _ := compile("typedir.go", frontend+"gomlssa=6", flags...)
			if !bytes.Equal(want, got) {
				t.Errorf("SSA round trip changed object with %s %v", frontend, flags)
			}
		}
	}

	_, trace := compile("gomlssa.go", "gomlssa=15")
	// Inspect the graph before native copy elimination can hide the source
	// of the rewrite. The checks and store still have to execute.
	for _, name := range []string{"readBack", "readLoop"} {
		_, edit, ok := strings.Cut(trace, "GoML SSA for "+name+" [generic] after goml generic ")
		if !ok {
			t.Errorf("no typed load forwarding in %s", name)
			continue
		}
		edit, _, _ = strings.Cut(edit, "GoML SSA for ")
		if strings.Contains(edit, " = Load ") || !strings.Contains(edit, " = Store ") ||
			!strings.Contains(edit, " = Copy ") || strings.Count(edit, " = NilCheck ") != 2 {
			t.Errorf("unexpected typed store-load forwarding in %s:\n%s", name, edit)
		}
	}
	_, fields := compile("gomlssa_memory/main.go", "typedir=1,gomlssa=31")
	for _, tc := range []struct {
		name    string
		forward bool
	}{
		{"update", true}, {"branch", true}, {"mixed", true}, {"reuse", true},
		{"otherLoad", false}, {"different", false}, {"overwrite", false}, {"redirect", false},
		{"called", false}, {"cycle", false},
	} {
		label := "GoML SSA for " + tc.name + " [generic] after "
		_, before, ok := strings.Cut(fields, label+"number lines ")
		before, _, _ = strings.Cut(before, "GoML SSA for ")
		if !ok || !strings.Contains(before, " = Load ") {
			t.Fatalf("missing initial load in %s", tc.name)
		}
		after := before
		if _, edited, ok := strings.Cut(fields, label+"goml generic "); ok {
			after, _, _ = strings.Cut(edited, "GoML SSA for ")
		}
		want := strings.Count(before, " = Load ")
		if tc.forward {
			want--
		}
		if got := strings.Count(after, " = Load "); got != want {
			t.Errorf("%s has %d loads, want %d:\n%s", tc.name, got, want, after)
		}
		for _, op := range []string{" = NilCheck ", " = Store ", " = Phi "} {
			if strings.Count(before, op) != strings.Count(after, op) {
				t.Errorf("changed %s count in %s:\n%s", op, tc.name, after)
			}
		}
	}
	_, dump := compile("typedir_opt.go", "gomlssa=15")
	for _, phase := range []string{
		"[generic] after build", "[generic] after goml generic",
		"[generic] after early phielim and copyelim", "[calls expanded] after expand calls",
		"[expanded] after decompose builtin", "[barriered] after writebarrier",
		"[lowering] after lower", "[lowered] after checkLower", "[prepared] after critical",
		"[laid out] after layout", "[scheduled] after schedule", "[flagged] after flagalloc",
		"[allocated] after regalloc", "[final] after trim",
	} {
		var ok bool
		_, dump, ok = strings.Cut(dump, "GoML SSA for foldChain "+phase+" (generation ")
		if !ok {
			t.Fatalf("missing or out-of-order phase %q", phase)
		}
	}
	for _, flag := range []string{"-N", "-d=ssa/early_phielim_and_copyelim/off"} {
		_, dump = compile("typedir_opt.go", "gomlssa=15", flag)
		if !strings.Contains(dump, "GoML SSA for foldChain [final]") ||
			strings.Contains(dump, "after goml generic") || strings.Contains(dump, "after early phielim and copyelim") {
			t.Errorf("unexpected SSA pass selection with %s", flag)
		}
	}
}

func TestGoMLSSARun(t *testing.T) {
	testenv.MustHaveGoRun(t)
	t.Parallel()
	for _, name := range []string{"gomlssa.go", "gomlssa_memory/main.go", "gomlssa_bounds/main.go", "typedir_opt.go", "typedir.go", "typedir_objects/main.go"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-d=typedir=1,gomlssa=7,ssa/check/on", filepath.Join("testdata", name))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
}

func TestGoMLBoundsCodegen(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	t.Parallel()
	cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-c=1", "-p=main", "-l", "-S", "-d=typedir=1,gomlssa=87,ssa/check/on", "-o", filepath.Join(t.TempDir(), "bounds.o"), filepath.Join("testdata", "gomlssa_bounds", "main.go"))
	cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=amd64")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile bounds: %v\n%s", err, out)
	}
	for _, name := range []string{"sparse", "dynamic", "guarded", "merged", "short", "negative"} {
		_, text, ok := strings.Cut(string(out), "main."+name+" STEXT")
		if !ok {
			t.Fatalf("missing %s in assembly", name)
		}
		text, _, _ = strings.Cut(text, "\nmain.")
		want := name == "short" || name == "negative"
		if strings.Contains(text, "runtime.panicBounds") != want {
			t.Errorf("%s: want bounds check=%t\n%s", name, want, text)
		}
	}
}
