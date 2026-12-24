package textengine

import (
	"strings"

	"github.com/rivo/uniseg"
)

type Transformer interface {
	Transform(tok Token, params map[string]string, nouns Nouns) string
}

type Token struct {
	Name   string
	Marker string
}

type Noun struct {
	Name    string            `json:"name"`
	Gender  string            `json:"gender"`
	Animate bool              `json:"animate"`
	Cases   map[string]string `json:"cases"`
}

type Nouns map[string]Noun

type Pack interface {
	Catalog
	Lang() string
	Render(key string, params map[string]string) string
}

type pack struct {
	lang  string
	cat   Catalog
	tr    Transformer
	nouns Nouns
}

func NewPack(lang string, cat Catalog, tr Transformer, nouns Nouns) Pack {
	if tr == nil {
		tr = identityTransformer{}
	}
	return &pack{lang: lang, cat: cat, tr: tr, nouns: nouns}
}

func (p *pack) Get(key string) string {
	return p.cat.Get(key)
}

func (p *pack) Lang() string {
	return p.lang
}

func (p *pack) Render(key string, params map[string]string) string {
	return renderTemplate(p.cat.Get(key), params, p.tr, p.nouns)
}

type identityTransformer struct{}

func (identityTransformer) Transform(tok Token, params map[string]string, _ Nouns) string {
	return params[tok.Name]
}

func renderTemplate(tmpl string, params map[string]string, tr Transformer, nouns Nouns) string {
	var b strings.Builder
	for i := 0; i < len(tmpl); {
		if tmpl[i] != '{' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		end := strings.IndexByte(tmpl[i:], '}')
		if end < 0 {
			b.WriteString(tmpl[i:])
			break
		}
		raw := tmpl[i : i+end+1]
		tok := parseToken(tmpl[i+1 : i+end])
		b.WriteString(resolveToken(tok, raw, params, tr, nouns))
		i += end + 1
	}
	return b.String()
}

func parseToken(inner string) Token {
	if name, marker, found := strings.Cut(inner, "|"); found {
		return Token{Name: name, Marker: marker}
	}
	return Token{Name: inner}
}

func resolveToken(tok Token, raw string, params map[string]string, tr Transformer, nouns Nouns) string {
	value, ok := params[tok.Name]
	if !ok {
		return raw
	}
	switch {
	case tok.Marker == "":
		return value
	case tok.Marker == "cap":
		return capitalize(value)
	default:
		return tr.Transform(tok, params, nouns)
	}
}

func capitalize(s string) string {
	g := uniseg.NewGraphemes(s)
	if !g.Next() {
		return s
	}
	first := g.Str()
	return strings.ToUpper(first) + s[len(first):]
}

func Wrap(p Pack, wrapKey string) Pack {
	return &wrappedPack{Pack: p, wrapKey: wrapKey}
}

type wrappedPack struct {
	Pack

	wrapKey string
}

func (w *wrappedPack) Render(key string, params map[string]string) string {
	s := w.Pack.Render(key, params)
	tmpl := w.Pack.Get(w.wrapKey)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = renderTemplate(tmpl, map[string]string{"text": line}, identityTransformer{}, nil)
	}
	return strings.Join(lines, "\n")
}
