// Package modscan lee la carpeta mods/ y extrae los modids realmente
// instalados, abriendo cada jar como zip y parseando su metadata
// (mods.toml de Forge/NeoForge, fabric.mod.json, quilt.mod.json).
package modscan

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// Mod representa un jar instalado y los modids que declara.
// Un mismo jar puede declarar más de un modid (jars multi-mod de Forge,
// o mods Fabric/Quilt que "provide" ids adicionales).
type Mod struct {
	JarPath string
	ModIDs  []string
	Source  string // "mods.toml" | "fabric.mod.json" | "quilt.mod.json" | "nombre-de-archivo"
}

// Scan recorre modsDir (no recursivo) y devuelve los mods detectados.
// Los .jar.disabled se ignoran a propósito: un mod deshabilitado no
// protege su config de ser marcada como huérfana.
// warnings junta avisos no fatales (ej: jar sin metadata reconocible).
func Scan(modsDir string) (mods []Mod, warnings []string, err error) {
	entries, err := os.ReadDir(modsDir)
	if err != nil {
		return nil, nil, fmt.Errorf("leyendo %s: %w", modsDir, err)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".jar") {
			continue
		}
		jarPath := filepath.Join(modsDir, e.Name())

		ids, source, perr := readModIDs(jarPath)
		if perr != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", e.Name(), perr))
		}
		if len(ids) == 0 {
			// Metadata no reconocida: usamos el nombre de archivo como
			// respaldo para no arriesgarnos a marcar su config como huérfana.
			fallback := guessIDFromFilename(e.Name())
			ids = []string{fallback}
			source = "nombre-de-archivo"
			warnings = append(warnings, fmt.Sprintf(
				"%s: no se pudo leer metadata del mod, usando %q como id de respaldo", e.Name(), fallback))
		}

		mods = append(mods, Mod{JarPath: jarPath, ModIDs: ids, Source: source})
	}

	return mods, warnings, nil
}

// readModIDs intenta, en orden, Forge/NeoForge, Fabric y Quilt.
func readModIDs(jarPath string) (ids []string, source string, err error) {
	zr, err := zip.OpenReader(jarPath)
	if err != nil {
		return nil, "", fmt.Errorf("no se pudo abrir como jar/zip: %w", err)
	}
	defer zr.Close()

	if ids, ok := readForge(zr); ok {
		return ids, "mods.toml", nil
	}
	if ids, ok := readFabric(zr); ok {
		return ids, "fabric.mod.json", nil
	}
	if ids, ok := readQuilt(zr); ok {
		return ids, "quilt.mod.json", nil
	}
	return nil, "", nil
}

func readForge(zr *zip.ReadCloser) ([]string, bool) {
	data, ok := readZipEntry(zr, "META-INF/mods.toml")
	if !ok {
		return nil, false
	}

	var cfg struct {
		Mods []struct {
			ModID string `toml:"modId"`
		} `toml:"mods"`
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return nil, false
	}

	var ids []string
	for _, m := range cfg.Mods {
		if m.ModID != "" {
			ids = append(ids, strings.ToLower(m.ModID))
		}
	}
	return ids, len(ids) > 0
}

func readFabric(zr *zip.ReadCloser) ([]string, bool) {
	data, ok := readZipEntry(zr, "fabric.mod.json")
	if !ok {
		return nil, false
	}

	var cfg struct {
		ID       string   `json:"id"`
		Provides []string `json:"provides"`
	}
	if err := json.Unmarshal(stripJSONComments(data), &cfg); err != nil {
		return nil, false
	}

	var ids []string
	if cfg.ID != "" {
		ids = append(ids, strings.ToLower(cfg.ID))
	}
	for _, p := range cfg.Provides {
		if p != "" {
			ids = append(ids, strings.ToLower(p))
		}
	}
	return ids, len(ids) > 0
}

func readQuilt(zr *zip.ReadCloser) ([]string, bool) {
	data, ok := readZipEntry(zr, "quilt.mod.json")
	if !ok {
		return nil, false
	}

	var raw map[string]any
	if err := json.Unmarshal(stripJSONComments(data), &raw); err != nil {
		return nil, false
	}
	loader, ok := raw["quilt_loader"].(map[string]any)
	if !ok {
		return nil, false
	}

	var ids []string
	if id, ok := loader["id"].(string); ok && id != "" {
		ids = append(ids, strings.ToLower(id))
	}
	if provides, ok := loader["provides"].([]any); ok {
		for _, p := range provides {
			switch v := p.(type) {
			case string:
				ids = append(ids, strings.ToLower(v))
			case map[string]any:
				if id, ok := v["id"].(string); ok && id != "" {
					ids = append(ids, strings.ToLower(id))
				}
			}
		}
	}
	return ids, len(ids) > 0
}

func readZipEntry(zr *zip.ReadCloser, name string) ([]byte, bool) {
	for _, f := range zr.File {
		if f.Name == name {
			rc, err := f.Open()
			if err != nil {
				return nil, false
			}
			defer rc.Close()
			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, false
			}
			return data, true
		}
	}
	return nil, false
}

// stripJSONComments elimina comentarios estilo // que algunos fabric.mod.json
// traen (JSON5-ish), para que encoding/json no falle al parsear.
func stripJSONComments(data []byte) []byte {
	lineComment := regexp.MustCompile(`(?m)^\s*//.*$`)
	return lineComment.ReplaceAll(data, nil)
}

// guessIDFromFilename recorta versión y extensión de un nombre de jar
// para usarlo como modid aproximado cuando no hay metadata legible.
// Ej: "jei-1.20.1-15.2.0.27.jar" -> "jei"
func guessIDFromFilename(filename string) string {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	versionStart := regexp.MustCompile(`[-_ ](v)?\d`)
	if loc := versionStart.FindStringIndex(base); loc != nil {
		base = base[:loc[0]]
	}
	return strings.ToLower(strings.TrimSpace(base))
}
