package display

// Align cached rows on a one-line scroll. A false guess only costs time.
// The ordinary update path still checks every ID after the rotation.
func (c *frameCache) align(lines []Line) {
	n := len(lines)
	if n < 2 || lines[0].ID == c.ids[0] {
		return
	}
	up := lines[0].ID == c.ids[1]
	if !up && lines[1].ID != c.ids[0] {
		return
	}
	rotate(c.ids, up)
	rotate(c.cells, up)
	rotate(c.rows, up)
}

func rotate[T any](a []T, up bool) {
	last := len(a) - 1
	if up {
		spare := a[0]
		copy(a, a[1:])
		a[last] = spare
	} else {
		spare := a[last]
		copy(a[1:], a)
		a[0] = spare
	}
}
