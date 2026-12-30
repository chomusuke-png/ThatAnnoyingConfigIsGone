package match

import (
	"testing"

	"that-annoying-config-is-gone/internal/configscan"
	"that-annoying-config-is-gone/internal/modscan"
	"that-annoying-config-is-gone/internal/usage"
)

func finder(hits map[string]usage.Hit, failed ...string) Finder {
	return func(names []string) (map[string]usage.Hit, []string) { return hits, failed }
}

func one(e configscan.Entry, mods []modscan.Mod, allow map[string]bool, f Finder) Result {
	return Categorize(mods, []configscan.Entry{e}, allow, f)[0]
}

func TestClassify(t *testing.T) {
	mods := []modscan.Mod{
		{ModIDs: []string{"jei"}, Names: []string{"Just Enough Items"}},
		{ModIDs: []string{"distanthorizons"}},
		{ModIDs: []string{"sodium"}},
		{ModIDs: []string{"foo_client"}},
	}
	allow := map[string]bool{"manual": true, "conext.toml": true}
	hits := map[string]usage.Hit{
		"etf_warnings.json": {Strength: usage.File, Jar: "etf.jar"},
		"trender.json":      {Strength: usage.Name, Jar: "t.jar"},
		"viejo.toml":        {Strength: usage.File, Jar: "v.jar"},
	}
	tests := []struct {
		file string
		want Category
	}{
		{"jei-client.toml", Match},
		{"JEI.json5", Match},
		{"foo_client.toml", Match},
		{"Distant_Horizons.toml", Match},
		{"JustEnoughItems.cfg", Match},
		{"jei-client-1.toml.bak", Match},
		{"fml.toml", Match},
		{"neoforge-common.toml", Match},
		{"forge.cfg", Match},
		{"manual.toml", Match},
		{"conext.toml", Match},
		{"etf_warnings.json", Match},
		{"viejo-2.toml.bak", Match},
		{"trender.json", Uncertain},
		{"sodium-extra.json", Uncertain},
		{"create-client.toml", Orphan},
		{"jeistuff.toml", Orphan},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			got := one(configscan.Entry{Name: tt.file}, mods, allow, finder(hits))
			if got.Category != tt.want {
				t.Errorf("%v (%s), want %v", got.Category, got.Reason, tt.want)
			}
		})
	}
}

func TestFolderClaimedByContent(t *testing.T) {
	mods := []modscan.Mod{{ModIDs: []string{"minimap"}}}
	shared := configscan.Entry{Name: "autor", IsDir: true, Children: []string{"minimap", "otro.toml"}}
	if got := one(shared, mods, nil, finder(nil)); got.Category != Match {
		t.Errorf("got %v", got)
	}
	other := configscan.Entry{Name: "autor", IsDir: true, Children: []string{"general.json"}}
	if got := one(other, mods, nil, finder(nil)); got.Category != Orphan {
		t.Errorf("got %v", got)
	}
}

func TestNeverOrphanWithoutFullPicture(t *testing.T) {
	e := configscan.Entry{Name: "create.toml"}
	ok := []modscan.Mod{{ModIDs: []string{"jei"}}}
	cases := map[string]Result{
		"sin mods":         one(e, nil, nil, finder(nil)),
		"jar ilegible":     one(e, append(ok, modscan.Mod{ModIDs: []string{"x"}, Unreadable: true}), nil, finder(nil)),
		"busqueda parcial": one(e, ok, nil, finder(nil, "roto.jar")),
	}
	for name, r := range cases {
		if r.Category != Uncertain {
			t.Errorf("%s: %v, want %v", name, r.Category, Uncertain)
		}
	}
}
