package display

type Cell struct {
	Glyph rune
	Pen   uint16
	Width uint8
	Flags uint8
}

// Cells are valid Unicode scalars. Width may be 0, 1 or 2.
// Lines can differ in length, including empty lines.
type Line struct {
	Cells []Cell
	// Within a stream, equal IDs guarantee equal cell contents for a line.
	// Different IDs can have identical contents. IDs can repeat across streams.
	ID uint64
}

type Input struct {
	Stream  uint64
	Lines   []Line
	Palette []uint32
	X, Y    int
}

// Text is UTF-8. Each input cell has one mark giving its byte offset,
// resolved color (0 if Pen is out of range), width and flags.
type Mark struct {
	Offset       int
	Color        uint32
	Width, Flags uint8
}
type OutputLine struct {
	Text  []byte
	Marks []Mark
}
type Frame struct {
	Lines []OutputLine
	X, Y  int
}

// Update takes a read-only input and returns a complete frame. The caller
// may overwrite any input storage immediately after return. It only reads
// the frame, which is valid until this same State's next Update.
// The zero value of State must work. Independent States can run concurrently.
// All valid inputs must work regardless of update order. Empty slices and
// nil slices are equivalent. No globals or unbounded history.
type Updater interface {
	Update(*Input) Frame
}

var _ Updater = (*State)(nil)
