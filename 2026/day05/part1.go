package main

import (
	"strings"
)

func newButton(s string) func(d int) int {
	switch {
	case s == "[oct]":
		return func(d int) int {
			octal := 0
			place := 1
			for d > 0 {
				octal += (d & 7) * place
				d >>= 3
				place *= 10
			}
			return octal
		}
	case s == "[bksp]":
		return func(d int) int {
			return d / 10
		}
	case strings.Contains(s, "*"):
		A := int(s[2] - '0')
		return func(d int) int {
			return d * A
		}
	case strings.Contains(s, "/"):
		A := int(s[2] - '0')
		return func(d int) int {
			return d / A
		}
	case strings.Contains(s, "->"):
		A := int(s[1] - '0')
		B := int(s[4] - '0')
		return func(d int) int {
			if d == 0 {
				if A == 0 {
					return B
				}
				return 0
			}
			result := 0
			place := 1

			for d > 0 {
				digit := d % 10
				if digit == A {
					digit = B
				}
				result += digit * place
				place *= 10
				d /= 10
			}

			return result
		}
	}

	A := int(s[1] - '0')
	return func(d int) int {
		return d*10 + A
	}
}

func doPartOne(input string) int {
	var buttons []func(d int) int

	for btn := range strings.FieldsSeq(input) {
		buttons = append(buttons, newButton(btn))
	}

	var m = make(map[int]bool)

	for _, btnA := range buttons {
		m[btnA(0)] = true
		for _, btnB := range buttons {
			m[btnB(btnA(0))] = true
			for _, btnC := range buttons {
				m[btnC(btnB(btnA(0)))] = true
			}
		}
	}

	var s int

	for n := range m {
		s += n
	}

	return s
}
