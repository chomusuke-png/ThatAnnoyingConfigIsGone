package main

import (
	"os"
	"path/filepath"
	"testing"

	"that-annoying-config-is-gone/internal/testjar"
)

func TestRunMovesOnlyOrphans(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	os.MkdirAll(cfg, 0o755)
	testjar.Write(t, filepath.Join(dir, "mods"), "Jeed.jar", map[string][]byte{
		"META-INF/neoforge.mods.toml": []byte("[[mods]]\nmodId=\"jeed\""),
		"A.class":                     testjar.Class("config/raro.json"),
	})
	kept := []string{"jeed-client.toml", "raro.json", "fml.toml", "jeed-extra.toml"}
	for _, n := range append(kept, "create-client.toml") {
		os.WriteFile(filepath.Join(cfg, n), []byte(n), 0o644)
	}

	if code := run(dir, true); code != 0 {
		t.Fatalf("code = %d", code)
	}
	for _, n := range kept {
		if _, err := os.Stat(filepath.Join(cfg, n)); err != nil {
			t.Errorf("%s no debia moverse", n)
		}
	}
	got, _ := filepath.Glob(filepath.Join(dir, "_config_backups", "*", "create-client.toml"))
	if len(got) != 1 {
		t.Error("create-client.toml debia quedar en el respaldo")
	}
}

func TestRunWithEmptyModsMovesNothing(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "mods"), 0o755)
	os.MkdirAll(filepath.Join(dir, "config"), 0o755)
	file := filepath.Join(dir, "config", "create.toml")
	os.WriteFile(file, nil, 0o644)
	if code := run(dir, true); code != 0 {
		t.Fatalf("code = %d", code)
	}
	if _, err := os.Stat(file); err != nil {
		t.Error("con mods/ vacia no se debe mover nada")
	}
}
