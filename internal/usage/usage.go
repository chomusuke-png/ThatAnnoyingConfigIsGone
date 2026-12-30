// Package usage busca en el bytecode de los mods quien usa cada config
package usage

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

type Strength int

const (
	None Strength = iota
	// Name: una clase que trabaja con configs contiene el nombre sin extension
	Name
	// File: el nombre completo del archivo aparece escrito en el codigo
	File
)

type Hit struct {
	Strength Strength
	Jar      string
}

const (
	maxDepth     = 5
	maxEntrySize = 256 << 20
	maxString    = 260
)

// strings que delatan que una clase lee o escribe configs. sin esto, un
// simple isModLoaded("create") salvaria la config de create para siempre
var configMarkers = map[string]bool{
	"config": true, "configs": true, "getConfigDir": true, "getConfigDirectory": true,
	"getConfigFolder": true, "getConfigPath": true, "configDir": true, "CONFIGDIR": true,
	"getSuggestedConfigurationFile": true,
	// la clase principal de un mod: ahi nace el nombre de su config
	"Lcpw/mods/fml/common/Mod;": true, "Lnet/minecraftforge/fml/common/Mod;": true,
	"net/neoforged/fml/loading/FMLPaths":                             true,
	"net/minecraftforge/fml/loading/FMLPaths":                        true,
	"Lme/shedaniel/autoconfig/annotation/Config;":                    true,
	"Lnet/minecraftforge/common/config/Config;":                      true,
	"Lcom/teamresourceful/resourcefulconfig/api/annotations/Config;": true,
	".json": true, ".json5": true, ".toml": true, ".cfg": true, ".conf": true,
	".hocon": true, ".properties": true, ".yml": true, ".yaml": true, ".ini": true, ".txt": true,
}

// lo que no dice nada sobre el dueno en una plantilla como "\x01-client.toml"
var genericWords = regexp.MustCompile(`config|configs|client|common|server|startup|settings|options|default|[^a-z]`)

var loadSuffix = regexp.MustCompile(`[-_](client|common|server|startup)$`)

type query struct {
	full, base map[string][]string
	// exact guarda los nombres con mayusculas: no pueden ser un modid, asi
	// que verlos escritos igual ya es indicio suficiente
	exact map[string][]string
}

func newQuery(names []string) query {
	q := query{full: map[string][]string{}, base: map[string][]string{}, exact: map[string][]string{}}
	for _, n := range names {
		low := strings.ToLower(n)
		base := low
		if ext := path.Ext(low); ext != "" && ext != low {
			base = strings.TrimSuffix(low, ext)
			q.full[low] = append(q.full[low], n)
		}
		q.base[base] = append(q.base[base], n)
		if short := loadSuffix.ReplaceAllString(base, ""); short != base {
			q.base[short] = append(q.base[short], n)
		}
		if original := n[:len(base)]; original != base {
			q.exact[original] = append(q.exact[original], n)
		}
	}
	return q
}

// Find revisa los jars en paralelo. failed trae los que no se pudieron leer
// completos: para esos, que no haya resultados no prueba nada
func Find(jars []string, names []string) (hits map[string]Hit, failed []string) {
	hits = map[string]Hit{}
	if len(names) == 0 {
		return hits, nil
	}
	q := newQuery(names)

	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, jar := range jars {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			s := scanner{q: q, found: map[string]Strength{}}
			err := s.file(jar)

			mu.Lock()
			defer mu.Unlock()
			label := filepath.Base(jar)
			if err != nil {
				failed = append(failed, fmt.Sprintf("%s: %v", label, err))
			}
			for name, strength := range s.found {
				old := hits[name]
				if strength > old.Strength || strength == old.Strength && label < old.Jar {
					hits[name] = Hit{Strength: strength, Jar: label}
				}
			}
		}()
	}
	wg.Wait()
	return hits, failed
}

type scanner struct {
	q     query
	found map[string]Strength
}

func (s *scanner) file(jar string) error {
	zr, err := zip.OpenReader(jar)
	if err != nil {
		return err
	}
	defer zr.Close()
	return s.zip(&zr.Reader, 0)
}

func (s *scanner) zip(zr *zip.Reader, depth int) error {
	var firstErr error
	keep := func(name string, err error) {
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("%s: %w", name, err)
		}
	}
	for _, f := range zr.File {
		switch strings.ToLower(path.Ext(f.Name)) {
		case ".class":
			data, err := read(f)
			keep(f.Name, err)
			if err == nil {
				s.class(data, strings.Contains(strings.ToLower(f.Name), "config"))
			}
		case ".jar":
			if depth >= maxDepth {
				keep(f.Name, fmt.Errorf("demasiados jars anidados"))
				continue
			}
			data, err := read(f)
			if err != nil {
				keep(f.Name, err)
				continue
			}
			inner, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				keep(f.Name, err)
				continue
			}
			keep(f.Name, s.zip(inner, depth+1))
		}
	}
	return firstErr
}

func read(f *zip.File) ([]byte, error) {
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

// usesConfig viene en true si el nombre de la clase ya habla de configs
func (s *scanner) class(data []byte, usesConfig bool) {
	var bases []string
	constantStrings(data, func(raw []byte) {
		if len(raw) > maxString {
			return
		}
		text := string(raw)
		if configMarkers[text] || strings.HasPrefix(text, "config/") || strings.HasPrefix(text, "./config") {
			usesConfig = true
		}
		s.mark(s.q.exact[text], Name)
		low := strings.ToLower(strings.ReplaceAll(text, `\`, "/"))
		bases = append(bases, s.q.base[strings.Trim(low, "/")]...)

		segments := strings.Split(low, "/")
		for i, seg := range segments {
			s.mark(s.q.full[seg], File)
			s.template(seg)
			// una carpeta solo cuenta colgando de config/: los paquetes java
			// tambien usan / y traen nombres parecidos
			if i > 0 && segments[i-1] == "config" && (i == 1 || i == 2 && segments[0] == ".") {
				s.mark(s.q.base[seg], File)
			}
		}
	})
	if usesConfig {
		s.mark(bases, Name)
	}
}

// template reconoce nombres armados al vuelo. javac guarda "a" + x + "b.json"
// como "a\x01b.json", y los compiladores viejos dejan suelto el "-b.json"
func (s *scanner) template(seg string) {
	seg = strings.ReplaceAll(seg, "%s", "\x01")
	if strings.HasPrefix(seg, "-") || strings.HasPrefix(seg, "_") {
		seg = "\x01" + seg
	}
	ext := path.Ext(seg)
	if !strings.Contains(seg, "\x01") || len(ext) < 2 || strings.Contains(ext, "\x01") {
		return
	}
	if len(genericWords.ReplaceAllString(strings.TrimSuffix(seg, ext), "")) < 4 {
		return
	}
	parts := strings.Split(seg, "\x01")
	for name, originals := range s.q.full {
		if matchParts(name, parts) {
			s.mark(originals, File)
		}
	}
}

func matchParts(name string, parts []string) bool {
	rest, ok := strings.CutPrefix(name, parts[0])
	if !ok {
		return false
	}
	last := parts[len(parts)-1]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(rest, p)
		if i < 0 {
			return false
		}
		rest = rest[i+len(p):]
	}
	return strings.HasSuffix(rest, last)
}

func (s *scanner) mark(names []string, strength Strength) {
	for _, n := range names {
		s.found[n] = max(s.found[n], strength)
	}
}

// constantStrings recorre las entradas CONSTANT_Utf8 de un .class
func constantStrings(data []byte, yield func([]byte)) {
	if len(data) < 10 || binary.BigEndian.Uint32(data) != 0xCAFEBABE {
		return
	}
	count := int(binary.BigEndian.Uint16(data[8:]))
	pos := 10
	for i := 1; i < count && pos < len(data); i++ {
		switch data[pos] {
		case 1:
			if pos+3 > len(data) {
				return
			}
			end := pos + 3 + int(binary.BigEndian.Uint16(data[pos+1:]))
			if end > len(data) {
				return
			}
			yield(data[pos+3 : end])
			pos = end
		case 3, 4, 9, 10, 11, 12, 17, 18:
			pos += 5
		case 5, 6:
			// Long y Double ocupan dos indices del pool
			pos += 9
			i++
		case 7, 8, 16, 19, 20:
			pos += 3
		case 15:
			pos += 4
		default:
			return
		}
	}
}
