package textengine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nikonor/nrog/internal/textengine"
)

func writeMessages(t *testing.T, dir, lang, content string) {
	t.Helper()
	path := filepath.Join(dir, "lang", lang, "messages.json")
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestCatalogFallback(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeMessages(t, dir, "en", `{"ui.more":"--More--","ui.status":"HP {hp}"}`)
	writeMessages(t, dir, "ru", `{"ui.more":"--Далее--"}`)
	cat, err := textengine.LoadCatalog(dir, "ru")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := cat.Get("ui.more"); got != "--Далее--" {
		t.Fatalf("ui.more = %q, want --Далее--", got)
	}
	if got := cat.Get("ui.status"); got != "HP {hp}" {
		t.Fatalf("ui.status fallback = %q, want HP {hp}", got)
	}
	if got := cat.Get("no.such.key"); got != "no.such.key" {
		t.Fatalf("missing key = %q, want the key itself", got)
	}
}

func TestCatalogMissingLang(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeMessages(t, dir, "en", `{"ui.more":"--More--"}`)
	cat, err := textengine.LoadCatalog(dir, "xx")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := cat.Get("ui.more"); got != "--More--" {
		t.Fatalf("ui.more = %q, want --More--", got)
	}
}

func TestCatalogMissingEn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := textengine.LoadCatalog(dir, "ru")
	if err == nil {
		t.Fatal("expected error when en catalog is missing")
	}
}

func TestCatalogBadJSON(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeMessages(t, dir, "en", `{"ui.more":"--More--"}`)
	writeMessages(t, dir, "ru", `{not json`)
	_, err := textengine.LoadCatalog(dir, "ru")
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestInterpolate(t *testing.T) {
	t.Parallel()
	got := textengine.Interpolate("HP {hp}/{hpmax}", map[string]string{"hp": "16", "hpmax": "16"})
	if got != "HP 16/16" {
		t.Fatalf("Interpolate = %q, want HP 16/16", got)
	}
	if got := textengine.Interpolate(unknownToken, map[string]string{}); got != unknownToken {
		t.Fatalf("unknown token = %q, want {x}", got)
	}
}
