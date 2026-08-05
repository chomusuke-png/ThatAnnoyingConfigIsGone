// Package report arma el resumen que se muestra en terminal y el
// report.txt que queda guardado junto a los archivos movidos.
package report

import (
	"fmt"
	"io"
	"strings"

	"modconfigcleaner/internal/match"
)

type Counts struct {
	Match     int
	Orphan    int
	Uncertain int
}

func count(results []match.Result) Counts {
	var c Counts
	for _, r := range results {
		switch r.Category {
		case match.Match:
			c.Match++
		case match.Orphan:
			c.Orphan++
		case match.Uncertain:
			c.Uncertain++
		}
	}
	return c
}

// PrintSummary escribe el resumen legible en w (normalmente os.Stdout).
func PrintSummary(w io.Writer, results []match.Result, modWarnings []string) {
	c := count(results)

	fmt.Fprintf(w, "\nRevisé %d entradas en config/:\n", len(results))
	fmt.Fprintf(w, "  OK (en uso):     %d\n", c.Match)
	fmt.Fprintf(w, "  Huérfanas:       %d\n", c.Orphan)
	fmt.Fprintf(w, "  Inciertas:       %d\n\n", c.Uncertain)

	if c.Orphan > 0 {
		fmt.Fprintln(w, "Huérfanas (sin ningún mod instalado que las reclame):")
		for _, r := range results {
			if r.Category == match.Orphan {
				fmt.Fprintf(w, "  - %s\n", r.Entry.Name)
			}
		}
		fmt.Fprintln(w)
	}

	if c.Uncertain > 0 {
		fmt.Fprintln(w, "Inciertas (revisar a mano, no se tocan automáticamente):")
		for _, r := range results {
			if r.Category == match.Uncertain {
				fmt.Fprintf(w, "  - %s  (%s)\n", r.Entry.Name, r.Reason)
			}
		}
		fmt.Fprintln(w)
	}

	if len(modWarnings) > 0 {
		fmt.Fprintln(w, "Avisos al leer mods/:")
		for _, wmsg := range modWarnings {
			fmt.Fprintf(w, "  - %s\n", wmsg)
		}
		fmt.Fprintln(w)
	}
}

// BuildText arma el contenido completo del report.txt que se guarda junto
// a los archivos movidos: incluye el detalle de las 3 categorías, no solo
// las huérfanas, para que quede como referencia completa de esa corrida.
func BuildText(results []match.Result, modWarnings []string, movedNames []string, timestamp string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "mod config cleaner - reporte %s\n", timestamp)
	fmt.Fprintf(&b, "%s\n\n", strings.Repeat("=", 40))

	PrintSummary(&b, results, modWarnings)

	if len(movedNames) > 0 {
		fmt.Fprintln(&b, "Movidos a esta carpeta de respaldo:")
		for _, n := range movedNames {
			fmt.Fprintf(&b, "  - %s\n", n)
		}
		fmt.Fprintln(&b)
	}

	fmt.Fprintln(&b, "Detalle completo:")
	for _, r := range results {
		fmt.Fprintf(&b, "  [%s] %s — %s\n", r.Category, r.Entry.Name, r.Reason)
	}

	return b.String()
}
