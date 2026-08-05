package configscan

import (
	"os"
	"path/filepath"
	"strings"
)

type Entry struct {
	Name  string
	Path  string
	IsDir bool
}

var osJunk = map[string]bool{
	"thumbs.db":   true,
	".ds_store":   true,
	"desktop.ini": true,
}

// Scan solo mira el primer nivel de config/: la mayoría de los mods
// dejan un archivo suelto o una carpeta con su modid ahí mismo.
func Scan(configDir string) ([]Entry, error) {
	items, err := os.ReadDir(configDir)
	if err != nil {
		return nil, err
	}

	var entries []Entry
	for _, it := range items {
		if osJunk[strings.ToLower(it.Name())] {
			continue
		}
		entries = append(entries, Entry{
			Name:  it.Name(),
			Path:  filepath.Join(configDir, it.Name()),
			IsDir: it.IsDir(),
		})
	}
	return entries, nil
}
