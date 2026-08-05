// Package backup mueve las entradas huérfanas fuera de config/ hacia una
// carpeta hermana con timestamp. Nunca borra nada: mover es reversible,
// borrar no.
package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"modconfigcleaner/internal/instance"
	"modconfigcleaner/internal/match"
	"modconfigcleaner/internal/report"
)

// Move crea instance.BackupsDir/<timestamp>/, mueve ahí cada entrada
// categorizada como huérfana, y escribe report.txt con el detalle
// completo de la corrida (no solo lo movido).
func Move(root *instance.Root, results []match.Result, modWarnings []string) (backupDir string, moved []string, err error) {
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	backupDir = filepath.Join(root.BackupsDir, timestamp)

	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", nil, fmt.Errorf("creando carpeta de respaldo: %w", err)
	}

	for _, r := range results {
		if r.Category != match.Orphan {
			continue
		}
		dest := filepath.Join(backupDir, r.Entry.Name)
		if err := os.Rename(r.Entry.Path, dest); err != nil {
			return backupDir, moved, fmt.Errorf("moviendo %s: %w", r.Entry.Name, err)
		}
		moved = append(moved, r.Entry.Name)
	}

	text := report.BuildText(results, modWarnings, moved, timestamp)
	reportPath := filepath.Join(backupDir, "report.txt")
	if err := os.WriteFile(reportPath, []byte(text), 0o644); err != nil {
		return backupDir, moved, fmt.Errorf("escribiendo report.txt: %w", err)
	}

	return backupDir, moved, nil
}
