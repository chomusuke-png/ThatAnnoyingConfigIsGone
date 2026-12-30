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
	// Children son los nombres del primer nivel, si es carpeta
	Children []string
}

var osJunk = map[string]bool{
	"thumbs.db":   true,
	".ds_store":   true,
	"desktop.ini": true,
}

// Scan clasifica por el primer nivel de config/: la mayoria de los mods
// dejan un archivo suelto o una carpeta con su modid ahi mismo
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
		e := Entry{
			Name:  it.Name(),
			Path:  filepath.Join(configDir, it.Name()),
			IsDir: it.IsDir(),
		}
		if e.IsDir {
			children, err := os.ReadDir(e.Path)
			if err != nil {
				return nil, err
			}
			for _, c := range children {
				e.Children = append(e.Children, c.Name())
			}
		}
		entries = append(entries, e)
	}
	return entries, nil
}
