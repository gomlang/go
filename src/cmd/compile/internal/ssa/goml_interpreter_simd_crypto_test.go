// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"encoding/binary"
	"math/bits"
)

// Scalar definitions of the integer SIMD instructions used in cryptographic
// primitives. These are instruction semantics for the test interpreter.
func goMLVectorCrypto(op string, imm byte, x, y, z, r []byte) {
	switch op {
	case "carrylessMultiply":
		for i := 0; i < len(r)/8; i += 2 {
			a, b := goMLLane(x, 8, i+int(imm&1)), goMLLane(y, 8, i+int(imm>>4&1))
			var lo, hi uint64
			for j := range 64 {
				if b>>j&1 != 0 {
					lo ^= a << j
					hi ^= a >> (64 - j)
				}
			}
			goMLPutLane(r, 8, i, lo)
			goMLPutLane(r, 8, i+1, hi)
		}
	case "GaloisFieldMul":
		for i, a := range x {
			r[i] = goMLGFProduct(a, y[i])
		}
	case "GaloisFieldAffineTransform", "GaloisFieldAffineTransformInverse":
		for i, a := range x {
			if op == "GaloisFieldAffineTransformInverse" {
				a = goMLGFInverse(a)
			}
			r[i] = imm
			for bit := range 8 {
				row := y[i&^7+7-bit]
				r[i] ^= byte(bits.OnesCount8(a&row)&1) << bit
			}
		}
	case "AESRoundKeyGenAssist":
		// AESKEYGENASSIST uses input words 1 and 3, with the
		// substituted word preceding its rotated copy in memory.
		for i := 0; i < 16; i += 8 {
			for j := range 4 {
				r[i+j] = goMLAESSub(x[i+4+j], false)
				r[i+4+j] = goMLAESSub(x[i+4+(j+1)%4], false)
			}
			r[i+4] ^= imm
		}
	case "AESInvMixColumns":
		copy(r, x)
		goMLAESMix(r, true)
	case "AESEncryptOneRound", "AESEncryptLastRound", "AESDecryptOneRound", "AESDecryptLastRound":
		inverse := op == "AESDecryptOneRound" || op == "AESDecryptLastRound"
		for i := range r {
			row := i % 4
			j := i + 4*row
			if inverse {
				j = i - 4*row
			}
			r[i] = goMLAESSub(x[i&^15+(j&15)], inverse)
		}
		if op == "AESEncryptOneRound" || op == "AESDecryptOneRound" {
			goMLAESMix(r, inverse)
		}
		for i := range r {
			r[i] ^= y[i]
		}
	default:
		goMLVectorSHA(op, imm, x, y, z, r)
	}
}

func goMLGFProduct(a, b byte) byte {
	var r byte
	for b != 0 {
		if b&1 != 0 {
			r ^= a
		}
		b >>= 1
		if a&0x80 != 0 {
			a = a<<1 ^ 0x1b
		} else {
			a <<= 1
		}
	}
	return r
}

func goMLGFInverse(a byte) byte {
	// a^254 also gives the required value for zero.
	r := byte(1)
	for i := 0; i < 7; i++ {
		a = goMLGFProduct(a, a)
		r = goMLGFProduct(r, a)
	}
	return r
}

func goMLAESSub(a byte, inverse bool) byte {
	if inverse {
		return goMLGFInverse(bits.RotateLeft8(a, 1) ^ bits.RotateLeft8(a, 3) ^ bits.RotateLeft8(a, 6) ^ 5)
	}
	x := goMLGFInverse(a)
	return x ^ bits.RotateLeft8(x, 1) ^ bits.RotateLeft8(x, 2) ^ bits.RotateLeft8(x, 3) ^ bits.RotateLeft8(x, 4) ^ 0x63
}

func goMLAESMix(r []byte, inverse bool) {
	row := [4]byte{2, 3, 1, 1}
	if inverse {
		row = [4]byte{14, 11, 13, 9}
	}
	for i := 0; i < len(r); i += 4 {
		x := [4]byte(r[i:])
		for j := range 4 {
			var sum byte
			for k, c := range row {
				sum ^= goMLGFProduct(x[(j+k)%4], c)
			}
			r[i+j] = sum
		}
	}
}

func goMLVectorSHA(op string, imm byte, x, y, z, r []byte) {
	var p, q, out [4]uint32
	for i := range p {
		p[i] = binary.LittleEndian.Uint32(x[i*4:])
		q[i] = binary.LittleEndian.Uint32(y[i*4:])
	}
	rot := bits.RotateLeft32
	choose := func(x, y, z uint32) uint32 { return x&y | z&^x }
	majority := func(x, y, z uint32) uint32 { return x&y | x&z | y&z }
	switch op {
	case "SHA1Message1":
		out = [4]uint32{p[0] ^ q[2], p[1] ^ q[3], p[2] ^ p[0], p[3] ^ p[1]}
	case "SHA1Message2":
		for i := 3; i > 0; i-- {
			out[i] = rot(p[i]^q[i-1], 1)
		}
		out[0] = rot(p[0]^out[3], 1)
	case "SHA1NextE":
		out = q
		out[3] += rot(p[3], 30)
	case "SHA1FourRounds":
		a, b, c, d := p[3], p[2], p[1], p[0]
		// The first message word already includes E.
		var e uint32
		k := [4]uint32{0x5a827999, 0x6ed9eba1, 0x8f1bbcdc, 0xca62c1d6}[imm&3]
		for i := 3; i >= 0; i-- {
			f := b ^ c ^ d
			switch imm & 3 {
			case 0:
				f = choose(b, c, d)
			case 2:
				f = majority(b, c, d)
			}
			a, b, c, d, e = rot(a, 5)+f+e+k+q[i], a, rot(b, 30), c, d
		}
		out = [4]uint32{d, c, b, a}
	case "SHA256Message1":
		u := [4]uint32{p[1], p[2], p[3], q[0]}
		for i, w := range u {
			out[i] = p[i] + (rot(w, -7) ^ rot(w, -18) ^ w>>3)
		}
	case "SHA256Message2":
		for i := range 4 {
			w := q[(i+2)%4]
			if i >= 2 {
				w = out[i-2]
			}
			out[i] = p[i] + (rot(w, -17) ^ rot(w, -19) ^ w>>10)
		}
	case "SHA256TwoRounds":
		a, b, c, d := q[3], q[2], p[3], p[2]
		e, f, g, h := q[1], q[0], p[1], p[0]
		for i := range 2 {
			s1 := rot(e, -6) ^ rot(e, -11) ^ rot(e, -25)
			s0 := rot(a, -2) ^ rot(a, -13) ^ rot(a, -22)
			t1 := h + s1 + choose(e, f, g) + binary.LittleEndian.Uint32(z[i*4:])
			t2 := s0 + majority(a, b, c)
			a, b, c, d, e, f, g, h = t1+t2, a, b, c, d+t1, e, f, g
		}
		out = [4]uint32{f, e, b, a}
	default:
		panic("unhandled SHA operation")
	}
	for i, u := range out {
		binary.LittleEndian.PutUint32(r[4*i:], u)
	}
}
