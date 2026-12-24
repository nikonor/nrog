package console_test

import (
	"strings"
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

type fakeCatalog map[string]string

const featureFloor = "floor"

const hungerFull = "сыт"

func (c fakeCatalog) Get(key string) string {
	if v, ok := c[key]; ok {
		return v
	}
	return key
}

func testGlyphs() map[string]rune {
	return map[string]rune{
		"wall": '#', featureFloor: '.', "pit": '^',
		"stairs_down": '>', "stairs_up": '<', "ration": '%',
	}
}

func rowString(cells [][]console.Cell, y int) string {
	var b strings.Builder
	for _, c := range cells[y] {
		b.WriteRune(c.Ch)
	}
	return strings.TrimRight(b.String(), " ")
}

func TestRenderMap(t *testing.T) {
	t.Parallel()
	s := console.NewHeadlessScreen(80, 24, nil)
	lay := console.ComputeLayout(80, 24)
	console.RenderMap(s, lay, console.StubView(), testGlyphs())
	cells := s.Cells()
	if cells[7][40].Ch != '@' {
		t.Fatalf("player cell = %q, want @", cells[7][40].Ch)
	}
	if cells[2][10].Ch != '^' {
		t.Fatalf("pit cell = %q, want ^", cells[2][10].Ch)
	}
	if cells[7][41].Ch != '%' {
		t.Fatalf("ration cell = %q, want %%", cells[7][41].Ch)
	}
	if cells[15][0].Ch != ' ' {
		t.Fatalf("status row touched by map: %q", cells[15][0].Ch)
	}
}

func TestRenderMapDim(t *testing.T) {
	t.Parallel()
	v := console.StubView()
	v.Tiles[5*v.Width+5] = protocol.Tile{Feature: featureFloor, Visible: false, Explored: true}
	v.Tiles[6*v.Width+6] = protocol.Tile{Feature: featureFloor, Visible: false, Explored: false}
	s := console.NewHeadlessScreen(80, 24, nil)
	console.RenderMap(s, console.ComputeLayout(80, 24), v, testGlyphs())
	cells := s.Cells()
	if !cells[2][5].Style.Dim {
		t.Fatal("explored-not-visible tile should be dim")
	}
	if cells[3][6].Ch != ' ' {
		t.Fatalf("unexplored tile = %q, want space", cells[3][6].Ch)
	}
}

func TestRenderMapScroll(t *testing.T) {
	t.Parallel()
	v := console.StubView()
	v.Player.Y = 20
	s := console.NewHeadlessScreen(80, 24, nil)
	console.RenderMap(s, console.ComputeLayout(80, 24), v, testGlyphs())
	cells := s.Cells()
	if cells[14][40].Ch != '@' {
		t.Fatalf("player at bottom = %q (row 14), want @", cells[14][40].Ch)
	}
}

func TestRenderStatus(t *testing.T) {
	t.Parallel()
	cat := fakeCatalog{
		"ui.status":  "HP {hp}/{hpmax} | {hunger} | D{depth} T{turn}",
		"stage.full": hungerFull,
	}
	s := console.NewHeadlessScreen(80, 24, nil)
	pack := textengine.NewPack("ru", cat, nil, nil)
	console.RenderStatus(s, console.ComputeLayout(80, 24), console.StubView(), pack)
	line := rowString(s.Cells(), 15)
	for _, want := range []string{"16/16", hungerFull, "D1", "T0"} {
		if !strings.Contains(line, want) {
			t.Fatalf("status %q missing %q", line, want)
		}
	}
}
