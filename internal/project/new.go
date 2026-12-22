// Package project implements git-backed installation and project operations.
package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/enzodevs/gobatt/internal/catalog"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/module"
)

type Manifest struct {
	EmbeddingDimensions int    `toml:"embedding_dimensions,omitempty"`
	Module              string `toml:"module"`
	App                 string `toml:"app"`
	Version             string `toml:"gobatt_version"`
	Lockset             string `toml:"lockset"`
	// Kind is "gate" for a Go module that has the quality gate and no backend.
	Kind       string   `toml:"kind,omitempty"`
	Installed  []string `toml:"installed"`
	Removed    []string `toml:"removed,omitempty"`
	Drift      []string `toml:"drift,omitempty"`
	Exceptions []string `toml:"exceptions,omitempty"`
}
type Error struct {
	Code int
	Err  error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }
func pre(err error) error      { return &Error{Code: 2, Err: err} }
func Code(err error) int {
	if err == nil {
		return 0
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}
	return 1
}

func command(ctx context.Context, dir string, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // Commands and flag positions are selected by the toolkit.
	cmd.Dir = dir
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		for _, k := range []string{"COMPOSE_PROJECT_NAME=", "COMPOSE_FILE=", "GIT_DIR=", "GIT_WORK_TREE=", "GIT_INDEX_FILE=", "GIT_COMMON_DIR=", "POSTGRES_PORT=", "TIKA_PORT=", "GEMINI_API_KEY=", "GEMINI_API_KEY_FILE="} {
			if strings.HasPrefix(v, k) {
				return true
			}
		}
		return false
	})
	cmd.Env = append(cmd.Env, "GOWORK=off", "AI_FAKE=1")
	if os.Getenv("GOBATT_OFFLINE") == "1" {
		cmd.Env = append(cmd.Env, "GOPROXY=off", "npm_config_offline=true")
	}
	out, err := cmd.CombinedOutput()
	if e := record(ctx, name, args, out); e != nil {
		return "", errors.Join(err, e)
	}
	if err != nil {
		if os.Getenv("GOBATT_OFFLINE") == "1" {
			out = append(out, []byte("\nRun gobatt prefetch while online to warm the cache.")...)
		}
		return strings.TrimSpace(string(out)), fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	if slices.Contains(args, "--show-prefix") || slices.Contains(args, "-z") {
		return strings.TrimSuffix(string(out), "\n"), nil
	}
	return strings.TrimSpace(string(out)), nil
}

func write(dir, name string, data []byte) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err := root.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	mode := fs.FileMode(0o600)
	if strings.HasPrefix(name, "scripts/") && strings.HasSuffix(name, ".sh") {
		mode = 0o700
	}
	return root.WriteFile(name, data, mode)
}

func targetReady(target string) error {
	info, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("target must be an empty directory")
	}
	entries, err := os.ReadDir(target)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return errors.New("target directory is non-empty")
	}
	return nil
}

func prerequisites(ctx context.Context) error {
	for name := range strings.FieldsSeq("go git sqlc golangci-lint govulncheck docker rg jq python3 pnpm") {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("install missing prerequisite %s: %w", name, err)
		}
	}
	for _, args := range [][]string{{"docker", "version", "--format", "{{.Server.Version}}"}, {"docker", "compose", "version"}} {
		if _, err := command(ctx, "", args[0], args[1:]...); err != nil {
			return err
		}
	}
	return nil
}

func saveManifest(dir string, m Manifest) error {
	data, err := toml.Marshal(m)
	if err != nil {
		return err
	}
	return write(dir, "gobatt.toml", data)
}

func generate(ctx context.Context, dir string, formatPaths ...string) error {
	if err := installBatteryPackages(ctx, dir); err != nil {
		return err
	}
	// Batteries and the product both add pages, so the route tree is derived from the files present.
	// Without the web battery, its empty folders or the product's own pages may remain.
	_, app := fs.Stat(os.DirFS(dir), "web/package.json")
	_, routes := fs.Stat(os.DirFS(dir), "web/src/routes")
	if err := errors.Join(app, routes); err == nil {
		if _, err := pnpm(ctx, dir, "web", "run", "--if-present", "routes"); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	format := append([]string{"golangci-lint", "fmt"}, formatPaths...)
	for _, args := range [][]string{{"sqlc", "generate"}, {"go", "mod", "tidy"}, {"pnpm"}, {"scripts/gen.sh"}, format, format} {
		var err error
		if args[0] == "pnpm" {
			_, err = pnpm(ctx, dir, "tools/schema", "install", "--frozen-lockfile")
		} else {
			_, err = command(ctx, dir, args[0], args[1:]...)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// pnpm runs inside the package: there the launcher picks the release that
// package.json pins. From the project root it would run the host's default,
// which refuses a package pinned to another.
func pnpm(ctx context.Context, dir, pkg string, args ...string) (string, error) {
	return command(ctx, filepath.Join(dir, pkg), "pnpm", args...)
}

// batteryPackages are the pnpm projects a battery may install; their tests run them.
var batteryPackages = []string{"tools/reducer", "web"}

func installBatteryPackages(ctx context.Context, dir string) error {
	for _, p := range batteryPackages {
		if _, err := fs.Stat(os.DirFS(dir), p+"/package.json"); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if _, err := pnpm(ctx, dir, p, "install", "--frozen-lockfile"); err != nil {
			return err
		}
	}
	return nil
}

func gate(ctx context.Context, dir string) error {
	m, err := load(dir)
	if err != nil {
		return err
	}
	if m.Lockset == "2026.11.1" || m.Lockset == "2026.11.2" {
		err = archivedGate(ctx, dir, m)
	} else {
		_, err = command(ctx, dir, "scripts/check.sh")
	}
	if err != nil {
		return &Error{Code: 3, Err: err}
	}
	return nil
}

// Keep the recorded gate and tool pins for pre-release checkouts. The archived
// check and e2e scripts both sourced dotenv. Replace their loading step before
// execution, leaving the owner's files and the archived checksum inventory intact.
func archivedGate(ctx context.Context, dir string, m Manifest) (err error) {
	order, err := ordered(m)
	if err != nil {
		return err
	}
	files, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "gobatt-archived-gate-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	env, err := catalog.Files.ReadFile("core/scripts/gate-env.py")
	if err != nil {
		return err
	}
	if err := write(temp, "env.py", env); err != nil {
		return err
	}
	script := strings.NewReplacer(
		`cd "$(dirname "$0")/.." || exit 2`, "", // command already runs in the project.
		"set -a; source .env.example; source .env; set +a", "",
		"docker compose ", "docker compose --env-file /dev/null ",
		"if ! scripts/e2e.sh;", "if ! go test -count=1 ./tests/e2e;",
	).Replace(string(files["scripts/check.sh"]))
	if err := write(temp, "check.sh", []byte(script)); err != nil {
		return err
	}
	_, err = command(ctx, dir, "python3", "-I", filepath.Join(temp, "env.py"), "bash", filepath.Join(temp, "check.sh"))
	return err
}

// The allocator writes this header exclusively before starting Compose. On a
// failed startup it distinguishes a partially created stack from an unused name.
func serviceReserved(dir, project string) (bool, error) {
	f, err := os.OpenInRoot(dir, ".env")
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	header := "COMPOSE_PROJECT_NAME=" + project + "\n"
	data, e := io.ReadAll(io.LimitReader(f, int64(len(header))))
	return string(data) == header, errors.Join(e, f.Close())
}

// Docker bind mounts preserve host permissions. Both creation and a fresh
// Git checkout apply the caller's umask, so set the mode in the disposable
// project just before Compose starts. Never widen permissions via a symlink.
func prepareProxyMount(dir string) (err error) {
	const config = "ops/tika-proxy.cfg"
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	info, err := root.Lstat(config)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected regular proxy configuration: %s", config)
	}
	f, err := root.Open(config)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	opened, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, opened) {
		return fmt.Errorf("proxy configuration changed: %s", config)
	}
	return f.Chmod(0o644)
}

// The allocator derives its unique Compose identity from this disposable worktree.
func withServices(ctx context.Context, dir string, run func() error) (err error) {
	if _, e := os.Lstat(filepath.Join(dir, ".env")); !errors.Is(e, fs.ErrNotExist) {
		if e != nil {
			return e
		}
		return pre(errors.New("refusing to replace existing .env in disposable worktree"))
	}
	if err := prepareProxyMount(dir); err != nil {
		return err
	}
	absolute, e := filepath.EvalSymlinks(dir)
	if e != nil {
		return e
	}
	digest := sha256.Sum256([]byte(absolute))
	project := fmt.Sprintf("gobatt-%x", digest[:12])
	started := false
	defer func() {
		if !started {
			reserved, e := serviceReserved(dir, project)
			if e != nil {
				err = errors.Join(err, e)
				return
			}
			if !reserved {
				return
			}
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer cancel()
		_, e := command(cleanup, dir, "docker", "compose", "-p", project, "down", "--volumes")
		err = errors.Join(err, e)
	}()
	if _, err := command(ctx, dir, "python3", "scripts/local-services.py", "--disposable"); err != nil {
		return err
	}
	started = true
	return run()
}

func New(ctx context.Context, target, mod string, names []string) (head string, err error) {
	return NewWithWidth(ctx, target, mod, names, catalog.DefaultVectorWidth)
}

func NewWithWidth(ctx context.Context, target, mod string, names []string, width int) (head string, err error) {
	if width < 1 || width > 4000 {
		return "", pre(errors.New("embedding dimensions must be between 1 and 4000"))
	}
	if err := module.CheckPath(mod); err != nil {
		return "", pre(err)
	}
	if err := targetReady(target); err != nil {
		return "", pre(err)
	}
	entries, err := catalog.List()
	if err != nil {
		return "", err
	}
	order, err := catalog.Resolve(entries, names)
	if err != nil {
		return "", pre(err)
	}
	phase(ctx, "Checking prerequisites")
	if err := prerequisites(ctx); err != nil {
		return "", pre(err)
	}
	if err := offlineReady(ctx, catalog.Current, order); err != nil {
		return "", pre(err)
	}
	dest, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	temp, err := os.MkdirTemp(filepath.Dir(dest), ".gobatt-new-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	stage, env, err := scaffoldStage(ctx, temp, dest)
	if err != nil {
		return "", err
	}
	m := Manifest{EmbeddingDimensions: width, Module: mod, App: filepath.Base(dest), Version: catalog.Version, Lockset: catalog.Current}
	for _, b := range order {
		m.Installed = append(m.Installed, b.Name)
	}
	files, err := catalog.RenderWidth(mod, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return "", err
	}
	for path, data := range files {
		if err := write(stage, path, data); err != nil {
			return "", err
		}
	}
	// Git needs a tracked file to carry each empty product directory into clones.
	for _, kind := range []string{"migrations", "queries"} {
		if err := write(stage, "internal/db/"+kind+"/app/.gitkeep", nil); err != nil {
			return "", err
		}
	}
	if err := saveManifest(stage, m); err != nil {
		return "", err
	}
	for _, harness := range []string{".claude", ".pi", ".codex"} {
		dir := filepath.Join(stage, harness, "skills")
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return "", err
		}
		if err := os.Symlink("../../.agents/skills/gobatt", filepath.Join(dir, "gobatt")); err != nil {
			return "", err
		}
	}
	stageGit := func(args ...string) (string, error) {
		if env == nil {
			return command(ctx, stage, "git", args...)
		}
		return command(ctx, stage, "env", append(env, args...)...)
	}
	phase(ctx, "Generating project")
	if err := generate(ctx, stage); err != nil {
		return "", err
	}
	for name := range files {
		if name == "cmd/server/app.go" {
			continue
		}
		data, e := fs.ReadFile(os.DirFS(stage), name)
		if e != nil {
			return "", e
		}
		if e := write(stage, ".gobatt/base/"+name, data); e != nil {
			return "", e
		}
	}
	var paths string
	phase(ctx, "Running generated project gate")
	if err := withServices(ctx, stage, func() error {
		if _, err := stageGit("add", "."); err != nil {
			return err
		}
		if env != nil {
			list, e := stageGit("ls-files", "-z")
			if e != nil {
				return e
			}
			if e := verifyScaffold(stage, list); e != nil {
				return e
			}
			paths = list
		}
		if err := gate(ctx, stage); err != nil {
			return err
		}
		_, err := stageGit("diff", "--exit-code", "--", ".")
		return err
	}); err != nil {
		return "", err
	}
	phase(ctx, "Publishing scaffold")
	if err := keepDatabase(stage); err != nil {
		return "", err
	}
	if env == nil {
		head, err = scaffoldCommit(ctx, stage, false)
		if err != nil {
			return "", err
		}
	}
	if err := targetReady(dest); err != nil {
		return "", pre(err)
	}
	if err := syscall.Rename(stage, dest); err != nil {
		return "", err
	}
	if env != nil {
		args := append([]string{"--literal-pathspecs", "add", "--"}, strings.Split(strings.TrimSuffix(paths, "\x00"), "\x00")...)
		if _, e := command(ctx, dest, "git", args...); e != nil {
			return "", e
		}
		return scaffoldCommit(ctx, dest, true)
	}
	return head, nil
}

// keepDatabase makes the database safe again after the gate: the stage and its
// .env become the user's project, and only the gate's own data was disposable.
func keepDatabase(stage string) (err error) {
	root, err := os.OpenRoot(stage)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	data, err := root.ReadFile(".env")
	if err != nil {
		return err
	}
	return root.WriteFile(".env", bytes.ReplaceAll(data, []byte("\nPOSTGRES_FSYNC=off\n"), []byte("\n")), 0o600)
}

func scaffoldCommit(ctx context.Context, dir string, published bool) (string, error) {
	if err := gitCommit(ctx, dir, "Scaffold gated Go backend"); err != nil {
		if published {
			return "", fmt.Errorf("scaffold left in %s after commit failure; review staged files there, fix the error and run git commit --only -- .: %w", dir, err)
		}
		return "", err
	}
	return command(ctx, dir, "git", "rev-parse", "--short", "HEAD")
}

// Before the gate, every file in the fresh scaffold is ours except local
// services and package caches. Include generated files, symlinks and snapshots.
func verifyScaffold(stage, list string) error {
	tracked := map[string]bool{}
	for p := range strings.SplitSeq(list, "\x00") {
		tracked[p] = true
	}
	var missing []string
	err := fs.WalkDir(os.DirFS(stage), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || p == ".var" || p == "web/dist" {
				return fs.SkipDir
			}
			return nil
		}
		if p != ".env" && !tracked[p] {
			missing = append(missing, p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return pre(fmt.Errorf("scaffold files missing from Git index (check ignore rules): %s", strings.Join(missing, ", ")))
	}
	return nil
}
