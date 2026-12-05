package main

import (
	"strings"
)

func doPartTwo(input string) int {
	s := strings.ReplaceAll(input, "\n", "")

	for L := 1; ; L++ {
		var slot [20000]byte
		var seen [20000]bool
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
			return L
		}
	}
}
