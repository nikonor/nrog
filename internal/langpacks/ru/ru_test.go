package ru_test

import (
	"testing"

	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/ru"
	"github.com/nikonor/nrog/internal/textengine"
)

func ruTransformer(t *testing.T) textengine.Transformer {
	t.Helper()
	tr, ok := langpacks.Build("ru", textengine.Nouns{})
	if !ok {
		t.Fatal("ru processor not registered")
	}
	return tr
}

func TestRuPlural(t *testing.T) {
	t.Parallel()
	tr := ruTransformer(t)
	tok := textengine.Token{Name: "damage", Marker: "plural:урон|урона|уронов"}
	cases := []struct {
		n, expected string
	}{
		{"1", "урон"},
		{"2", "урона"},
		{"5", "уронов"},
		{"11", "уронов"},
		{"14", "уронов"},
		{"21", "урон"},
		{"22", "урона"},
		{"111", "уронов"},
		{"0", "уронов"},
	}
	for _, tc := range cases {
		got := tr.Transform(tok, map[string]string{"damage": tc.n}, nil)
		if got != tc.expected {
			t.Fatalf("plural(%s) = %q, want %q", tc.n, got, tc.expected)
		}
	}
}

func TestRuCase(t *testing.T) {
	t.Parallel()
	nouns := textengine.Nouns{
		"ration": {Name: "паёк", Cases: map[string]string{"acc": "паёк"}},
		"amulet": {Name: "амулет", Cases: map[string]string{"acc": "амулет"}},
	}
	tr, ok := langpacks.Build("ru", nouns)
	if !ok {
		t.Fatal("ru processor not registered")
	}
	tok := textengine.Token{Name: "item", Marker: "acc"}
	if got := tr.Transform(tok, map[string]string{"item": "ration"}, nouns); got != "паёк" {
		t.Fatalf("acc(ration) = %q, want паёк", got)
	}
	if got := tr.Transform(tok, map[string]string{"item": "amulet"}, nouns); got != "амулет" {
		t.Fatalf("acc(amulet) = %q, want амулет", got)
	}
}
