package match

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"that-annoying-config-is-gone/internal/configscan"
	"that-annoying-config-is-gone/internal/modscan"
	"that-annoying-config-is-gone/internal/usage"
)

type Category int

const (
	Match Category = iota
	Orphan
	Uncertain
)

func (c Category) String() string {
	switch c {
	case Match:
		return "OK"
	case Orphan:
		return "HUÉRFANO"
	case Uncertain:
		return "INCIERTO"
	default:
		return "?"
	}
}

type Result struct {
	Entry    configscan.Entry
	Category Category
	Reason   string
}

// Finder busca nombres de config en el codigo de los mods, ver usage.Find
type Finder func(names []string) (hits map[string]usage.Hit, failed []string)

// configs de los loaders: no pertenecen a ningun jar de mods/. van aca y no
// solo en la allowlist para cubrir a quien ya tiene su archivo creado
var loaderConfigs = map[string]bool{
	"fml": true, "forge": true, "forgechunkloading": true, "splash": true,
	"forge-client": true, "forge-common": true, "forge-server": true,
	"neoforge-client": true, "neoforge-common": true, "neoforge-server": true, "neoforge-startup": true,
	"fabric": true, "fabricloader": true, "fabric_loader_dependencies": true,
	"quilt": true, "quilt-loader": true, "quilt-loader-overrides": true,
}

var suffixes = []string{
	"-client", "-common", "-server", "-startup",
	"_client", "_common", "_server", "_startup",
}

// respaldos que dejan Forge y NeoForge al corregir: "jei-client-1.toml.bak"
var backupName = regexp.MustCompile(`(?i)^(.+?)(-\d+)?(\.[a-z0-9]+)\.(bak|old|backup)$`)

func originalName(e configscan.Entry) string {
	if g := backupName.FindStringSubmatch(e.Name); g != nil && !e.IsDir {
		return g[1] + g[3]
	}
	return e.Name
}

func rawBase(name string, isDir bool) string {
	if ext := path.Ext(name); !isDir && ext != name {
		name = strings.TrimSuffix(name, ext)
	}
	return strings.ToLower(name)
}

func stripSuffix(base string) string {
	for _, s := range suffixes {
		if trimmed := strings.TrimSuffix(base, s); trimmed != base {
			return trimmed
		}
	}
	return base
}

var separators = strings.NewReplacer("-", "", "_", "", " ", "", ".", "", "'", "")

func normalize(s string) string {
	return separators.Replace(strings.ToLower(s))
}

type known struct {
	ids  []string
	keys map[string]string
}

func newKnown(mods []modscan.Mod) known {
	k := known{keys: map[string]string{}}
	for _, m := range mods {
		for _, id := range m.ModIDs {
			if key := normalize(id); key != "" {
				k.ids = append(k.ids, id)
				k.keys[key] = id
			}
		}
	}
	for _, m := range mods {
		for _, name := range m.Names {
			if key := normalize(name); key != "" && k.keys[key] == "" {
				k.keys[key] = name
			}
		}
	}
	slices.Sort(k.ids)
	k.ids = slices.Compact(k.ids)
	return k
}

func (k known) owner(base string) string {
	if id := k.keys[normalize(base)]; id != "" {
		return id
	}
	return k.keys[normalize(stripSuffix(base))]
}

// Categorize solo marca Orphan cuando hay certeza de que ningun mod usa la
// config. ante cualquier duda queda Uncertain, que nunca se mueve
func Categorize(mods []modscan.Mod, entries []configscan.Entry, allow map[string]bool, find Finder) []Result {
	k := newKnown(mods)
	results := make([]Result, len(entries))
	var pending []int
	var names []string
	for i, e := range entries {
		results[i] = Result{Entry: e, Category: Match}
		if reason := claimedByName(e, k, allow); reason != "" {
			results[i].Reason = reason
			continue
		}
		pending = append(pending, i)
		names = append(names, originalName(e))
	}
	if len(pending) == 0 {
		return results
	}

	blind := ""
	if len(mods) == 0 {
		blind = "no hay ningún mod en mods/, no se puede saber si está en uso"
	}
	for _, m := range mods {
		if m.Unreadable {
			blind = "hay mods que no se pudieron leer completos, uno de ellos podría usarla"
		}
	}
	hits, failed := find(names)
	if len(failed) > 0 {
		blind = "hay mods que no se pudieron leer completos, uno de ellos podría usarla"
	}

	for n, i := range pending {
		r := &results[i]
		base := rawBase(names[n], r.Entry.IsDir)
		hit := hits[names[n]]
		switch {
		case hit.Strength == usage.File:
			r.Reason = fmt.Sprintf("%s usa este archivo en su código", hit.Jar)
		case hit.Strength == usage.Name:
			r.Category = Uncertain
			r.Reason = fmt.Sprintf("%s menciona este nombre en código que maneja configs", hit.Jar)
		default:
			if related := relatedIDs(base, k.ids); len(related) > 0 {
				r.Category = Uncertain
				r.Reason = fmt.Sprintf("el nombre se parece a mods activos (%s)", strings.Join(related, ", "))
			} else if blind != "" {
				r.Category, r.Reason = Uncertain, blind
			} else {
				r.Category, r.Reason = Orphan, "ningún mod instalado la usa"
			}
		}
	}
	return results
}

func claimedByName(e configscan.Entry, k known, allow map[string]bool) string {
	name := originalName(e)
	// las listas van sobre el nombre crudo, antes de sacar sufijos:
	// "forge-common" tiene que calzar tal cual, no como "forge"
	base := rawBase(name, e.IsDir)
	if allow[base] || allow[strings.ToLower(name)] || allow[strings.ToLower(e.Name)] {
		return "en la lista de exclusiones (mcc_allowlist.txt)"
	}
	if loaderConfigs[base] {
		return "es del mod loader"
	}
	if id := k.owner(base); id != "" {
		return fmt.Sprintf("coincide con el mod activo %q", id)
	}
	for _, child := range e.Children {
		if id := k.owner(rawBase(child, false)); id != "" {
			return fmt.Sprintf("adentro hay configs del mod activo %q", id)
		}
	}
	return ""
}

func relatedIDs(base string, ids []string) []string {
	var out []string
	for _, id := range ids {
		if hasPrefixSep(base, id) || hasPrefixSep(id, base) {
			out = append(out, id)
		}
	}
	return out
}

func hasPrefixSep(s, prefix string) bool {
	return prefix != "" && (strings.HasPrefix(s, prefix+"-") || strings.HasPrefix(s, prefix+"_"))
}
