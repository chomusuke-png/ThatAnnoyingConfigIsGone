// Package match decide, para cada entrada de config/, si corresponde a
// un mod activo (MATCH), a nada reconocible (ORPHAN), o si la relación
// es dudosa y necesita ojo humano (UNCERTAIN). Ante la duda, nunca se
// asume ORPHAN directo: eso solo pasa cuando no hay ni una pista de
// relación con algún modid instalado.
package match

import (
	"fmt"
	"sort"
	"strings"

	"modconfigcleaner/internal/configscan"
	"modconfigcleaner/internal/modscan"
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

// staticAllowlist son nombres (normalizados, sin extensión) que el propio
// mod loader genera y que no corresponden a un modid instalado puntual.
// Se puede ampliar a mano si aparecen más casos en el reporte de INCIERTOS.
var staticAllowlist = map[string]bool{
	"fabricloader":    true,
	"forge-client":    true,
	"forge-common":    true,
	"forge-server":    true,
	"permissions":     true,
	"neoforge-client": true,
	"neoforge-common": true,
	"neoforge-server": true,
}

var suffixes = []string{"-client", "-common", "-server", "_client", "_common", "_server"}

// rawBase saca la extensión (si es archivo) y pasa a minúsculas, sin tocar
// sufijos: así "forge-common.toml" queda en "forge-common" tal cual, que es
// como está cargado en staticAllowlist.
func rawBase(entry configscan.Entry) string {
	name := entry.Name
	if !entry.IsDir {
		if i := strings.LastIndex(name, "."); i > 0 {
			name = name[:i]
		}
	}
	return strings.ToLower(name)
}

// stripSuffix saca sufijos tipo -client/-common/-server, usado solo para
// comparar contra modids (un mod puede dejar "modid-client.json").
func stripSuffix(base string) string {
	for _, s := range suffixes {
		if trimmed := strings.TrimSuffix(base, s); trimmed != base {
			return trimmed
		}
	}
	return base
}

// Categorize evalúa cada entrada de config/ contra el set de modids activos.
func Categorize(mods []modscan.Mod, entries []configscan.Entry) []Result {
	modIDSet := map[string]bool{}
	for _, m := range mods {
		for _, id := range m.ModIDs {
			modIDSet[id] = true
		}
	}

	results := make([]Result, 0, len(entries))
	for _, e := range entries {
		results = append(results, classify(e, modIDSet))
	}
	return results
}

func classify(e configscan.Entry, modIDSet map[string]bool) Result {
	raw := rawBase(e)

	if staticAllowlist[raw] {
		return Result{Entry: e, Category: Match, Reason: "config del mod loader, no de un mod puntual"}
	}

	base := stripSuffix(raw)
	if modIDSet[base] {
		return Result{Entry: e, Category: Match, Reason: fmt.Sprintf("coincide con el modid activo %q", base)}
	}

	candidates := prefixCandidates(base, modIDSet)
	switch len(candidates) {
	case 0:
		return Result{Entry: e, Category: Orphan, Reason: "ningún mod instalado coincide con este nombre"}
	case 1:
		return Result{Entry: e, Category: Match, Reason: fmt.Sprintf("coincidencia parcial con el modid activo %q", candidates[0])}
	default:
		sort.Strings(candidates)
		return Result{Entry: e, Category: Uncertain, Reason: fmt.Sprintf(
			"coincide parcialmente con varios modids activos (%s), revisar a mano", strings.Join(candidates, ", "))}
	}
}

// prefixCandidates busca modids activos que compartan prefijo con base
// (en cualquiera de los dos sentidos), separados por "-" o "_".
func prefixCandidates(base string, modIDSet map[string]bool) []string {
	var out []string
	seen := map[string]bool{}
	for id := range modIDSet {
		if id == "" || base == "" {
			continue
		}
		if hasPrefixSep(base, id) || hasPrefixSep(id, base) {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

func hasPrefixSep(s, prefix string) bool {
	return strings.HasPrefix(s, prefix+"-") || strings.HasPrefix(s, prefix+"_")
}
