package main

func doPartTwo(input []byte) int {
	countValues(input)

	// Bottom 3 by (occurrences asc, value desc): complementing the count in
	// the key reuses the same keep-largest-of-3 scan as part one. Absent
	// values (count 0) would rank as the best bottom entries, so they are
	// skipped explicitly here (part one's key encoding needs no such check).
	var bottom [3]int
	gate, gIdx := 0, 0
	for n, c := range &countsBuf {
		if c == 0 {
			continue
		}
		k := (255-int(c))<<10 | n
		if k > gate {
			bottom[gIdx] = k
			gate, gIdx = bottom[0], 0
			if bottom[1] < gate {
				gate, gIdx = bottom[1], 1
			}
			if bottom[2] < gate {
				gate, gIdx = bottom[2], 2
			}
		}
	}

	return (bottom[0] & 1023) * (bottom[1] & 1023) * (bottom[2] & 1023)
}
