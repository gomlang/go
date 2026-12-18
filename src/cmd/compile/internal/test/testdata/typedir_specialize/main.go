package main

func adjusted(x, scale, offset int, mode uint8) int {
	product := x * scale
	if mode == 1 {
		return product + offset
	}
	if mode == 2 {
		return product - offset
	}
	return product ^ offset
}

func partial(x int) int { return adjusted(x, 5, 7, 1) }
func whole() int        { return adjusted(8, 5, 7, 2) }

func chained(x int) int { return adjusted(ratio(12, 3), x, 1, 1) }

func modular(x, delta uint64) uint64 { return x + delta }
func overflow() uint64               { return modular(0xffffffffffffffff, 2) }

func propagated(x int) int {
	mode := uint8(1)
	k := 9
	return adjusted(x, k+2, 3, mode)
}

func matched(x int, selectFirst bool) int {
	if !selectFirst {
		return x - 1
	} else {
		return x + 1
	}
}

func inverted(x int) int { return matched(x, false) }

type small int8

func narrow(x, y small) int { return int(x + y) }
func wrapped() int          { return narrow(120, 17) }

func ratio(x, d int) int    { return x / d }
func safeRatio(x int) int   { return ratio(x, 4) }
func zeroRatio(x int) int   { return ratio(x, 0) }
func unknown(d int) int     { return ratio(1, d) }
func shift(x, n int) int    { return x << n }
func negative(x int) int    { return shift(x, -1) }
func wide(x int) int        { return shift(x, 128) }
func variable(x, y int) int { return ratio(x, y) }

func dynamic(x int, mode uint8) int { return adjusted(x, 5, 7, mode) }
func indirect(f func(int, int) int, x int) int {
	return f(x, 4)
}

func recursive(x, n int) int {
	if n == 0 {
		return x
	}
	return recursive(x+1, n-1)
}

func recurse(x int) int { return recursive(x, 2) }

func expanding(x, m int) int {
	a := x * x
	b := a * a
	c := b * b
	d := c * c
	return d * m
}

func bounded(x int) int { return expanding(x, 3) }

var events int

func tick(x int) int {
	events = events*10 + x
	return x
}

func effect(x int) int { return tick(1) + x }
func state(x int) int  { return x + events }
func global() int      { return state(5) }
func ignore(x, y int) int {
	return y + 1
}

func originalEvaluation() int {
	return ignore(tick(2), 5)
}

func sideEffect(x int) int {
	if x == 1 {
		return x
	}
	events++
	return x
}

func side() int { return sideEffect(2) }

func deferred(x int) int {
	defer tick(3)
	return x
}

func delayed() int { return deferred(1) }

func guarded(x, d int, skip bool) int {
	if skip {
		return x
	}
	return x / d
}

func bypass(x int) int { return guarded(x, 0, true) }
func trap(x int) int   { return guarded(x, 0, false) }

func early(x, n int) int {
	v := 1 / n
	if x == 0 {
		return 7
	}
	return v
}

func earlyPanic() int { return early(0, 0) }

func mustPanic(f func()) {
	defer func() {
		if recover() == nil {
			panic("missing panic")
		}
	}()
	f()
}

func main() {
	if partial(9) != 52 || whole() != 33 || propagated(9) != 102 || inverted(9) != 8 || wrapped() != -119 {
		panic("scalar specialization")
	}
	if chained(10) != 41 || overflow() != 1 || bypass(7) != 7 {
		panic("constant propagation")
	}
	if safeRatio(17) != 4 || variable(17, 4) != 4 || wide(1) != 0 || indirect(ratio, 17) != 4 {
		panic("integer arithmetic")
	}
	if dynamic(9, 2) != 38 || dynamic(9, 3) != 42 || recurse(9) != 11 || bounded(2) != 196608 {
		panic("dynamic call")
	}
	if effect(3) != 4 || originalEvaluation() != 6 || events != 12 || global() != 17 {
		panic("argument effects")
	}
	if side() != 2 || events != 13 || delayed() != 1 || events != 133 {
		panic("callee effects")
	}
	mustPanic(func() { _ = zeroRatio(3) })
	mustPanic(func() { _ = unknown(0) })
	mustPanic(func() { _ = negative(1) })
	mustPanic(func() { _ = earlyPanic() })
	mustPanic(func() { _ = trap(1) })
	mustPanic(func() {
		var a []int
		_ = ignore(a[tick(4)], 5)
	})
	if events != 1334 {
		panic("lost argument evaluation")
	}
}
