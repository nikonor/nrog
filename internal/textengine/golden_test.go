package textengine_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/en"
	_ "github.com/nikonor/nrog/internal/langpacks/ru"
	_ "github.com/nikonor/nrog/internal/langpacks/xx"
)

var updateGolden = flag.Bool("update", false, "regenerate golden files")

type goldenCase struct {
	Key      string            `json:"key"`
	Params   map[string]string `json:"params"`
	Expected string            `json:"expected"`
}

func TestGolden(t *testing.T) {
	t.Parallel()
	for _, lang := range []string{"ru", "en", "xx"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			checkGolden(t, lang)
		})
	}
}

func checkGolden(t *testing.T, lang string) {
	t.Helper()
	p, err := langpacks.LoadPack("../..", lang)
	if err != nil {
		t.Fatalf("load pack: %v", err)
	}
	path := filepath.Join("testdata", "golden_"+lang+".json")
	cases := readGolden(t, path)
	for i, c := range cases {
		got := p.Render(c.Key, c.Params)
		switch {
		case *updateGolden:
			cases[i].Expected = got
		case got != c.Expected:
			t.Errorf("%s[%d] key=%q params=%v: got %q, want %q", lang, i, c.Key, c.Params, got, c.Expected)
		}
	}
	if *updateGolden {
		writeGolden(t, path, cases)
	}
}

func readGolden(t *testing.T, path string) []goldenCase {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var cases []goldenCase
	err = json.Unmarshal(data, &cases)
	if err != nil {
		t.Fatalf("parse golden: %v", err)
	}
	return cases
}

func writeGolden(t *testing.T, path string, cases []goldenCase) {
	t.Helper()
	out, err := json.MarshalIndent(cases, "", "  ")
	if err != nil {
		t.Fatalf("marshal golden: %v", err)
	}
	err = os.WriteFile(path, append(out, '\n'), 0o600)
	if err != nil {
		t.Fatalf("write golden: %v", err)
	}
}
