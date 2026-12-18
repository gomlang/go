package main

func xorBytes(dst, x, y []byte) {
	if len(dst) > len(x) || len(dst) > len(y) {
		return
	}
	for i := range dst {
		dst[i] = x[i] ^ y[i]
	}
}

func orWords(dst, x *[37]uint32) {
	for i := range dst {
		dst[i] |= x[i]
	}
}

func addWords(dst, x, y []uint32) {
	if len(dst) > len(x) || len(dst) > len(y) {
		return
	}
	for i := range dst {
		dst[i] = x[i] + y[i]
	}
}

func subWords(dst, x, y *[19]uint64) {
	for i := range dst {
		dst[i] = x[i] - y[i]
	}
}

func andHalves(dst, x, y []uint16) {
	for i := range dst {
		dst[i] = x[i] & y[i]
	}
}

func withChecks(dst, x, y []byte) {
	for i := range dst {
		dst[i] = x[i] ^ y[i]
	}
}

func withEffect(dst, x, y *[32]byte, log *int) {
	for i := range dst {
		dst[i] = x[i] ^ y[i]
		*log++
	}
}

func short(dst, x, y *[15]byte) {
	for i := range dst {
		dst[i] = x[i] ^ y[i]
	}
}

func stride(dst, x, y *[32]byte) {
	for i := 0; i < len(dst); i += 2 {
		dst[i] = x[i] ^ y[i]
	}
}

func panics(f func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	f()
	return
}

func main() {
	var seed [224]byte
	for i := range seed {
		seed[i] = byte(i*91 + i/7)
	}
	for n := 0; n <= 71; n++ {
		for a := 0; a <= 40; a++ {
			for b := 0; b <= 40; b++ {
				got, want := seed, seed
				xorBytes(got[20:20+n], got[a:a+n], got[b:b+n])
				for i := 0; i < n; i++ {
					want[20+i] = want[a+i] ^ want[b+i]
				}
				if got != want {
					panic("overlapping byte vector")
				}
				got = seed
				withChecks(got[20:20+n], got[a:a+n], got[b:b+n])
				if got != want {
					panic("overlapping checked vector")
				}
			}
		}
	}
	var original [96]uint32
	for i := range original {
		original[i] = uint32(i)*0xd4a1136b + 13
	}
	for d := 0; d <= 24; d++ {
		got, want := original, original
		orWords((*[37]uint32)(got[d:]), (*[37]uint32)(got[8:]))
		for i := 0; i < 37; i++ {
			want[d+i] |= want[8+i]
		}
		if got != want {
			panic("overlapping word vector")
		}
		for n := 0; n <= 33; n++ {
			got, want = original, original
			addWords(got[d:d+n], got[7:7+n], got[19:19+n])
			for i := 0; i < n; i++ {
				want[d+i] = want[7+i] + want[19+i]
			}
			if got != want {
				panic("word addition")
			}
		}
	}
	var l, r, out [57]uint16
	for i := range l {
		l[i], r[i] = uint16(i*1731), uint16((63-i)*966)
	}
	andHalves(out[:], l[:], r[:])
	for i, v := range out {
		if v != l[i]&r[i] {
			panic("halfword intersection")
		}
	}
	var x, y, dst [19]uint64
	for i := range x {
		x[i], y[i] = uint64(i)<<58, uint64(59-i)<<57
	}
	subWords(&dst, &x, &y)
	for i, v := range dst {
		if v != x[i]-y[i] {
			panic("word subtraction")
		}
	}
	got := original
	if !panics(func() { orWords((*[37]uint32)(got[:]), nil) }) || got != original {
		panic("nil source")
	}
	if !panics(func() { orWords(nil, (*[37]uint32)(got[:])) }) {
		panic("nil destination")
	}
	data := seed
	if !panics(func() { withChecks(data[:40], seed[10:33], seed[75:]) }) {
		panic("missing bounds panic")
	}
	for i, v := range data {
		want := seed[i]
		if i < 23 {
			want = seed[10+i] ^ seed[75+i]
		}
		if v != want {
			panic("bounds panic reordered")
		}
	}
	data = seed
	if !panics(func() { withChecks(data[:40], seed[:], seed[75:92]) }) {
		panic("missing second bounds panic")
	}
	for i, v := range data {
		want := seed[i]
		if i < 17 {
			want ^= seed[75+i]
		}
		if v != want {
			panic("second bounds panic reordered")
		}
	}
	withChecks(nil, nil, nil)
	xorBytes(nil, nil, nil)
	xorBytes(data[:48], data[:47], nil)
}
