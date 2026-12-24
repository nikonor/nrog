package console_test

import (
	"strings"
	"testing"

	"github.com/nikonor/nrog/internal/client/console"
	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/en"
	_ "github.com/nikonor/nrog/internal/langpacks/ru"
	_ "github.com/nikonor/nrog/internal/langpacks/xx"
	"github.com/nikonor/nrog/internal/protocol"
	"github.com/nikonor/nrog/internal/textengine"
)

const repoRoot = "../../.."

func loadPack(t *testing.T, lang string) textengine.Pack {
	t.Helper()
	p, err := langpacks.LoadPack(repoRoot, lang)
	if err != nil {
		t.Fatalf("load pack %s: %v", lang, err)
	}
	return p
}

func TestEventMessageRu(t *testing.T) {
	t.Parallel()
	p := loadPack(t, "ru")
	if got := console.EventMessage(p, protocol.Event{Kind: "pit.fall", Amount: 5}); got != "Вы падаете в яму: 5 уронов." {
		t.Fatalf("pit.fall = %q", got)
	}
	if got := console.EventMessage(p, protocol.Event{Kind: "eat", Item: "ration"}); got != "Вы съедаете паёк." {
		t.Fatalf("eat = %q", got)
	}
}

func TestEventMessageEn(t *testing.T) {
	t.Parallel()
	p := loadPack(t, "en")
	if got := console.EventMessage(p, protocol.Event{Kind: "pit.fall", Amount: 5}); got != "You fall into a pit: 5 damage." {
		t.Fatalf("pit.fall = %q", got)
	}
	if got := console.EventMessage(p, protocol.Event{Kind: "eat", Item: "ration"}); got != "You eat the ration." {
		t.Fatalf("eat = %q", got)
	}
}

func TestEventMessageXx(t *testing.T) {
	t.Parallel()
	p := loadPack(t, "xx")
	got := console.EventMessage(p, protocol.Event{Kind: "eat", Item: "ration"})
	if !strings.HasPrefix(got, "«") || !strings.HasSuffix(got, "»") {
		t.Fatalf("xx eat not wrapped: %q", got)
	}
}

func TestEventMessageUnknownKind(t *testing.T) {
	t.Parallel()
	p := loadPack(t, "ru")
	if got := console.EventMessage(p, protocol.Event{Kind: "bogus.event"}); got != "bogus.event" {
		t.Fatalf("unknown kind = %q, want the key", got)
	}
}

func TestSameEventAllLangs(t *testing.T) {
	t.Parallel()
	ev := protocol.Event{Kind: "pit.fall", Amount: 3}
	for _, lang := range []string{"ru", "en", "xx"} {
		p := loadPack(t, lang)
		if got := console.EventMessage(p, ev); got == "" {
			t.Fatalf("%s: empty message", lang)
		}
	}
	if ev.Kind != "pit.fall" || ev.Amount != 3 {
		t.Fatalf("event mutated: %+v", ev)
	}
}
