// Package instance ubica la raíz de la instancia de Minecraft modeada
// (la carpeta que contiene "mods" y "config" como hermanas).
package instance

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrNotFound se devuelve cuando el directorio actual no parece ser
// la raíz de una instancia modeada.
var ErrNotFound = errors.New("no se encontraron las carpetas mods/ y config/")

// Root representa la instancia detectada, con las rutas ya resueltas.
type Root struct {
	Path       string // carpeta raíz de la instancia
	ModsDir    string
	ConfigDir  string
	BackupsDir string // hermana de config/, para huérfanos movidos
}

// Detect busca mods/ y config/ dentro de dir. Si ambas existen y son
// carpetas, devuelve un Root listo para usar. Si no, ErrNotFound.
func Detect(dir string) (*Root, error) {
	modsDir := filepath.Join(dir, "mods")
	configDir := filepath.Join(dir, "config")

	if !isDir(modsDir) || !isDir(configDir) {
		return nil, ErrNotFound
	}

	return &Root{
		Path:       dir,
		ModsDir:    modsDir,
		ConfigDir:  configDir,
		BackupsDir: filepath.Join(dir, "_config_backups"),
	}, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
