package en

import (
	"strconv"
	"strings"

	"github.com/nikonor/nrog/internal/langpacks"
	"github.com/nikonor/nrog/internal/textengine"
)

func init() {
	langpacks.Register("en", func(_ textengine.Nouns) textengine.Transformer { return processor{} })
}

type processor struct{}

func (processor) Transform(tok textengine.Token, params map[string]string, nouns textengine.Nouns) string {
	value := params[tok.Name]
	if forms, ok := strings.CutPrefix(tok.Marker, "plural:"); ok {
		parts := strings.Split(forms, "|")
		n, err := strconv.Atoi(value)
		if err != nil || n == 1 {
			return parts[0]
		}
		return parts[len(parts)-1]
	}
	return nouns.Case(value, tok.Marker)
}
