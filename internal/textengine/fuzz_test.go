package textengine_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
	"github.com/nikonor/nrog/internal/textengine"
	"github.com/rivo/uniseg"
)

func FuzzWrap(f *testing.F) {
	seeds := []struct {
		text  string
		width int
	}{
		{"Вы падаете в яму", 10},
		{"aaaaaaaaaa", 4},
		{"日本語", 4},
		{"a👨‍👩‍👧‍👦b", 3},
		{"e\u0301x", 1},
		{"ab  cd", 3},
		{"a\nbb", 5},
		{"", 5},
		{"日本", 1},
	}
	for _, s := range seeds {
		f.Add(s.text, s.width)
	}
	f.Fuzz(func(t *testing.T, text string, width int) {
		if width < 1 {
			width = 1
		}
		lines := textengine.UniversalWrapper{}.Wrap(text, width)
		if len(lines) == 0 {
			t.Fatalf("Wrap(%q, %d) returned no lines", text, width)
		}
		for _, line := range lines {
			w := runewidth.StringWidth(line)
			if w > width && graphemeCount(line) != 1 {
				t.Fatalf("line %q width %d exceeds %d and is not a single grapheme", line, w, width)
			}
		}
		joined := strings.Join(lines, "\n")
		if !slices.Equal(graphemeSeq(text), graphemeSeq(joined)) {
			t.Fatalf("grapheme sequence changed:\ninput %q\nlines %q", text, lines)
		}
		if !slices.Equal(nonSpaceRunes(text), nonSpaceRunes(joined)) {
			t.Fatalf("content truncated or reordered:\ninput %q\nlines %q", text, lines)
		}
	})
}

func graphemeCount(s string) int {
	n := 0
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		n++
	}
	return n
}

func graphemeSeq(s string) []string {
	seq := make([]string, 0, len(s))
	for part := range strings.SplitSeq(s, " ") {
		for sub := range strings.SplitSeq(part, "\n") {
			if sub == "" {
				continue
			}
			g := uniseg.NewGraphemes(sub)
			for g.Next() {
				seq = append(seq, g.Str())
			}
		}
	}
	return seq
}

func nonSpaceRunes(s string) []rune {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r != ' ' && r != '\n' {
			out = append(out, r)
		}
	}
	return out
}
