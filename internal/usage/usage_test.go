package usage

import (
	"os"
	"path/filepath"
	"testing"

	"that-annoying-config-is-gone/internal/testjar"
)

func find(t *testing.T, files map[string][]byte, names ...string) map[string]Hit {
	t.Helper()
	jar := testjar.Write(t, t.TempDir(), "mod.jar", files)
	hits, failed := Find([]string{jar}, names)
	if len(failed) != 0 {
		t.Fatalf("no debia fallar: %v", failed)
	}
	return hits
}

func TestFind(t *testing.T) {
	nested := testjar.Bytes(t, map[string][]byte{"L.class": testjar.Class("nested.json")})
	tests := []struct {
		name  string
		files map[string][]byte
		query string
		want  Strength
	}{
		{"nombre completo", map[string][]byte{"A.class": testjar.Class("sodium-options.json")}, "sodium-options.json", File},
		{"dentro de una ruta", map[string][]byte{"A.class": testjar.Class("./config/sodium-mixins.properties")}, "sodium-mixins.properties", File},
		{"sin distinguir mayusculas", map[string][]byte{"A.class": testjar.Class("MyMod.TOML")}, "mymod.toml", File},
		{"jar anidado", map[string][]byte{"META-INF/jarjar/lib.jar": nested}, "nested.json", File},
		{"carpeta bajo config", map[string][]byte{"A.class": testjar.Class("config/xaero/lib")}, "xaero", File},
		{"base con uso de config", map[string][]byte{"A.class": testjar.Class("trender", "getConfigDir")}, "trender.json", Name},
		{"base sin uso de config", map[string][]byte{"A.class": testjar.Class("create", "isModLoaded")}, "create.json", None},
		{"base y marca en clases distintas", map[string][]byte{"A.class": testjar.Class("create"), "B.class": testjar.Class("getConfigDir")}, "create.json", None},
		{"paquete java no es carpeta", map[string][]byte{"A.class": testjar.Class("xaero/common/Main", "getConfigDir")}, "xaero", None},
		{"subcadena no cuenta", map[string][]byte{"A.class": testjar.Class("my-foo.json")}, "foo.json", None},
		{"pegado a una concatenacion", map[string][]byte{"A.class": testjar.Class("\x01midnightlurkerconfig.json")}, "midnightlurkerconfig.json", File},
		{"plantilla con parte distintiva", map[string][]byte{"A.class": testjar.Class("\x01-iteminteractions-server.toml")}, "puzzlesapi-iteminteractions-server.toml", File},
		{"plantilla con %s", map[string][]byte{"A.class": testjar.Class("config/%s-radar.json")}, "mapa-radar.json", File},
		{"concatenacion antigua", map[string][]byte{"A.class": testjar.Class("-iteminteractions.toml")}, "puzzlesapi-iteminteractions.toml", File},
		{"plantilla generica no prueba nada", map[string][]byte{"A.class": testjar.Class("\x01-client.toml", "\x01.toml", "\x01_config.json", "\x01\x01")}, "create-client.toml", None},
		{"base con mayusculas", map[string][]byte{"A.class": testjar.Class("TinkerModules")}, "TinkerModules.cfg", Name},
		{"clase dentro de config", map[string][]byte{"a/config/Holder.class": testjar.Class("addonpacks")}, "addonpacks.cfg", Name},
		{"base sin sufijo", map[string][]byte{"A.class": testjar.Class("iteminteractions", "getConfigDir")}, "iteminteractions-client.toml", Name},
		{"anotacion Mod de forge", map[string][]byte{"A.class": testjar.Class("oldmod", "Lnet/minecraftforge/fml/common/Mod;")}, "oldmod.cfg", Name},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := find(t, tt.files, tt.query)[tt.query].Strength; got != tt.want {
				t.Errorf("Strength = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindReportsBrokenJars(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.jar")
	os.WriteFile(bad, []byte("no soy un zip"), 0o644)
	if _, failed := Find([]string{bad}, []string{"x.json"}); len(failed) != 1 {
		t.Errorf("failed = %v, want 1", failed)
	}
	brokenInner := testjar.Write(t, t.TempDir(), "outer.jar", map[string][]byte{"META-INF/jars/in.jar": []byte("roto")})
	if _, failed := Find([]string{brokenInner}, []string{"x.json"}); len(failed) != 1 {
		t.Errorf("anidado roto: failed = %v, want 1", failed)
	}
}

func TestConstantStringsTruncated(t *testing.T) {
	c := testjar.Class("hola", "mundo")
	for i := range c {
		constantStrings(c[:i], func([]byte) {})
	}
}
