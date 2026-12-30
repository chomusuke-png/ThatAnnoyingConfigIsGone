package allowlist

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

const FileName = "mcc_allowlist.txt"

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

const header = `# That Annoying Config Is Gone - lista de exclusiones
#
# Una entrada por línea: el nombre del archivo o carpeta de config/ SIN
# extensión y en minúscula, tal cual aparece en disco. Si el nombre
# termina en -client, -common o -server déjalo tal cual, no lo recortes.
#
# Todo lo que esté en este archivo nunca se marca como huérfano ni
# incierto, pase lo que pase con los mods instalados.
#
# Las líneas que empiezan con # son comentarios y se ignoran.
# Ejemplo: si "cloth-config-common" te aparece siempre como huérfano o
# incierto y sabes que es una librería compartida, agrégalo así:
# cloth-config-common

`

// Load crea el archivo con los valores por defecto si todavía no existe.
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

// Defaults sirve de respaldo si Load falla (ej: carpeta de solo lectura).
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
