package project

import (
	"os"
	"path/filepath"
	"slices"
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
	err = cachedModules(t.Context(), app, sums)
	if err == nil {
		t.Fatal("accepted incomplete cache")
	}
	summary, _, _ := strings.Cut(err.Error(), "\n")
	if !strings.Contains(summary, "fixture.test/transitive@v1.0.0") || !strings.Contains(summary, "gobatt prefetch") {
		t.Fatalf("transitive gap: %v", err)
	}
}

func TestPrefetchCoversEverySelection(t *testing.T) {
	entries, err := catalog.List()
	if err != nil {
		t.Fatal(err)
	}
	all, err := selections(entries)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, order := range all {
		names := make([]string, 0, len(order))
		for _, b := range order {
			names = append(names, b.Name)
		}
		slices.Sort(names)
		key := strings.Join(names, ",")
		if seen[key] {
			t.Fatalf("duplicate selection %s", key)
		}
		seen[key] = true
		for _, b := range order {
			for _, dep := range b.Requires {
				if !slices.Contains(names, dep) {
					t.Fatalf("selection %s misses %s required by %s", key, dep, b.Name)
				}
			}
		}
	}
	// The default `new --with chat,rag` selection, which the union graph alone did not warm.
	if !seen["ai,auth-password,blobs,chat,jobs,mail,rag"] {
		t.Fatalf("default chat,rag selection missing from %d selections", len(all))
	}
}
