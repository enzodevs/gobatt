package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"go/version"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/enzodevs/gobatt/internal/catalog"
	"golang.org/x/mod/semver"
)

func pristine(ctx context.Context, dir string, m Manifest) (map[string][]byte, error) {
	order, err := ordered(m)
	if err != nil {
		return nil, err
	}
	files, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return nil, err
	}
	for p, data := range files {
		if e := write(dir, p, data); e != nil {
			return nil, e
		}
	}
	if err := generate(ctx, dir); err != nil {
		return nil, err
	}
	for p := range files {
		data, e := fs.ReadFile(os.DirFS(dir), p)
		if e != nil {
			return nil, e
		}
		files[p] = data
	}
	return files, nil
}

func snapshot(dir string) (map[string][]byte, error) {
	result := map[string][]byte{}
	root := os.DirFS(filepath.Join(dir, ".gobatt", "base"))
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("invalid pristine file %s", p)
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		result[p] = data
		return nil
	})
	return result, err
}

func removeFile(dir, p string) (err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if e := root.Remove(p); e != nil && !errors.Is(e, fs.ErrNotExist) {
		return e
	}
	return nil
}

var managedBlock = regexp.MustCompile(`(?m)^# gobatt:begin ([a-z0-9-]+)\n(?:[^\n]*\n)*?# gobatt:end ([a-z0-9-]+)\n`)

// If only battery blocks changed upstream, preserve the owner's surrounding
// text byte for byte. Edits inside a changed block still use the three-way merge.
func mergeBlocks(base, local, incoming []byte) ([]byte, bool) {
	old := managedBlock.FindAllSubmatch(base, -1)
	if len(old) == 0 || !bytes.Equal(managedBlock.ReplaceAll(base, nil), managedBlock.ReplaceAll(incoming, nil)) {
		return nil, false
	}
	blocks := map[string][]byte{}
	next := managedBlock.FindAllSubmatch(incoming, -1)
	for _, b := range next {
		if !bytes.Equal(b[1], b[2]) || blocks[string(b[1])] != nil {
			return nil, false
		}
		blocks[string(b[1])] = b[0]
	}
	result := bytes.Clone(local)
	for _, b := range old {
		name := string(b[1])
		if !bytes.Equal(b[1], b[2]) {
			return nil, false
		}
		replacement := blocks[name]
		delete(blocks, name)
		if bytes.Equal(b[0], replacement) {
			continue
		}
		if bytes.Count(result, b[0]) != 1 {
			return nil, false
		}
		result = bytes.Replace(result, b[0], replacement, 1)
	}
	for _, b := range next {
		if blocks[string(b[1])] == nil {
			continue
		}
		if bytes.Contains(result, append([]byte("# gobatt:begin "), b[1]...)) {
			return nil, false
		}
		if len(result) > 0 && result[len(result)-1] != '\n' {
			result = append(result, '\n')
		}
		result = append(result, b[0]...)
	}
	return result, true
}

func merge(ctx context.Context, p string, base, local, next []byte) (merged []byte, conflicts bool, err error) {
	if bytes.Equal(local, base) || bytes.Equal(local, next) {
		return next, false, nil
	}
	if bytes.Equal(next, base) {
		return local, false, nil
	}
	if bytes.IndexByte(base, 0) >= 0 || bytes.IndexByte(local, 0) >= 0 || bytes.IndexByte(next, 0) >= 0 {
		return local, true, nil
	}
	if merged, ok := mergeBlocks(base, local, next); ok {
		return merged, false, nil
	}
	temp, err := os.MkdirTemp("", "gobatt-merge-")
	if err != nil {
		return nil, false, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	for name, data := range map[string][]byte{"base": base, "local": local, "incoming": next} {
		if err := write(temp, name, data); err != nil {
			return nil, false, err
		}
	}
	cmd := exec.CommandContext(ctx, "git", "merge-file", "-p", "-L", p, "-L", "pristine base", "-L", "gobatt release", "local", "base", "incoming") //nolint:gosec // The file label is data supplied to a fixed git merge-file command.
	cmd.Dir = temp
	out, err := cmd.Output()
	if err == nil {
		return out, false, nil
	}
	if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() > 0 && cmd.ProcessState.ExitCode() <= 127 && bytes.Contains(out, []byte("<<<<<<<")) {
		return out, true, nil
	}
	return nil, false, fmt.Errorf("merge %s: %w", p, err)
}

func reconcile(ctx context.Context, dir string, next map[string][]byte) ([]string, error) {
	return reconcileFiles(ctx, dir, next, true)
}

// The web source tree is starter code, including the route tree derived from product routes.
func productSource(p string) bool { return strings.HasPrefix(p, "web/src/") }

func reconcileFiles(ctx context.Context, dir string, next map[string][]byte, retainMigrations bool) ([]string, error) {
	base, err := snapshot(dir)
	if err != nil {
		return nil, err
	}
	var conflicts []string
	for _, p := range slices.Sorted(maps.Keys(base)) {
		if _, ok := next[p]; ok {
			continue
		}
		if !retainMigrations || !strings.HasPrefix(p, "internal/db/migrations/") {
			local, e := fs.ReadFile(os.DirFS(dir), p)
			switch {
			case errors.Is(e, fs.ErrNotExist):
			case e != nil:
				return nil, e
			case !bytes.Equal(local, base[p]):
				if !productSource(p) {
					conflicts = append(conflicts, p)
				}
			default:
				if err := removeFile(dir, p); err != nil {
					return nil, err
				}
			}
		}
		if err := removeFile(dir, ".gobatt/base/"+p); err != nil {
			return nil, err
		}
	}
	for _, p := range slices.Sorted(maps.Keys(next)) {
		incoming := next[p]
		local, err := fs.ReadFile(os.DirFS(dir), p)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if p == "cmd/server/app.go" {
			if errors.Is(err, fs.ErrNotExist) {
				if err := write(dir, p, incoming); err != nil {
					return nil, err
				}
			}
			continue
		}
		prior, owned := base[p]
		if owned && productSource(p) && (err != nil || !bytes.Equal(local, prior)) {
			// Advance the installation snapshot without reviving or merging a customized starter.
			if err := write(dir, ".gobatt/base/"+p, incoming); err != nil {
				return nil, err
			}
			continue
		}
		if !owned && err == nil && (productSource(p) || p == ".dockerignore") {
			// The product wrote this file before a release shipped one: its own stays, and the starter goes to the snapshot.
			if err := write(dir, ".gobatt/base/"+p, incoming); err != nil {
				return nil, err
			}
			continue
		}
		if !owned && err == nil && !bytes.Equal(local, incoming) {
			return nil, pre(fmt.Errorf("existing file would be overwritten: %s", p))
		}
		if owned && err != nil && !bytes.Equal(prior, incoming) {
			conflicts = append(conflicts, p)
		}
		if p == "go.mod" && err == nil {
			if err := addPins(dir, incoming); err != nil {
				return nil, err
			}
		} else if p != "go.sum" && (!owned || !errors.Is(err, fs.ErrNotExist)) {
			merged, conflict, e := merge(ctx, p, prior, local, incoming)
			if e != nil {
				return nil, e
			}
			if conflict {
				conflicts = append(conflicts, p)
			}
			if !bytes.Equal(local, merged) {
				if e := write(dir, p, merged); e != nil {
					return nil, e
				}
			}
		}
		if err := write(dir, ".gobatt/base/"+p, incoming); err != nil {
			return nil, err
		}
	}
	return conflicts, nil
}

func addPins(dir string, data []byte) error {
	local, err := readMod(dir, "go.mod")
	if err != nil {
		return err
	}
	next, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return err
	}
	versions := map[string]string{}
	for _, r := range local.Require {
		versions[r.Mod.Path] = r.Mod.Version
	}
	for _, r := range next.Require {
		if semver.Compare(versions[r.Mod.Path], r.Mod.Version) < 0 {
			if e := local.AddRequire(r.Mod.Path, r.Mod.Version); e != nil {
				return e
			}
		}
	}
	if next.Go != nil && (local.Go == nil || version.Compare("go"+local.Go.Version, "go"+next.Go.Version) < 0) {
		if e := local.AddGoStmt(next.Go.Version); e != nil {
			return e
		}
	}
	out, err := local.Format()
	if err != nil {
		return err
	}
	return write(dir, "go.mod", out)
}

func dependents(ctx context.Context, dir, name string, m Manifest, remaining []catalog.Battery) error {
	prev, err := ordered(m)
	if err != nil {
		return err
	}
	old, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, prev, m.EmbeddingDimensions)
	if err != nil {
		return err
	}
	next, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, remaining, m.EmbeddingDimensions)
	if err != nil {
		return err
	}
	gone := map[string]bool{}
	for p := range old {
		if strings.HasSuffix(p, ".go") && next[p] == nil {
			gone[path.Dir(p)] = true
		}
	}
	for p := range next {
		delete(gone, path.Dir(p))
	}
	paths, err := command(ctx, dir, "git", "ls-files", "--", "*.go")
	if err != nil {
		return err
	}
	var users []string
	for f := range strings.SplitSeq(paths, "\n") {
		if f == "" || strings.HasPrefix(f, ".gobatt/") || f == "cmd/server/batteries_gen.go" || (old[f] != nil && next[f] == nil) {
			continue
		}
		data, err := fs.ReadFile(os.DirFS(dir), f)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), f, data, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			p, e := strconv.Unquote(imp.Path.Value)
			if e != nil {
				return e
			}
			if gone[strings.TrimPrefix(p, m.Module+"/")] {
				users = append(users, f)
				break
			}
		}
	}
	if len(users) > 0 {
		return pre(fmt.Errorf("%s imported by %s", name, strings.Join(users, ", ")))
	}
	return nil
}

func updateSelection(ctx context.Context, dir, name string, adding, force bool, m *Manifest) error {
	entries, err := catalog.ListFor(m.Lockset)
	if err != nil {
		return err
	}
	if adding {
		order, e := catalog.Resolve(entries, append(slices.Clone(m.Installed), name))
		if e != nil {
			return pre(e)
		}
		m.Installed = nil
		for _, b := range order {
			m.Installed = append(m.Installed, b.Name)
			m.Removed = slices.DeleteFunc(m.Removed, func(s string) bool { return s == b.Name })
		}
		if force {
			m.Exceptions = append(m.Exceptions, "force-red: add "+name)
		}
		return nil
	}
	if !slices.Contains(m.Installed, name) {
		return pre(fmt.Errorf("%s is not installed", name))
	}
	names := slices.DeleteFunc(slices.Clone(m.Installed), func(s string) bool { return s == name })
	order, err := catalog.Resolve(entries, names)
	if err != nil {
		return err
	}
	for _, b := range order {
		if slices.Contains(b.Requires, name) {
			return pre(fmt.Errorf("%s required by %s", name, b.Name))
		}
	}
	if err := dependents(ctx, dir, name, *m, order); err != nil {
		return err
	}
	m.Installed = names
	m.Removed = append(m.Removed, name)
	return nil
}

func mutationLock(ctx context.Context, dir string) (*os.File, error) {
	root, err := command(ctx, dir, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return nil, err
	}
	gitRoot, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	f, err := gitRoot.OpenFile("gobatt.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if e := gitRoot.Close(); e != nil {
		if f != nil {
			return nil, errors.Join(err, e, f.Close())
		}
		return nil, errors.Join(err, e)
	}
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return f, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, errors.Join(err, f.Close())
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), f.Close())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func isolated(ctx context.Context, dir, before string, fn func(string, string) error) (err error) {
	head, err := prepareChange(ctx, dir, before, fn)
	if err != nil {
		return err
	}
	now, err := clean(ctx, dir)
	if err != nil {
		return err
	}
	if before != now {
		return pre(errors.New("HEAD changed during operation"))
	}
	_, err = command(ctx, dir, "git", "merge", "--ff-only", head)
	return err
}

func prepareChange(ctx context.Context, dir, before string, fn func(string, string) error) (head string, err error) {
	temp, err := os.MkdirTemp("", "gobatt-change-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	stage := filepath.Join(temp, "project")
	if _, err := command(ctx, dir, "git", "worktree", "add", "-q", "--detach", stage, before); err != nil {
		return "", err
	}
	defer func() {
		cleanup := context.WithoutCancel(ctx)
		_, e := command(cleanup, dir, "git", "worktree", "remove", "--force", stage)
		err = errors.Join(err, e)
	}()
	if err := fn(stage, temp); err != nil {
		return "", err
	}
	return clean(ctx, stage)
}

func setupTest(ctx context.Context, dir string) error {
	if _, err := command(ctx, dir, "pnpm", "--dir", "tools/schema", "install", "--frozen-lockfile"); err != nil {
		return err
	}
	return installBatteryPackages(ctx, dir)
}

func Change(ctx context.Context, dir, name string, adding, force, drop bool) (summary string, err error) {
	lock, err := mutationLock(ctx, dir)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	if _, e := pending(ctx, dir); e == nil {
		return "", pre(errors.New("upgrade pending"))
	} else if !errors.Is(e, fs.ErrNotExist) {
		return "", e
	}
	head, err := clean(ctx, dir)
	if err != nil {
		return "", err
	}
	m, err := manifestAt(ctx, dir, head)
	if err != nil {
		return "", err
	}
	if adding && slices.Contains(m.Installed, name) {
		return name + " is installed", nil
	}
	if err := integrity(dir, m); err != nil {
		return "", err
	}

	if err := updateSelection(ctx, dir, name, adding, force, &m); err != nil {
		return "", err
	}
	order, err := ordered(m)
	if err != nil {
		return "", err
	}
	if err := offlineReady(ctx, m.Lockset, order); err != nil {
		return "", pre(err)
	}
	msg := "Remove " + name
	if adding {
		msg = "Add " + name
	}
	err = isolated(ctx, dir, head, func(stage, temp string) error {
		if adding && !force {
			phase(ctx, "Checking the installed project")
			if err := setupTest(ctx, stage); err != nil {
				return err
			}
			if err := withServices(ctx, stage, func() error { return gate(ctx, stage) }); err != nil {
				return err
			}
			if err := removeFile(stage, ".env"); err != nil {
				return err
			}
		}
		phase(ctx, "Generating battery changes")
		fresh := filepath.Join(temp, "pristine")
		if err := os.Mkdir(fresh, 0o750); err != nil {
			return err
		}
		next, err := pristine(ctx, fresh, m)
		if err != nil {
			return err
		}
		conflicts, err := reconcile(ctx, stage, next)
		if err != nil {
			return err
		}
		if len(conflicts) > 0 {
			return fmt.Errorf("managed file conflict: %s", strings.Join(conflicts, ", "))
		}
		if drop {
			if err := downReview(stage, name); err != nil {
				return err
			}
		}
		if err := regenerate(ctx, stage); err != nil {
			return err
		}
		if err := setupTest(ctx, stage); err != nil {
			return err
		}
		if err := saveDrift(stage, m); err != nil {
			return err
		}
		phase(ctx, "Running candidate gate")
		if err := withServices(ctx, stage, func() error { return Check(ctx, stage) }); err != nil {
			return err
		}
		if _, err := command(ctx, stage, "git", "add", "-A"); err != nil {
			return err
		}
		if err := verifyStaged(ctx, stage, next); err != nil {
			return err
		}
		phase(ctx, "Publishing battery changes")
		return gitCommit(ctx, stage, msg)
	})
	if err != nil {
		return "", err
	}
	return committed(ctx, dir, head)
}

// Check the paths that generation and the gate actually consumed. Git add -A
// quietly skips an untracked file matched by a project or global ignore rule.
func verifyStaged(ctx context.Context, dir string, incoming map[string][]byte) error {
	list, err := command(ctx, dir, "git", "ls-files", "--cached", "-z")
	if err != nil {
		return err
	}
	tracked := map[string]bool{}
	for p := range strings.SplitSeq(list, "\x00") {
		tracked[p] = true
	}
	required := []string{"gobatt.toml"}
	for p := range incoming {
		required = append(required, p, ".gobatt/base/"+p)
	}
	for _, pattern := range []string{"internal/db/sqlc/*.go", "api/*"} {
		paths, err := fs.Glob(os.DirFS(dir), pattern)
		if err != nil {
			return err
		}
		required = append(required, paths...)
	}
	slices.Sort(required)
	for _, p := range required {
		if tracked[p] {
			continue
		}
		_, err := fs.Stat(os.DirFS(dir), p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		return pre(fmt.Errorf("tested file missing from Git index (check ignore rules): %s", p))
	}
	return nil
}

func regenerate(ctx context.Context, dir string) error {
	// sqlc leaves old generated files when a query directory disappears. Only
	// remove tracked outputs with the generator's own header.
	list, err := command(ctx, dir, "git", "ls-files", "internal/db/sqlc/*.go")
	if err != nil {
		return err
	}
	for p := range strings.SplitSeq(list, "\n") {
		if p == "" {
			continue
		}
		data, err := fs.ReadFile(os.DirFS(dir), p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if bytes.HasPrefix(data, []byte("// Code generated by sqlc.")) {
			if err := removeFile(dir, p); err != nil {
				return err
			}
		}
	}
	// Pristine templates are formatted during generation. In an existing project
	// keep the adopter's composition hook outside both formatter passes.
	serverFiles, err := fs.Glob(os.DirFS(dir), "cmd/server/*.go")
	if err != nil {
		return err
	}
	formatPaths := []string{"internal", "tests", "cmd/migrate"}
	for _, p := range serverFiles {
		if p != "cmd/server/app.go" {
			formatPaths = append(formatPaths, p)
		}
	}
	return generate(ctx, dir, formatPaths...)
}

func downReview(dir, name string) error {
	entries, err := fs.Glob(os.DirFS(dir), "internal/db/migrations/"+name+"/*.sql")
	if err != nil {
		return err
	}
	slices.Reverse(entries)
	var s strings.Builder
	s.WriteString("-- Review only. Run manually after backing up dependent data.\nBEGIN;\n")
	for _, p := range entries {
		data, err := fs.ReadFile(os.DirFS(dir), p)
		if err != nil {
			return err
		}
		if _, down, ok := strings.Cut(string(data), "-- +goose Down"); ok {
			s.WriteString(down)
		}
	}
	s.WriteString("\nCOMMIT;\n")
	return write(dir, ".gobatt/review/"+name+"-down.sql", []byte(s.String()))
}
