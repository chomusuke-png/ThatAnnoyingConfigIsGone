package backup

import (
	"os"
	"path/filepath"
	"testing"

	"that-annoying-config-is-gone/internal/configscan"
	"that-annoying-config-is-gone/internal/instance"
	"that-annoying-config-is-gone/internal/match"
)

func TestMove(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	os.MkdirAll(cfg, 0o755)
	res := func(name string, c match.Category) match.Result {
		return match.Result{Entry: configscan.Entry{Name: name, Path: filepath.Join(cfg, name)}, Category: c}
	}
	for _, n := range []string{"report.txt", "viejo.toml", "usado.toml", "duda.toml"} {
		os.WriteFile(filepath.Join(cfg, n), []byte(n), 0o644)
	}
	root := &instance.Root{Path: dir, ConfigDir: cfg, BackupsDir: filepath.Join(dir, "_config_backups")}
	// el que no existe falla, y los demas se mueven igual
	out, moved, err := Move(root, []match.Result{
		res("no-existe.toml", match.Orphan), res("report.txt", match.Orphan), res("viejo.toml", match.Orphan),
		res("usado.toml", match.Match), res("duda.toml", match.Uncertain),
	}, nil)
	if err == nil {
		t.Error("debia avisar del archivo que no se pudo mover")
	}
	if len(moved) != 2 {
		t.Errorf("moved = %v", moved)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "report.txt")); string(b) != "report.txt" {
		t.Error("el reporte piso un config llamado report.txt")
	}
	if _, err := os.Stat(filepath.Join(out, "_reporte.txt")); err != nil {
		t.Error("falta el reporte alternativo")
	}
	for _, n := range []string{"usado.toml", "duda.toml"} {
		if _, err := os.Stat(filepath.Join(cfg, n)); err != nil {
			t.Errorf("%s no debia moverse", n)
		}
	}
}
