<!-- You can add some comments here if you want to :D -->

Optimized version of day 02. Part 2 is already O(1), so only part 1 was reworked.

## Part 1 idea

The robot always lands on the instructed color, so telescoping the per-step
distance `dist = (c - prev - 1) mod 6 + 1` gives a closed form:

```
total = 6n + idx(last) - 6*K
```

where K is the number of adjacent strictly increasing pairs in color order
r<o<y<g<b<v, counting a virtual red start before the first instruction.

K is counted 8 bytes at a time with SWAR: each byte maps to an
order-isomorphic code via `f(c) = ((c^0x5C)*3 >> 1) & 0x1F`
(r=5, o=12, y=23, g=24, b=29, v=31 — products stay below 256 so the per-byte
multiply never carries across lanes), and a biased per-lane subtraction
`f_i + 127 - f_{i-1}` sets the lane's high bit exactly for increasing pairs,
so K is the popcount of the sign bits.

## Bench

| Part | Time | Allocated | Allocs |
| ---- | ---- | --------- | ------ |
| Part 1 | `0.13 μs` | `0 B` | `0` |
| Part 2 | `0.24 ns` | `0 B` | `0` |

Measured with `go test -benchmem -benchtime=5s`, Apple M4.
Day 02 part 1 runs the same input in `6.81 μs`, about 53x slower.
