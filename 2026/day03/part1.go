package main

// grid is # .
func doPartOne(input []byte) int {
	var width int
	var height int
	var pos int
	m := make(map[int]bool, len(input))

	for i, c := range input {
		if c == '\n' {
			if width == 0 {
				width = i
			}
			height++
			continue
		}

		m[pos] = c == '#'
		pos++
	}

	var square int

	for i := range len(m) {
		w := i % width
		tillEnd := width - w
		for j := range tillEnd - 1 {
			// be there or be square
			r := i + j + 1
			d := i + (j+1)*width
			rd := i + (j+1)*(width+1)
			if r < len(m) && d < len(m) && rd < len(m) {
				if m[i] && m[r] && m[d] && m[rd] {
					square++
				}
			}
		}
	}

	return square
}
