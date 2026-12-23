package console_test

import (
	"strings"
	"testing"
	"time"

	"github.com/nikonor/nrog/internal/client/console"
)

func appCatalog() fakeCatalog {
	return fakeCatalog{
		"ui.more":             "--Далее--",
		"ui.repeat":           "×{n}",
		"ui.status":           "HP {hp}/{hpmax} | {hunger} | D{depth} T{turn}",
		"hunger.full":         hungerFull,
		"stub.small_terminal": "Terminal too small. Need at least 24x80.",
		"demo.intro":          strings.Repeat("demo line\n", 10) + "press any key",
	}
}

func findRune(cells [][]console.Cell, ch rune) bool {
	for _, row := range cells {
		for _, c := range row {
			if c.Ch == ch {
				return true
			}
		}
	}
	return false
}

func TestAppHeadlessSmoke(t *testing.T) {
	t.Parallel()
	script := []console.Key{
		{Kind: console.KeyEnter}, {Kind: console.KeyEnter}, {Kind: console.KeyEnter},
		{Kind: console.KeyEnter}, {Kind: console.KeyEnter},
		{Kind: console.KeyPgUp}, {Kind: console.KeyPgDn}, {Kind: console.KeyEsc},
		{Kind: console.KeyRune, Rune: 'q'},
	}
	s := console.NewHeadlessScreen(80, 24, script)
	app := console.NewApp(s, appCatalog(), testGlyphs(), console.StubView())
	app.Run()
	cells := s.Cells()
	if !findRune(cells, '@') {
		t.Fatal("map never rendered @")
	}
	if !strings.Contains(rowString(cells, 15), "16/16") {
		t.Fatalf("status missing 16/16: %q", rowString(cells, 15))
	}
}

func TestAppSmallTerminal(t *testing.T) {
	t.Parallel()
	s := console.NewHeadlessScreen(79, 23, []console.Key{{Kind: console.KeyRune, Rune: 'q'}})
	app := console.NewApp(s, appCatalog(), testGlyphs(), console.StubView())
	app.Run()
	cells := s.Cells()
	if findRune(cells, '@') {
		t.Fatal("map drawn on too-small terminal")
	}
	var b strings.Builder
	for _, row := range cells {
		for _, c := range row {
			b.WriteRune(c.Ch)
		}
	}
	if !strings.Contains(b.String(), "Terminal too small") {
		t.Fatalf("bootstrap stub missing: %q", b.String())
	}
}

func TestRenderBudget(t *testing.T) {
	t.Parallel()
	s := console.NewHeadlessScreen(80, 24, []console.Key{{Kind: console.KeyRune, Rune: 'q'}})
	view := console.StubView()
	view.Inventory = []string{"ration"}
	view.Flags = []string{"stuck"}
	app := console.NewApp(s, appCatalog(), testGlyphs(), view)
	start := time.Now()
	app.Run()
	if elapsed := time.Since(start); elapsed > 16*time.Millisecond {
		t.Fatalf("frame took %v, want <= 16ms", elapsed)
	}
}
