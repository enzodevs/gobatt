package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gobatt/gobatt/internal/catalog"
)

// Stub expensive external processes. Git, the renderer, manifest and filesystem
// transactions run unchanged. The acceptance suite runs these cases with real gates.
func stubCommands(t *testing.T) {
	t.Helper()
	lock, err := catalog.Lock(catalog.Current)
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	for name, script := range map[string]string{
		"docker": "exit 0", "sqlc": "exit 0", "golangci-lint": "exit 0", "govulncheck": "exit 0", "pnpm": "exit 0",
		"go":      `if [ "$1" = env ]; then echo go` + lock.Go + `; else echo '{}'; fi`,
		"python3": `printf 'COMPOSE_PROJECT_NAME=isolated_test\n' >.env`,
		"bash":    `case "$1" in *check.sh) if [ -f planted ] || { [ -n "${FAIL_CANDIDATE:-}" ] && grep -q auth-password gobatt.toml; }; then echo 'planted failure'; exit 1; fi;; esac; exit 0`,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestTransaction(t *testing.T) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/txn", nil); err != nil {
		t.Fatal(err)
	}
	initial, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAIL_CANDIDATE", "1")
	if _, err := Change(t.Context(), dir, "auth-password", true, false, false); Code(err) != 3 {
		t.Fatalf("expected gate findings: %v", err)
	}
	after, err := clean(t.Context(), dir)
	if err != nil || initial != after {
		t.Fatal(after, err)
	}
	t.Setenv("FAIL_CANDIDATE", "")
	if _, err := Change(t.Context(), dir, "auth-password", true, true, false); err != nil {
		t.Fatal(err)
	}
	m, err := load(dir)
	if err != nil || len(m.Exceptions) != 1 {
		t.Fatal(m, err)
	}
	if _, err := Change(t.Context(), dir, "mail", false, false, false); Code(err) != 2 {
		t.Fatal(err)
	}
	if _, err := Change(t.Context(), dir, "auth-password", false, false, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gobatt", "review", "auth-password-down.sql")); err != nil {
		t.Fatal(err)
	}
	if _, err := Change(t.Context(), dir, "auth-password", true, false, false); err != nil {
		t.Fatal(err)
	}
	if summary, err := Doctor(t.Context(), dir); err != nil || !strings.Contains(summary, "integrity verified") {
		t.Fatal(summary, err)
	}
	if err := Check(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "scripts/check.sh", []byte("exit 0")); err != nil {
		t.Fatal(err)
	}
	if err := Check(t.Context(), dir); Code(err) != 3 {
		t.Fatal(err)
	}
	m.Version = "9.0.0"
	if err := saveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	if _, err := Doctor(t.Context(), dir); Code(err) != 2 || !strings.Contains(err.Error(), catalog.Module) {
		t.Fatal(err)
	}
	if _, err := fs.Stat(os.DirFS(dir), "internal/password/service.go"); errors.Is(err, fs.ErrNotExist) {
		t.Fatal("re-add lost the password package")
	}
}
