package modscan

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type Mod struct {
	JarPath string
	// ModIDs incluye los de los jars anidados: esas librerias tambien
	// cargan y tambien dejan configs
	ModIDs []string
	Names  []string
	Source string
	// Unreadable marca un jar del que no se pudo saber todo lo que trae
	Unreadable bool
}

const (
	maxDepth     = 5
	maxEntrySize = 256 << 20
)

// Scan ignora los .jar.disabled a proposito: un mod deshabilitado no
// salva su config de terminar como huerfana. las subcarpetas si cuentan,
// porque Quilt y el Forge antiguo cargan mods desde ahi
func Scan(modsDir string) (mods []Mod, warnings []string, err error) {
	err = filepath.WalkDir(modsDir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			if p == modsDir {
				return werr
			}
			warnings = append(warnings, fmt.Sprintf("%s: %v", p, werr))
			mods = append(mods, Mod{JarPath: p, Unreadable: true})
			return nil
		}
		if d.IsDir() {
			if p != modsDir && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(p), ".jar") {
			return nil
		}
		mod, warning := readMod(p)
		mods = append(mods, mod)
		if warning != "" {
			warnings = append(warnings, warning)
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("leyendo %s: %w", modsDir, err)
	}
	return mods, warnings, nil
}

func readMod(jarPath string) (Mod, string) {
	name := filepath.Base(jarPath)
	fallback := guessIDFromFilename(name)
	mod := Mod{JarPath: jarPath}

	zr, err := zip.OpenReader(jarPath)
	if err != nil {
		mod.ModIDs, mod.Source, mod.Unreadable = []string{fallback}, "nombre-de-archivo", true
		return mod, fmt.Sprintf("%s: no se pudo abrir como jar/zip: %v", name, err)
	}
	defer zr.Close()

	var m metadata
	err = m.collect(&zr.Reader, 0)
	mod.ModIDs, mod.Names, mod.Source = m.ids, m.names, strings.Join(m.sources, ", ")
	if len(mod.ModIDs) == 0 {
		mod.ModIDs, mod.Source = []string{fallback}, "nombre-de-archivo"
	}
	if err != nil {
		mod.Unreadable = true
		return mod, fmt.Sprintf("%s: %v", name, err)
	}
	if len(m.ids) == 0 {
		return mod, fmt.Sprintf("%s: no trae metadata de mod, usando %q como id de respaldo", name, fallback)
	}
	return mod, ""
}

type metadata struct{ ids, names, sources []string }

func (m *metadata) addID(id string) {
	id = strings.ToLower(strings.TrimSpace(id))
	if id != "" && !slices.Contains(m.ids, id) {
		m.ids = append(m.ids, id)
	}
}

func (m *metadata) addName(name string) {
	if name != "" && !slices.Contains(m.names, name) {
		m.names = append(m.names, name)
	}
}

// collect junta todos los formatos en vez de quedarse con el primero: un
// jar multiloader puede declarar un ID distinto en cada uno
func (m *metadata) collect(zr *zip.Reader, depth int) error {
	var firstErr, parseErr error
	hasID := false
	keep := func(name string, err error) {
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", name, err)
		}
	}
	for _, f := range zr.File {
		parse, isMeta := parsers[f.Name]
		isJar := strings.EqualFold(path.Ext(f.Name), ".jar")
		if !isMeta && !isJar {
			continue
		}
		data, err := readEntry(f)
		if err != nil {
			keep(f.Name, err)
			continue
		}
		if isMeta {
			if err := parse(m, data); err != nil {
				parseErr = fmt.Errorf("%s: %w", f.Name, err)
				continue
			}
			hasID = true
			if depth == 0 {
				m.sources = append(m.sources, path.Base(f.Name))
			}
			continue
		}
		if depth >= maxDepth {
			keep(f.Name, fmt.Errorf("demasiados jars anidados"))
			continue
		}
		inner, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			keep(f.Name, err)
			continue
		}
		keep(f.Name, m.collect(inner, depth+1))
	}
	// una metadata rota no importa si otra del mismo jar se leyo bien
	if firstErr == nil && !hasID {
		firstErr = parseErr
	}
	return firstErr
}

func readEntry(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > maxEntrySize {
		return nil, fmt.Errorf("archivo demasiado grande")
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, maxEntrySize))
}

var versionStart = regexp.MustCompile(`[-_ ](v)?\d`)

// "jei-1.20.1-15.2.0.27.jar" -> "jei"
func guessIDFromFilename(filename string) string {
	base := strings.TrimSuffix(filename, filepath.Ext(filename))
	if loc := versionStart.FindStringIndex(base); loc != nil {
		base = base[:loc[0]]
	}
	return strings.ToLower(strings.TrimSpace(base))
}
