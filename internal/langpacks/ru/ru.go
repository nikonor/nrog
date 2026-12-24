package ru

import (
	"strconv"
	"strings"

	"github.com/nikonor/nrog/internal/langpacks"
	"github.com/nikonor/nrog/internal/textengine"
)

func init() {
	langpacks.Register("ru", func(_ textengine.Nouns) textengine.Transformer { return processor{} })
}

type processor struct{}

func (processor) Transform(tok textengine.Token, params map[string]string, nouns textengine.Nouns) string {
	value := params[tok.Name]
	if forms, ok := strings.CutPrefix(tok.Marker, "plural:"); ok {
		return plural(value, forms)
	}
	return nouns.Case(value, tok.Marker)
}

func plural(value, forms string) string {
	parts := strings.Split(forms, "|")
	n, err := strconv.Atoi(value)
	if err != nil {
		return parts[0]
	}
	idx := pluralIndex(n)
	if idx >= len(parts) {
		idx = len(parts) - 1
	}
	return parts[idx]
}

func pluralIndex(n int) int {
	if n < 0 {
		n = -n
	}
	if n%100 >= 11 && n%100 <= 14 {
		return 2
	}
	switch n % 10 {
	case 1:
		return 0
	case 2, 3, 4:
		return 1
	default:
		return 2
	}
}
