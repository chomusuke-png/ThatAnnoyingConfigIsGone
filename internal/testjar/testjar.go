// Package testjar arma jars minimos en memoria para los tests
package testjar

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func Bytes(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func Write(t *testing.T, dir, name string, files map[string][]byte) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, Bytes(t, files), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Class arma el constant pool de un .class con los strings dados, mas un
// Long y un Methodref para ejercitar los tamanos distintos de cada tag
func Class(strs ...string) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xCA, 0xFE, 0xBA, 0xBE, 0, 0, 0, 65})
	// Long ocupa dos indices, Methodref uno, y el conteo va con uno extra
	binary.Write(&b, binary.BigEndian, uint16(len(strs)+4))
	b.Write([]byte{5, 0, 0, 0, 0, 0, 0, 0, 1})
	b.Write([]byte{10, 0, 1, 0, 2})
	for _, s := range strs {
		b.WriteByte(1)
		binary.Write(&b, binary.BigEndian, uint16(len(s)))
		b.WriteString(s)
	}
	return b.Bytes()
}
