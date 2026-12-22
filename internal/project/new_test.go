package project

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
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

func TestNewRejectsIncompleteScaffold(t *testing.T) {
	stubCommands(t)
	dir, _ := monorepo(t)
	if err := write(filepath.Dir(dir), ".gitignore", []byte(".env*\nlib/\n*.gitkeep\n")); err != nil {
		t.Fatal(err)
	}
	_, err := New(t.Context(), dir, "example.test/api", []string{"web", "auth-password"})
	if Code(err) != 2 {
		t.Fatalf("expected ignored scaffold error, got %v", err)
	}
	for _, path := range []string{".env.example", ".gobatt/base/.env.example", "web/src/lib/", "internal/db/queries/app/.gitkeep"} {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("missing ignored path %s: %v", path, err)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("published incomplete scaffold", err)
	}
}

func TestNewUsesTargetIgnoreRules(t *testing.T) {
	for _, tc := range []struct{ name, rule, missing string }{
		{"parent", "/backend*/", "api"}, {"staging", "/backend*/.*", ""}, {"target", "/backend*/api/", "api"}, {"nested", "/backend*/api/.env.example", ".env.example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stubCommands(t)
			dir, check := monorepo(t)
			root := filepath.Dir(filepath.Dir(dir))
			if err := write(root, ".git/info/exclude", []byte(tc.rule+"\n")); err != nil {
				t.Fatal(err)
			}
			_, err := New(t.Context(), dir, "example.test/api", nil)
			if tc.missing == "" {
				if err != nil {
					t.Fatal(err)
				}
				check()
				return
			}
			if Code(err) != 2 || !strings.Contains(err.Error(), "ignore") || !strings.Contains(err.Error(), tc.missing) {
				t.Errorf("wrong diagnostic: %.100v", err)
			}
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("unexpected published project", err)
			}
		})
	}
}

func TestNewReportsHookRecovery(t *testing.T) {
	stubCommands(t)
	dir, _ := monorepo(t)
	root := filepath.Dir(filepath.Dir(dir))
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := New(t.Context(), dir, "example.test/api", nil)
	if err == nil || !strings.Contains(err.Error(), "git commit --only") || !strings.Contains(err.Error(), dir) {
		t.Fatal(err)
	}
	if files, e := command(t.Context(), dir, "git", "diff", "--cached", "--relative", "--name-only", "--", "."); e != nil || !strings.Contains(files, "gobatt.toml") {
		t.Fatal(e, files)
	}
}

func TestContainerMountUnderPrivateUmask(t *testing.T) {
	// No parallel test may observe this process-wide setting.
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	stubCommands(t)
	dir := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), dir, "example.test/app", []string{"extract"}); err != nil {
		t.Fatal(err)
	}
	verify := func(root string) {
		t.Helper()
		for p, want := range map[string]os.FileMode{"ops/tika-proxy.cfg": 0o644, ".gobatt/base/ops/tika-proxy.cfg": 0o600, ".env.example": 0o600} {
			info, err := os.Stat(filepath.Join(root, p))
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != want {
				t.Errorf("%s mode %o, want %o", p, got, want)
			}
		}
	}
	verify(dir)
	stage, cleanup, err := projectWorktree(t.Context(), dir, t.TempDir(), "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := cleanup(); err != nil {
			t.Fatal(err)
		}
	}()
	if err := withServices(t.Context(), stage, func() error { verify(stage); return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestProxyMountRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	if err := write(dir, "ops/private", nil); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("private", filepath.Join(dir, "ops", "tika-proxy.cfg")); err != nil {
		t.Fatal(err)
	}
	if err := prepareProxyMount(dir); err == nil {
		t.Fatal("accepted symlink instead of proxy configuration")
	}
	info, err := os.Stat(filepath.Join(dir, "ops", "private"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal(info, err)
	}
}
