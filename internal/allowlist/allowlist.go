// Package allowlist maneja la lista de exclusiones editable a mano:
// nombres de config/ que nunca hay que marcar como huérfanos ni
// inciertos porque son del mod loader o de una librería compartida,
// no de un mod puntual.
package allowlist

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// FileName es el nombre del archivo, esperado al lado del .exe
// (mismo lugar que mods/ y config/).
const FileName = "mcc_allowlist.txt"

// defaults son los mismos casos que antes vivían hardcodeados en el código.
var defaults = []string{
	"fabricloader",
	"forge-client",
	"forge-common",
	"forge-server",
	"permissions",
	"neoforge-client",
	"neoforge-common",
	"neoforge-server",
}

const header = `# mod config cleaner - lista de exclusiones
#
# Una entrada por linea: el nombre del archivo o carpeta de config/ SIN
# extension y en minuscula, tal cual aparece en disco. Si el nombre
# termina en -client, -common o -server dejalo tal cual, no lo recortes.
#
# Todo lo que este en este archivo nunca se marca como huerfano ni
# incierto, pase lo que pase con los mods instalados.
#
# Las lineas que empiezan con # son comentarios y se ignoran.
# Ejemplo: si "cloth-config-common" te aparece siempre como huerfano o
# incierto y sabes que es una libreria compartida, agregalo asi:
# cloth-config-common

`

// Load lee <dir>/mcc_allowlist.txt y devuelve el set de nombres excluidos.
// Si el archivo no existe, lo crea con los valores por defecto para no
// perder el comportamiento previo (sin archivo, no había nada para editar).
func Load(dir string) (map[string]bool, error) {
	path := filepath.Join(dir, FileName)

	if _, err := os.Stat(path); os.IsNotExist(err) {
		if werr := writeDefault(path); werr != nil {
			return nil, werr
		}
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	set := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		set[strings.ToLower(line)] = true
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return set, nil
}

// Defaults devuelve los valores de fábrica como set, para usar si Load
// falla (ej: carpeta de solo lectura) y aun así poder seguir andando.
func Defaults() map[string]bool {
	set := make(map[string]bool, len(defaults))
	for _, d := range defaults {
		set[d] = true
	}
	return set
}

func writeDefault(path string) error {
	var b strings.Builder
	b.WriteString(header)
	for _, d := range defaults {
		b.WriteString(d)
		b.WriteString("\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
