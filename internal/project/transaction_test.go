package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/enzodevs/gobatt/internal/catalog"
)

// Stub expensive external processes. Git, the renderer, manifest and filesystem
// transactions run unchanged. The acceptance suite runs these cases with real gates.
func stubCommands(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	for name, script := range map[string]string{
		"docker": "exit 0", "sqlc": "exit 0", "golangci-lint": "exit 0", "govulncheck": "exit 0", "pnpm": "exit 0",
		// Go selects the toolchain the project's go.mod names.
		"go":      `if [ "$1" = env ]; then sed -n 's/^go \([0-9]\)/go\1/p' go.mod; else echo '{}'; fi`,
		"python3": `printf 'COMPOSE_PROJECT_NAME=isolated_test\n' >.env`,
		"bash":    `case "$1" in *check.sh) if [ -f planted ] || { [ -n "${FAIL_CANDIDATE:-}" ] && grep -q auth-password gobatt.toml; }; then echo 'planted failure'; exit 1; fi;; esac; exit 0`,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestTransaction(t *testing.T) { projectLayouts(t, exerciseTransaction) }

func exerciseTransaction(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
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

func TestTrackedEnvNeverTornDown(t *testing.T) { projectLayouts(t, exerciseTrackedEnvNeverTornDown) }

func exerciseTrackedEnvNeverTornDown(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/services", nil); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, ".env", []byte("COMPOSE_PROJECT_NAME=developer\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := command(t.Context(), dir, "git", "add", "-f", ".env"); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Track owner configuration"); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	t.Setenv("CALL_LOG", log)
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\necho \"$@\" >> \"$CALL_LOG\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	// A refusing allocator must never trigger a teardown.
	if err := os.WriteFile(filepath.Join(bin, "python3"), []byte("#!/bin/sh\ntest ! -e .env\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Change(t.Context(), dir, "jobs", true, false, false); err == nil {
		t.Fatal("accepted tracked environment")
	}
	calls, err := os.ReadFile(log)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if strings.Contains(string(calls), "down") {
		t.Fatalf("foreign teardown: %s", calls)
	}
}

func TestMutationHonorsGitLock(t *testing.T) { projectLayouts(t, exerciseMutationHonorsGitLock) }

func exerciseMutationHonorsGitLock(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/lock", nil); err != nil {
		t.Fatal(err)
	}
	root, err := command(t.Context(), dir, "git", "rev-parse", "--absolute-git-dir")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(root, "gobatt.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	_, err = Change(ctx, dir, "jobs", true, true, false)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("mutation ignored lock: %v", err)
	}
}

func TestIgnoredBatterySourceBlocksPublication(t *testing.T) {
	projectLayouts(t, exerciseIgnoredBatterySourceBlocksPublication)
}

func exerciseIgnoredBatterySourceBlocksPublication(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/ignored", nil); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, ".gitignore"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, e := f.WriteString("\n/internal/jobs/\n")
	if err := errors.Join(e, f.Close()); err != nil {
		t.Fatal(err)
	}
	if _, err := command(t.Context(), dir, "git", "add", ".gitignore"); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Ignore incoming jobs package"); err != nil {
		t.Fatal(err)
	}
	before, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Change(t.Context(), dir, "jobs", true, true, false)
	if err == nil || !strings.Contains(err.Error(), "internal/jobs/") {
		t.Fatalf("published ignored package: %v", err)
	}
	after, err := clean(t.Context(), dir)
	if err != nil || after != before {
		t.Fatal(after, err)
	}
}

func TestDoctorRejectsInvalidInventory(t *testing.T) {
	projectLayouts(t, exerciseDoctorRejectsInvalidInventory)
}

func exerciseDoctorRejectsInvalidInventory(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/inventory", []string{"mail"}); err != nil {
		t.Fatal(err)
	}
	m, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ installed, removed []string }{
		{[]string{"mail", "mail"}, nil}, {[]string{"auth-password", "mail"}, nil}, {[]string{"jobs", "mail"}, []string{"mail"}}, {[]string{"jobs", "mail"}, []string{"ai", "ai"}},
	} {
		m.Installed, m.Removed = tc.installed, tc.removed
		if err := saveManifest(dir, m); err != nil {
			t.Fatal(err)
		}
		if _, err := Doctor(t.Context(), dir); Code(err) != 2 {
			t.Fatalf("invalid inventory %v/%v: %v", tc.installed, tc.removed, err)
		}
	}
}

func TestCommandPhasesAndFailureLog(t *testing.T) {
	projectLayouts(t, exerciseCommandPhasesAndFailureLog)
}

func exerciseCommandPhasesAndFailureLog(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	var progress strings.Builder
	ctx, out := WithOutput(t.Context(), &progress)

	if _, err := New(ctx, dir, "example.test/progress", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := out.Finish(true); err != nil {
		t.Fatal(err)
	}
	if want := "Checking prerequisites\nGenerating project\nRunning generated project gate\nPublishing scaffold\n"; progress.String() != want {
		t.Fatal(progress.String())
	}
	progress.Reset()
	ctx, out = WithOutput(t.Context(), &progress)
	t.Setenv("FAIL_CANDIDATE", "1")
	if _, err := Change(ctx, dir, "auth-password", true, false, false); Code(err) != 3 {
		t.Fatal(err)
	}
	log, err := out.Finish(false)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "planted failure") || strings.Contains(progress.String(), "planted failure") || !strings.Contains(progress.String(), "Running candidate gate") {
		t.Fatalf("progress: %s", progress.String())
	}
}

func TestArchivedGateTreatsEnvAsData(t *testing.T) {
	dir := t.TempDir()
	m := Manifest{Module: "example.test/archive", App: "archive", Version: catalog.Version, Lockset: "2026.11.2"}
	files, err := catalog.Render(m.Module, m.App, m.Lockset, nil)
	if err != nil {
		t.Fatal(err)
	}
	for path, data := range files {
		if err := write(dir, path, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveManifest(dir, m); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, ".env", []byte("CHAT_SYSTEM_PROMPT=$(touch evaluated)\nexit 0\n")); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\ntouch compose-ran\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if err := Check(t.Context(), dir); Code(err) != 3 {
		t.Fatalf("expected deliberate compose failure: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "compose-ran")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "evaluated")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestOnlyReservedServiceIdentitiesAreCleaned(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "python3"), []byte("#!/bin/sh\nif test -n \"$RESERVED\"; then echo \"COMPOSE_PROJECT_NAME=$RESERVED\" > .env; fi\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\necho \"$@\" > teardown\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	for _, partial := range []bool{false, true} {
		dir := t.TempDir()
		root, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256([]byte(root))
		project := fmt.Sprintf("gobatt-%x", digest[:12])
		t.Setenv("RESERVED", "")
		if partial {
			t.Setenv("RESERVED", project)
		}
		if err := withServices(t.Context(), dir, func() error { t.Fatal("startup failed"); return nil }); err == nil {
			t.Fatal("allocator failure lost")
		}
		data, err := os.ReadFile(filepath.Join(dir, "teardown"))
		if !partial {
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("unreserved: %s %v", data, err)
			}
			continue
		}
		if err != nil || string(data) != "compose -p "+project+" down --volumes\n" {
			t.Fatalf("partially started: %s %v", data, err)
		}
	}
}

func TestRegenerationPreservesAdopterSource(t *testing.T) {
	projectLayouts(t, exerciseRegenerationPreservesAdopterSource)
}

func exerciseRegenerationPreservesAdopterSource(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/owner", nil); err != nil {
		t.Fatal(err)
	}
	const hook = "cmd/server/app.go"
	local := []byte("package main\n\n// local hook\n")
	if err := write(dir, hook, local); err != nil {
		t.Fatal(err)
	}
	bin, _, _ := strings.Cut(os.Getenv("PATH"), string(os.PathListSeparator))
	// Simulate a formatter rewriting a file covered by its argument list.
	formatter := `#!/bin/sh
shift
if [ "$#" -eq 0 ]; then echo reformatted >cmd/server/app.go; fi
for path do
 case "$path" in .|./...|cmd|cmd/server|cmd/server/app.go) echo reformatted >cmd/server/app.go ;; esac
done
`
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(formatter), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := regenerate(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, hook))
	if err != nil || string(got) != string(local) {
		t.Fatalf("formatter overwrote adopter hook: %q %v", got, err)
	}
}

func TestAdopterSchemaLifecycle(t *testing.T) { projectLayouts(t, exerciseAdopterSchemaLifecycle) }

func exerciseAdopterSchemaLifecycle(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/schema", nil); err != nil {
		t.Fatal(err)
	}
	paths := []string{"internal/db/migrations/app", "internal/db/queries/app"}
	for _, path := range paths {
		if tracked, err := command(t.Context(), dir, "git", "ls-files", "--", path); err != nil || tracked == "" {
			t.Fatalf("fresh scaffold must track %s: %v", path, err)
		}
		if err := write(dir, path+"/1000000_bookmarks.sql", []byte("-- product SQL\n")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := command(t.Context(), dir, "git", "add", "--", paths[0], paths[1]); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(t.Context(), dir, "Add adopter SQL"); err != nil {
		t.Fatal(err)
	}
	for _, adding := range []bool{true, false} {
		if _, err := Change(t.Context(), dir, "auth-password", adding, false, false); err != nil {
			t.Fatal(err)
		}
		config, err := os.ReadFile(filepath.Join(dir, "sqlc.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			if !strings.Contains(string(config), path+"/*.sql") {
				t.Fatalf("missing %s in sqlc.yaml", path)
			}
			diff, err := command(t.Context(), dir, "git", "diff", "HEAD^", "HEAD", "--", path)
			if err != nil || diff != "" {
				t.Fatal(diff, err)
			}
			if _, err := os.Stat(filepath.Join(dir, ".gobatt", "base", path)); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("adopter directory entered the base: %s (%v)", path, err)
			}
		}
	}
}

// A command that commits starts only from a clean tree, so work in progress
// can never enter its commit, and says what it committed.
func TestChangesNeverCommitUnrelatedWork(t *testing.T) {
	projectLayouts(t, exerciseChangesNeverCommitUnrelatedWork)
}

func exerciseChangesNeverCommitUnrelatedWork(t *testing.T, dir string) {
	t.Helper()
	stubCommands(t)
	if _, err := New(t.Context(), dir, "example.test/dirty", nil); err != nil {
		t.Fatal(err)
	}
	head, err := clean(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]func() (string, error){
		"add":     func() (string, error) { return Change(t.Context(), dir, "mail", true, false, false) },
		"remove":  func() (string, error) { return Change(t.Context(), dir, "mail", false, false, false) },
		"upgrade": func() (string, error) { return Upgrade(t.Context(), dir, "") },
	}
	for _, state := range []struct {
		name, path string
		staged     bool
	}{{"untracked", "notes file.txt", false}, {"staged", "notes file.txt", true}, {"modified", "AGENTS.md", false}} {
		if err := write(dir, state.path, []byte("work in progress")); err != nil {
			t.Fatal(err)
		}
		if state.staged {
			if _, err := command(t.Context(), dir, "git", "add", "--", state.path); err != nil {
				t.Fatal(err)
			}
		}
		before, err := command(t.Context(), dir, "git", "status", "--porcelain")
		if err != nil {
			t.Fatal(err)
		}
		for name, operate := range operations {
			if _, err := operate(); Code(err) != 2 || !strings.Contains(err.Error(), state.path) {
				t.Errorf("%s with %s work: %v", name, state.name, err)
			}
		}
		after, err := command(t.Context(), dir, "git", "status", "--porcelain")
		if err != nil || after != before {
			t.Errorf("%s work changed: %q, %v", state.name, after, err)
		}
		for _, args := range [][]string{{"restore", "--source=HEAD", "--staged", "--worktree", "--", "."}, {"clean", "-qfd", "--", "."}} {
			if _, err := command(t.Context(), dir, "git", args...); err != nil {
				t.Fatal(err)
			}
		}
	}
	if now, err := clean(t.Context(), dir); err != nil || now != head {
		t.Fatal("a refused command committed", now, err)
	}
	for _, name := range []string{"add", "remove"} {
		summary, err := operations[name]()
		if err != nil {
			t.Fatal(err)
		}
		want := "committed " // then the short hash, the subject and the number of files
		if !strings.HasPrefix(summary, want) || !strings.Contains(strings.ToLower(summary), "\""+name+" mail\" (") {
			t.Errorf("%s does not say what it committed: %s", name, summary)
		}
	}
}

func TestCommitSummaryCountsFiles(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := command(t.Context(), dir, "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.test"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("init", "-q")
	git("commit", "-q", "--allow-empty", "-m", "start")
	for _, c := range []struct {
		files []string
		want  string
	}{{nil, "(0 files)"}, {[]string{"a"}, "(1 file)"}, {[]string{"b", "c d"}, "(2 files)"}} {
		before := git("rev-parse", "HEAD")
		for _, name := range c.files {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		git("add", "-A")
		git("commit", "-q", "--allow-empty", "-m", "change")
		if got, err := committed(t.Context(), dir, before); err != nil || !strings.HasSuffix(got, c.want) {
			t.Errorf("%q, %v: want %s", got, err, c.want)
		}
	}
}

func projectLayouts(t *testing.T, run func(*testing.T, string)) {
	t.Helper()
	t.Run("root", func(t *testing.T) { run(t, filepath.Join(t.TempDir(), "app")) })
	t.Run("subfolder", func(t *testing.T) { dir, check := monorepo(t); run(t, dir); check() })
}

func monorepo(t *testing.T) (string, func()) {
	t.Helper()
	root := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		out, err := command(t.Context(), root, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("init", "-q")
	put := func(name, data string) {
		t.Helper()
		if err := write(root, name, []byte(data)); err != nil {
			t.Fatal(err)
		}
	}
	put("other/file", "original\n")
	git("add", ".")
	if err := gitCommit(t.Context(), root, "initial"); err != nil {
		t.Fatal(err)
	}
	put("other/file", "staged\n")
	git("add", ".")
	index := git("ls-files", "--stage", "--", "other")
	put("other/file", "unstaged\n")
	put("other/new", "new\n")
	dir := filepath.Join(root, "backend [go]", "api")
	if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
		t.Fatal(err)
	}
	return dir, func() {
		t.Helper()
		for name, want := range map[string]string{"file": "unstaged\n", "new": "new\n"} {
			data, err := os.ReadFile(filepath.Join(root, "other", name))
			if err != nil || string(data) != want {
				t.Fatal(name, err)
			}
		}
		if git("ls-files", "--stage", "--", "other") != index || git("log", "--format=%s", "--", "other") != "initial" {
			t.Fatal("outside index or history changed")
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal("nested repository", err)
		}
		if git("ls-files", "--", ":(literal)backend [go]/api/gobatt.toml") == "" {
			t.Fatal("missing scaffold")
		}
	}
}

func TestMonorepoChanges(t *testing.T) {
	stubCommands(t)
	dir, check := monorepo(t)
	ctx := t.Context()
	if _, err := New(ctx, dir, "example.test/api", nil); err != nil {
		t.Fatal(err)
	}
	check()
	if err := Check(ctx, dir); err != nil {
		t.Fatal(err)
	}
	for _, add := range []bool{true, false} {
		if _, err := Change(ctx, dir, "auth-password", add, false, false); err != nil {
			t.Fatal(err)
		}
		check()
	}
}

func TestMonorepoNewProtectsStagedDeletion(t *testing.T) {
	stubCommands(t)
	dir, _ := monorepo(t)
	ctx := t.Context()
	if err := os.Mkdir(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, "previous", []byte("owner")); err != nil {
		t.Fatal(err)
	}
	if _, err := command(ctx, dir, "git", "add", "."); err != nil {
		t.Fatal(err)
	}
	if err := gitCommit(ctx, dir, "old project"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "previous")); err != nil {
		t.Fatal(err)
	}
	if _, err := New(ctx, dir, "example.test/api", nil); Code(err) != 2 || !strings.Contains(err.Error(), "tracked files") {
		t.Fatal("lost unstaged deletion", err)
	}
	if _, err := command(ctx, dir, "git", "rm", "previous"); err != nil {
		t.Fatal(err)
	}
	if _, err := New(ctx, dir, "example.test/api", nil); Code(err) != 2 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "gobatt.toml")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestWorktreeCommitsSkipHooks(t *testing.T) {
	for _, relative := range []bool{false, true} {
		t.Run(fmt.Sprintf("relative=%t", relative), func(t *testing.T) {
			stubCommands(t)
			ctx := t.Context()
			dir, check := monorepo(t)
			if _, err := New(ctx, dir, "example.test/api", nil); err != nil {
				t.Fatal(err)
			}
			root := filepath.Dir(filepath.Dir(dir))
			hooks := filepath.Join(root, ".git", "hooks")
			if relative {
				hooks = filepath.Join(dir, "hooks")
				if err := os.Mkdir(hooks, 0o750); err != nil {
					t.Fatal(err)
				}
			}
			for _, hook := range []string{"post-checkout", "prepare-commit-msg"} {
				if err := os.WriteFile(filepath.Join(hooks, hook), []byte("#!/bin/sh\ntest -f other/file\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if relative {
				if _, err := command(ctx, dir, "git", "add", "hooks"); err != nil {
					t.Fatal(err)
				}
				if err := gitCommit(ctx, dir, "Install hook"); err != nil {
					t.Fatal(err)
				}
				if _, err := command(ctx, dir, "git", "config", "core.hooksPath", "backend [go]/api/hooks"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Change(ctx, dir, "blobs", true, false, false); err != nil {
				t.Fatal(err)
			}
			check()
		})
	}
}

// The gate's database is thrown away and may skip fsync. The project that new
// publishes keeps the same .env, and its database must not.
func TestPublishedDatabaseIsSafe(t *testing.T) { projectLayouts(t, exercisePublishedDatabaseIsSafe) }

func exercisePublishedDatabaseIsSafe(t *testing.T, dir string) {
	t.Helper()
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	stubCommands(t)
	bin, _, _ := strings.Cut(os.Getenv("PATH"), string(os.PathListSeparator))
	seen := filepath.Join(t.TempDir(), "gate.env")
	for name, script := range map[string]string{
		"python3": fmt.Sprintf("HOME='%s' exec '%s' \"$@\"", t.TempDir(), python),
		"docker":  fmt.Sprintf(`case "$*" in *" up -d") cp .env '%s';; esac`, seen),
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := New(t.Context(), dir, "example.test/safe", nil); err != nil {
		t.Fatal(err)
	}
	const unsafe = "\nPOSTGRES_FSYNC=off\n"
	during, err := os.ReadFile(seen)
	if err != nil || !strings.Contains(string(during), unsafe) {
		t.Fatalf("the gate's database waited for the disk: %v\n%s", err, during)
	}
	path := filepath.Join(dir, ".env")
	published, err := os.ReadFile(path)
	if err != nil || string(published) != strings.Replace(string(during), unsafe, "\n", 1) {
		t.Fatalf("published .env: %v\n%s", err, published)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("published .env mode", info, err)
	}
}
