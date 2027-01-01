package display

import "testing"

// Travel through 171 viewport positions and back. No intervening
// updates are required for this particular workload.
func sweep(a, source *Input, k int) {
	top := k % 340
	if top > 170 {
		top = 340 - top
	}
	a.Lines = source.Lines[top : top+30]
}

func TestSweep(t *testing.T) {
	a, source := newScreen(), sample(80, 200)
	var s State
	for k := range 680 {
		sweep(a, source, k)
		check(t, a, s.Update(a))
	}
}

func BenchmarkSweep(b *testing.B) {
	a, source := newScreen(), sample(80, 200)
	var s State
	sweep(a, source, 0)
	last = s.Update(a)
	k := 1
	for b.Loop() {
		sweep(a, source, k)
		last = s.Update(a)
		k++
	}
}

// Exercise view reuse with repeated IDs, changed colors, false scroll
// predictions and modifications unrelated to the cursor.
func TestViewChanges(t *testing.T) {
	a := sample(41, 11)
	var s State
	for k := range 600 {
		a.Palette[(73*k)%len(a.Palette)]++
		i := (k * 7) % len(a.Lines)
		if k%3 == 0 {
			a.Lines[0], a.Lines[1] = a.Lines[1], a.Lines[0]
		}
		if k%5 == 0 {
			a.Lines[3] = a.Lines[1]
		}
		a.Lines[i] = Line{ID: uint64(30 + k), Cells: []Cell{{Glyph: rune(32 + k), Pen: uint16((k * 73) % 256), Width: 1}}}
		check(t, a, s.Update(a))
	}
}
