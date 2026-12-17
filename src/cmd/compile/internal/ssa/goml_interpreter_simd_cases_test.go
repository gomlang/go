// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"encoding/binary"
	"encoding/hex"
	"math"
	"strings"
	"testing"
)

// Exercise the actual evaluator for every shape, including architectures
// where the Go experiment and the instruction set are unavailable.
func TestGoMLVectorCoverage(t *testing.T) {
	c := testConfig(t)
	for op := OpZeroSIMD; int(op) < len(opcodeTable); op++ {
		if !goMLVectorSupported(op) {
			t.Errorf("unhandled SIMD opcode %s", op)
			continue
		}
		s := goMLVectors[op-OpZeroSIMD]
		width := s.width
		args := make([][]byte, opcodeTable[op].argLen)
		for i := range args {
			n := s.argSize(i)
			if op == OpIsZeroVec {
				n = 16
			}
			args[i] = make([]byte, n)
			for j := range args[i] {
				args[i][j] = byte(73*i + 41*j + 3)
			}
		}
		switch op {
		case OpIsZeroVec:
			width = 1
		case OpZeroSIMD:
			width = 16
		}
		checkVectorFrontend(t, c, op, args, width)
		for _, imm := range []int64{0, 1, -1} {
			got := goMLVectorStep(int(op), imm, args, width)
			if len(got) != max(width, 8) {
				t.Errorf("%s returned %d bytes, want %d", op, len(got), max(width, 8))
				break
			}
			if s.mask {
				packed := goMLVectorStep(int(op), imm, args, 8)
				if len(packed) != 8 {
					t.Fatalf("%s missing compact mask", op)
				}
				for i := range s.lanes {
					if goMLMaskBit(packed, s.size, i) != goMLMaskBit(got, s.size, i) {
						t.Fatalf("%s masked lane %d", op, i)
					}
				}
			}
		}
	}
	for _, op := range []Op{-1, OpAdd64, OpAMD64MOVQconst, Op(len(opcodeTable))} {
		if goMLVectorSupported(op) || goMLVectorStep(int(op), 0, nil, 16) != nil {
			t.Errorf("accepted non-vector opcode %d", op)
		}
	}
	if goMLVectorStep(int(OpAddInt32x4), 0, [][]byte{{1}, {2}}, 16) != nil ||
		goMLVectorStep(int(OpGetHiUint8x32), 0, nil, 16) != nil ||
		goMLVectorStep(int(OpZeroSIMD), 0, nil, 17) != nil {
		t.Fatal("accepted malformed vector instruction")
	}
}

func TestGoMLVectorLanes(t *testing.T) {
	vec := func(d int, words ...uint64) []byte {
		v := make([]byte, d*len(words))
		for i, w := range words {
			goMLPutLane(v, d, i, w)
		}
		return v
	}
	scalar := func(x uint64) []byte { return binary.LittleEndian.AppendUint64(nil, x) }
	check := func(op Op, imm int64, want []byte, args ...[]byte) {
		t.Helper()
		got := goMLVectorStep(int(op), imm, args, len(want))
		if !bytes.Equal(got, want) {
			t.Errorf("%s(%x): got %x, want %x", op, args, got, want)
		}
	}
	x := vec(4, 1, 2, 3, 4)
	y := vec(4, 5, 6, 7, 8)
	mask := vec(4, 0, ^uint64(0), 0, ^uint64(0))
	check(OpCvt8toMask32x4, 0, mask, scalar(0xfa))
	check(OpCvtMask32x4to8, 0, scalar(10), mask)
	check(OpCompressUint32x4, 0, vec(4, 2, 4, 0, 0), x, mask)
	check(OpExpandUint32x4, 0, vec(4, 0, 1, 0, 2), x, scalar(10))
	check(OpSetElemUint32x4, 2, vec(4, 1, 2, 33, 4), x, scalar(33))
	check(OpGetElemUint32x4, 3, scalar(4), x)
	check(OpAndNotUint32x4, 0, vec(4, 4, 4, 4, 8), x, y)
	check(OpternUint32x4, -106, vec(4, 5, 6, 7, 8), x, y, x) // 0x96 = XOR of three inputs
	check(OpConcatPermuteUint32x4, 0, vec(4, 1, 7, 4, 6), vec(4, 0, 6, 3, 13), x, y)
	check(OpShiftLeftConcatUint32x4, 0, vec(4, 2, 5, 6, 9), x, mask, vec(4, 1, 1, 1, 1))
	check(OpShiftAllRightInt32x4, 0, vec(4, 0, ^uint64(0), 0, ^uint64(0)), mask, scalar(64))
	check(OpconcatSelectedConstantUint32x4, -46, vec(4, 3, 1, 6, 8), x, y)
	check(OppermuteScalarsGroupedUint32x8, 0x1b, vec(4, 4, 3, 2, 1, 8, 7, 6, 5), append(x, y...))
	check(OpAddSaturatedInt8x16, 0, bytes.Repeat([]byte{127, 128}, 8), bytes.Repeat([]byte{126, 129}, 8), bytes.Repeat([]byte{3, 253}, 8))
	check(OpSaturateToInt8Int32x4, 0, append([]byte{127, 128, 255, 7}, make([]byte, 12)...), vec(4, 128, 0xffffff7f, 0xffffffff, 7))
	check(OpAddPairsGroupedUint32x8, 0, vec(4, 3, 7, 11, 15, 11, 15, 3, 7), append(x, y...), append(y, x...))
	check(OpDotProductPairsSaturatedUint8x16, 0, bytes.Repeat([]byte{255, 127, 0, 128}, 4), bytes.Repeat([]byte{255}, 16), bytes.Repeat([]byte{127, 127, 128, 128}, 4))
	check(OpblendInt8x16, 0, bytes.Repeat([]byte{1, 2}, 8), bytes.Repeat([]byte{1}, 16), bytes.Repeat([]byte{2}, 16), bytes.Repeat([]byte{127, 128}, 8))
	check(OpIsZeroVec, 0, scalar(1), make([]byte, 32))
	check(OpIsZeroVec, 0, scalar(0), x)
	check(OpIsNaNFloat32x4, 0, scalar(10), vec(4, 0, 0x7fc00000, 0x7f800000, 0xffc00001))
	check(OpConvertToInt32Float32x4, 0, vec(4, 0, 1, 0x80000000, 0x80000000), vec(4, 0, 0x3fe00000, 0x7f800000, 0x7fc00000))
	floats := func(fs ...float64) []byte {
		var v []byte
		for _, f := range fs {
			v = binary.LittleEndian.AppendUint64(v, math.Float64bits(f))
		}
		return v
	}
	check(OpFloorScaledFloat64x2, 0x10, floats(0.5, -1), floats(.75, -.75))
	check(OpCeilScaledResidueFloat64x2, 0x10, floats(-.25, math.Nextafter(-.5, 0)), floats(.75, math.SmallestNonzeroFloat64))
	check(OpMulAddSubFloat64x2, 0, floats(5, 18), floats(2, 3), floats(3, 5), floats(1, 3))
	check(OpReciprocalSqrtFloat64x2, 0, floats(.5, .25), floats(4, 16))
	check(OpScaleFloat64x2, 0, floats(math.Inf(1), 0), floats(math.NaN(), math.NaN()), floats(math.Inf(1), math.Inf(-1)))
	// FIPS 197, AES-128 example after the initial AddRoundKey and round 1.
	h := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	check(OpAESEncryptOneRoundUint8x16, 0, h("89d810e8855ace682d1843d8cb128fe4"), h("00102030405060708090a0b0c0d0e0f0"), h("d6aa74fdd2af72fadaa678f1d6ab76fe"))
	check(OpGaloisFieldMulUint8x16, 0, bytes.Repeat([]byte{0xfe}, 16), bytes.Repeat([]byte{0x57}, 16), bytes.Repeat([]byte{0x13}, 16))
	check(OpcarrylessMultiplyUint64x2, 0x10, vec(8, 5, 0), vec(8, 3, 0), vec(8, 0, 3))
	check(OpSHA1Message1Uint32x4, 0, vec(4, 6, 10, 2, 6), x, y)
}

// Verify the GoML argument/result marshalling before and after the
// optimizer. TestGoMLVectorLanes checks the lane semantics independently.
func checkVectorFrontend(t *testing.T, c *Conf, op Op, args [][]byte, width int) {
	t.Helper()
	s := goMLVectors[op-OpZeroSIMD]
	ty := c.config.Types
	shape := func(n int) *types.Type {
		switch n {
		case 1:
			return ty.UInt8
		case 2:
			return ty.UInt16
		case 4:
			return ty.UInt32
		case 8:
			return ty.UInt64
		case 16:
			return types.TypeVec128
		case 32:
			return types.TypeVec256
		case 64:
			return types.TypeVec512
		}
		t.Fatalf("unknown width %d for %s", n, op)
		return nil
	}
	element := func() *types.Type {
		if s.kind == "Float" {
			if s.size == 4 {
				return ty.Float32
			}
			return ty.Float64
		}
		return shape(s.size)
	}
	flat := func(v []byte) []int64 {
		if len(v) == 8 {
			return []int64{int64(binary.LittleEndian.Uint64(v))}
		}
		out := make([]int64, len(v))
		for i, b := range v {
			out[i] = int64(b)
		}
		return out
	}
	entries := []any{Valu("mem", OpInitMem, types.TypeMem, 0, nil)}
	inputs := []string{"x", "y", "z"}[:len(args)]
	for i, a := range args {
		at := shape(len(a))
		if s.action == "SetElem" && i == 1 {
			at = element()
		}
		entries = append(entries, Valu(inputs[i], OpArg, at, 0, nil))
	}
	result := shape(width)
	switch s.action {
	case "GetElem":
		result = element()
	case "IsZeroVec":
		result = ty.Bool
	case "UnpackMask":
		result = types.TypeMask
	}
	imm := int64(0)
	if opcodeTable[op].auxType == auxUInt8 {
		imm = 1
		if strings.Contains(s.action, "Scaled") {
			imm <<= 4
		}
	}
	entries = append(entries, Valu("v", op, result, imm, nil, inputs...),
		Valu("ret", OpMakeResult, types.NewResults([]*types.Type{result, types.TypeMem}), 0, nil, "v", "mem"), Ret("ret"))
	fn := c.Fun("entry", Bloc("entry", entries...))
	in := executionCase{parts: make(map[ID][]int64)}
	for i, name := range inputs {
		in.parts[fn.values[name].ID] = flat(args[i])
	}
	data := goMLVectorStep(int(op), imm, args, int(result.Size()))
	if data == nil {
		t.Fatalf("unsupported %s", op)
	}
	out := flat(data)
	if result.IsInteger() {
		out[0] = goMLSign(int(result.Size()), uint64(out[0]))
	}
	in.want = observation{stop: "return", returns: out}
	checkDifferential(t, fn.f, []executionCase{in})
}
