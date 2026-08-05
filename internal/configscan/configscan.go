// Package configscan inventaría el contenido de config/. Solo mira el
// primer nivel: la gran mayoría de los mods dejan un archivo suelto o
// una carpeta con su modid ahí mismo (config/<modid>/...), así que cada
// entrada de primer nivel se trata como una unidad a clasificar.
package configscan

import (
	"os"
	"path/filepath"
	"strings"
)

// Entry es un archivo o carpeta de primer nivel dentro de config/.
type Entry struct {
	Name  string // nombre tal cual aparece en disco (con extensión si es archivo)
	Path  string
	IsDir bool
}

// osJunk son archivos que el sistema operativo deja tirados y que nunca
// hay que marcar como huérfanos de un mod.
var osJunk = map[string]bool{
	"thumbs.db":   true,
	".ds_store":   true,
	"desktop.ini": true,
}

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
