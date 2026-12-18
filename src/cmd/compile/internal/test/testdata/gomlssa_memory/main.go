package main

type record struct {
	A, B, C, D, E int64
}

func update(r *record, x int64) int64 {
	r.A = x
	r.B = 1
	r.C = 2
	r.D = 3
	r.E = 4
	return r.A
}

func branch(r *record, x int64, cond bool) int64 {
	r.A = x
	if cond {
		r.B = 1
	} else {
		r.C = 2
	}
	return r.A
}

type nested struct {
	header uint16
	value  record
	tail   byte
}

func mixed(r *nested, x int64, cond bool) int64 {
	r.value.D = x
	r.header = 12
	if cond {
		r.value.E = 23
	}
	r.tail = 34
	return r.value.D
}

func reuse(r *record, cond bool) int64 {
	before := r.A
	if cond {
		r.B = 1
	} else {
		r.D = 3
	}
	return before + r.A
}

func otherLoad(r *record, cond bool) int64 {
	x := r.B
	if cond {
		r.A = x
	}
	return r.A
}

func different(r, q *record, x int64) int64 {
	r.A = x
	q.A = 5
	return r.A
}

func overwrite(r *record, x int64, cond bool) int64 {
	r.A = x
	if cond {
		r.A = 6
	} else {
		r.C = 2
	}
	return r.A
}

func redirect(r, q *record, x int64, cond bool) int64 {
	r.A = x
	if cond {
		r = q
	}
	return r.A
}

func called(r *record, x int64, f func(*record)) int64 {
	r.A = x
	f(r)
	return r.A
}

func cycle(r *record, x int64, n int) int64 {
	r.A = x
	for i := 0; i < n; i++ {
		r.B = int64(i)
	}
	return r.A
}

func main() {
	var r, q record
	if update(&r, 9) != 9 || r != (record{9, 1, 2, 3, 4}) {
		panic("long store chain")
	}
	for _, b := range []bool{false, true} {
		r = record{}
		if branch(&r, 7, b) != 7 || b && r.B != 1 || !b && r.C != 2 {
			panic("memory phi")
		}
		if reuse(&r, b) != 14 {
			panic("dominating load")
		}
		var s nested
		if mixed(&s, -1, b) != -1 || s.header != 12 || s.tail != 34 || b && s.value.E != 23 {
			panic("mixed store widths")
		}
	}
	if otherLoad(&r, false) != 7 || otherLoad(&r, true) != r.B {
		panic("different load")
	}
	if different(&r, &r, 13) != 5 || different(&r, &q, 15) != 15 ||
		overwrite(&r, 7, true) != 6 || overwrite(&r, 7, false) != 7 ||
		redirect(&r, &q, 8, true) != 5 || redirect(&r, &q, 8, false) != 8 ||
		called(&r, 8, func(r *record) { r.A++ }) != 9 || cycle(&r, 10, 3) != 10 || r.B != 2 {
		panic("unsafe load forwarding")
	}
}
