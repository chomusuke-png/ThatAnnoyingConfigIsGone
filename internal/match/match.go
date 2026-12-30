package match

import (
	"fmt"
	"sort"
	"strings"

	"that-annoying-config-is-gone/internal/configscan"
	"that-annoying-config-is-gone/internal/modscan"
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

var suffixes = []string{"-client", "-common", "-server", "_client", "_common", "_server"}

func rawBase(entry configscan.Entry) string {
	name := entry.Name
	if !entry.IsDir {
		if i := strings.LastIndex(name, "."); i > 0 {
			name = name[:i]
		}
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

func Categorize(mods []modscan.Mod, entries []configscan.Entry, allow map[string]bool) []Result {
	modIDSet := map[string]bool{}
	for _, m := range mods {
		for _, id := range m.ModIDs {
			modIDSet[id] = true
		}
	}

	results := make([]Result, 0, len(entries))
	for _, e := range entries {
		results = append(results, classify(e, modIDSet, allow))
	}
	return results
}

func classify(e configscan.Entry, modIDSet map[string]bool, allow map[string]bool) Result {
	// el chequeo de allowlist va sobre el nombre crudo, antes de sacar
	// sufijos -client/-common/-server: "forge-common" tiene que matchear
	// tal cual, no como "forge".
	raw := rawBase(e)
	if allow[raw] {
		return Result{Entry: e, Category: Match, Reason: "en la lista de exclusiones (mcc_allowlist.txt)"}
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
