package console

import (
	"strconv"

	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

func EventMessage(pack textengine.Pack, ev protocol.Event) string {
	params := map[string]string{
		"item":   ev.Item,
		"actor":  ev.Actor,
		"target": ev.Target,
		"damage": strconv.Itoa(ev.Amount),
		"amount": strconv.Itoa(ev.Amount),
	}
	return pack.Render(ev.Kind, params)
}
