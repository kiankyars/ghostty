package display

import "testing"

// Same cells and cursor as BenchmarkUpdate. Even lines whose content is
// identical get new identities. Includes the extra ID assignments.
func BenchmarkRetag(b *testing.B) {
	a := sample(80, 30)
	var s State
	last = s.Update(a)
	b.ReportAllocs()
	k := 0
	for b.Loop() {
		step(a, k, 1)
		for y := range a.Lines {
			a.Lines[y].ID = uint64(31 + k*30 + y)
		}
		last = s.Update(a)
		k++
	}
}

func TestRetag(t *testing.T) {
	a := sample(80, 30)
	var s State
	check(t, a, s.Update(a))
	for k := range 300 {
		step(a, k, 1)
		for y := range a.Lines {
			a.Lines[y].ID = uint64(31 + k*30 + y)
		}
		check(t, a, s.Update(a))
	}
}
