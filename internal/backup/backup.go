package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"that-annoying-config-is-gone/internal/instance"
	"that-annoying-config-is-gone/internal/match"
	"that-annoying-config-is-gone/internal/report"
)

// Move mueve las huérfanas a instance.BackupsDir/<timestamp>/ y escribe
// report.txt ahi mismo con el detalle completo de la corrida. si alguna
// falla sigue con las demas, y err las junta todas
func Move(root *instance.Root, results []match.Result, modWarnings []string) (backupDir string, moved []string, err error) {
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	backupDir = filepath.Join(root.BackupsDir, timestamp)

	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", nil, fmt.Errorf("creando carpeta de respaldo: %w", err)
	}

	var failures []error
	for _, r := range results {
		if r.Category != match.Orphan {
			continue
		}
		dest := filepath.Join(backupDir, r.Entry.Name)
		if err := os.Rename(r.Entry.Path, dest); err != nil {
			failures = append(failures, fmt.Errorf("moviendo %s: %w", r.Entry.Name, err))
			continue
		}
		moved = append(moved, r.Entry.Name)
	}

	text := report.BuildText(results, modWarnings, moved, timestamp)
	reportPath := filepath.Join(backupDir, "report.txt")
	if _, err := os.Lstat(reportPath); err == nil {
		// habia una config que se llamaba igual, no la pisamos
		reportPath = filepath.Join(backupDir, "_reporte.txt")
	}
	if err := os.WriteFile(reportPath, []byte(text), 0o644); err != nil {
		failures = append(failures, fmt.Errorf("escribiendo el reporte: %w", err))
	}

	return backupDir, moved, errors.Join(failures...)
}
