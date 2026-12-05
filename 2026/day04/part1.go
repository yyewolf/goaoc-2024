package main

import (
	"strings"
)

func doPartOne(input string) int {
	var sum int
	for line := range strings.Lines(input) {
		s := line[:len(line)-1]

		for L := 1; ; L++ {
			var slot [10]byte
			var seen [10]bool
			ok := true
			for i := 0; i < len(s) && ok; i++ {
				if s[i] == '?' {
					continue
				}
				k := i % L
				if seen[k] && slot[k] != s[i] {
					ok = false
				}
				seen[k], slot[k] = true, s[i]
			}
			if ok {
				sum += L
				break
			}
		}
	}

	return sum
}
