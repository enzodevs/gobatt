package project

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gobatt/gobatt/internal/catalog"
)

func TestUpgradeResolution(t *testing.T)                               { exerciseUpgrade(t, false) }
func TestInterruptedPublicationResumesVerifiedResolution(t *testing.T) { exerciseUpgrade(t, true) }
func exerciseUpgrade(t *testing.T, interrupt bool) {
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/upgrade", []string{"auth-password"}); err != nil {
		t.Fatal(err)
	}
	m, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	m.Lockset = "2026.10.0"
	if err := saveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	files, err := pristine(t.Context(), t.TempDir(), m)
	if err != nil {
		t.Fatal(err)
	}
	// Start from the full earlier release, including its trusted gate.
	for path, data := range files {
		if err := write(dir, path, data); err != nil {
			t.Fatal(err)
		}
		if err := write(dir, ".gobatt/base/"+path, data); err != nil {
			t.Fatal(err)
		}
	}
	const owned = "internal/password/password.go"
	original := string(files[owned])
	local := strings.Replace(original, "Previous lockset policy.", "Owner policy.", 1)
	if err := write(dir, owned, []byte(local)); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, ".gobatt/base/"+owned, files[owned]); err != nil {
		t.Fatal(err)
	}
	if _, err := command(t.Context(), dir, "git", "add", "."); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Previous lockset with edits"); err != nil {
		t.Fatal(err)
	}
	head, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	report, err := Upgrade(t.Context(), dir, "--check")
	if err != nil || !strings.Contains(report, owned) {
		t.Fatal(report, err)
	}
	for _, abort := range []bool{true, false} {
		if _, err := Upgrade(t.Context(), dir, ""); Code(err) != 4 {
			t.Fatalf("expected conflict: %v", err)
		}
		if _, err := Upgrade(t.Context(), dir, "--continue"); Code(err) != 4 {
			t.Fatal(err)
		}
		if abort {
			if _, err := Upgrade(t.Context(), dir, "--abort"); err != nil {
				t.Fatal(err)
			}
			got, err := clean(t.Context(), dir)
			if got != head || err != nil {
				t.Fatal(got, err)
			}
			continue
		}
		if err := write(dir, owned, []byte(local)); err != nil {
			t.Fatal(err)
		}
		if interrupt {
			realGit, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			marker := filepath.Join(bin, "interrupt")
			t.Setenv("INTERRUPT_MARKER", marker)
			t.Setenv("REAL_GIT", realGit)
			script := "#!/bin/sh\ncase $1 in merge) touch \"$INTERRUPT_MARKER\"; exit 1;; apply) test ! -e \"$INTERRUPT_MARKER\" || exit 1;; esac\nexec \"$REAL_GIT\" \"$@\"\n"
			if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o700); err != nil {
				t.Fatal(err)
			}
			old := os.Getenv("PATH")
			t.Setenv("PATH", bin+":"+old)
			if _, err := Upgrade(t.Context(), dir, "--continue"); err == nil {
				t.Fatal("expected interruption")
			}
			t.Setenv("PATH", old)
		}
		if _, err := Upgrade(t.Context(), dir, "--continue"); err != nil {
			t.Fatal(err)
		}
		m, err = load(dir)
		if err != nil || m.Lockset != catalog.Current {
			t.Fatal(m, err)
		}
		if _, err := pending(t.Context(), dir); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, owned))
		if err != nil || string(got) != local {
			t.Fatal(err)
		}
	}
}
