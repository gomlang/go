package test

import (
	"internal/testenv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoMLAutoVectorCodegen(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	src := filepath.Join("testdata", "gomlssa_vector", "main.go")
	obj := filepath.Join(t.TempDir(), "vector.o")
	compile := func(arch, level, mode string, extra ...string) string {
		t.Helper()
		args := []string{"tool", "compile", "-l", "-p=main", "-S", "-d=ssa/check/on,gomlssa=" + mode, "-o", obj}
		args = append(args, extra...)
		cmd := testenv.Command(t, testenv.GoToolPath(t), append(args, src)...)
		cmd.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch, "GOAMD64="+level)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
		return string(out)
	}
	expect := func(text, name, instruction string, want bool) {
		t.Helper()
		_, fn, ok := strings.Cut(text, "main."+name+" STEXT")
		if !ok {
			t.Fatalf("missing %s in assembly", name)
		}
		fn, _, _ = strings.Cut(fn, "\nmain.")
		if strings.Contains(fn, "\t"+instruction+"\t") != want {
			t.Errorf("%s: want %s present=%t\n%s", name, instruction, want, fn)
		}
	}
	v1 := compile("amd64", "v1", "7")
	expect(v1, "xorBytes", "PXOR", true)
	expect(v1, "xorBytes", "MOVUPS", true)
	expect(v1, "xorBytes", "MOVB", true)
	expect(v1, "orWords", "POR", true)
	expect(v1, "addWords", "VPADDD", false)
	expect(v1, "addWords", "PADDL", true)
	expect(v1, "subWords", "PSUBQ", true)
	expect(v1, "andHalves", "PAND", true)
	expect(v1, "withChecks", "PXOR", true)
	for _, name := range []string{"withEffect", "short", "stride"} {
		expect(v1, name, "PXOR", false)
	}
	v3 := compile("amd64", "v3", "23")
	expect(v3, "addWords", "VPADDD", true)
	expect(v3, "subWords", "VPSUBQ", true)
	expect(v3, "andHalves", "VPAND", true)
	expect(compile("amd64", "v1", "1", "-race"), "xorBytes", "PXOR", false)
	expect(compile("amd64", "v1", "6"), "xorBytes", "PXOR", false)
	expect(compile("amd64", "v1", "1", "-N"), "xorBytes", "PXOR", false)
	expect(compile("arm64", "v1", "1"), "xorBytes", "PXOR", false)
}

func TestGoMLAutoVectorRun(t *testing.T) {
	testenv.MustHaveGoRun(t)
	cmd := testenv.Command(t, testenv.GoToolPath(t), "run", "-gcflags=-l -d=gomlssa=7,ssa/check/on", filepath.Join("testdata", "gomlssa_vector", "main.go"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", cmd, err, out)
	}
}
