package main

import "testing"

func BenchmarkUpdate(b *testing.B) {
	var r record
	x := int64(1)
	for b.Loop() {
		x = update(&r, x+1)
	}
}

func BenchmarkBranch(b *testing.B) {
	var r record
	x := int64(1)
	for b.Loop() {
		x = branch(&r, x+1, x&1 != 0)
	}
}
