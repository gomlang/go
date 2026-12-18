package main

import "testing"

func BenchmarkSparse(b *testing.B) {
	var a [113]byte
	for i := range a {
		a[i] = byte(i + 1)
	}
	x := uint(1)
	for b.Loop() {
		x = uint(sparse(&a, x, x>>2))
	}
}
