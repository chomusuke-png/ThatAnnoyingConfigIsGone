package instance

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrNotFound = errors.New("no se encontraron las carpetas mods/ y config/")

type Root struct {
	Path       string
	ModsDir    string
	ConfigDir  string
	BackupsDir string
}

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
