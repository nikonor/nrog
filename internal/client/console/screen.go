package console

type Style struct {
	Dim bool
}

type KeyKind int

const (
	KeyRune KeyKind = iota
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyPgUp
	KeyPgDn
	KeyEsc
	KeyEnter
	KeyResize
	KeyEOF
	KeyOther
)

type Key struct {
	Kind KeyKind
	Rune rune
}

type Cell struct {
	Ch    rune
	Style Style
}

type Screen interface {
	Size() (int, int)
	SetCell(x, y int, ch rune, style Style)
	Flush()
	Poll() Key
	Close()
}

const (
	LogicalWidth = 80
	minHeight    = 24
	mapHeight    = 15
)

type Layout struct {
	W, H    int
	Stub    bool
	MapH    int
	StatusY int
	LogY    int
	LogH    int
}

func ComputeLayout(w, h int) Layout {
	if w < LogicalWidth || h < minHeight {
		return Layout{W: w, H: h, Stub: true}
	}
	return Layout{
		W:       w,
		H:       h,
		MapH:    mapHeight,
		StatusY: mapHeight,
		LogY:    mapHeight + 1,
		LogH:    h - mapHeight - 1,
	}
}
