package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

func TestOfflineNamesMissingTransitiveModule(t *testing.T) {
	// Warm the direct module from a local file proxy. Its dependency is intentionally absent.
	root := t.TempDir()
	direct := "module fixture.test/direct\n\ngo 1.27.4\n\nrequire fixture.test/transitive v1.0.0\n"
	source := t.TempDir()
	if err := write(source, "go.mod", []byte(direct)); err != nil {
		t.Fatal(err)
	}
	if err := write(source, "direct.go", []byte("package direct\nimport _ \"fixture.test/transitive\"\n")); err != nil {
		t.Fatal(err)
	}
	prefix := "fixture.test/direct/@v/v1.0.0"
	if err := write(root, prefix+".mod", []byte(direct)); err != nil {
		t.Fatal(err)
	}
	if err := write(root, prefix+".info", []byte(`{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`)); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(root, prefix+".zip"))
	if err != nil {
		t.Fatal(err)
	}
	if err := zip.CreateFromDir(f, module.Version{Path: "fixture.test/direct", Version: "v1.0.0"}, source); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	app := []byte("module fixture.test/app\n\ngo 1.27.4\n\nrequire fixture.test/direct v1.0.0\n")
	if err := write(work, "go.mod", app); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPROXY", "file://"+root)
	t.Setenv("GOMODCACHE", t.TempDir())
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOFLAGS", "-modcacherw")
	if _, err := command(t.Context(), work, "go", "mod", "download", "fixture.test/direct@v1.0.0"); err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join(work, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOBATT_OFFLINE", "1")
	err = cachedModules(t.Context(), app, sums, "gobatt prefetch")
	if err == nil {
		t.Fatal("accepted incomplete cache")
	}
	summary, _, _ := strings.Cut(err.Error(), "\n")
	if !strings.Contains(summary, "fixture.test/transitive@v1.0.0") || !strings.Contains(summary, "gobatt prefetch") {
		t.Fatalf("transitive gap: %v", err)
	}
}

func TestPrefetchCommandNamesTheSelection(t *testing.T) {
	entries, err := catalog.List()
	if err != nil {
		t.Fatal(err)
	}
	order, err := catalog.Resolve(entries, []string{"retrieval"})
	if err != nil {
		t.Fatal(err)
	}
	if got := prefetchCommand(order); got != "gobatt prefetch --core-only --with ai,retrieval,vector" {
		t.Fatal(got)
	}
	if got := prefetchCommand(nil); got != "gobatt prefetch --core-only" {
		t.Fatal(got)
	}
}
