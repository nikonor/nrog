package console_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
	"github.com/nikonor/nrog/internal/textengine"
)

func zoneCatalog() fakeCatalog {
	return fakeCatalog{"ui.more": "--Далее--", "ui.repeat": "×{n}"}
}

func newZone() *console.TextZone {
	pack := textengine.NewPack("ru", zoneCatalog(), nil, nil)
	return console.NewTextZone(pack, textengine.UniversalWrapper{})
}

func zoneText(cells [][]console.Cell, lay console.Layout) string {
	var b strings.Builder
	for y := lay.LogY; y < lay.LogY+lay.LogH; y++ {
		b.WriteString(rowString(cells, y))
		b.WriteByte('\n')
	}
	return b.String()
}

func TestPagerBlocksUntilKey(t *testing.T) {
	t.Parallel()
	z := newZone()
	z.Push(strings.Repeat("строка\n", 19) + "строка")
	if z.Mode() != console.ModePager {
		t.Fatalf("mode = %v, want pager", z.Mode())
	}
	s := console.NewHeadlessScreen(80, 24, nil)
	lay := console.ComputeLayout(80, 24)
	z.Render(s, lay)
	cells := s.Cells()
	if !strings.Contains(zoneText(cells, lay), "--Далее--") {
		t.Fatalf("pager prompt missing: %q", zoneText(cells, lay))
	}
	if rowString(cells, 0) != "" {
		t.Fatalf("map row 0 not empty: %q", rowString(cells, 0))
	}
	if !z.HandleKey(console.Key{Kind: console.KeyEnter}) {
		t.Fatal("pager key not consumed")
	}
	if z.Mode() != console.ModePager {
		t.Fatalf("after one key mode = %v, want still pager", z.Mode())
	}
	for range 20 {
		if z.Mode() == console.ModeGame {
			break
		}
		z.HandleKey(console.Key{Kind: console.KeyEnter})
	}
	if z.Mode() != console.ModeGame {
		t.Fatalf("pager never finished, mode = %v", z.Mode())
	}
}

func TestHistoryRepeat(t *testing.T) {
	t.Parallel()
	z := newZone()
	z.Push("a")
	z.Push("a")
	z.Push("a")
	s := console.NewHeadlessScreen(80, 24, nil)
	lay := console.ComputeLayout(80, 24)
	z.Render(s, lay)
	if !strings.Contains(zoneText(s.Cells(), lay), "×3") {
		t.Fatalf("repeat ×3 missing: %q", zoneText(s.Cells(), lay))
	}
	z.Push("b")
	z.Push("a")
	z.Render(s, lay)
	if strings.Contains(zoneText(s.Cells(), lay), "×4") {
		t.Fatal("repeats collapsed across a separator")
	}
}

func TestHistoryOverflow(t *testing.T) {
	t.Parallel()
	z := newZone()
	for i := range 1500 {
		z.Push("m" + strconv.Itoa(i))
	}
	s := console.NewHeadlessScreen(80, 24, nil)
	lay := console.ComputeLayout(80, 24)
	z.HandleKey(console.Key{Kind: console.KeyPgUp})
	for range 200 {
		z.HandleKey(console.Key{Kind: console.KeyPgUp})
	}
	z.Render(s, lay)
	if got := rowString(s.Cells(), lay.LogY); got != "m500" {
		t.Fatalf("oldest remaining entry = %q, want m500", got)
	}
}

func TestHistoryMode(t *testing.T) {
	t.Parallel()
	z := newZone()
	z.Push("hello")
	if !z.HandleKey(console.Key{Kind: console.KeyPgUp}) || z.Mode() != console.ModeHistory {
		t.Fatalf("PgUp did not enter history, mode = %v", z.Mode())
	}
	if !z.HandleKey(console.Key{Kind: console.KeyPgDn}) {
		t.Fatal("PgDn not consumed in history")
	}
	if !z.HandleKey(console.Key{Kind: console.KeyEsc}) || z.Mode() != console.ModeGame {
		t.Fatalf("Esc did not exit history, mode = %v", z.Mode())
	}
}

func TestPagerResize(t *testing.T) {
	t.Parallel()
	z := newZone()
	z.Push(strings.Repeat("строка\n", 5) + "строка")
	if z.Mode() != console.ModeGame {
		t.Fatalf("6-line message should fit, mode = %v", z.Mode())
	}
	s := console.NewHeadlessScreen(80, 24, nil)
	z.Render(s, console.ComputeLayout(80, 24))
	s.SetSize(80, 20)
	z.Render(s, console.ComputeLayout(80, 20))
	if z.Mode() != console.ModePager {
		t.Fatalf("after shrink mode = %v, want pager", z.Mode())
	}
}
