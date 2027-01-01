package display

type State struct{}

func (s *State) Update(in *Input) Frame {
	out := Frame{Lines: make([]OutputLine, len(in.Lines)), X: in.X, Y: in.Y}
	for i, line := range in.Lines {
		row := &out.Lines[i]
		for _, c := range line.Cells {
			var color uint32
			if int(c.Pen) < len(in.Palette) {
				color = in.Palette[c.Pen]
			}
			row.Marks = append(row.Marks, Mark{len(row.Text), color, c.Width, c.Flags})
			row.Text = append(row.Text, string(c.Glyph)...)
		}
	}
	return out
}
