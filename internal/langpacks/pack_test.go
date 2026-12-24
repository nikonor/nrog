package langpacks_test

import (
	"testing"

	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/en"
	_ "github.com/nikonor/nrog/internal/langpacks/ru"
	_ "github.com/nikonor/nrog/internal/langpacks/xx"
)

const repoRoot = "../.."

func TestLoadPackRu(t *testing.T) {
	t.Parallel()
	p, err := langpacks.LoadPack(repoRoot, "ru")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cases := []struct {
		key      string
		params   map[string]string
		expected string
	}{
		{"pit.fall", map[string]string{"damage": "5"}, "Вы падаете в яму: 5 уронов."},
		{"pit.fall", map[string]string{"damage": "1"}, "Вы падаете в яму: 1 урон."},
		{"pit.fall", map[string]string{"damage": "2"}, "Вы падаете в яму: 2 урона."},
		{"eat", map[string]string{"item": "ration"}, "Вы съедаете паёк."},
	}
	for _, tc := range cases {
		if got := p.Render(tc.key, tc.params); got != tc.expected {
			t.Fatalf("Render(%q,%v) = %q, want %q", tc.key, tc.params, got, tc.expected)
		}
	}
}

func TestLoadPackEn(t *testing.T) {
	t.Parallel()
	p, err := langpacks.LoadPack(repoRoot, "en")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := p.Render("eat", map[string]string{"item": "ration"}); got != "You eat the ration." {
		t.Fatalf("eat = %q, want You eat the ration.", got)
	}
	if got := p.Render("pit.fall", map[string]string{"damage": "2"}); got != "You fall into a pit: 2 damage." {
		t.Fatalf("pit.fall = %q", got)
	}
}

func TestLoadPackUnknownLang(t *testing.T) {
	t.Parallel()
	p, err := langpacks.LoadPack(repoRoot, "zz")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := p.Render("eat", map[string]string{"item": "ration"}); got != "You eat the ration." {
		t.Fatalf("unknown lang fallback = %q, want en", got)
	}
}
