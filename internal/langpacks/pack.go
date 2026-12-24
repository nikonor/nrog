package langpacks

import (
	"fmt"

	"github.com/nikonor/nrog/internal/textengine"
)

func LoadPack(dataDir, lang string) (textengine.Pack, error) {
	cat, err := textengine.LoadCatalog(dataDir, lang)
	if err != nil {
		return nil, fmt.Errorf("load catalog: %w", err)
	}
	nouns, err := textengine.LoadNouns(dataDir, lang)
	if err != nil {
		return nil, fmt.Errorf("load nouns: %w", err)
	}
	tr, _ := Build(lang, nouns)
	p := textengine.NewPack(lang, cat, tr, nouns)
	if lang == "xx" {
		p = textengine.Wrap(p, "xx.wrap")
	}
	return p, nil
}
