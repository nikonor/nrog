package console

type HeadlessScreen struct {
	w, h  int
	cells [][]Cell
	keys  []Key
}

func NewHeadlessScreen(w, h int, keys []Key) *HeadlessScreen {
	s := &HeadlessScreen{keys: keys}
	s.resize(w, h)
	return s
}

func (s *HeadlessScreen) Size() (int, int) {
	return s.w, s.h
}

func (s *HeadlessScreen) SetCell(x, y int, ch rune, style Style) {
	if y < 0 || y >= s.h || x < 0 || x >= s.w {
		return
	}
	s.cells[y][x] = Cell{Ch: ch, Style: style}
}

func (s *HeadlessScreen) Flush() {}

func (s *HeadlessScreen) Poll() Key {
	if len(s.keys) == 0 {
		return Key{Kind: KeyEOF}
	}
	k := s.keys[0]
	s.keys = s.keys[1:]
	return k
}

func (s *HeadlessScreen) Close() {}

func (s *HeadlessScreen) Cells() [][]Cell {
	out := make([][]Cell, len(s.cells))
	for y, row := range s.cells {
		out[y] = make([]Cell, len(row))
		copy(out[y], row)
	}
	return out
}

func (s *HeadlessScreen) SetSize(w, h int) {
	s.resize(w, h)
	s.keys = append(s.keys, Key{Kind: KeyResize})
}

func (s *HeadlessScreen) resize(w, h int) {
	s.w, s.h = w, h
	s.cells = make([][]Cell, h)
	for y := range s.cells {
		row := make([]Cell, w)
		for x := range row {
			row[x] = Cell{Ch: ' '}
		}
		s.cells[y] = row
	}
}
