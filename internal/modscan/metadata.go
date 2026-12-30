package modscan

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

var parsers = map[string]func(*metadata, []byte) error{
	"META-INF/neoforge.mods.toml": parseForge,
	"META-INF/mods.toml":          parseForge,
	"fabric.mod.json":             parseFabric,
	"quilt.mod.json":              parseQuilt,
	"mcmod.info":                  parseMcmod,
}

var errNoID = errors.New("no se encontró ningún id de mod")

func trimBOM(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
}

func parseForge(m *metadata, data []byte) error {
	data = trimBOM(data)
	var cfg struct {
		Mods []struct {
			ModID       string `toml:"modId"`
			DisplayName string `toml:"displayName"`
		} `toml:"mods"`
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return parseForgeByLine(m, data)
	}
	// puede no declarar mods: es valido en jars que son solo libreria
	for _, mod := range cfg.Mods {
		m.addID(mod.ModID)
		m.addName(mod.DisplayName)
	}
	return nil
}

var modIDLine = regexp.MustCompile(`^modId\s*=\s*["']([^"']+)["']`)

// parseForgeByLine rescata los IDs de un toml invalido. solo mira dentro
// de [[mods]]: las dependencias tambien usan modId
func parseForgeByLine(m *metadata, data []byte) error {
	inMods, found := false, false
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inMods = strings.HasPrefix(strings.ReplaceAll(line, " ", ""), "[[mods]]")
			continue
		}
		if g := modIDLine.FindStringSubmatch(line); inMods && g != nil {
			m.addID(g[1])
			found = true
		}
	}
	if !found {
		return errNoID
	}
	return nil
}

func parseFabric(m *metadata, data []byte) error {
	var cfg struct {
		ID       string `json:"id"`
		Name     any    `json:"name"`
		Provides any    `json:"provides"`
	}
	if err := json.Unmarshal(cleanJSON(data), &cfg); err != nil {
		return err
	}
	if cfg.ID == "" {
		return errNoID
	}
	m.addID(cfg.ID)
	if name, ok := cfg.Name.(string); ok {
		m.addName(name)
	}
	m.addProvides(cfg.Provides)
	return nil
}

func parseQuilt(m *metadata, data []byte) error {
	var cfg struct {
		Loader struct {
			ID       string `json:"id"`
			Provides any    `json:"provides"`
			Metadata struct {
				Name any `json:"name"`
			} `json:"metadata"`
		} `json:"quilt_loader"`
	}
	if err := json.Unmarshal(cleanJSON(data), &cfg); err != nil {
		return err
	}
	if cfg.Loader.ID == "" {
		return errNoID
	}
	m.addID(cfg.Loader.ID)
	if name, ok := cfg.Loader.Metadata.Name.(string); ok {
		m.addName(name)
	}
	m.addProvides(cfg.Loader.Provides)
	return nil
}

func (m *metadata) addProvides(provides any) {
	list, _ := provides.([]any)
	for _, p := range list {
		switch v := p.(type) {
		case string:
			m.addID(v)
		case map[string]any:
			if id, ok := v["id"].(string); ok {
				m.addID(id)
			}
		}
	}
}

func parseMcmod(m *metadata, data []byte) error {
	type mod struct {
		ModID string `json:"modid"`
		Name  string `json:"name"`
	}
	data = cleanJSON(data)
	var mods []mod
	if err := json.Unmarshal(data, &mods); err != nil {
		var wrapped struct {
			ModList []mod `json:"modList"`
		}
		if err := json.Unmarshal(data, &wrapped); err != nil {
			return err
		}
		mods = wrapped.ModList
	}
	for _, mod := range mods {
		m.addID(mod.ModID)
		m.addName(mod.Name)
	}
	return nil
}

// cleanJSON deja en JSON estricto lo que los loaders aceptan de mas:
// comentarios, comas finales y saltos de linea crudos dentro de strings
func cleanJSON(data []byte) []byte {
	data = trimBOM(data)
	out := make([]byte, 0, len(data))
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			switch {
			case c == '\\' && i+1 < len(data):
				out = append(out, c, data[i+1])
				i++
			case c < 0x20:
				out = append(out, ' ')
			default:
				inString = c != '"'
				out = append(out, c)
			}
			continue
		}
		switch {
		case c == '"':
			inString = true
			out = append(out, c)
		case bytes.HasPrefix(data[i:], []byte("//")):
			for i+1 < len(data) && data[i+1] != '\n' {
				i++
			}
		case bytes.HasPrefix(data[i:], []byte("/*")):
			end := bytes.Index(data[i+2:], []byte("*/"))
			if end < 0 {
				return out
			}
			i += end + 3
		case c == '}' || c == ']':
			out = append(bytes.TrimSuffix(bytes.TrimRight(out, " \t\r\n"), []byte(",")), c)
		default:
			out = append(out, c)
		}
	}
	return out
}
