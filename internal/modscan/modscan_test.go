package modscan

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"that-annoying-config-is-gone/internal/testjar"
)

func ids(t *testing.T, files map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	raw := map[string][]byte{}
	for k, v := range files {
		raw[k] = []byte(v)
	}
	testjar.Write(t, dir, "Some-File-1.0.jar", raw)
	mods, _, err := Scan(dir)
	if err != nil || len(mods) != 1 {
		t.Fatalf("Scan = %v, %v", mods, err)
	}
	return mods[0].ModIDs
}

func TestMetadataFormats(t *testing.T) {
	inner := string(testjar.Bytes(t, map[string][]byte{"fabric.mod.json": []byte(`{"id":"innerlib"}`)}))
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"neoforge", map[string]string{"META-INF/neoforge.mods.toml": "[[mods]]\nmodId=\"jeed\""}, []string{"jeed"}},
		{"forge", map[string]string{"META-INF/mods.toml": "[[mods]]\nmodId=\"JEI\""}, []string{"jei"}},
		{"forge con BOM", map[string]string{"META-INF/mods.toml": "\ufeff[[mods]]\nmodId=\"jei\""}, []string{"jei"}},
		{"toml invalido ignora dependencias", map[string]string{"META-INF/mods.toml": "x = = 1\n[[mods]]\nmodId='foo' # c\n[[dependencies.foo]]\nmodId=\"create\""}, []string{"foo"}},
		{"multiloader", map[string]string{"META-INF/mods.toml": "[[mods]]\nmodId=\"a_forge\"", "fabric.mod.json": `{"id":"a-fabric"}`}, []string{"a_forge", "a-fabric"}},
		{"fabric con provides", map[string]string{"fabric.mod.json": `{"id":"a","provides":["b"]}`}, []string{"a", "b"}},
		{"fabric con comentarios y saltos crudos", map[string]string{"fabric.mod.json": "{ // c\n\"id\":\"a\", /* x */ \"description\":\"uno\ndos // http://x\",}"}, []string{"a"}},
		{"quilt", map[string]string{"quilt.mod.json": `{"quilt_loader":{"id":"q","provides":["r",{"id":"s"}]}}`}, []string{"q", "r", "s"}},
		{"mcmod lista", map[string]string{"mcmod.info": `[{"modid":"Old"}]`}, []string{"old"}},
		{"mcmod objeto", map[string]string{"mcmod.info": `{"modList":[{"modid":"old2"}]}`}, []string{"old2"}},
		{"jar anidado", map[string]string{"fabric.mod.json": `{"id":"outer"}`, "META-INF/jars/in.jar": inner}, []string{"outer", "innerlib"}},
		{"sin metadata usa el nombre", map[string]string{"x.txt": ""}, []string{"some-file"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ids(t, tt.files)
			slices.Sort(got)
			slices.Sort(tt.want)
			if !slices.Equal(got, tt.want) {
				t.Errorf("ids = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScanFolders(t *testing.T) {
	dir := t.TempDir()
	meta := map[string][]byte{"fabric.mod.json": []byte(`{"id":"a"}`)}
	testjar.Write(t, dir, "a.jar", meta)
	testjar.Write(t, dir, "off.jar.disabled", meta)
	testjar.Write(t, dir, "1.12.2/b.jar", meta)
	testjar.Write(t, dir, "viejos/c.jar", meta)
	mods, warnings, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 3 {
		t.Errorf("mods = %d, want 3 (los de subcarpetas cuentan, los disabled no)", len(mods))
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v", warnings)
	}
}

func TestScanMarksUnreadable(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "roto-1.0.jar"), []byte("x"), 0o644)
	mods, warnings, err := Scan(dir)
	if err != nil || len(mods) != 1 || !mods[0].Unreadable || len(warnings) == 0 {
		t.Errorf("mods=%+v warnings=%v err=%v", mods, warnings, err)
	}
	if _, _, err := Scan(filepath.Join(dir, "nada")); err == nil {
		t.Error("una carpeta inexistente debe dar error")
	}
}

func TestBrokenMetadata(t *testing.T) {
	good := []byte(`{"id":"a"}`)
	for name, tt := range map[string]struct {
		files map[string][]byte
		want  bool
	}{
		"otra metadata sirve": {map[string][]byte{"mcmod.info": []byte("{roto"), "fabric.mod.json": good}, false},
		"era la unica":        {map[string][]byte{"fabric.mod.json": []byte("{roto")}, true},
	} {
		dir := t.TempDir()
		testjar.Write(t, dir, "a.jar", tt.files)
		mods, _, err := Scan(dir)
		if err != nil || mods[0].Unreadable != tt.want {
			t.Errorf("%s: %+v, %v", name, mods, err)
		}
	}
}
