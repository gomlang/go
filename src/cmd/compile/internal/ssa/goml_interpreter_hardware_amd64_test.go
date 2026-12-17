// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"internal/cpu"
	"internal/testenv"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Run an independent reference on hosts providing the full instruction set.
// The overlay makes even package-private intrinsics available without any
// changes to simd/archsimd. The generated test only copies raw results.
func TestGoMLVectorHardware(t *testing.T) {
	if os.Getenv("GOMLSSA_SIMD") != "1" {
		t.Skip("set GOMLSSA_SIMD=1 for hardware comparisons")
	}
	testenv.MustHaveGoRun(t)
	if !(cpu.X86.HasAVX512 && cpu.X86.HasAVX512VNNI && cpu.X86.HasAVX512VBMI && cpu.X86.HasAVX512VBMI2 &&
		cpu.X86.HasAVX512BITALG && cpu.X86.HasAVX512VPOPCNTDQ && cpu.X86.HasAVX512GFNI &&
		cpu.X86.HasAVX512VAES && cpu.X86.HasAVX512VPCLMULQDQ && cpu.X86.HasSHA && cpu.X86.HasAES) {
		t.Skip("requires full AVX-512, SHA, AES and GFNI support")
	}
	dir := t.TempDir()
	pkg := filepath.Join(testenv.GOROOT(t), "src", "simd", "archsimd")
	methods := vectorMethods(t, pkg)
	var src strings.Builder
	src.WriteString(`package archsimd
import ("testing";"unsafe";"os")
func TestGoMLProbe(t *testing.T) {
	data,err:=os.ReadFile(os.Getenv("GOML_INPUT"))
	if err!=nil {t.Fatal(err)}
	var results []byte
	for len(data)>0 {
		x,y,z:=data[:64],data[64:128],data[128:192]
		data=data[192:]
`)
	var immediates []int64
	for op := OpZeroSIMD; int(op) < len(opcodeTable); op++ {
		expr, imm := vectorExpression(t, op, methods)
		immediates = append(immediates, imm)
		fmt.Fprintf(&src, "{v:=%s; n:=int(unsafe.Sizeof(v)); results=append(results,byte(n)); results=append(results,unsafe.Slice((*byte)(unsafe.Pointer(&v)),n)...)}\n", expr)
	}
	src.WriteString(`}
	if err:=os.WriteFile(os.Getenv("GOML_OUTPUT"),results,0600);err!=nil {t.Fatal(err)}
}
`)
	write := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	probe := "gomlprobe_test.go"
	overlay, err := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(pkg, probe): write(probe, []byte(src.String()))}})
	if err != nil {
		t.Fatal(err)
	}
	input := hardwareInputs()
	output := filepath.Join(dir, "results")
	cmd := testenv.Command(t, testenv.GoToolPath(t), "test", "-count=1", "-overlay="+write("overlay.json", overlay),
		"-gcflags=simd/archsimd=-d=gomlssa=7,ssa/check/on", "-run=^TestGoMLProbe$", "simd/archsimd")
	cmd.Env = append(os.Environ(), "GOEXPERIMENT=simd", "GOML_INPUT="+write("inputs", input), "GOML_OUTPUT="+output)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("SIMD probe: %v\n%s", err, out)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var checked int
	for len(input) > 0 {
		for i, imm := range immediates {
			op := OpZeroSIMD + Op(i)
			spec := goMLVectors[i]
			args := [][]byte{input[:64], input[64:128], input[128:192]}[:opcodeTable[op].argLen]
			for j := range args {
				size := spec.argSize(j)
				if op == OpIsZeroVec {
					size = 16
				}
				args[j] = args[j][:size]
			}
			// The frontend permutes the Go receiver and arguments for
			// these SSA instructions.
			switch spec.action {
			case "AndNot", "Permute":
				args[0], args[1] = args[1], args[0]
			case "ConcatPermute":
				args[0], args[1], args[2] = args[2], args[0], args[1]
			}
			if len(data) == 0 || int(data[0]) >= len(data) {
				t.Fatalf("truncated probe results at %s", op)
			}
			n := int(data[0])
			got := data[1 : n+1]
			data = data[n+1:]
			want := goMLVectorStep(int(op), imm, args, n)
			if len(want) < n || !spec.matchesHardware(got, want[:n], args) {
				t.Fatalf("%s args %x: hardware %x, interpreter %x", op, args, got, want)
			}
			checked++
		}
		input = input[192:]
	}
	if len(data) > 0 {
		t.Fatalf("extra %d bytes of probe results", len(data))
	}
	t.Logf("%d SIMD hardware comparisons", checked)
}

func vectorMethods(t *testing.T, dir string) map[string]*ast.FuncDecl {
	decls := make(map[string]*ast.FuncDecl)
	for _, name := range []string{"ops_amd64.go", "ops_internal_amd64.go"} {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
				typ := fn.Recv.List[0].Type.(*ast.Ident).Name
				decls[fn.Name.Name+typ] = fn
			}
		}
	}
	return decls
}

func vectorExpression(t *testing.T, op Op, methods map[string]*ast.FuncDecl) (string, int64) {
	operand := func(typ string, i int) string { return fmt.Sprintf("(*(*%s)(unsafe.Pointer(&%c[0])))", typ, "xyz"[i]) }
	name := opcodeTable[op].name
	switch {
	case op == OpZeroSIMD:
		return "Uint8x16{}", 0
	case op == OpIsZeroVec:
		return operand("Uint8x16", 0) + ".IsZero()", 0
	case strings.HasPrefix(name, "IsNaN"):
		return operand(name[5:], 0) + ".IsNaN()", 0
	case strings.HasPrefix(name, "Cvt"):
		from, to, _ := strings.Cut(name[3:], "to")
		if strings.HasPrefix(from, "Mask") {
			return operand(from, 0) + ".ToBits()", 0
		}
		return to + "FromBits(" + operand("uint"+from, 0) + ")", 0
	}
	fn := methods[name]
	if fn == nil {
		t.Fatalf("no native SIMD method for %s", name)
	}
	receiver := operand(fn.Recv.List[0].Type.(*ast.Ident).Name, 0)
	var args []string
	var imm int64
	next := 1
	for _, field := range fn.Type.Params.List {
		typ := field.Type.(*ast.Ident).Name
		for _, param := range field.Names {
			if typ == "uint8" && !(fn.Name.Name == "SetElem" && param.Name == "y") {
				args = append(args, "1")
				imm = 1
				switch {
				case fn.Name.Name == "Select128FromPair":
					imm = 0x11
				case strings.Contains(fn.Name.Name, "Scaled"):
					imm = 0x10
				case fn.Name.Name == "tern":
					imm = 0x27
					args[len(args)-1] = "0x27"
				}
			} else {
				args = append(args, operand(typ, next))
				next++
			}
		}
	}
	return receiver + "." + fn.Name.Name + "(" + strings.Join(args, ",") + ")", imm
}

func hardwareInputs() []byte {
	r := rand.New(rand.NewPCG(0, 0))
	data := make([]byte, 160*192)
	special := [...]float64{0, math.Copysign(0, -1), 1, -1, math.Inf(1), math.Inf(-1), math.NaN(), math.SmallestNonzeroFloat64, math.MaxFloat64, 1.5, -2.5, 0x1p-126, 0x1p-149}
	for k := range 160 {
		row := data[k*192:][:192]
		for i := range 64 {
			row[i], row[i+64], row[i+128] = byte(r.Uint32()), byte(r.Uint32()), byte(r.Uint32())
		}
		if k >= 32 {
			for j := range 8 {
				binary.LittleEndian.PutUint64(row[8*j:], math.Float64bits(special[(k+j)%len(special)]))
				binary.LittleEndian.PutUint64(row[64+8*j:], math.Float64bits(special[(k/len(special)+j)%len(special)]))
			}
		}
	}
	return data
}

func (s goMLVectorSpec) matchesHardware(got, want []byte, args [][]byte) bool {
	if bytes.Equal(got, want) {
		return true
	}
	if s.kind != "Float" || s.mask || s.dest != "" {
		return false
	}
	for i := range len(got) / s.size {
		a := goMLFloatLane(s.size, goMLLane(got, s.size, i))
		b := goMLFloatLane(s.size, goMLLane(want, s.size, i))
		if a == b || math.IsNaN(a) && math.IsNaN(b) {
			continue
		}
		if s.action == "Reciprocal" || s.action == "ReciprocalSqrt" {
			// The estimate instructions have a relative error bound and
			// legacy single-precision variants flush subnormals to zero.
			if !math.IsInf(b, 0) && math.Abs(a-b) <= math.Abs(b)*0.00037 {
				continue
			}
			if s.size == 4 && s.width < 64 {
				x := goMLFloatLane(4, goMLLane(args[0], 4, i))
				if math.Abs(b) < 0x1p-126 && a == 0 || math.Abs(x) < 0x1p-126 && math.IsInf(a, 0) {
					continue
				}
			}
		}
		return false
	}
	return true
}
