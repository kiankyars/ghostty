package display

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Use a fresh copy for checking to catch accidental writes to input
// and results that still point into the caller's memory.
func cloneInput(a *Input) *Input {
	b := *a
	b.Lines = slices.Clone(a.Lines)
	b.Palette = slices.Clone(a.Palette)
	for i := range b.Lines {
		b.Lines[i].Cells = slices.Clone(a.Lines[i].Cells)
	}
	return &b
}

func TestTrace(t *testing.T) {
	rng := rand.New(rand.NewPCG(31, 817))
	var s State
	var uid uint64
	stream := uint64(0)
	var a *Input
	for k := range 3000 {
		if k%113 == 0 {
			a = sample(1+rng.IntN(97), 1+rng.IntN(41))
			stream++
			a.Stream = stream
			uid = 100
		}
		i := rng.IntN(len(a.Lines))
		r := &a.Lines[i]
		switch rng.IntN(12) {
		case 0:
			a.Palette = make([]uint32, rng.IntN(330))
		case 1:
			if len(a.Palette) > 0 {
				a.Palette[rng.IntN(len(a.Palette))] = rng.Uint32()
			}
		case 2:
			a.Lines[i], a.Lines[0] = a.Lines[0], a.Lines[i]
		case 3:
			a.X, a.Y = rng.IntN(50), i
		case 4:
			if len(a.Lines) > 1 {
				a.Lines = a.Lines[:len(a.Lines)-1]
			}
		case 5:
			a.Lines = append(a.Lines, Line{})
			r = &a.Lines[len(a.Lines)-1]
			uid++
			r.ID = uid
		case 6:
			a = cloneInput(a)
		default:
			uid++
			r.ID = uid
			if rng.IntN(4) == 0 {
				r.Cells = make([]Cell, rng.IntN(125))
			}
			if n := len(r.Cells); n > 0 {
				j := rng.IntN(n)
				r.Cells[j] = Cell{[]rune{0, 'x', '\u0301', 'λ', '本', '🍐', 0x10ffff}[rng.IntN(7)], uint16(rng.IntN(330)), uint8(rng.IntN(3)), uint8(rng.Uint32())}
			}
		}
		want := cloneInput(a)
		f := s.Update(a)
		if a.X != want.X || a.Y != want.Y || a.Stream != want.Stream || !slices.Equal(a.Palette, want.Palette) || len(a.Lines) != len(want.Lines) {
			t.Fatal("input changed")
		}
		for y, line := range a.Lines {
			if line.ID != want.Lines[y].ID {
				t.Fatal("line ID changed")
			}
			if !slices.Equal(line.Cells, want.Lines[y].Cells) {
				t.Fatal("cells changed")
			}
		}
		check(t, want, f)
		if k%17 == 0 {
			for _, line := range a.Lines {
				clear(line.Cells)
			}
			clear(a.Palette)
			check(t, want, f)
			a = want
		}
	}
}

func TestConcurrent(t *testing.T) {
	for range 4 {
		t.Run("independent", func(t *testing.T) {
			t.Parallel()
			var s State
			a := sample(43, 19)
			for k := range 150 {
				step(a, k, k%20)
				check(t, a, s.Update(a))
			}
		})
	}
}

func BenchmarkEveryRow(b *testing.B) {
	a := sample(80, 30)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		step(a, k, 30)
		last = s.Update(a)
		k++
	}
}

func BenchmarkOffCursor(b *testing.B) {
	a := sample(80, 30)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		step(a, k, 1)
		a.X, a.Y = 0, 0
		last = s.Update(a)
		k++
	}
}

// Alternate a screen of single-byte characters with a screen of three-byte
// characters. The input preparation is identical for all implementations.
func repaint(a *Input, k int) {
	for y := range a.Lines {
		row := &a.Lines[y]
		row.ID = uint64(31 + k*30 + y)
		glyph := []rune{'界', 'a'}[k%2]
		for x := range row.Cells {
			row.Cells[x].Glyph = glyph
		}
	}
}

func BenchmarkRepaint(b *testing.B) {
	a := sample(80, 30)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		repaint(a, k)
		last = s.Update(a)
		k++
	}
}

func TestBenchFrames(t *testing.T) {
	for _, n := range []int{1, 30, 0, -1, -2} {
		var s State
		a := sample(80, 30)
		if n == -2 {
			a = sample(157, 47)
		}
		check(t, a, s.Update(a))
		for k := range 300 {
			switch n {
			case 0:
				repaint(a, k)
			case -1, -2:
				step(a, k, 1)
				a.X, a.Y = 0, 0
			default:
				step(a, k, n)
			}
			check(t, a, s.Update(a))
		}
	}
}

func BenchmarkWide(b *testing.B) {
	a := sample(157, 47)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		step(a, k, 1)
		a.X, a.Y = 0, 0
		last = s.Update(a)
		k++
	}
}
