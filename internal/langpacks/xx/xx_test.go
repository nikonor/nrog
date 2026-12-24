package xx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nikonor/nrog/internal/textengine"
)

func writeCat(t *testing.T, dir, lang, content string) {
	t.Helper()
	path := filepath.Join(dir, "lang", lang, "messages.json")
	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestXxWrap(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeCat(t, dir, "en", `{"ui.more":"--More--","eat":"You eat {item}."}`)
	writeCat(t, dir, "xx", `{"xx.wrap":"«{text}»"}`)
	cat, err := textengine.LoadCatalog(dir, "xx")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	p := textengine.Wrap(textengine.NewPack("xx", cat, nil, nil), "xx.wrap")
	if got := p.Render("ui.more", nil); got != "«--More--»" {
		t.Fatalf("Render(ui.more) = %q, want «--More--»", got)
	}
	if got := p.Render("eat", map[string]string{"item": "ration"}); got != "«You eat ration.»" {
		t.Fatalf("Render(eat) = %q, want «You eat ration.»", got)
	}
}
