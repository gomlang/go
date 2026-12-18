package main

func sparse(a *[113]byte, x, y uint) byte {
	return a[(x&112)^(y&112)]
}

func dynamic(a []byte, x, y uint) byte {
	if len(a) <= 112 {
		return 0
	}
	return a[(x&112)^(y&112)]
}

func guarded(a *[97]byte, x, y uint) byte {
	if x >= 4 || y >= 4 {
		return 0
	}
	return a[(x*32)^(y*32)]
}

func merged(a *[64]byte, x, y uint, takeY bool) byte {
	z := x & 15
	if takeY {
		z = y % 13
	}
	return a[(z*4)^3]
}

func short(a *[112]byte, x, y uint) byte {
	return a[(x&112)^(y&112)]
}

func negative(a *[256]byte, x int8) byte {
	return a[x]
}

func panics(f func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	f()
	return false
}

func main() {
	var a [256]byte
	for i := range a {
		a[i] = byte(i)
	}
	for x := uint(0); x < 256; x++ {
		if panics(func() { negative(&a, int8(x)) }) != (x >= 128) {
			panic("signed bounds")
		}
		for y := uint(0); y < 256; y++ {
			expect := byte((x ^ y) & 112)
			if sparse((*[113]byte)(a[:]), x, y) != expect || dynamic(a[:], x, y) != expect || dynamic(a[:112], x, y) != 0 {
				panic("known bits")
			}
			if panics(func() { short((*[112]byte)(a[:]), x, y) }) != (expect == 112) {
				panic("upper bound")
			}
			want := byte(0)
			if x < 4 && y < 4 {
				want = byte((x ^ y) * 32)
			}
			if guarded((*[97]byte)(a[:]), x, y) != want {
				panic("guard scope")
			}
			p := (*[64]byte)(a[:])
			if merged(p, x, y, true) != byte((y%13)*4^3) || merged(p, x, y, false) != byte((x&15)*4^3) {
				panic("interval union")
			}
		}
	}
}
