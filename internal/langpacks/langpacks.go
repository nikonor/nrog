package langpacks

import "github.com/nikonor/nrog/internal/textengine"

var registry = map[string]func(textengine.Nouns) textengine.Transformer{}

func Register(lang string, factory func(textengine.Nouns) textengine.Transformer) {
	registry[lang] = factory
}

func Build(lang string, nouns textengine.Nouns) (textengine.Transformer, bool) {
	factory, ok := registry[lang]
	if !ok {
		return nil, false
	}
	return factory(nouns), true
}
