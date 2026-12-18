package project

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
)

func TestThreeWay(t *testing.T) {
	for _, tc := range []struct {
		base, local, next, want string
		conflict                bool
	}{{"a", "a", "b", "b", false}, {"a", "local", "a", "local", false}, {"base\n", "mine\n", "theirs\n", "<<<<<<<", true}, {"a\nmiddle\nb\n", "A\nmiddle\nb\n", "a\nmiddle\nB\n", "A\nmiddle\nB", false}} {
		b, c, err := merge(t.Context(), "file", []byte(tc.base), []byte(tc.local), []byte(tc.next))
		if err != nil || c != tc.conflict || !strings.Contains(string(b), tc.want) {
			t.Fatalf("%s: %t %v", b, c, err)
		}
	}
}

func TestReconcilePreservesUsersAndData(t *testing.T) {
	dir := t.TempDir()
	old := map[string]string{"AGENTS.md": "base", "go.mod": "module example.test/app\n\ngo 1.27.4\n\nrequire example.test/mod v1.0.0\n", "internal/db/migrations/one/00100_test.sql": "SELECT 1;", "internal/one/code.go": "package one"}
	for name, data := range old {
		for _, p := range []string{name, ".gobatt/base/" + name} {
			if err := write(dir, p, []byte(data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := write(dir, "AGENTS.md", []byte("user")); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "go.mod", []byte(strings.ReplaceAll(old["go.mod"], "v1.0.0", "v1.2.0"))); err != nil {
		t.Fatal(err)
	}
	conflicts, err := reconcile(t.Context(), dir, map[string][]byte{"AGENTS.md": []byte("base"), "go.mod": []byte(old["go.mod"])})
	if err != nil || len(conflicts) > 0 {
		t.Fatal(conflicts, err)
	}
	for name, want := range map[string]string{"AGENTS.md": "user", "go.mod": "v1.2.0", "internal/db/migrations/one/00100_test.sql": "SELECT 1;"} {
		data, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil || !strings.Contains(string(data), want) {
			t.Fatal(name, e, string(data))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "one", "code.go")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// Releases before 0.5.1 shipped no .dockerignore without the web battery, so a
// product wrote its own; one that came with the battery still takes the update.
func TestUpgradeKeepsTheProductsDockerignore(t *testing.T) {
	for _, tc := range []struct {
		name, base, local, want string
	}{
		{"none", "", "", "release\n"},
		{"written by the product", "", "mine\n", "mine\n"},
		{"from the web battery", "battery\n", "battery\n", "release\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, ".gobatt", "base"), 0o750); err != nil {
				t.Fatal(err)
			}
			for p, data := range map[string]string{".dockerignore": tc.local, ".gobatt/base/.dockerignore": tc.base} {
				if data == "" {
					continue
				}
				if err := write(dir, p, []byte(data)); err != nil {
					t.Fatal(err)
				}
			}
			conflicts, err := reconcile(t.Context(), dir, map[string][]byte{".dockerignore": []byte("release\n")})
			if err != nil || len(conflicts) > 0 {
				t.Fatal(conflicts, err)
			}
			for p, want := range map[string]string{".dockerignore": tc.want, ".gobatt/base/.dockerignore": "release\n"} {
				got, err := os.ReadFile(filepath.Join(dir, p))
				if err != nil || string(got) != want {
					t.Fatalf("%s: %q, want %q (%v)", p, got, want, err)
				}
			}
		})
	}
}

func TestBatteryBlocksPreserveAdjacentUserText(t *testing.T) {
	core := "# gobatt:begin core\nsetting\n# gobatt:end core\n"
	extra := "# gobatt:begin jobs\nqueue\n# gobatt:end jobs\n"
	owner := "# Owner instructions\n"
	for _, tc := range []struct{ base, local, next, want string }{
		{core, core + owner, core + extra, core + owner + extra},
		{core + extra, core + owner + extra, core, core + owner},
	} {
		got, conflict, err := merge(t.Context(), "AGENTS.md", []byte(tc.base), []byte(tc.local), []byte(tc.next))
		if err != nil || conflict || string(got) != tc.want {
			t.Fatalf("got %q conflict=%t err=%v", got, conflict, err)
		}
	}
}

func TestManifestRecordsOffCatalogDrift(t *testing.T) {
	dir := t.TempDir()
	const base = "module example.test/app\n\ngo 1.27.4\n\nrequire example.test/curated v1.0.0\n"
	const local = "module example.test/app\n\ngo 1.27.4\n\nrequire (\nexample.test/curated v1.2.0\nexample.test/extra v1.0.0\ngithub.com/shopspring/decimal v1.6.0\ngithub.com/failsafe-go/failsafe-go v0.9.7\n)\nreplace example.test/extra => ./extra\n"
	if err := write(dir, ".gobatt/base/go.mod", []byte(base)); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "go.mod", []byte(local)); err != nil {
		t.Fatal(err)
	}
	m := Manifest{Module: "example.test/app", App: "app", Version: catalog.Version, Lockset: catalog.Current}
	if err := saveDrift(dir, m); err != nil {
		t.Fatal(err)
	}
	recorded, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	// decimal is a curated escalation at its pin; failsafe-go is one off its pin.
	want := []string{"untested drift: example.test/curated v1.2.0 (base v1.0.0)", "untested drift: example.test/extra v1.0.0 (base )", "untested drift: github.com/failsafe-go/failsafe-go v0.9.7 (base v0.9.8)", "untested drift: replace example.test/extra with ./extra "}
	if !slices.Equal(recorded.Drift, want) {
		t.Fatal(recorded.Drift)
	}
}

func TestUpstreamRenameKeepsEditedSourceForResolution(t *testing.T) {
	dir := t.TempDir()
	for p, data := range map[string]string{"old.txt": "owner's edit", ".gobatt/base/old.txt": "original"} {
		if err := write(dir, p, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	conflicts, err := reconcile(t.Context(), dir, map[string][]byte{"new.txt": []byte("original")})
	if err != nil || !slices.Equal(conflicts, []string{"old.txt"}) {
		t.Fatalf("rename conflict: %v %v", conflicts, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "old.txt"))
	if err != nil || string(data) != "owner's edit" {
		t.Fatal(string(data), err)
	}
}

// The product and the batteries both add pages, so generation derives the
// route tree instead of trusting either copy.
func TestGenerateDerivesRouteTree(t *testing.T) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/routes", []string{"web"}); err != nil {
		t.Fatal(err)
	}
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "pnpm.log")
	t.Setenv("PNPM_LOG", log)
	if err := os.WriteFile(filepath.Join(bin, "pnpm"), []byte("#!/bin/sh\necho \"in $(basename \"$PWD\"): $*\" >>\"$PNPM_LOG\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := generate(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(log)
	install, routes := strings.Index(string(got), "in web: install"), strings.Index(string(got), "in web: run --if-present routes")
	if err != nil || install < 0 || routes < install {
		t.Fatalf("%v\n%s", err, got)
	}
	// Removing the battery leaves its folders, and pages the product wrote.
	if err := errors.Join(removeFile(dir, "web/package.json"), os.Remove(log), generate(t.Context(), dir)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(log); err != nil || strings.Contains(string(got), "in web:") {
		t.Fatalf("pnpm ran in a removed web app: %v\n%s", err, got)
	}
}
