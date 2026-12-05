package main

import (
	"strings"
)

func doPartTwo(input string) int {
	var buttons []func(d int) int

	for btn := range strings.FieldsSeq(input) {
		buttons = append(buttons, newButton(btn))
	}

	var m = make(map[int]bool)

	var stack = []int{0}
	for len(stack) > 0 {
		pop := stack[0]
		stack = stack[1:]

		for _, btn := range buttons {
			n := btn(pop)
			if n > 9999 {
				continue
			}

			if m[n] {
				continue
			}

			m[n] = true
			stack = append(stack, n)
		}
	}

	var s int

	for n := range m {
		s += n
	}

	return s
}
