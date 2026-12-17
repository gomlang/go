// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"encoding/binary"
	"math"
	"math/big"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
)

// The generic SIMD opcode names encode the receiver type. The other
// operands and result can have different lane counts, types and sizes.
// Decode once so execution doesn't need the target instruction tables.
type goMLVectorSpec struct {
	action         string
	kind           string
	size, lanes    int // input lane size in bytes, input lane count
	dest           string
	outSize, width int  // output lane size and result size in bytes
	mask           bool // a predicate result, either a vector or a compact mask
}

var goMLVectors = func() []goMLVectorSpec {
	shape := regexp.MustCompile(`^(.+?)(Float|Int|Uint|Mask)(8|16|32|64)x([0-9]+)(?:to[0-9]+)?$`)
	convert := regexp.MustCompile(`^(Extend|Convert|Saturate|Truncate)(?:Lo([248]))?To(Float|Int|Uint)(8|16|32|64)(Concat)?$`)
	specs := make([]goMLVectorSpec, OpternUint64x8-OpZeroSIMD+1)
	for i := range specs {
		op := OpZeroSIMD + Op(i)
		s := &specs[i]
		name := opcodeTable[op].name
		if op == OpZeroSIMD || op == OpIsZeroVec {
			s.action = name
			continue
		}
		m := shape.FindStringSubmatch(name)
		if m == nil {
			continue
		}
		s.action, s.kind = strings.TrimSuffix(m[1], "Grouped"), m[2]
		n, _ := strconv.Atoi(m[3])
		s.size = n / 8
		s.lanes, _ = strconv.Atoi(m[4])
		s.width = s.lanes * s.size
		s.outSize = s.size
		switch {
		case s.kind == "Mask" && s.action == "Cvt":
			s.action = "PackMask"
			s.width = max(1, s.lanes/8)
		case s.kind == "Mask" && strings.HasPrefix(s.action, "Cvt"):
			s.action, s.mask = "UnpackMask", true
		case strings.HasPrefix(s.action, "Broadcast1To"):
			count, _ := strconv.Atoi(strings.TrimPrefix(s.action, "Broadcast1To"))
			s.action, s.width = "Broadcast", count*s.size
		case convert.MatchString(s.action):
			c := convert.FindStringSubmatch(s.action)
			s.action, s.dest = c[1]+c[5], c[3]
			n, _ := strconv.Atoi(c[4])
			s.outSize = n / 8
			count := s.lanes
			if c[2] != "" {
				count, _ = strconv.Atoi(c[2])
			}
			if c[5] != "" {
				count *= 2
			}
			s.width = max(16, count*s.outSize)
		case s.action == "GetHi" || s.action == "GetLo":
			s.width /= 2
		case s.action == "GetElem":
			s.width = s.size
		case s.action == "Equal" || s.action == "NotEqual" || s.action == "Less" ||
			s.action == "LessEqual" || s.action == "Greater" || s.action == "GreaterEqual" || s.action == "IsNaN":
			s.mask = true
		}
	}
	return specs
}()

func goMLVectorSupported(op Op) bool {
	return op >= OpZeroSIMD && op <= OpternUint64x8 && goMLVectors[op-OpZeroSIMD].action != ""
}

func goMLLane(v []byte, size, i int) uint64 {
	p := v[i*size:]
	switch size {
	case 1:
		return uint64(p[0])
	case 2:
		return uint64(binary.LittleEndian.Uint16(p))
	case 4:
		return uint64(binary.LittleEndian.Uint32(p))
	case 8:
		return binary.LittleEndian.Uint64(p)
	}
	panic("invalid SIMD lane size")
}

func goMLPutLane(v []byte, size, i int, x uint64) {
	p := v[i*size:]
	switch size {
	case 1:
		p[0] = byte(x)
	case 2:
		binary.LittleEndian.PutUint16(p, uint16(x))
	case 4:
		binary.LittleEndian.PutUint32(p, uint32(x))
	case 8:
		binary.LittleEndian.PutUint64(p, x)
	default:
		panic("invalid SIMD lane size")
	}
}

// Before lowering most masks are full vectors. The abstract TypeMask
// represents a bit per lane. Only the sign bit of a vector lane is used.
func goMLMaskBit(mask []byte, size, i int) bool {
	if len(mask) == 8 {
		return mask[i/8]&(1<<(i%8)) != 0
	}
	return mask[(i+1)*size-1]&128 != 0
}

func goMLSetMask(v []byte, size, i int) {
	if len(v) == 8 {
		v[i/8] |= 1 << (i % 8)
	} else {
		goMLPutLane(v, size, i, ^uint64(0))
	}
}

func (s goMLVectorSpec) argSize(i int) int {
	n := s.size * s.lanes
	switch s.action {
	case "UnpackMask":
		return 8
	case "SetElem", "ShiftAllLeft", "ShiftAllRight":
		if i == 1 {
			return 8
		}
	case "SetLo", "SetHi":
		if i == 1 {
			return n / 2
		}
	}
	return n
}

func (s goMLVectorSpec) maskArg(i int) bool {
	switch s.action {
	case "PackMask":
		return i == 0
	case "Compress", "Expand":
		return i == 1
	case "blend", "blendMasked":
		return i == 2
	}
	return false
}

func goMLVectorStep(op int, aux int64, args [][]byte, width int) []byte {
	if op < int(OpZeroSIMD) || op > int(OpternUint64x8) || len(args) != int(opcodeTable[op].argLen) {
		return nil
	}
	s := goMLVectors[op-int(OpZeroSIMD)]
	switch s.action {
	case "":
		return nil
	case "ZeroSIMD":
		if width != 16 && width != 32 && width != 64 {
			return nil
		}
		return make([]byte, width)
	case "IsZeroVec":
		n := len(args[0])
		if (width != 1 && width != 8) || (n != 16 && n != 32 && n != 64) {
			return nil
		}
		r := make([]byte, 8)
		for _, b := range args[0] {
			if b != 0 {
				return r
			}
		}
		r[0] = 1
		return r
	}
	if width != s.width && !(width == 8 && (s.mask || s.width < 8)) {
		return nil
	}
	var v [3][]byte
	for i, a := range args {
		if len(a) != s.argSize(i) && !(len(a) == 8 && s.maskArg(i)) {
			return nil
		}
		v[i] = a
	}
	r := make([]byte, max(width, 8))
	x, y, z := v[0], v[1], v[2]
	n, d := s.lanes, s.size
	imm := int(uint8(aux))
	switch s.action {
	case "PackMask", "UnpackMask":
		for i := range n {
			if goMLMaskBit(x, d, i) {
				goMLSetMask(r, d, i)
			}
		}
	case "Broadcast":
		for i := 0; i < width; i += d {
			copy(r[i:], x[:d])
		}
	case "GetLo":
		copy(r, x)
	case "GetHi":
		copy(r, x[width:])
	case "SetLo":
		copy(r, x)
		copy(r, y)
	case "SetHi":
		copy(r, x)
		copy(r[width/2:], y)
	case "GetElem":
		goMLPutLane(r, d, 0, goMLLane(x, d, imm%n))
	case "SetElem":
		copy(r, x)
		goMLPutLane(r, d, imm%n, goMLLane(y, d, 0))
	case "Select128FromPair":
		for i := range 2 {
			j := imm >> (4 * i)
			if j&8 == 0 {
				copy(r[16*i:16*(i+1)], v[(j>>1)&1][16*(j&1):])
			}
		}
	case "Compress", "Expand":
		j := 0
		for i := range n {
			if goMLMaskBit(y, d, i) {
				src, dst := i, j
				if s.action == "Expand" {
					src, dst = dst, src
				}
				goMLPutLane(r, d, dst, goMLLane(x, d, src))
				j++
			}
		}
	case "blend", "blendMasked":
		for i := range n {
			a := x
			if goMLMaskBit(z, d, i) {
				a = y
			}
			goMLPutLane(r, d, i, goMLLane(a, d, i))
		}
	case "Permute", "ConcatPermute":
		// opLen2_21 and opLen3_231 put indices first in SSA.
		for i := range n {
			j := int(goMLLane(x, d, i) & uint64(2*n-1))
			source := y
			if s.action == "ConcatPermute" && j >= n {
				source = z
			}
			goMLPutLane(r, d, i, goMLLane(source, d, j%n))
		}
	case "PermuteOrZero":
		for i, j := range y {
			if j&0x80 == 0 {
				r[i] = x[i&^15+int(j&15)]
			}
		}
	case "ConcatShiftBytesRight":
		for i := range r {
			j := i%16 + imm
			if j < 32 {
				r[i] = v[1-j/16][i&^15+j%16]
			}
		}
	case "InterleaveLo", "InterleaveHi", "concatSelectedConstant", "permuteScalars", "permuteScalarsLo", "permuteScalarsHi":
		// Grouped shuffles operate separately in each 128-bit group.
		k := 16 / d
		for i := range n {
			t := i % k
			source, j := 0, t
			switch s.action {
			case "InterleaveLo", "InterleaveHi":
				source, j = t%2, t/2
				if s.action == "InterleaveHi" {
					j += k / 2
				}
			case "concatSelectedConstant":
				source = t / (k / 2)
				if d == 4 {
					j = imm >> (2 * t) & 3
				} else {
					j = imm >> i & 1
				}
			case "permuteScalars":
				j = imm >> (2 * t) & 3
			case "permuteScalarsLo":
				if t < 4 {
					j = imm >> (2 * t) & 3
				}
			case "permuteScalarsHi":
				if t >= 4 {
					j = 4 + (imm >> (2 * (t - 4)) & 3)
				}
			}
			goMLPutLane(r, d, i, goMLLane(v[source], d, i-t+j))
		}
	case "AddPairs", "SubPairs", "AddPairsSaturated", "SubPairsSaturated":
		k := 16 / d
		for i := range n {
			a := v[i%k/(k/2)]
			j := i - i%k + 2*(i%(k/2))
			lo, hi := goMLLane(a, d, j), goMLLane(a, d, j+1)
			var val uint64
			if s.kind == "Float" {
				val = goMLFloatBits(d, goMLFloatLane(d, lo)+goMLFloatLane(d, hi))
				if s.action == "SubPairs" {
					val = goMLFloatBits(d, goMLFloatLane(d, lo)-goMLFloatLane(d, hi))
				}
			} else {
				l, h := goMLSign(d, lo), goMLSign(d, hi)
				if strings.HasPrefix(s.action, "Sub") {
					h = -h
				}
				val = uint64(l + h)
				if strings.HasSuffix(s.action, "Saturated") {
					val = goMLSaturate(d, l+h, true)
				}
			}
			goMLPutLane(r, d, i, val)
		}
	case "DotProductPairs", "DotProductPairsSaturated", "MulEvenWiden":
		for i := range n / 2 {
			var sum int64
			for j := 2 * i; j < 2*i+2; j++ {
				a, b := goMLLane(x, d, j), goMLLane(y, d, j)
				if s.action == "MulEvenWiden" {
					if s.kind == "Int" {
						sum = goMLSign(d, a) * goMLSign(d, b)
					} else {
						sum = int64(a * b)
					}
					break
				}
				if d == 1 {
					sum += int64(a) * goMLSign(d, b)
				} else {
					sum += goMLSign(d, a) * goMLSign(d, b)
				}
			}
			if s.action == "DotProductPairsSaturated" {
				sum = int64(goMLSaturate(2, sum, true))
			}
			goMLPutLane(r, 2*d, i, uint64(sum))
		}
	case "SumAbsDiff":
		for i := range n / 8 {
			var sum uint64
			for j := 8 * i; j < 8*i+8; j++ {
				sum += uint64(max(x[j], y[j]) - min(x[j], y[j]))
			}
			goMLPutLane(r, 8, i, sum)
		}
	case "SaturateConcat":
		for i := range n {
			a := v[i%4/2]
			j := i - i%4 + 2*(i%2)
			for k := range 2 {
				goMLPutLane(r, 2, 2*i+k, goMLSaturate(2, goMLSign(4, goMLLane(a, 4, j+k)), s.dest == "Int"))
			}
		}
	case "Extend", "Truncate", "Saturate", "Convert":
		for i := range min(n, width/s.outSize) {
			goMLPutLane(r, s.outSize, i, s.convert(goMLLane(x, d, i)))
		}
	case "AESDecryptLastRound", "AESDecryptOneRound", "AESEncryptLastRound", "AESEncryptOneRound",
		"AESInvMixColumns", "AESRoundKeyGenAssist", "GaloisFieldAffineTransform",
		"GaloisFieldAffineTransformInverse", "GaloisFieldMul", "carrylessMultiply",
		"SHA1Message1", "SHA1Message2", "SHA1NextE", "SHA1FourRounds",
		"SHA256Message1", "SHA256Message2", "SHA256TwoRounds":
		goMLVectorCrypto(s.action, byte(imm), x, y, z, r)
	default:
		for i := range n {
			a := goMLLane(x, d, i)
			var b, c uint64
			if y != nil {
				if len(y) == 8 {
					b = goMLLane(y, 8, 0)
				} else {
					b = goMLLane(y, d, i)
				}
			}
			if z != nil {
				c = goMLLane(z, d, i)
			}
			var val uint64
			var ok bool
			if s.kind == "Float" {
				val, ok = s.float(i, imm, a, b, c)
			} else {
				val, ok = s.integer(imm, a, b, c)
			}
			if !ok {
				return nil
			}
			if s.mask {
				if val != 0 {
					goMLSetMask(r, d, i)
				}
			} else {
				goMLPutLane(r, d, i, val)
			}
		}
	}
	return r
}

func goMLSign(d int, x uint64) int64 {
	k := 64 - 8*d
	return int64(x<<k) >> k
}

func goMLSaturate(d int, x int64, signed bool) uint64 {
	if signed {
		m := int64(1) << (8*d - 1)
		return uint64(max(-m, min(m-1, x)))
	}
	return uint64(max(0, min(1<<(8*d)-1, x)))
}

func goMLFloatLane(d int, x uint64) float64 {
	if d == 4 {
		return float64(math.Float32frombits(uint32(x)))
	}
	return math.Float64frombits(x)
}
func goMLFloatBits(d int, x float64) uint64 {
	if d == 4 {
		return uint64(math.Float32bits(float32(x)))
	}
	return math.Float64bits(x)
}

func (s goMLVectorSpec) convert(x uint64) uint64 {
	d := s.outSize
	if s.kind == "Float" {
		f := goMLFloatLane(s.size, x)
		if s.dest == "Float" {
			return goMLFloatBits(d, f)
		}
		// Match the indefinite integers returned by VCVTT* on overflow.
		f = math.Trunc(f)
		if s.dest == "Int" {
			bound := math.Ldexp(1, d*8-1)
			if math.IsNaN(f) || f < -bound || f >= bound {
				return 1 << (d*8 - 1)
			}
			return uint64(int64(f))
		}
		if math.IsNaN(f) || f < 0 || f >= math.Ldexp(1, d*8) {
			return ^uint64(0)
		}
		return uint64(f)
	}
	if s.kind == "Int" {
		x = uint64(goMLSign(s.size, x))
	}
	switch s.action {
	case "Saturate":
		if s.dest == "Int" {
			return goMLSaturate(d, int64(x), true)
		}
		return min(x, 1<<(8*d)-1)
	case "Convert":
		// Convert to binary32 directly to avoid double rounding.
		if d == 4 {
			if s.kind == "Int" {
				return uint64(math.Float32bits(float32(int64(x))))
			}
			return uint64(math.Float32bits(float32(x)))
		}
		if s.kind == "Int" {
			return math.Float64bits(float64(int64(x)))
		}
		return math.Float64bits(float64(x))
	}
	return x
}

func goMLPredicate(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

func (s goMLVectorSpec) integer(imm int, x, y, z uint64) (uint64, bool) {
	d := s.size
	n := uint64(8 * d)
	signed := s.kind == "Int"
	a, b := goMLSign(d, x), goMLSign(d, y)
	less, greater := x < y, x > y
	if signed {
		less, greater = a < b, a > b
	}
	switch s.action {
	case "Abs":
		if a < 0 {
			x = -x
		}
	case "Add":
		x += y
	case "Sub":
		x -= y
	case "AddSaturated", "SubSaturated":
		if !signed {
			a, b = int64(x), int64(y)
		}
		if s.action == "SubSaturated" {
			b = -b
		}
		x = goMLSaturate(d, a+b, signed)
	case "Mul":
		x *= y
	case "MulHigh":
		if signed {
			x = uint64((a * b) >> n)
		} else {
			x = (x * y) >> n
		}
	case "And":
		x &= y
	case "AndNot":
		x = y &^ x // opLen2_21 reverses the method arguments.
	case "Or":
		x |= y
	case "Xor":
		x ^= y
	case "Average":
		x = (x + y + 1) / 2
	case "CopySign":
		if b < 0 {
			x = -x
		} else if b == 0 {
			x = 0
		}
	case "Equal":
		x = goMLPredicate(x == y)
	case "NotEqual":
		x = goMLPredicate(x != y)
	case "Less":
		x = goMLPredicate(less)
	case "LessEqual":
		x = goMLPredicate(!greater)
	case "Greater":
		x = goMLPredicate(greater)
	case "GreaterEqual":
		x = goMLPredicate(!less)
	case "Max":
		if less {
			x = y
		}
	case "Min":
		if greater {
			x = y
		}
	case "LeadingZeros":
		x = uint64(bits.LeadingZeros64(x)) - 64 + n
	case "OnesCount":
		x = uint64(bits.OnesCount64(x))
	case "ShiftLeft", "ShiftAllLeft":
		x <<= y
	case "ShiftRight", "ShiftAllRight":
		if signed {
			x = uint64(a >> y)
		} else {
			x >>= y
		}
	case "RotateLeft", "RotateAllLeft", "RotateRight", "RotateAllRight",
		"ShiftLeftConcat", "ShiftAllLeftConcat", "ShiftRightConcat", "ShiftAllRightConcat":
		if strings.Contains(s.action, "All") {
			z, y = y, uint64(imm)
		}
		if strings.HasPrefix(s.action, "Rotate") {
			z = x
		} else if s.action == "ShiftLeftConcat" || s.action == "ShiftRightConcat" {
			// VPSHLDV/VPSHRDV take the fill bits from arg1 and
			// the variable shift counts from arg2.
			y, z = z, y
		}
		y %= n
		if strings.Contains(s.action, "Left") {
			x = x<<y | z>>(n-y)
		} else {
			x = x>>y | z<<(n-y)
		}
	case "tern":
		var r uint64
		for bit := range n {
			r |= uint64(imm>>(((x>>bit&1)<<2)|((y>>bit&1)<<1)|(z>>bit&1))&1) << bit
		}
		x = r
	default:
		return 0, false
	}
	return x, true
}

func (s goMLVectorSpec) float(i, imm int, a, b, c uint64) (uint64, bool) {
	x, y, z := goMLFloatLane(s.size, a), goMLFloatLane(s.size, b), goMLFloatLane(s.size, c)
	switch s.action {
	case "Add":
		x += y
	case "Sub":
		x -= y
	case "Mul":
		x *= y
	case "Div":
		x /= y
	case "AddSub":
		if i%2 == 0 {
			x -= y
		} else {
			x += y
		}
	case "MulAdd", "MulAddSub", "MulSubAdd":
		if s.action == "MulAddSub" && i%2 == 0 || s.action == "MulSubAdd" && i%2 == 1 {
			z = -z
		}
		if s.size == 4 && !math.IsNaN(x) && !math.IsNaN(y) && !math.IsNaN(z) && !math.IsInf(x, 0) && !math.IsInf(y, 0) && !math.IsInf(z, 0) {
			// A finite binary32 product is exact in binary64. Retain all bits
			// of its sum with z before rounding once to binary32.
			sum := new(big.Float).SetPrec(512).Add(big.NewFloat(x*y), big.NewFloat(z))
			f, _ := sum.Float32()
			return uint64(math.Float32bits(f)), true
		}
		x = math.FMA(x, y, z)
	case "Min":
		if !(x < y) {
			return b, true
		}
	case "Max":
		if !(x > y) {
			return b, true
		}
	case "Equal":
		return goMLPredicate(x == y), true
	case "NotEqual":
		return goMLPredicate(x != y), true
	case "Less":
		return goMLPredicate(x < y), true
	case "LessEqual":
		return goMLPredicate(x <= y), true
	case "Greater":
		return goMLPredicate(x > y), true
	case "GreaterEqual":
		return goMLPredicate(x >= y), true
	case "IsNaN":
		return goMLPredicate(math.IsNaN(x)), true
	case "Sqrt":
		x = math.Sqrt(x)
	// These two instructions specify approximations. Use the mathematical
	// reference, with no dependence on the host CPU's estimate tables.
	case "Reciprocal":
		x = 1 / x
	case "ReciprocalSqrt":
		x = 1 / math.Sqrt(x)
	case "Scale":
		// VSCALEF gives an infinite exponent special handling. A
		// quiet NaN in the first operand is treated as a positive
		// finite number in this case.
		quiet := uint64(1) << 51
		if s.size == 4 {
			quiet = 1 << 22
		}
		switch {
		case math.IsInf(y, 0) && math.IsNaN(x) && a&quiet != 0:
			x = math.Exp2(y)
		case math.IsInf(y, 1) && x == 0 || math.IsInf(y, -1) && math.IsInf(x, 0):
			x = math.Float64frombits(0xfff8000000000000)
		case math.IsNaN(y):
			x = y
		default:
			x = math.Ldexp(x, int(max(-4096.0, min(4096.0, math.Floor(y)))))
		}
	case "Ceil", "Floor", "Trunc", "RoundToEven",
		"CeilScaled", "FloorScaled", "TruncScaled", "RoundToEvenScaled",
		"CeilScaledResidue", "FloorScaledResidue", "TruncScaledResidue", "RoundToEvenScaledResidue":
		prec := imm >> 4
		f := math.Ldexp(x, prec)
		if !math.IsInf(f, 0) {
			switch {
			case strings.HasPrefix(s.action, "Ceil"):
				f = math.Ceil(f)
			case strings.HasPrefix(s.action, "Floor"):
				f = math.Floor(f)
			case strings.HasPrefix(s.action, "Trunc"):
				f = math.Trunc(f)
			default:
				f = math.RoundToEven(f)
			}
			f = math.Ldexp(f, -prec)
		} else {
			f = x
		}
		if strings.HasSuffix(s.action, "Residue") {
			if math.IsInf(f, 0) {
				x = 0
			} else if !math.IsNaN(f) {
				// VREDUCE rounds the subtraction in the same direction
				// as the scaled rounding, even for a tiny nonzero x.
				prec := uint(53)
				if s.size == 4 {
					prec = 24
				}
				mode := big.ToNearestEven
				switch s.action {
				case "CeilScaledResidue":
					mode = big.ToPositiveInf
				case "FloorScaledResidue":
					mode = big.ToNegativeInf
				case "TruncScaledResidue":
					mode = big.ToZero
				}
				diff := new(big.Float).SetPrec(prec).SetMode(mode)
				x, _ = diff.Sub(big.NewFloat(x), big.NewFloat(f)).Float64()
			}
		} else {
			x = f
		}
	default:
		return 0, false
	}
	return goMLFloatBits(s.size, x), true
}
