package console

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/gdamore/tcell/v2/terminfo"
)

type tcellScreen struct {
	screen tcell.Screen
}

func NewTcellScreen() (Screen, error) {
	s, err := newLegacyScreen()
	if err != nil {
		return nil, err
	}
	err = s.Init()
	if err != nil {
		return nil, fmt.Errorf("init tcell screen: %w", err)
	}
	return &tcellScreen{screen: s}, nil
}

// tcell v2.13 negotiates CSI u / modifyOtherKeys / win32-input-mode and synchronized
// output for XTerm-like terminals. Some terminals answer these queries with sequences
// tcell's input parser cannot complete, leaving it stuck mid-escape so Poll blocks
// forever (a plain byte like space still works, nothing else does, not even Ctrl-C).
// A terminfo with XTermLike=false keeps legacy input and skips the negotiation.
func newLegacyScreen() (tcell.Screen, error) {
	term := os.Getenv("TERM")
	if term == "" {
		term = "xterm-256color"
	}
	ti, err := terminfo.LookupTerminfo(term)
	if err != nil {
		return nil, fmt.Errorf("lookup terminfo %q: %w", term, err)
	}
	legacy := *ti
	legacy.XTermLike = false
	s, err := tcell.NewTerminfoScreenFromTtyTerminfo(nil, &legacy)
	if err != nil {
		return nil, fmt.Errorf("new tcell screen: %w", err)
	}
	return s, nil
}

func (s *tcellScreen) Size() (int, int) {
	return s.screen.Size()
}

func (s *tcellScreen) SetCell(x, y int, ch rune, style Style) {
	st := tcell.StyleDefault
	if style.Dim {
		st = st.Dim(true)
	}
	s.screen.SetContent(x, y, ch, nil, st)
}

func (s *tcellScreen) Flush() {
	s.screen.Show()
}

func (s *tcellScreen) Poll() Key {
	for {
		switch e := s.screen.PollEvent().(type) {
		case *tcell.EventResize:
			return Key{Kind: KeyResize}
		case *tcell.EventKey:
			return mapKey(e)
		case nil:
			return Key{Kind: KeyEOF}
		}
	}
}

func (s *tcellScreen) Close() {
	s.screen.Fini()
}

func mapKey(e *tcell.EventKey) Key {
	switch e.Key() {
	case tcell.KeyUp:
		return Key{Kind: KeyUp}
	case tcell.KeyDown:
		return Key{Kind: KeyDown}
	case tcell.KeyLeft:
		return Key{Kind: KeyLeft}
	case tcell.KeyRight:
		return Key{Kind: KeyRight}
	case tcell.KeyPgUp:
		return Key{Kind: KeyPgUp}
	case tcell.KeyPgDn:
		return Key{Kind: KeyPgDn}
	case tcell.KeyEsc:
		return Key{Kind: KeyEsc}
	case tcell.KeyEnter:
		return Key{Kind: KeyEnter}
	case tcell.KeyRune:
		return Key{Kind: KeyRune, Rune: e.Rune()}
	default:
		return Key{Kind: KeyOther}
	}
}
