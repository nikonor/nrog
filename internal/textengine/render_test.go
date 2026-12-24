package textengine_test

import (
	"testing"

	"github.com/nikonor/nrog/internal/textengine"
)

type mapCatalog map[string]string

func (c mapCatalog) Get(key string) string {
	if v, ok := c[key]; ok {
		return v
	}
	return key
}

type idTransformer struct{}

const unknownToken = "{x}"

func (idTransformer) Transform(tok textengine.Token, params map[string]string, _ textengine.Nouns) string {
	return params[tok.Name]
}

func TestPackRender(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		template string
		params   map[string]string
		expected string
	}{
		{"interpolation", "HP {hp}/{hpmax}", map[string]string{"hp": "16", "hpmax": "16"}, "HP 16/16"},
		{"word", "Вы съедаете {item}.", map[string]string{"item": "ration"}, "Вы съедаете ration."},
		{"cap", "{name|cap} пришёл.", map[string]string{"name": "иван"}, "Иван пришёл."},
		{"missing param", unknownToken, map[string]string{}, unknownToken},
		{"unclosed token", "a { b", nil, "a { b"},
		{"cap grapheme", "{a|cap} {b}", map[string]string{"a": "ёж", "b": "2"}, "Ёж 2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			p := textengine.NewPack("ru", mapCatalog{"k": tc.template}, idTransformer{}, nil)
			if got := p.Render("k", tc.params); got != tc.expected {
				t.Fatalf("Render(%q, %v) = %q, want %q", tc.template, tc.params, got, tc.expected)
			}
		})
	}
}

func TestPackGetFallback(t *testing.T) {
	t.Parallel()
	p := textengine.NewPack("ru", mapCatalog{"present": "value"}, idTransformer{}, nil)
	if got := p.Get("present"); got != "value" {
		t.Fatalf("Get(present) = %q, want value", got)
	}
	if got := p.Get("missing"); got != "missing" {
		t.Fatalf("Get(missing) = %q, want the key", got)
	}
	if got := p.Lang(); got != "ru" {
		t.Fatalf("Lang() = %q, want ru", got)
	}
}
