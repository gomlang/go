//go:build linux || darwin

package test

import (
	"cmd/internal/objfile"
	"internal/testenv"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

func BenchmarkGoMLCompile(b *testing.B) {
	testenv.MustHaveGoBuild(b)
	dir, err := testenv.Command(b, testenv.GoToolPath(b), "env", "GOTOOLDIR").Output()
	if err != nil {
		b.Fatal(err)
	}
	compiler := filepath.Join(strings.TrimSpace(string(dir)), "compile")
	for _, fixture := range []string{"gomlssa_memory", "gomlssa_bounds", "typedir_objects", "typedir_fusion", "typedir_specialize", "gomlssa_vector"} {
		for _, mode := range []struct{ name, flags string }{
			{"native", "typedir=0,gomlssa=0"},
			{"goml", "typedir=1,gomlssa=17"},
		} {
			b.Run(fixture+"/"+mode.name, func(b *testing.B) {
				src := filepath.Join("testdata", fixture, "main.go")
				out := filepath.Join(b.TempDir(), "bench.o")
				var peak int64
				for b.Loop() {
					cmd := testenv.Command(b, compiler, "-p", "main", "-c=1", "-l", "-d="+mode.flags, "-o", out, src)
					if buf, err := cmd.CombinedOutput(); err != nil {
						b.Fatalf("%v: %s", err, buf)
					}
					peak = max(peak, int64(cmd.ProcessState.SysUsage().(*syscall.Rusage).Maxrss))
				}
				if runtime.GOOS == "linux" {
					peak *= 1024
				}
				b.ReportMetric(float64(peak), "peak-RSS-B")
				file, err := objfile.Open(out)
				if err != nil {
					b.Fatal(err)
				}
				defer file.Close()
				syms, err := file.Symbols()
				if err != nil {
					b.Fatal(err)
				}
				var text int64
				for _, sym := range syms {
					if sym.Code == 'T' || sym.Code == 't' {
						text += sym.Size
					}
				}
				if text <= 0 {
					b.Fatal("object has no code")
				}
				b.ReportMetric(float64(text), "text-B")
			})
		}
	}
}
