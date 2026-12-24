package textengine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nikonor/nrog/internal/textengine"
)

func TestCase(t *testing.T) {
	t.Parallel()
	n := textengine.Nouns{
		"ration": {Name: "паёк", Cases: map[string]string{"acc": "паёк", "gen": "пайка"}},
	}
	cases := []struct {
		id, caseName, expected string
	}{
		{"ration", "acc", "паёк"},
		{"ration", "gen", "пайка"},
		{"ration", "xxx", "паёк"},
		{"unknown", "acc", "unknown"},
	}
	for _, tc := range cases {
		if got := n.Case(tc.id, tc.caseName); got != tc.expected {
			t.Fatalf("Case(%q,%q) = %q, want %q", tc.id, tc.caseName, got, tc.expected)
		}
	}
}

func writeNouns(t *testing.T, dir, lang, content string) {
	t.Helper()
	path := filepath.Join(dir, "lang", lang, "nouns.json")
	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestLoadNouns(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeNouns(t, dir, "ru", `{"ration":{"name":"паёк","cases":{"gen":"пайка"}}}`)
	n, err := textengine.LoadNouns(dir, "ru")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := n.Case("ration", "gen"); got != "пайка" {
		t.Fatalf("Case = %q, want пайка", got)
	}
}

func TestLoadNounsMissing(t *testing.T) {
	t.Parallel()
	n, err := textengine.LoadNouns(t.TempDir(), "xx")
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if len(n) != 0 {
		t.Fatalf("expected empty Nouns, got %v", n)
	}
}

func TestLoadNounsBadJSON(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeNouns(t, dir, "ru", `{not json`)
	_, err := textengine.LoadNouns(dir, "ru")
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
