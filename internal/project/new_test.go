package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRefuseBeforeWriting(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "sentinel")
	if err := os.WriteFile(p, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		dir, mod string
		names    []string
	}{{dir, "example.test/app", nil}, {dir + "/missing", "bad module", nil}, {dir + "/missing", "example.test/app", []string{"mcp"}}} {
		_, err := New(t.Context(), tc.dir, tc.mod, tc.names)
		if Code(err) != 2 {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "sentinel" {
		t.Fatal(entries, err)
	}
}
