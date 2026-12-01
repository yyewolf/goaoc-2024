package main

import "encoding/binary"

// magic multiplies the 3 digit bytes (little-endian h,te,o) so that byte 2 of
// the product is h*100 + te*10 + o, i.e. the number itself. Byte 3 also
// receives te*100 + o*10 + carry; o*10 flips bit 1 for odd o, so the carry
// bits are corrected with an XOR of 0x200.
const magic = 0x640A01

// countsBuf backs countValues; cleared on every call, single-threaded.
var countsBuf [1024]uint8

// countValues histograms 3-digit lines ("NNN\n") into countsBuf. Each u32
// line load is "\n o te h" little-endian; subtracting 0x0A303030 zeroes the
// '\n' byte and un-ASCII's the digits in one operation.
func countValues(input []byte) {
	clear(countsBuf[:])

	i := 0
	for ; i+31 < len(input); i += 32 {
		t := binary.LittleEndian.Uint64(input[i:]) - 0x0A3030300A303030
		u := binary.LittleEndian.Uint64(input[i+8:]) - 0x0A3030300A303030
		v := binary.LittleEndian.Uint64(input[i+16:]) - 0x0A3030300A303030
		w := binary.LittleEndian.Uint64(input[i+24:]) - 0x0A3030300A303030
		countsBuf[((t&0xFFFFFFFF)*magic>>16&1023)^((t>>7)&0x200)]++
		countsBuf[(((t>>32)*magic)>>16&1023)^((t>>39)&0x200)]++
		countsBuf[((u&0xFFFFFFFF)*magic>>16&1023)^((u>>7)&0x200)]++
		countsBuf[(((u>>32)*magic)>>16&1023)^((u>>39)&0x200)]++
		countsBuf[((v&0xFFFFFFFF)*magic>>16&1023)^((v>>7)&0x200)]++
		countsBuf[(((v>>32)*magic)>>16&1023)^((v>>39)&0x200)]++
		countsBuf[((w&0xFFFFFFFF)*magic>>16&1023)^((w>>7)&0x200)]++
		countsBuf[(((w>>32)*magic)>>16&1023)^((w>>39)&0x200)]++
	}
	for ; i+3 < len(input); i += 4 {
		t := uint64(binary.LittleEndian.Uint32(input[i:]) - 0x0A303030)
		countsBuf[((t*magic)>>16&1023)^((t>>7)&0x200)]++
	}
}

func doPartOne(input []byte) int {
	countValues(input)

	// Top 3 by (occurrences desc, value asc): the count sits in the high
	// bits and the value is complemented, so ties go to the smaller value.
	// Absent values (count 0) yield keys below 1024, worse than any real
	// key, so no zero check is needed. gate/gIdx track the minimum of top.
	var top [3]int
	gate, gIdx := 0, 0
	for n, c := range &countsBuf {
		k := int(c)<<10 | (1023 - n)
		if k > gate {
			top[gIdx] = k
			gate, gIdx = top[0], 0
			if top[1] < gate {
				gate, gIdx = top[1], 1
			}
			if top[2] < gate {
				gate, gIdx = top[2], 2
			}
		}
	}

	return (1023 - top[0]&1023) * (1023 - top[1]&1023) * (1023 - top[2]&1023)
}
