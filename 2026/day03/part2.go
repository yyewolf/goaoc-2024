package main

func doPartTwo(input []byte) int {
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
		if !m[i] {
			continue
		}

		w := i % width
		h := i / width
		tillEnd := (height-(h+1))*width + width - w
		for j := range tillEnd - 1 {
			// be there or be square
			if m[i+j+1] {
				r := i + j + 1

				jw := (r) % width
				jh := (r) / width

				dw := jw - w
				dh := jh - h

				dc, dr := w-dh, h+dw
				rc, rr := jw-dh, jh+dw
				if dc >= 0 && dc < width && dr >= 0 && dr < height &&
					rc >= 0 && rc < width && rr >= 0 && rr < height {
					d, rd := dr*width+dc, rr*width+rc
					if m[d] && m[rd] && d > i && rd > i {
						square++
					}
				}
			}
		}
	}

	return square
}
