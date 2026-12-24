package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nikonor/nrog/internal/client/console"
	"github.com/nikonor/nrog/internal/langpacks"
	_ "github.com/nikonor/nrog/internal/langpacks/en"
	_ "github.com/nikonor/nrog/internal/langpacks/ru"
	_ "github.com/nikonor/nrog/internal/langpacks/xx"
)

func main() {
	lang := flag.String("lang", "ru", "interface language")
	dataDir := flag.String("data-dir", defaultDataDir(), "data directory")
	flag.Parse()

	pack, err := langpacks.LoadPack(*dataDir, *lang)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	glyphs, err := console.LoadGlyphs(
		filepath.Join(*dataDir, "data", "features.json"),
		filepath.Join(*dataDir, "data", "items.json"),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s, err := console.NewTcellScreen()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer s.Close()
	console.NewApp(s, pack, glyphs, console.StubView()).Run()
}

func defaultDataDir() string {
	_, err := os.Stat(filepath.Join("lang", "en", "messages.json"))
	if err == nil {
		return "."
	}
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "nrog")
	}
	home, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(home, ".local", "share", "nrog")
	}
	return "."
}
