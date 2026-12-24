package console

import (
	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

const bootstrapStub = "Terminal too small. Need at least 24x80."

const demoPitDamage = 3

type App struct {
	s      Screen
	pack   textengine.Pack
	glyphs map[string]rune
	view   protocol.View
	zone   *TextZone
}

func NewApp(s Screen, pack textengine.Pack, glyphs map[string]rune, view protocol.View) *App {
	return &App{
		s:      s,
		pack:   pack,
		glyphs: glyphs,
		view:   view,
		zone:   NewTextZone(pack, textengine.UniversalWrapper{}),
	}
}

func (a *App) Run() {
	a.pushDemo()
	for {
		w, h := a.s.Size()
		lay := ComputeLayout(w, h)
		if lay.Stub {
			a.renderStub(lay)
			a.s.Flush()
			if isQuit(a.s.Poll()) {
				return
			}
			continue
		}
		a.render(lay)
		a.s.Flush()
		k := a.s.Poll()
		if k.Kind == KeyResize {
			continue
		}
		if a.zone.HandleKey(k) {
			continue
		}
		if isQuit(k) {
			return
		}
	}
}

func (a *App) pushDemo() {
	events := []protocol.Event{
		{Kind: "pickup", Item: itemRation},
		{Kind: "eat", Item: itemRation},
		{Kind: "pit.fall", Amount: demoPitDamage},
		{Kind: "pit.free"},
		{Kind: "hunger.hungry"},
		{Kind: "hunger.weak"},
		{Kind: "hunger.starve", Amount: 2},
		{Kind: "descend"},
		{Kind: "ascend"},
		{Kind: "win"},
	}
	for _, ev := range events {
		a.zone.Push(EventMessage(a.pack, ev))
	}
	a.zone.Push(a.pack.Render("demo.intro", nil))
}

func (a *App) render(lay Layout) {
	RenderMap(a.s, lay, a.view, a.glyphs)
	RenderStatus(a.s, lay, a.view, a.pack)
	a.zone.Render(a.s, lay)
}

func (a *App) renderStub(lay Layout) {
	for y := range lay.H {
		for x := range lay.W {
			a.s.SetCell(x, y, ' ', Style{})
		}
	}
	col := max((lay.W-len(bootstrapStub))/2, 0)
	for _, r := range bootstrapStub {
		if col >= lay.W {
			break
		}
		a.s.SetCell(col, lay.H/2, r, Style{})
		col++
	}
}

func isQuit(k Key) bool {
	return k.Kind == KeyEOF || k.Kind == KeyEsc || (k.Kind == KeyRune && k.Rune == 'q')
}
