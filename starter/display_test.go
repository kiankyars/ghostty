package display

import (
	"slices"
	"testing"
	"unicode/utf8"
)

func sample(w, h int) *Input {
	a := &Input{Stream: 7, Lines: make([]Line, h), Palette: make([]uint32, 256)}
	for i := range a.Palette {
		a.Palette[i] = uint32(i * 1234567)
	}
	for y := range a.Lines {
		a.Lines[y].ID = uint64(y + 1)
		cells := make([]Cell, w)
		for x := range cells {
			c := Cell{rune(32 + (x+3*y)%94), uint16((x/8 + y) % 256), 1, 0}
			if (x+3*y)%23 == 0 {
				c.Glyph = '界'
				c.Width = 2
			}
			cells[x] = c
		}
		a.Lines[y].Cells = cells
	}
	return a
}

func check(t *testing.T, a *Input, f Frame) {
	t.Helper()
	if f.X != a.X || f.Y != a.Y || len(a.Lines) != len(f.Lines) {
		t.Fatal("frame")
	}
	for i, line := range a.Lines {
		row := f.Lines[i]
		if len(row.Marks) != len(line.Cells) {
			t.Fatalf("marks at %d", i)
		}
		var text []byte
		for j, c := range line.Cells {
			var col uint32
			if int(c.Pen) < len(a.Palette) {
				col = a.Palette[c.Pen]
			}
			if row.Marks[j] != (Mark{len(text), col, c.Width, c.Flags}) {
				t.Fatalf("mark at %d,%d", i, j)
			}
			text = utf8.AppendRune(text, c.Glyph)
		}
		if !slices.Equal(text, row.Text) {
			t.Fatalf("text at %d", i)
		}
	}
}

func TestUpdate(t *testing.T) {
	var s, other State
	a := sample(13, 7)
	check(t, a, s.Update(a))
	a.X = 4
	a.Lines[4].Cells[1] = Cell{'😀', 600, 0, 3}
	a.Lines[4].ID = 10
	f := s.Update(a)
	check(t, a, f)
	a.Palette[0]++
	check(t, a, s.Update(a))
	a.Lines[1], a.Lines[4] = a.Lines[4], a.Lines[1]
	check(t, a, s.Update(a))
	a.Stream++
	a.Lines[0].Cells = nil
	saved := sample(5, 5)
	q := other.Update(saved)
	check(t, a, s.Update(a))
	check(t, &Input{}, s.Update(&Input{}))
	clear(saved.Lines[0].Cells)
	check(t, sample(5, 5), q)
}

// Each step writes one cell in each of n lines. This includes the cost
// of the writes, the cursor change and constructing a complete frame.
func step(a *Input, k, n int) {
	h := len(a.Lines)
	a.X = k % len(a.Lines[0].Cells)
	a.Y = k % h
	for i := range n {
		r := &a.Lines[(a.Y+i)%h]
		r.Cells[a.X].Glyph ^= 1
		r.ID = uint64(h + 1 + k*h + i)
	}
}

var last Frame

func BenchmarkUpdate(b *testing.B) {
	a := sample(80, 30)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		step(a, k, 1)
		last = s.Update(a)
		k++
	}
}
