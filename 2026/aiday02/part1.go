package main

import (
	"encoding/binary"
	"math/bits"
)

// The robot walks a fixed 6-cycle, so after instruction c it always sits on c.
// Telescoping over the per-step distance dist = (c-prev-1) mod 6 + 1 gives a
// closed form: total = 6n + idx(last) - 6*K, where K is the number of adjacent
// strictly increasing pairs in color order r<o<y<g<b<v, counting a virtual red
// start before the first instruction.
//
// K is computed 8 bytes at a time with SWAR. Each color byte maps to a small
// order-isomorphic code f(c) = ((c^0x5C)*3 >> 1) & 0x1F
// (r=5, o=12, y=23, g=24, b=29, v=31; products stay under 256 so the per-byte
// multiply never carries across lanes). A biased per-lane subtraction
// f_i + 127 - f_{i-1} then has its high bit set exactly for increasing pairs,
// so K is the popcount of the sign bits, chained across chunks via prev.
const (
	mapXor = 0x5c5c5c5c5c5c5c5c
	fMask  = 0x1f1f1f1f1f1f1f1f
	bias   = 0x7f7f7f7f7f7f7f7f
	signs  = 0x8080808080808080
)

func doPartOne(input []byte) int {
	input = input[:len(input)-1]
	n := len(input)

	K := 0
	prev := uint64(5) // f('r'): the robot starts at a red waypoint

	i := 0
	for ; i+8 <= n; i += 8 {
		u := ((binary.LittleEndian.Uint64(input[i:]) ^ mapXor) * 3 >> 1) & fMask
		t := (u + bias) - ((u << 8) | prev)
		K += bits.OnesCount64(t & signs)
		prev = (u >> 56) & 0x1f
	}
	if i < n {
		// Pad the tail by repeating its last byte: (c,c) pairs are never
		// increasing, so the padding lanes add nothing to K.
		var buf [8]byte
		tail := copy(buf[:], input[i:])
		for j := tail; j < 8; j++ {
			buf[j] = buf[tail-1]
		}
		u := ((binary.LittleEndian.Uint64(buf[:]) ^ mapXor) * 3 >> 1) & fMask
		t := (u + bias) - ((u << 8) | prev)
		K += bits.OnesCount64(t & signs)
	}

	var last int
	switch input[n-1] {
	case 'o':
		last = 1
	case 'y':
		last = 2
	case 'g':
		last = 3
	case 'b':
		last = 4
	case 'v':
		last = 5
	}

	return 6*n + last - 6*K
}
