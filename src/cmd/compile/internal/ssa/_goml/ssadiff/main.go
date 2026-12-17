// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command ssadiff compares three builds of a deterministic Go program.
// It uses the Go toolchain that built the command, including its native
// backends, linker, ABI and runtime. Program arguments follow the package.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

var (
	target  = flag.String("target", runtime.GOOS+"/"+runtime.GOARCH, "target GOOS/GOARCH")
	runner  = flag.String("runner", "", "path to a target runner (auto-detected for Linux and js/wasm)")
	pattern = flag.String("pattern", "", "apply compiler flags to this package pattern (default main package)")
	input   = flag.String("stdin", "", "read identical program input from this file")
	timeout = flag.Duration("timeout", 30*time.Second, "time limit per execution")
	clobber = flag.Bool("clobber", false, "overwrite dead stack slots and registers in every build")
	passes  = flag.Bool("passes", true, "compare native and GoML pass fingerprints before comparing execution (false checks legacy replay modes)")
	show    = flag.Bool("show", false, "replay the matching output once")
)

func main() {
	log.SetFlags(0)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: ssadiff [flags] package-or-file [program arguments...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}

func targetRunner(goos, arch string) (string, error) {
	if *runner != "" {
		return *runner, nil
	}
	if goos == runtime.GOOS && arch == runtime.GOARCH {
		return "", nil
	}
	if *target == "js/wasm" {
		return filepath.Join(runtime.GOROOT(), "lib/wasm/go_js_wasm_exec"), nil
	}
	if goos != "linux" {
		return "", fmt.Errorf("specify -runner for %s", *target)
	}
	cpu := map[string]string{
		"386": "i386", "amd64": "x86_64", "arm64": "aarch64", "loong64": "loongarch64",
		"mipsle": "mipsel", "mips64le": "mips64el",
	}[arch]
	if cpu == "" {
		cpu = arch
	}
	return "qemu-" + cpu, nil
}

type output struct{ stdout, stderr bytes.Buffer }

func compare() error {
	goos, arch, ok := strings.Cut(*target, "/")
	if !ok || goos == "" || arch == "" {
		return fmt.Errorf("expected GOOS/GOARCH, got %q", *target)
	}
	run, err := targetRunner(goos, arch)
	if err != nil {
		return err
	}
	var stdin []byte
	if *input != "" {
		stdin, err = os.ReadFile(*input)
		if err != nil {
			return err
		}
	}
	dir, err := os.MkdirTemp("", "ssadiff-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	// Reuse the executable name so os.Args[0] agrees in all three runs.
	exe := filepath.Join(dir, "app.exe")
	tool := filepath.Join(runtime.GOROOT(), "bin/go")
	var baseline *output
	modes := []string{"0", "6", "7"}
	if *passes {
		// 32 alone traces the native loop. 54 enables the GoML passes,
		// verification, replay and tracing. 23 also runs propagation,
		// which intentionally changes the graph and is checked by execution.
		modes = []string{"32", "54", "23"}
	}
	var reference []string
	for i, mode := range modes {
		flags := "-c=1 -d=gomlssa=" + mode + ",ssa/check/on"
		if *clobber {
			flags += " -clobberdead -clobberdeadreg"
		}
		if *pattern != "" {
			flags = *pattern + "=" + flags
		}
		build := exec.Command(tool, "build", "-o", exe, "-gcflags="+flags, flag.Arg(0))
		build.Env = append(os.Environ(), "GOROOT="+runtime.GOROOT(), "GOTOOLCHAIN=local", "GOOS="+goos, "GOARCH="+arch)
		if goos != runtime.GOOS || arch != runtime.GOARCH {
			build.Env = append(build.Env, "CGO_ENABLED=0")
		}
		log, err := build.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s mode %s build: %w\n%s", *target, mode, err, diagnostics(log))
		}
		if *passes && i < 2 {
			trace := passTrace(log)
			if len(trace) == 0 {
				return fmt.Errorf("no SSA pass traces for %q in mode %s, check -pattern and the installed compiler", flag.Arg(0), mode)
			}
			if i == 0 {
				reference = trace
			} else if err := comparePasses(reference, trace); err != nil {
				return err
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		args := append([]string{exe}, flag.Args()[1:]...)
		if run != "" {
			args = append([]string{run}, args...)
		}
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		if *target == "js/wasm" {
			// The Wasm loader has a small fixed argument and environment area.
			cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
		}
		got := new(output)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(stdin), &got.stdout, &got.stderr
		err = cmd.Run()
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		cancel()
		if err != nil {
			return fmt.Errorf("%s mode %s execution: %w\n%s", *target, mode, err, &got.stderr)
		}
		if baseline == nil {
			baseline = got
			continue
		}
		if err := diff(modes[0], mode, "stdout", baseline.stdout.Bytes(), got.stdout.Bytes()); err != nil {
			return err
		}
		if err := diff(modes[0], mode, "stderr", baseline.stderr.Bytes(), got.stderr.Bytes()); err != nil {
			return err
		}
	}
	if *show {
		_, _ = baseline.stdout.WriteTo(os.Stdout)
		_, _ = baseline.stderr.WriteTo(os.Stderr)
	} else {
		if *passes {
			fmt.Printf("%s matched %d SSA pass fingerprints\n", *target, len(reference))
		}
		fmt.Printf("%s matched modes %s (%d stdout bytes, %d stderr bytes)\n", *target, strings.Join(modes, ", "), baseline.stdout.Len(), baseline.stderr.Len())
	}
	return nil
}

const tracePrefix = "SSA-PASS\t"

// go build can report different packages in any order. Within each
// package -c=1 makes both function order and pass order significant.
func passTrace(out []byte) []string {
	var trace []string
	for line := range bytes.Lines(out) {
		if bytes.HasPrefix(line, []byte(tracePrefix)) {
			trace = append(trace, string(bytes.TrimSpace(line[len(tracePrefix):])))
		}
	}
	slices.SortStableFunc(trace, func(a, b string) int {
		x, _, _ := strings.Cut(a, "\t")
		y, _, _ := strings.Cut(b, "\t")
		return strings.Compare(x, y)
	})
	return trace
}

func comparePasses(want, got []string) error {
	for i := 0; i < min(len(want), len(got)); i++ {
		if want[i] != got[i] {
			return fmt.Errorf("SSA divergence at record %d\nnative  %s\nGoML    %s", i+1, want[i], got[i])
		}
	}
	if len(want) != len(got) {
		return fmt.Errorf("SSA trace length differs, native %d, GoML %d", len(want), len(got))
	}
	return nil
}

func diagnostics(out []byte) []byte {
	var buf bytes.Buffer
	for line := range bytes.Lines(out) {
		if !bytes.HasPrefix(line, []byte(tracePrefix)) {
			buf.Write(line)
		}
	}
	return buf.Bytes()
}

func diff(base, mode, stream string, want, got []byte) error {
	if bytes.Equal(want, got) {
		return nil
	}
	i := 0
	for i < min(len(got), len(want)) && got[i] == want[i] {
		i++
	}
	return fmt.Errorf("%s %s differs at byte %d, mode %s has %q, mode %s has %q", *target, stream, i, base, want[i:min(i+80, len(want))], mode, got[i:min(i+80, len(got))])
}
