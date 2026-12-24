package xx

import (
	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/en"
	"github.com/nikonor/nrog/internal/textengine"
)

func init() {
	langpacks.Register("xx", func(n textengine.Nouns) textengine.Transformer {
		tr, _ := langpacks.Build("en", n)
		return tr
	})
}
