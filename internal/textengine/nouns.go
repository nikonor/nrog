package textengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

func LoadNouns(dataDir, lang string) (Nouns, error) {
	path := filepath.Join(dataDir, "lang", lang, "nouns.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Nouns{}, nil
		}
		return nil, fmt.Errorf("read nouns %s: %w", path, err)
	}
	var n Nouns
	err = json.Unmarshal(data, &n)
	if err != nil {
		return nil, fmt.Errorf("parse nouns %s: %w", path, err)
	}
	return n, nil
}

func (n Nouns) Case(id, caseName string) string {
	noun, ok := n[id]
	if !ok {
		slog.Warn("noun not found", "id", id)
		return id
	}
	if form, ok := noun.Cases[caseName]; ok {
		return form
	}
	return noun.Name
}
