package main

const (
	mask48          = (1 << 48) - 1
	pattern  uint64 = 0x060504030201
	debruijn        = 0x03f79d71b4ca8b09
)

var (
	table = [64]int{
		0, 1, 56, 2, 57, 49, 28, 3, 61, 58, 42, 50, 38, 29, 17, 4,
		62, 47, 59, 36, 45, 43, 51, 22, 53, 39, 33, 30, 24, 18, 12, 5,
		63, 55, 48, 27, 60, 41, 37, 16, 46, 35, 44, 21, 52, 32, 23, 11,
		54, 26, 40, 15, 34, 20, 31, 10, 25, 14, 19, 9, 13, 8, 7, 6,
	}
)

func rr(v uint64, n int) uint64 {
	n %= 48
	v &= mask48

	return ((v >> n) | (v << (48 - n))) & mask48
}

func mapColor(c byte) uint64 {
	switch c {
	case 'r':
		return 0x01
	case 'o':
		return 0x02
	case 'y':
		return 0x03
	case 'g':
		return 0x04
	case 'b':
		return 0x05
	case 'v':
		return 0x06
	default:
		return 0
	}
}

func findByte(v uint64, target uint64) int {
	const mask = uint64(0x0101010101010101)

	x := v ^ (uint64(target) * mask)
	matches := (x - mask) & ^x & (mask << 7)

	if matches == 0 {
		return -1
	}

	return (table[((matches&-matches)*debruijn)>>58] / 8)
}

func doPartOne(input []byte) int {
	position := pattern
	stepSum := 0

	input = input[:len(input)-1]
	for _, c := range input {
		steps := findByte(position, mapColor(c))
		if steps == 0 {
			steps = 6
		}

		position = rr(position, steps*8)

		stepSum += steps
	}

	return stepSum
}
