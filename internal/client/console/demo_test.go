package console_test

import (
	"strings"
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
)

func TestDemoXxNoLiterals(t *testing.T) {
	t.Parallel()
	script := []console.Key{
		{Kind: console.KeyEnter}, {Kind: console.KeyEnter},
		{Kind: console.KeyPgUp}, {Kind: console.KeyPgDn}, {Kind: console.KeyEsc},
		{Kind: console.KeyRune, Rune: 'q'},
	}
	s := console.NewHeadlessScreen(80, 24, script)
	app := console.NewApp(s, loadPack(t, "xx"), testGlyphs(), console.StubView())
	app.Run()
	cells := s.Cells()
	if !findRune(cells, '@') {
		t.Fatal("map never rendered @")
	}
	for y := 15; y < 24; y++ {
		row := rowString(cells, y)
		if row == "" {
			continue
		}
		if !strings.HasPrefix(row, "«") || !strings.HasSuffix(row, "»") {
			t.Fatalf("text row %d not wrapped in «…» (hardcoded literal?): %q", y, row)
		}
	}
}
