package console

import (
	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

const bootstrapStub = "Terminal too small. Need at least 24x80."

type App struct {
	s      Screen
	cat    textengine.Catalog
	glyphs map[string]rune
	view   protocol.View
	zone   *TextZone
}

func NewApp(s Screen, cat textengine.Catalog, glyphs map[string]rune, view protocol.View) *App {
	return &App{
		s:      s,
		cat:    cat,
		glyphs: glyphs,
		view:   view,
		zone:   NewTextZone(cat, textengine.UniversalWrapper{}),
	}
}

func (a *App) Run() {
	a.zone.Push(a.cat.Get("demo.intro"))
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

func (a *App) render(lay Layout) {
	RenderMap(a.s, lay, a.view, a.glyphs)
	RenderStatus(a.s, lay, a.view, a.cat)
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
