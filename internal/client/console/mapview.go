package console

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

func LoadGlyphs(featuresPath, itemsPath string) (map[string]rune, error) {
	features, err := readGlyphFile(featuresPath)
	if err != nil {
		return nil, err
	}
	items, err := readGlyphFile(itemsPath)
	if err != nil {
		return nil, err
	}
	glyphs := make(map[string]rune, len(features)+len(items))
	for id, g := range features {
		glyphs[id] = firstRune(g)
	}
	for id, g := range items {
		glyphs[id] = firstRune(g)
	}
	return glyphs, nil
}

func RenderMap(s Screen, lay Layout, v protocol.View, glyphs map[string]rune) {
	camY := CameraY(v.Player.Y, v.Height, lay.MapH)
	for row := range lay.MapH {
		y := camY + row
		for x := range LogicalWidth {
			if y >= v.Height || x >= v.Width {
				s.SetCell(x, row, ' ', Style{})
				continue
			}
			ch, style := tileAt(v, x, y, glyphs)
			s.SetCell(x, row, ch, style)
		}
	}
	py := v.Player.Y - camY
	if py >= 0 && py < lay.MapH && v.Player.X < LogicalWidth {
		s.SetCell(v.Player.X, py, '@', Style{})
	}
}

func RenderStatus(s Screen, lay Layout, v protocol.View, cat textengine.Catalog) {
	params := map[string]string{
		"hp":     strconv.Itoa(v.HP),
		"hpmax":  strconv.Itoa(v.HPMax),
		"depth":  strconv.Itoa(v.Depth),
		"turn":   strconv.Itoa(v.Turn),
		"hunger": cat.Get("hunger." + v.Hunger),
	}
	line := textengine.Interpolate(cat.Get("ui.status"), params)
	col := 0
	for _, r := range line {
		if col >= LogicalWidth {
			break
		}
		s.SetCell(col, lay.StatusY, r, Style{})
		col++
	}
	for col < LogicalWidth {
		s.SetCell(col, lay.StatusY, ' ', Style{})
		col++
	}
}

func tileAt(v protocol.View, x, y int, glyphs map[string]rune) (rune, Style) {
	t := v.Tiles[y*v.Width+x]
	if !t.Explored {
		return ' ', Style{}
	}
	ch, ok := glyphs[t.Feature]
	if !ok {
		ch = '?'
	}
	if len(t.Items) > 0 {
		if g, ok := glyphs[t.Items[0]]; ok {
			ch = g
		}
	}
	return ch, Style{Dim: !t.Visible}
}

func readGlyphFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read glyphs %s: %w", path, err)
	}
	var m map[string]string
	err = json.Unmarshal(data, &m)
	if err != nil {
		return nil, fmt.Errorf("parse glyphs %s: %w", path, err)
	}
	return m, nil
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return '?'
}
