package textengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

type Catalog interface {
	Get(key string) string
}

type jsonCatalog struct {
	lang     string
	messages map[string]string
	fallback map[string]string
}

func LoadCatalog(dataDir, lang string) (Catalog, error) {
	fallback, err := readMessages(filepath.Join(dataDir, "lang", "en", "messages.json"))
	if err != nil {
		return nil, err
	}
	messages := map[string]string{}
	m, err := readMessages(filepath.Join(dataDir, "lang", lang, "messages.json"))
	if err == nil {
		messages = m
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return &jsonCatalog{lang: lang, messages: messages, fallback: fallback}, nil
}

func (c *jsonCatalog) Get(key string) string {
	if v, ok := c.messages[key]; ok {
		return v
	}
	if v, ok := c.fallback[key]; ok {
		return v
	}
	slog.Warn("message key not found", "key", key, "lang", c.lang)
	return key
}

func Interpolate(template string, params map[string]string) string {
	var b strings.Builder
	for i := 0; i < len(template); {
		if template[i] != '{' {
			b.WriteByte(template[i])
			i++
			continue
		}
		end := strings.IndexByte(template[i:], '}')
		if end < 0 {
			b.WriteByte(template[i])
			i++
			continue
		}
		name := template[i+1 : i+end]
		if v, ok := params[name]; ok {
			b.WriteString(v)
		} else {
			b.WriteString(template[i : i+end+1])
		}
		i += end + 1
	}
	return b.String()
}

func readMessages(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read messages %s: %w", path, err)
	}
	var m map[string]string
	err = json.Unmarshal(data, &m)
	if err != nil {
		return nil, fmt.Errorf("parse messages %s: %w", path, err)
	}
	return m, nil
}
