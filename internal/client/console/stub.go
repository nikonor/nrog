package console

import "github.com/nikonor/nrog/internal/protocol"

const itemRation = "ration"

func StubView() protocol.View {
	const w, h = 80, 21
	tiles := make([]protocol.Tile, w*h)
	for y := range h {
		for x := range w {
			feature := "floor"
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				feature = "wall"
			}
			tiles[y*w+x] = protocol.Tile{Feature: feature, Visible: true, Explored: true}
		}
	}
	tiles[5*w+10] = protocol.Tile{Feature: "pit", Visible: true, Explored: true}
	tiles[3*w+70] = protocol.Tile{Feature: "stairs_down", Visible: true, Explored: true}
	tiles[18*w+70] = protocol.Tile{Feature: "stairs_up", Visible: true, Explored: true}
	tiles[10*w+41] = protocol.Tile{
		Feature: "floor", Visible: true, Explored: true, Items: []string{itemRation},
	}
	return protocol.View{
		Width:     w,
		Height:    h,
		Tiles:     tiles,
		Player:    protocol.Position{X: 40, Y: 10},
		HP:        16,
		HPMax:     16,
		Hunger:    "full",
		Depth:     1,
		Turn:      0,
		Inventory: []string{},
		Flags:     []string{},
	}
}
