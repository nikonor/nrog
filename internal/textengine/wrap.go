package textengine

import (
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/rivo/uniseg"
)

type Wrapper interface {
	Wrap(text string, width int) []string
}

type UniversalWrapper struct{}

func (UniversalWrapper) Wrap(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	lines := make([]string, 0, len(text)/width+1)
	for para := range strings.SplitSeq(text, "\n") {
		lines = append(lines, wrapParagraph(para, width)...)
	}
	return lines
}

type grapheme struct {
	str   string
	width int
}

type word struct {
	str       string
	width     int
	graphemes []grapheme
}

func wrapParagraph(para string, width int) []string {
	words := splitWords(para)
	lines := make([]string, 0, len(words))
	var line strings.Builder
	lineWidth := 0
	flush := func() {
		lines = append(lines, line.String())
		line.Reset()
		lineWidth = 0
	}
	for _, w := range words {
		if line.Len() > 0 && lineWidth+1+w.width <= width {
			line.WriteByte(' ')
			line.WriteString(w.str)
			lineWidth += 1 + w.width
			continue
		}
		if line.Len() > 0 {
			flush()
		}
		if w.width <= width {
			line.WriteString(w.str)
			lineWidth = w.width
			continue
		}
		for _, g := range w.graphemes {
			if lineWidth+g.width <= width {
				line.WriteString(g.str)
				lineWidth += g.width
				continue
			}
			if line.Len() > 0 {
				flush()
			}
			line.WriteString(g.str)
			lineWidth = g.width
		}
	}
	flush()
	return lines
}

func splitWords(para string) []word {
	parts := strings.Split(para, " ")
	words := make([]word, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		var w word
		g := uniseg.NewGraphemes(part)
		for g.Next() {
			s := g.Str()
			gw := runewidth.StringWidth(s)
			w.graphemes = append(w.graphemes, grapheme{str: s, width: gw})
			w.str += s
			w.width += gw
		}
		words = append(words, w)
	}
	return words
}
