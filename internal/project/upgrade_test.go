package project

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
)

func TestUpgradeResolution(t *testing.T) {
	projectLayouts(t, func(t *testing.T, dir string) {
		t.Helper()
		exerciseUpgrade(t, false, dir)
	})
}

func TestInterruptedPublicationResumesVerifiedResolution(t *testing.T) {
	projectLayouts(t, func(t *testing.T, dir string) {
		t.Helper()
		exerciseUpgrade(t, true, dir)
	})
}

func exerciseUpgrade(t *testing.T, interrupt bool, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/upgrade", []string{"auth-password", "web"}); err != nil {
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
	const route = "web/src/routes/workspaces.$workspace.tsx"
	const guard = "web/src/lib/route-guard.ts"
	for _, p := range []string{route, guard} {
		if err := write(dir, ".gobatt/base/"+p, []byte("older starter")); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeFile(dir, route); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, guard, []byte("product guard")); err != nil {
		t.Fatal(err)
	}
	// A page this release adds, which the product had already written itself.
	const page = "web/src/routes/account.reset.tsx"
	if err := removeFile(dir, ".gobatt/base/"+page); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, page, []byte("product page")); err != nil {
		t.Fatal(err)
	}
	if summary, err := Doctor(t.Context(), dir); err != nil || strings.Contains(summary, guard) {
		t.Fatal(summary, err)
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
		state, err := pending(t.Context(), dir)
		if err != nil || !reflect.DeepEqual(state.Conflicts, []string{owned}) {
			t.Fatalf("unexpected upgrade conflicts: %v (%v)", state.Conflicts, err)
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
		if _, err := os.Stat(filepath.Join(dir, route)); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal("deleted route restored", err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, guard)); err != nil || string(got) != "product guard" {
			t.Fatal("product guard overwritten", err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, page)); err != nil || string(got) != "product page" {
			t.Fatal("product page overwritten", err)
		}
		if got, err := os.ReadFile(filepath.Join(dir, ".gobatt", "base", page)); err != nil || string(got) != string(files[page]) {
			t.Fatal("snapshot misses the added page", err)
		}
		got, err := os.ReadFile(filepath.Join(dir, owned))
		if err != nil || string(got) != local {
			t.Fatal(err)
		}
	}
}

func TestBinaryAndDeletedConflictsResume(t *testing.T) {
	for _, tc := range []struct {
		name          string
		local, choice *string
	}{
		{"binary keep", new("mine\x00asset"), new("mine\x00asset")},
		{"binary delete", new("mine\x00asset"), nil},
		{"deleted restore", nil, new("incoming")},
		{"deleted keep", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectLayouts(t, func(t *testing.T, dir string) {
				t.Helper()

				stubCommands(t)
				if _, err := New(t.Context(), dir, "example.test/conflicts", nil); err != nil {
					t.Fatal(err)
				}
				const path = "owner.asset"
				if err := write(dir, ".gobatt/base/"+path, []byte("old")); err != nil {
					t.Fatal(err)
				}
				if tc.local != nil {
					if err := write(dir, path, []byte(*tc.local)); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := command(t.Context(), dir, "git", "add", "."); err != nil {
					t.Fatal(err)
				}
				if err := gitCommit(t.Context(), dir, "Owner version"); err != nil {
					t.Fatal(err)
				}
				head, err := clean(t.Context(), dir)
				if err != nil {
					t.Fatal(err)
				}
				for _, abort := range []bool{true, false} {
					_, err := prepareChange(t.Context(), dir, head, func(stage, _ string) error {
						base, err := snapshot(stage)
						if err != nil {
							return err
						}
						base[path] = []byte("incoming")
						conflicts, err := reconcile(t.Context(), stage, base)
						if err != nil {
							return err
						}
						if len(conflicts) != 1 {
							t.Fatalf("expected conflict, got %v", conflicts)
						}
						return exposeConflicts(t.Context(), dir, stage, conflicts, nil)
					})
					if Code(err) != 4 {
						t.Fatalf("expected exit 4: %v", err)
					}
					if abort {
						if _, err := Upgrade(t.Context(), dir, "--abort"); err != nil {
							t.Fatal(err)
						}
						after, err := clean(t.Context(), dir)
						if err != nil || after != head {
							t.Fatal(after, err)
						}
						continue
					}
					if tc.choice != nil {
						if err := write(dir, path, []byte(*tc.choice)); err != nil {
							t.Fatal(err)
						}
					} else if err := removeFile(dir, path); err != nil {
						t.Fatal(err)
					}
					if _, err := Upgrade(t.Context(), dir, "--continue"); err != nil {
						t.Fatal(err)
					}
					got, err := os.ReadFile(filepath.Join(dir, path))
					if tc.choice == nil {
						if !errors.Is(err, fs.ErrNotExist) {
							t.Fatal(string(got), err)
						}
					} else if err != nil || string(got) != *tc.choice {
						t.Fatal(string(got), err)
					}
					if _, err := clean(t.Context(), dir); err != nil {
						t.Fatal(err)
					}
				}
			})
		})
	}
}

func TestRenameConflictRestoresBothSnapshotPaths(t *testing.T) {
	projectLayouts(t, exerciseRenameConflictRestoresBothSnapshotPaths)
}

func exerciseRenameConflictRestoresBothSnapshotPaths(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/rename", nil); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, ".gobatt/base/old.asset", []byte("base")); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "old.asset", []byte("owner")); err != nil {
		t.Fatal(err)
	}
	if _, err := command(t.Context(), dir, "git", "add", "."); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Owner edit"); err != nil {
		t.Fatal(err)
	}
	head, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = prepareChange(t.Context(), dir, head, func(stage, _ string) error {
		next, e := snapshot(stage)
		if e != nil {
			return e
		}
		next["new.asset"] = next["old.asset"]
		delete(next, "old.asset")
		conflicts, e := reconcile(t.Context(), stage, next)
		if e != nil {
			return e
		}
		return exposeConflicts(t.Context(), dir, stage, conflicts, nil)
	})
	if Code(err) != 4 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gobatt", "base", "old.asset")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("obsolete base still exposed: %v", err)
	}
	if _, err := Upgrade(t.Context(), dir, "--abort"); err != nil {
		t.Fatal(err)
	}
	after, err := clean(t.Context(), dir)
	if err != nil || after != head {
		t.Fatal(after, err)
	}
}

func TestAdopterRegistrationSurvivesUpgrade(t *testing.T) {
	dir := t.TempDir()
	const path = "cmd/server/app.go"
	local := []byte("package main\n// product-owned worker registration\n")
	if err := write(dir, path, local); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, ".gobatt/base/example", []byte("example")); err != nil {
		t.Fatal(err)
	}
	next := map[string][]byte{path: []byte("package main\n// updated starter hook\n")}
	conflicts, err := reconcile(t.Context(), dir, next)
	if err != nil || len(conflicts) != 0 {
		t.Fatal(conflicts, err)
	}
	got, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil || string(got) != string(local) {
		t.Fatalf("owner hook changed: %q, %v", got, err)
	}
}

func TestSavedUpgradeStateRoundTrip(t *testing.T) {
	const original = `{"Head":"abc","Paths":["go.mod"],"Conflicts":["file.go"],"Candidate":"def","Verified":"fed","Exposing":true}`
	dir := t.TempDir()
	if _, err := command(t.Context(), dir, "git", "init"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ".git", stateName)
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := pending(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := savePending(t.Context(), dir, s); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var before, after map[string]any
	if err := json.Unmarshal([]byte(original), &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &after); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("saved upgrade state changed: %s", data)
	}
}

// A release that breaks the product (here: any gate failure on the merged
// project) leaves the upgrade pending in the working copy. The owner fixes a
// product file, which no upgrade path covers, and continues.
func TestBreakingUpgradeIsResolvedInProductCode(t *testing.T) {
	projectLayouts(t, exerciseBreakingUpgradeIsResolvedInProductCode)
}

func exerciseBreakingUpgradeIsResolvedInProductCode(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/breaking", nil); err != nil {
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
	for path, data := range files {
		if err := errors.Join(write(dir, path, data), write(dir, ".gobatt/base/"+path, data)); err != nil {
			t.Fatal(err)
		}
	}
	// The stub gate fails while this product file exists.
	const product = "planted"
	if err := write(dir, product, []byte("calls an API the new release changed")); err != nil {
		t.Fatal(err)
	}
	if _, err := command(t.Context(), dir, "git", "add", "."); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Previous lockset with product code"); err != nil {
		t.Fatal(err)
	}
	head, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, abort := range []bool{true, false} {
		_, err := Upgrade(t.Context(), dir, "")
		if Code(err) != 4 || !strings.Contains(err.Error(), "gobatt upgrade --continue") {
			t.Fatalf("a failing gate must leave a resumable upgrade: %v", err)
		}
		if m, err := load(dir); err != nil || m.Lockset != catalog.Current {
			t.Fatal("the merged project is not in the working copy", m, err)
		}
		// Still failing: the upgrade stays pending.
		if _, err := Upgrade(t.Context(), dir, "--continue"); err == nil {
			t.Fatal("continued over a failing gate")
		}
		if abort {
			if _, err := Upgrade(t.Context(), dir, "--abort"); err != nil {
				t.Fatal(err)
			}
			if got, err := clean(t.Context(), dir); got != head || err != nil {
				t.Fatal(got, err)
			}
			continue
		}
		if err := errors.Join(removeFile(dir, product), write(dir, "fix.txt", []byte("new product file"))); err != nil {
			t.Fatal(err)
		}
		// A new file enters the commit only when the owner chose it.
		if _, err := Upgrade(t.Context(), dir, "--continue"); Code(err) != 2 || !strings.Contains(err.Error(), "fix.txt") {
			t.Fatal("untracked file not refused", err)
		}
		if _, err := command(t.Context(), dir, "git", "add", "fix.txt"); err != nil {
			t.Fatal(err)
		}
		summary, err := Upgrade(t.Context(), dir, "--continue")
		if err != nil || !strings.Contains(summary, "committed ") || !strings.Contains(summary, "your changes to fix.txt, planted") {
			t.Fatal(summary, err)
		}
		got, err := clean(t.Context(), dir)
		if err != nil || got == head {
			t.Fatal("the upgrade commit was not published on a clean tree", got, err)
		}
		if listed, err := command(t.Context(), dir, "git", "ls-files", product, "fix.txt"); err != nil || listed != "fix.txt" {
			t.Fatal("the product fix is missing from the upgrade commit", listed, err)
		}
	}
}

func TestUpgradeNamesStaleSettings(t *testing.T) {
	projectLayouts(t, exerciseStaleSettings)
}

func exerciseStaleSettings(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/settings", nil); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		if _, err := command(t.Context(), dir, "git", args...); err != nil {
			t.Fatal(err)
		}
	}

	if err := write(dir, ".env.example", []byte("BLOB_URL=old\nKEPT=same\nUNSET=old\n")); err != nil {
		t.Fatal(err)
	}
	git("add", ".")
	if err := gitCommit(t.Context(), dir, "before"); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		write(dir, ".env.example", []byte("BLOB_URL=new\nKEPT=same\nUNSET=new\nADDED=x\n")),
		write(dir, ".env", []byte("BLOB_URL=secret-old-value\nKEPT=mine\nADDED=y\n")),
	); err != nil {
		t.Fatal(err)
	}
	note := staleSettings(t.Context(), dir, "HEAD")
	if !strings.Contains(note, ".env still sets BLOB_URL:") || strings.Contains(note, "secret-old-value") || strings.Contains(note, "KEPT") || strings.Contains(note, "UNSET") || strings.Contains(note, "ADDED") {
		t.Fatal(note)
	}
}

func TestAbortAfterUnrelatedCommit(t *testing.T) {
	stubCommands(t)
	ctx := t.Context()
	dir, _ := monorepo(t)
	if _, err := New(ctx, dir, "example.test/api", nil); err != nil {
		t.Fatal(err)
	}
	head, err := clean(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := savePending(ctx, dir, upgradeState{Head: head, Paths: []string{"AGENTS.md"}}); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "AGENTS.md", []byte("pending")); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(filepath.Dir(filepath.Dir(dir)), "other")
	if err := gitCommit(ctx, sibling, "Outside change"); err != nil {
		t.Fatal(err)
	}
	if _, err := Upgrade(ctx, dir, "--continue"); Code(err) != 2 || !strings.Contains(err.Error(), "discards your resolution") {
		t.Fatal(err)
	}
	if _, err := Upgrade(ctx, dir, "--abort"); err != nil {
		t.Fatal(err)
	}
	if now, err := clean(ctx, dir); err != nil || now == head {
		t.Fatal(now, err)
	}
	if err := savePending(ctx, dir, upgradeState{Head: head, Paths: []string{"AGENTS.md"}}); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "AGENTS.md", []byte("new owner edit")); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(ctx, dir, "Inside change"); err != nil {
		t.Fatal(err)
	}
	if _, err := Upgrade(ctx, dir, "--abort"); Code(err) != 2 || !strings.Contains(err.Error(), head) {
		t.Fatal(err)
	}
	if _, err := clean(ctx, dir); err != nil {
		t.Fatal(err)
	}
}

func TestPendingStateBelongsToProject(t *testing.T) {
	ctx := t.Context()
	dir, _ := monorepo(t)
	other := filepath.Join(filepath.Dir(dir), "sibling")
	for _, project := range []string{dir, other} {
		if err := os.Mkdir(project, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := pending(ctx, project); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("%s saw another project's pending upgrade: %v", project, err)
		}
		if err := savePending(ctx, project, upgradeState{Head: filepath.Base(project)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, project := range []string{dir, other} {
		state, err := pending(ctx, project)
		if err != nil || state.Head != filepath.Base(project) {
			t.Fatal(state, err)
		}
	}
}
