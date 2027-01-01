package display

import "testing"

func newScreen() *Input {
	a := sample(80, 200)
	a.Lines = a.Lines[80:110]
	return a
}

func rewrite(a *Input, k int) {
	line := &a.Lines[14]
	line.ID = uint64(201 + k)
	for x := range line.Cells {
		line.Cells[x].Glyph = rune(' ' + (k+x)%90)
		line.Cells[x].Width = 1
	}
	a.X, a.Y = 79, 14
}

func scroll(a, source *Input, k int) {
	top := 81 - k%2
	a.Lines = source.Lines[top : top+30]
}

func TestRows(t *testing.T) {
	a, source := newScreen(), sample(80, 200)
	var s State
	for k := range 400 {
		if k < 200 {
			rewrite(a, k)
		} else {
			scroll(a, source, k)
		}
		check(t, a, s.Update(a))
	}
}

func BenchmarkRewrite(b *testing.B) {
	a := newScreen()
	var s State
	last = s.Update(a)
	k := 0
	for b.Loop() {
		rewrite(a, k)
		last = s.Update(a)
		k++
	}
}

func BenchmarkScroll(b *testing.B) {
	a, source := newScreen(), sample(80, 200)
	var s State
	last = s.Update(a)
	k := 0
	for b.Loop() {
		scroll(a, source, k)
		last = s.Update(a)
		k++
	}
}
