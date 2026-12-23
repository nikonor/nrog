package protocol_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/nikonor/nrog/internal/protocol"
)

func TestProtoConstant(t *testing.T) {
	t.Parallel()
	if protocol.Proto != 1 {
		t.Fatalf("Proto = %d, want 1", protocol.Proto)
	}
}

func TestCommandOmitEmpty(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(protocol.Command{Kind: "wait"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != `{"kind":"wait"}` {
		t.Fatalf("got %s, want {\"kind\":\"wait\"}", data)
	}
}

func TestResponseJSONRoundTrip(t *testing.T) {
	t.Parallel()
	original := protocol.Response{
		Proto: protocol.Proto,
		Turn:  42,
		View: protocol.View{
			Width:  2,
			Height: 2,
			Tiles: []protocol.Tile{
				{Feature: "floor", Visible: true, Explored: true},
				{Feature: "wall", Visible: true, Explored: true},
				{Feature: "pit", Visible: false, Explored: true, Items: []string{"ration"}},
				{Feature: "stairs_down", Visible: true, Explored: true},
			},
			Player:    protocol.Position{X: 1, Y: 1},
			HP:        16,
			HPMax:     16,
			Hunger:    "full",
			Depth:     1,
			Turn:      42,
			Inventory: []string{"ration"},
			Flags:     []string{"stuck"},
		},
		Events: []protocol.Event{
			{Kind: "pit.fall", Actor: "player", Amount: 3},
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded protocol.Response
	err = json.Unmarshal(data, &decoded)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if !reflect.DeepEqual(original, decoded) {
		t.Fatalf("round trip mismatch:\noriginal %+v\ndecoded  %+v", original, decoded)
	}
}
