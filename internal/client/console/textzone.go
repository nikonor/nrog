package console

import (
	"strconv"

	"github.com/nikonor/nrog/internal/textengine"
)

type Mode int

const (
	ModeGame Mode = iota
	ModePager
	ModeHistory
)

const (
	historyCapacity = 1000
	defaultLogH     = 8
)

type entry struct {
	text  string
	count int
	lines []string
}

type TextZone struct {
	cat        textengine.Catalog
	wrap       textengine.Wrapper
	entries    []entry
	mode       Mode
	curLines   []string
	curPos     int
	curPaged   bool
	histScroll int
	logH       int
}

func NewTextZone(cat textengine.Catalog, wrap textengine.Wrapper) *TextZone {
	return &TextZone{cat: cat, wrap: wrap, logH: defaultLogH}
}

func (z *TextZone) Mode() Mode {
	return z.mode
}

func (z *TextZone) Push(msg string) {
	if n := len(z.entries); n > 0 && z.entries[n-1].text == msg {
		z.entries[n-1].count++
		z.entries[n-1].lines = z.wrapEntry(z.entries[n-1])
	} else {
		e := entry{text: msg, count: 1}
		e.lines = z.wrapEntry(e)
		z.entries = append(z.entries, e)
		if len(z.entries) > historyCapacity {
			z.entries = z.entries[1:]
		}
	}
	last := z.entries[len(z.entries)-1]
	z.curLines = last.lines
	z.curPos = 0
	z.curPaged = false
	if len(z.curLines) > z.logH {
		z.mode = ModePager
	}
}

func (z *TextZone) HandleKey(k Key) bool {
	switch z.mode {
	case ModePager:
		z.curPos += z.pageSize()
		if z.curPos >= len(z.curLines) {
			z.mode = ModeGame
			z.curPaged = true
		}
		return true
	case ModeHistory:
		z.handleHistoryKey(k)
		return true
	case ModeGame:
		if k.Kind == KeyPgUp {
			z.mode = ModeHistory
			z.histScroll = z.maxScroll()
			return true
		}
		return false
	default:
		return false
	}
}

func (z *TextZone) Render(s Screen, lay Layout) {
	z.logH = lay.LogH
	z.clearZone(s, lay)
	if z.mode == ModeGame && !z.curPaged && len(z.curLines) > z.logH {
		z.mode = ModePager
		z.curPos = 0
	}
	switch z.mode {
	case ModePager:
		z.renderPager(s, lay)
	case ModeHistory:
		z.renderHistory(s, lay)
	case ModeGame:
		z.renderLog(s, lay)
	}
}

func (z *TextZone) handleHistoryKey(k Key) {
	switch {
	case k.Kind == KeyPgUp:
		z.histScroll = max(z.histScroll-z.logH, 0)
	case k.Kind == KeyPgDn:
		z.histScroll = min(z.histScroll+z.logH, z.maxScroll())
	case k.Kind == KeyEsc, k.Kind == KeyRune && k.Rune == 'q':
		z.mode = ModeGame
	}
}

func (z *TextZone) pageSize() int {
	return max(z.logH-1, 1)
}

func (z *TextZone) clearZone(s Screen, lay Layout) {
	for y := lay.LogY; y < lay.LogY+lay.LogH; y++ {
		for x := range LogicalWidth {
			s.SetCell(x, y, ' ', Style{})
		}
	}
}

func (z *TextZone) renderPager(s Screen, lay Layout) {
	end := min(z.curPos+z.pageSize(), len(z.curLines))
	for i, line := range z.curLines[z.curPos:end] {
		z.drawLine(s, lay.LogY+i, line)
	}
	z.drawLine(s, lay.LogY+lay.LogH-1, z.cat.Get("ui.more"))
}

func (z *TextZone) renderLog(s Screen, lay Layout) {
	lines := z.allLines()
	start := max(len(lines)-lay.LogH, 0)
	for i, line := range lines[start:] {
		z.drawLine(s, lay.LogY+i, line)
	}
}

func (z *TextZone) renderHistory(s Screen, lay Layout) {
	lines := z.allLines()
	z.histScroll = min(z.histScroll, z.maxScroll())
	end := min(z.histScroll+lay.LogH, len(lines))
	for i, line := range lines[z.histScroll:end] {
		z.drawLine(s, lay.LogY+i, line)
	}
}

func (z *TextZone) allLines() []string {
	n := 0
	for _, e := range z.entries {
		n += len(e.lines)
	}
	lines := make([]string, 0, n)
	for _, e := range z.entries {
		lines = append(lines, e.lines...)
	}
	return lines
}

func (z *TextZone) maxScroll() int {
	return max(len(z.allLines())-z.logH, 0)
}

func (z *TextZone) wrapEntry(e entry) []string {
	text := e.text
	if e.count > 1 {
		repeat := textengine.Interpolate(z.cat.Get("ui.repeat"), map[string]string{"n": strconv.Itoa(e.count)})
		text += " " + repeat
	}
	return z.wrap.Wrap(text, LogicalWidth)
}

func (z *TextZone) drawLine(s Screen, y int, line string) {
	col := 0
	for _, r := range line {
		if col >= LogicalWidth {
			break
		}
		s.SetCell(col, y, r, Style{})
		col++
	}
}
