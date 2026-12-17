// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"encoding/binary"
	"strings"
	"testing"
)

// Each graph includes address arithmetic that the optimizer must simplify.
// Check both the results and the complete image before and after that edit.
func checkMemoryCases(t *testing.T, fn fun, cases ...executionCase) {
	t.Helper()
	if checkDifferential(t, fn.f, cases) == 0 {
		t.Fatal("no address optimization was committed")
	}
}

// Run the complete generic atomic family, including the target feature
// variants. The old value is -2 in each width, so addition wraps and a
// successful 32-bit CAS compares equal despite the sign-extended argument.
func TestGoMLInterpreterAtomic(t *testing.T) {
	for code, info := range opcodeTable {
		if !info.generic || !strings.HasPrefix(info.name, "Atomic") {
			continue
		}
		t.Run(info.name, func(t *testing.T) {
			c := testConfig(t)
			ty := c.config.Types
			word, literal := ty.UInt64, OpConst64
			old := int64(-2)
			switch {
			case strings.Contains(info.name, "Ptr"):
				word, old = ty.BytePtr, 3
			case strings.Contains(info.name, "8"):
				word, literal = ty.UInt8, OpConst8
			case strings.Contains(info.name, "32"):
				word, literal = ty.UInt32, OpConst32
			}
			size := word.Size()
			image := func(x int64) []byte {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], uint64(x))
				return append(b[:size], 0xab)
			}
			args := []string{"ptr", "x", "m"}
			next, out, result := int64(5), old, word
			switch {
			case strings.HasPrefix(info.name, "AtomicLoad"):
				args, next = []string{"ptr", "m"}, old
			case strings.HasPrefix(info.name, "AtomicStore"):
				result = nil
			case strings.HasPrefix(info.name, "AtomicExchange"):
			case strings.HasPrefix(info.name, "AtomicCompareAndSwap"):
				args, result, out = []string{"ptr", "cmp", "x", "m"}, ty.Bool, 1
			case strings.HasPrefix(info.name, "AtomicAdd"):
				next, out = 3, 3
			case strings.HasPrefix(info.name, "AtomicAnd"):
				next = 4
				if !strings.Contains(info.name, "value") {
					result = nil
				}
			case strings.HasPrefix(info.name, "AtomicOr"):
				next = -1
				if !strings.Contains(info.name, "value") {
					result = nil
				}
			default:
				t.Fatal("missing atomic test case")
			}
			parts := []any{
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("base", OpArg, ty.Uintptr, 0, nil),
				Valu("zero", OpConst64, ty.Uintptr, 0, nil),
				Valu("ptr", OpAdd64, ty.Uintptr, 0, nil, "base", "zero"),
				Valu("x", literal, word, 5, nil),
				Valu("cmp", OpArg, word, 0, nil),
			}
			want := observation{stop: "return", memory: image(next)}
			if result == nil {
				parts = append(parts,
					Valu("op", Op(code), types.TypeMem, 0, nil, args...),
					Valu("ret", OpMakeResult, types.TypeResultMem, 0, nil, "op"))
			} else {
				want.returns = []int64{out}
				parts = append(parts,
					Valu("op", Op(code), types.NewTuple(result, types.TypeMem), 0, nil, args...),
					Valu("value", OpSelect0, result, 0, nil, "op"),
					Valu("mem", OpSelect1, types.TypeMem, 0, nil, "op"),
					Valu("ret", OpMakeResult, types.NewResults([]*types.Type{result, types.TypeMem}), 0, nil, "value", "mem"))
			}
			fn := c.Fun("entry", Bloc("entry", append(parts, Ret("ret"))...))
			base, cmp := fn.values["base"].ID, fn.values["cmp"].ID
			inputs := []executionCase{
				{args: map[ID]int64{base: 1, cmp: old}, initial: image(old), want: want},
				{args: map[ID]int64{base: 0, cmp: old}, initial: image(old), want: observation{stop: "nil pointer", memory: image(old)}},
			}
			if result == ty.Bool {
				inputs = append(inputs, executionCase{args: map[ID]int64{base: 1, cmp: 1}, initial: image(old),
					want: observation{stop: "return", returns: []int64{0}, memory: image(old)}})
			}
			checkMemoryCases(t, fn, inputs...)
		})
	}
}

func TestGoMLInterpreterMemoryVersions(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	for _, wb := range []bool{false, true} {
		move, zero, store := OpMove, OpZero, OpStore
		if wb {
			move, zero, store = OpMoveWB, OpZeroWB, OpStoreWB
		}
		t.Run(move.String(), func(t *testing.T) {
			// The load consumes m0 after overlapping writes have been
			// evaluated. Move must use AuxInt even when Aux says byte.
			fn := c.Fun("entry", Bloc("entry",
				Valu("m0", OpInitMem, types.TypeMem, 0, nil),
				Valu("p", OpConst64, ty.Uintptr, 1, nil),
				Valu("q", OpAdd64, ty.Uintptr, 0, nil, "p", "p"),
				Valu("r", OpConst64, ty.Uintptr, 6, nil),
				Valu("n", OpArg, ty.UInt64, 0, nil),
				Valu("x", OpConst64, ty.UInt64, 0x1234, nil),
				Valu("m1", move, types.TypeMem, 6, ty.UInt8, "q", "p", "m0"),
				Valu("m2", zero, types.TypeMem, 2, ty.UInt8, "r", "m1"),
				Valu("m3", store, types.TypeMem, 0, ty.UInt8, "r", "x", "m2"),
				Valu("m4", OpPubBarrier, types.TypeMem, 0, nil, "m3"),
				Valu("m5", OpPrefetchCache, types.TypeMem, 0, nil, "p", "m4"),
				Valu("m6", OpPrefetchCacheStreamed, types.TypeMem, 0, nil, "q", "m5"),
				Valu("old", OpLoad, ty.Int8, 0, nil, "q", "m0"),
				Valu("eq", OpMemEq, ty.Bool, 0, nil, "p", "q", "n", "m6"),
				Valu("ret", OpMakeResult, types.NewResults([]*types.Type{ty.Int8, ty.Bool, types.TypeMem}), 0, nil, "old", "eq", "m6"),
				Ret("ret")))
			initial := []byte{1, 254, 3, 4, 5, 6, 7, 8}
			want := []byte{1, 1, 254, 3, 4, 0x34, 0, 8}
			n := fn.values["n"].ID
			checkMemoryCases(t, fn,
				executionCase{args: map[ID]int64{n: 1}, initial: initial,
					want: observation{stop: "return", returns: []int64{-2, 1}, memory: want}},
				executionCase{args: map[ID]int64{n: 2}, initial: initial,
					want: observation{stop: "return", returns: []int64{-2, 0}, memory: want}})
		})
	}
}

func TestGoMLInterpreterMemoryAggregate(t *testing.T) {
	for _, arch := range []string{"amd64", "s390x"} {
		t.Run(arch, func(t *testing.T) {
			c := testConfigArch(t, arch)
			ty := c.config.Types
			var order binary.ByteOrder = binary.LittleEndian
			if arch == "s390x" {
				order = binary.BigEndian
			}
			var fields []*types.Field
			for _, field := range []*types.Type{ty.Int8, types.NewArray(ty.UInt16, 2), ty.String,
				types.NewSlice(ty.Int), types.NewInterface(nil), types.Types[types.TCOMPLEX64], ty.Bool} {
				fields = append(fields, types.NewField(src.NoXPos, nil, field))
			}
			record := types.NewStruct(fields)
			n := record.Size()
			initial := bytes.Repeat([]byte{0x55}, int(2*n))
			want := bytes.Clone(initial)
			for i, field := range fields {
				off := record.FieldOff(i)
				for j := int64(0); j < field.Type.Size(); j++ {
					x := byte(0x80 + off + j)
					if field.Type == ty.Bool {
						x = 1
					}
					initial[off+j], want[off+j], want[n+off+j] = x, x, x
				}
			}
			off := record.FieldOff(5)
			fn := c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("p", OpConst64, ty.Uintptr, 1, nil),
				Valu("q", OpConst64, ty.Uintptr, n+1, nil),
				Valu("off", OpConst64, ty.Uintptr, off, nil),
				Valu("r", OpAdd64, ty.Uintptr, 0, nil, "q", "off"),
				Valu("rec", OpDereference, record, 0, nil, "p", "m"),
				Valu("save", OpStore, types.TypeMem, 0, record, "q", "rec", "m"),
				Valu("x", OpLoad, ty.Float32, 0, nil, "r", "save"),
				Valu("ret", OpMakeResult, types.NewResults([]*types.Type{record, ty.Float32, types.TypeMem}), 0, nil, "rec", "x", "save"),
				Ret("ret")))
			// Check the decoded fields independently of the round trip.
			// An incorrect byte order in both directions would cancel out.
			results := []int64{int64(int8(initial[0]))}
			for i := record.FieldOff(1); i < record.FieldOff(1)+4; i += 2 {
				results = append(results, int64(int16(order.Uint16(initial[i:]))))
			}
			for i := record.FieldOff(2); i < off; i += 8 {
				results = append(results, int64(order.Uint64(initial[i:])))
			}
			real := int64(order.Uint32(initial[off:]))
			results = append(results, real, int64(order.Uint32(initial[off+4:])), 1, real)
			checkMemoryCases(t, fn, executionCase{initial: initial, want: observation{stop: "return", returns: results, memory: want}})
		})
	}
}

func TestGoMLInterpreterMaskedLanes(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	for _, test := range []struct {
		load, store Op
		width       int
	}{{OpLoadMasked8, OpStoreMasked8, 1}, {OpLoadMasked16, OpStoreMasked16, 2},
		{OpLoadMasked32, OpStoreMasked32, 4}, {OpLoadMasked64, OpStoreMasked64, 8}} {
		t.Run(test.load.String(), func(t *testing.T) {
			// The final lane extends beyond the image. It is disabled on
			// both operations, and all other disabled loads return zero.
			width := test.width
			n := 32 - width
			mask := int64(1)<<(n/width) - 1
			fn := c.Fun("entry", Bloc("entry",
				Valu("m", OpInitMem, types.TypeMem, 0, nil),
				Valu("base", OpArg, ty.Uintptr, 0, nil),
				Valu("zero", OpConst64, ty.Uintptr, 0, nil),
				Valu("p", OpAdd64, ty.Uintptr, 0, nil, "base", "zero"),
				Valu("q", OpArg, ty.Uintptr, 0, nil),
				Valu("read", OpArg, ty.UInt64, 0, nil),
				Valu("write", OpArg, ty.UInt64, 0, nil),
				Valu("vec", test.load, types.TypeVec256, 0, nil, "p", "read", "m"),
				Valu("save", test.store, types.TypeMem, 0, types.TypeVec256, "q", "write", "vec", "m"),
				Valu("ret", OpMakeResult, types.TypeResultMem, 0, nil, "save"),
				Ret("ret")))
			initial := bytes.Repeat([]byte{0x55}, 2*n)
			for i := range n {
				initial[n+i] = byte(i + 1)
			}
			want := bytes.Clone(initial)
			clear(want[:n])
			copy(want[:width], initial[n:])
			copy(want[2*width:3*width], initial[n+2*width:])
			p, q := fn.values["base"].ID, fn.values["q"].ID
			read, write := fn.values["read"].ID, fn.values["write"].ID
			nilTrap := observation{stop: "nil pointer", memory: initial}
			checkMemoryCases(t, fn,
				executionCase{args: map[ID]int64{p: int64(n + 1), q: 1, read: 5, write: mask}, initial: initial,
					want: observation{stop: "return", memory: want}},
				executionCase{args: map[ID]int64{p: 0, q: 0, read: 0, write: 0}, initial: initial,
					want: observation{stop: "return", memory: initial}},
				executionCase{args: map[ID]int64{p: 0, q: 0, read: 1, write: 0}, initial: initial, want: nilTrap},
				executionCase{args: map[ID]int64{p: 0, q: 0, read: 0, write: 1}, initial: initial, want: nilTrap})
		})
	}
}

func TestGoMLInterpreterMaskedVector(t *testing.T) {
	c := testConfig(t)
	ty := c.config.Types
	fn := c.Fun("entry", Bloc("entry",
		Valu("m", OpInitMem, types.TypeMem, 0, nil),
		Valu("p", OpConst64, ty.Uintptr, 1, nil),
		Valu("q", OpConst64, ty.Uintptr, 17, nil),
		Valu("offset", OpConst64, ty.Uintptr, 16, nil),
		Valu("r", OpAdd64, ty.Uintptr, 0, nil, "q", "offset"),
		Valu("mask", OpLoad, types.TypeVec128, 0, nil, "p", "m"),
		Valu("vec", OpLoadMasked32, types.TypeVec128, 0, nil, "q", "mask", "m"),
		Valu("save", OpStoreMasked32, types.TypeMem, 0, types.TypeVec128, "r", "mask", "vec", "m"),
		Valu("ret", OpMakeResult, types.TypeResultMem, 0, nil, "save"),
		Ret("ret")))
	// Only the high bit of each 32-bit lane is significant. The second
	// and third masks are nonzero but leave the destination untouched.
	initial := make([]byte, 48)
	initial[3], initial[7], initial[8], initial[15] = 128, 1, 128, 255
	for i := 16; i < len(initial); i++ {
		initial[i] = byte(i)
	}
	want := bytes.Clone(initial)
	copy(want[32:36], initial[16:20])
	copy(want[44:48], initial[28:32])
	checkMemoryCases(t, fn, executionCase{initial: initial, want: observation{stop: "return", memory: want}})
}
