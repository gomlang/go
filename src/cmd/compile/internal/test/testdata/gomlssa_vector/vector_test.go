package main

import "testing"

func BenchmarkXorBytes(b *testing.B) {
	const n = 8192
	d, x, y := make([]byte, n), make([]byte, n), make([]byte, n)
	for i := range x {
		x[i], y[i] = byte(i^0xa5), byte(i*13)
	}
	b.SetBytes(n)
	for b.Loop() {
		xorBytes(d, x, y)
	}
	if d[7] != x[7]^y[7] {
		b.Fail()
	}
}

func BenchmarkAddWords(b *testing.B) {
	const n = 2048
	d, x, y := make([]uint32, n), make([]uint32, n), make([]uint32, n)
	for i := range x {
		x[i], y[i] = uint32(i)*0xd4a1136b, uint32(i*13)
	}
	b.SetBytes(n * 4)
	for b.Loop() {
		addWords(d, x, y)
	}
	if d[7] != x[7]+y[7] {
		b.Fail()
	}
}
