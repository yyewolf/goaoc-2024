package main

func doPartTwo(input []byte) int {
	var counts [1001]uint8
	var buckets [8][1001]uint16
	var bucketsSize [8]uint16

	for inputIndex := 0; inputIndex < len(input); inputIndex++ {
		c := input[inputIndex]

		n := 0
		for i := 0; c != '\n'; i++ {
			c = input[inputIndex]
			if c >= '0' && c <= '9' {
				cI := int(c) - base
				n = n<<3 + n<<1 + cI
				inputIndex++
			}
		}

		counts[n]++
	}

	for n, count := range counts {
		if count > 0 {
			buckets[count][bucketsSize[count]] = uint16(n)
			bucketsSize[count]++
		}
	}

	var result = make([]uint16, 0, 1001)
	for occ := 7; occ >= 1; occ-- {
		for i := uint16(0); i < bucketsSize[occ]; i++ {
			result = append(result, buckets[occ][i])
		}
	}

	var l = len(result)
	return int(result[l-1]) * int(result[l-2]) * int(result[l-3])
}
