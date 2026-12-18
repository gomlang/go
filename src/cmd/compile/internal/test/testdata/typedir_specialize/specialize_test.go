package main

import "testing"

var result int

func BenchmarkPartialSpecialization(b *testing.B) {
	x := 42
	for b.Loop() {
		x = partial(x)
	}
	result = x
}

func BenchmarkConstantSpecialization(b *testing.B) {
	x := 0
	for b.Loop() {
		x += whole()
	}
	result = x
}
