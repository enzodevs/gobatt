package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/enzodevs/gobatt/internal/catalog"
	"github.com/pelletier/go-toml/v2"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

func load(dir string) (Manifest, error) {
	data, err := fs.ReadFile(os.DirFS(dir), "gobatt.toml")
	if err != nil {
		return Manifest{}, pre(err)
	}
	return parseManifest(data)
}

func manifestAt(ctx context.Context, dir, head string) (Manifest, error) {
	data, err := command(ctx, dir, "git", "show", head+":gobatt.toml")
	if err != nil {
		return Manifest{}, pre(err)
	}
	return parseManifest([]byte(data))
}

func parseManifest(data []byte) (Manifest, error) {
	var m Manifest
	if err := toml.Unmarshal(data, &m); err != nil {
		return m, pre(err)
	}
	if !semver.IsValid("v"+m.Version) || semver.Compare("v"+m.Version, "v"+catalog.Version) > 0 {
		return m, pre(fmt.Errorf("project needs gobatt %s; install with go install %s/cmd/gobatt@latest", m.Version, catalog.Module))
	}
	if _, err := catalog.Lock(m.Lockset); err != nil {
		return m, pre(err)
	}
	return m, nil
}

func ordered(m Manifest) ([]catalog.Battery, error) {
	entries, err := catalog.ListFor(m.Lockset)
	if err != nil {
		return nil, err
	}
	return catalog.Resolve(entries, m.Installed)
}

func integrity(dir string, m Manifest) error {
	order, err := ordered(m)
	if err != nil {
		return pre(err)
	}
	inventory := make(map[string]string)
	for _, name := range m.Installed {
		if inventory[name] != "" {
			return pre(fmt.Errorf("duplicate installed battery: %s", name))
		}
		inventory[name] = "installed"
	}
	for _, b := range order {
		if inventory[b.Name] != "installed" {
			return pre(fmt.Errorf("missing installed dependency: %s", b.Name))
		}
	}
	for _, name := range m.Removed {
		if status := inventory[name]; status != "" {
			return pre(fmt.Errorf("removed battery %s already listed as %s", name, status))
		}
		inventory[name] = "removed"
	}
	files, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(files[".guardrails/SHA256SUMS"])), "\n") {
		hash, path, found := strings.Cut(line, "  ")
		if !found {
			return errors.New("bad embedded checksum")
		}
		data, err := fs.ReadFile(os.DirFS(dir), path)
		if err != nil {
			return err
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != hash {
			return &Error{Code: 3, Err: fmt.Errorf("trusted gate file changed: %s", path)}
		}
	}
	recorded, err := fs.ReadFile(os.DirFS(dir), ".guardrails/SHA256SUMS")
	if err != nil {
		return err
	}
	if string(recorded) != string(files[".guardrails/SHA256SUMS"]) {
		return &Error{Code: 3, Err: errors.New("trusted gate checksum inventory changed")}
	}
	return schemaOwnership(dir, m, files)
}

func schemaOwnership(dir string, m Manifest, shipped map[string][]byte) error {
	retained, err := catalog.RetainedMigrations(m.Lockset, m.Removed)
	if err != nil {
		return err
	}
	for _, kind := range []string{"migrations", "queries"} {
		root := "internal/db/" + kind
		app := root + "/app"
		err := fs.WalkDir(os.DirFS(dir), root, func(p string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if p == app {
					return fs.SkipDir
				}
				return nil
			}
			if _, ok := shipped[p]; ok || slices.Contains(retained, p) || path.Dir(p) == root && entry.Type().IsRegular() {
				return nil
			}
			return &Error{Code: 3, Err: fmt.Errorf("unrecognized file in gobatt-owned schema: %s; place product SQL in %s/", p, app)}
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func drift(dir string, m Manifest) ([]string, error) {
	current, err := readMod(dir, "go.mod")
	if err != nil {
		return nil, err
	}
	base, err := readMod(dir, ".gobatt/base/go.mod")
	if err != nil {
		return nil, err
	}
	lock, err := catalog.Lock(m.Lockset)
	if err != nil {
		return nil, err
	}
	expected := map[string]string{}
	for _, r := range base.Require {
		expected[r.Mod.Path] = r.Mod.Version
	}
	var diffs []string
	for _, r := range current.Require {
		v, ok := expected[r.Mod.Path]
		if locked, exists := lock.Modules[r.Mod.Path]; exists {
			v = locked
		}
		if !ok && !r.Indirect || v != "" && semver.Compare(r.Mod.Version, v) != 0 {
			diffs = append(diffs, fmt.Sprintf("untested drift: %s %s (base %s)", r.Mod.Path, r.Mod.Version, v))
		}
	}
	for _, r := range current.Replace {
		diffs = append(diffs, fmt.Sprintf("untested drift: replace %s with %s %s", r.Old.Path, r.New.Path, r.New.Version))
	}
	slices.Sort(diffs)
	return diffs, nil
}

func saveDrift(dir string, m Manifest) error {
	diffs, err := drift(dir, m)
	if err != nil {
		return err
	}
	m.Drift = diffs
	return saveManifest(dir, m)
}

func readMod(dir, path string) (*modfile.File, error) {
	data, err := fs.ReadFile(os.DirFS(dir), path)
	if err != nil {
		return nil, err
	}
	return modfile.Parse(path, data, nil)
}

// Compare scaffold-owned files to their formatted installation snapshots.
func fileModifications(dir string, files map[string][]byte) ([]string, error) {
	root := os.DirFS(dir)
	var changes []string
	for _, p := range slices.Sorted(maps.Keys(files)) {
		local, err := fs.ReadFile(root, p)
		if err != nil {
			return nil, fmt.Errorf("manifest file missing: %s: %w", p, err)
		}
		// The hook belongs to the adopter. Module drift has its own diagnostic.
		if p == "cmd/server/app.go" || p == "go.mod" || p == "go.sum" {
			continue
		}
		base, err := fs.ReadFile(root, ".gobatt/base/"+p)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(base, local) {
			changes = append(changes, "local modification: "+p)
		}
	}
	return changes, nil
}

func boundedFindings(lines []string, label string) []string {
	const limit = 5
	if len(lines) <= limit {
		return lines
	}
	return append(lines[:limit:limit], fmt.Sprintf("… %d more %s", len(lines)-limit, label))
}

func Doctor(ctx context.Context, dir string) (string, error) {
	m, err := load(dir)
	if err != nil {
		return "", err
	}
	l, err := catalog.Lock(m.Lockset)
	if err != nil {
		return "", err
	}
	g, err := command(ctx, dir, "go", "env", "GOVERSION")
	if err != nil {
		return "", pre(err)
	}
	mod, err := readMod(dir, "go.mod")
	if err != nil {
		return "", pre(err)
	}
	if g != "go"+l.Go || mod.Go == nil || mod.Go.Version != l.Go {
		return "", pre(fmt.Errorf("toolchain mismatch: expected go%s, selected %s; check go.mod and GOTOOLCHAIN", l.Go, g))
	}
	if err := prerequisites(ctx); err != nil {
		return "", pre(err)
	}
	if err := integrity(dir, m); err != nil {
		return "", err
	}
	order, err := ordered(m)
	if err != nil {
		return "", err
	}
	files, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return "", err
	}
	changes, err := fileModifications(dir, files)
	if err != nil {
		return "", err
	}
	diffs, err := drift(dir, m)
	if err != nil {
		return "", err
	}
	// govulncheck runs Go subprocesses. Use the toolchain selected by this
	// project's go.mod even when the host go executable is an older launcher.
	goRoot, err := command(ctx, dir, "go", "env", "GOROOT")
	if err != nil {
		return "", pre(err)
	}
	toolPath := filepath.Join(goRoot, "bin") + string(os.PathListSeparator) + os.Getenv("PATH")
	if _, err = command(ctx, dir, "env", "PATH="+toolPath, "scripts/vuln.sh"); err != nil {
		return "", &Error{Code: 3, Err: err}
	}
	if mod.Module == nil || mod.Module.Mod.Path != m.Module {
		return "", pre(errors.New("manifest module disagrees with go.mod"))
	}
	date, err := time.Parse("2006.01", strings.Join(strings.Split(m.Lockset, ".")[:2], "."))
	if err != nil {
		return "", err
	}
	summary := fmt.Sprintf("go%s · lockset %s (%d days from release month) · gate integrity verified · no called vulnerabilities", l.Go, m.Lockset, int(time.Since(date).Hours()/24))
	names := slices.Clone(m.Installed)
	slices.Sort(names)
	label := "combination outside the published acceptance matrix"
	for _, row := range l.Matrix {
		if slices.Equal(row, names) {
			label = "combination verified by the published acceptance matrix"
			break
		}
	}
	lines := append([]string{summary, label}, boundedFindings(diffs, "untested dependencies")...)
	return strings.Join(append(lines, boundedFindings(changes, "local modifications")...), "\n"), nil
}

func CheckCommand(ctx context.Context, dir string) error {
	phase(ctx, "Checking gate integrity and running tests")
	return Check(ctx, dir)
}

func Check(ctx context.Context, dir string) error {
	m, err := load(dir)
	if err != nil {
		return err
	}
	if err := integrity(dir, m); err != nil {
		return err
	}
	return gate(ctx, dir)
}

// Installed returns the batteries recorded in the project's gobatt.toml.
func Installed(dir string) ([]string, error) {
	m, err := load(dir)
	return m.Installed, err
}

// Prefetch warms the caches that offline new, add and check need for one battery selection.
func Prefetch(ctx context.Context, names []string) (err error) {
	l, err := catalog.Lock(catalog.Current)
	if err != nil {
		return err
	}
	entries, err := catalog.List()
	if err != nil {
		return err
	}
	order, err := catalog.Resolve(entries, names)
	if err != nil {
		return pre(err)
	}
	dir, err := os.MkdirTemp("", "gobatt-prefetch-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	for _, m := range slices.Sorted(maps.Keys(l.Modules)) {
		if _, err := command(ctx, dir, "go", "mod", "download", m+"@"+l.Modules[m]); err != nil {
			return err
		}
	}
	for _, image := range slices.Sorted(maps.Values(l.Images)) {
		if _, err := command(ctx, "", "docker", "pull", image); err != nil {
			return err
		}
	}

	for _, ext := range []string{"mod", "sum"} {
		graph, err := catalog.Files.ReadFile("locksets/" + l.ID + "/graph." + ext)
		if err != nil {
			return err
		}
		if err := write(dir, "go."+ext, graph); err != nil {
			return err
		}
	}
	if _, err := command(ctx, dir, "go", "mod", "download", "all"); err != nil {
		return err
	}
	// Minimal version selection can pick older indirect modules for a subset than for the
	// union graph, so the selection's own graph is warmed as well.
	files, err := catalog.Render("example.test/prefetch", "prefetch", l.ID, order)
	if err != nil {
		return err
	}
	if err := downloadGraph(ctx, files["go.mod"], files["go.sum"]); err != nil {
		return err
	}
	for _, src := range []string{"core/tools/schema", "batteries/chat/files/tools/reducer"} {
		for _, p := range []string{"package.json", "pnpm-lock.yaml"} {
			data, e := catalog.Files.ReadFile(src + "/" + p)
			if e != nil {
				return e
			}
			if e := write(dir, p, data); e != nil {
				return e
			}
		}
		if _, err := command(ctx, dir, "pnpm", "fetch", "--frozen-lockfile"); err != nil {
			return err
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	nilaway := l.Modules["go.uber.org/nilaway"]
	binaryDir := filepath.Join(cache, "gobatt", "nilaway-"+nilaway+"-go"+l.Go)
	if err := os.MkdirAll(binaryDir, 0o750); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "env", "GOBIN="+binaryDir, "GOTOOLCHAIN=go"+l.Go, "go", "install", "go.uber.org/nilaway/cmd/nilaway@"+nilaway); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "curl", "--fail", "--silent", "--show-error", "--location", "https://vuln.go.dev/vulndb.zip", "--output", "vulndb.zip"); err != nil {
		return err
	}
	_, err = command(ctx, dir, "python3", "-m", "zipfile", "-e", "vulndb.zip", filepath.Join(cache, "gobatt", "vulndb"))
	return err
}

func clean(ctx context.Context, dir string) (string, error) {
	s, err := command(ctx, dir, "git", "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return "", pre(err)
	}
	if s != "" {
		return "", pre(errors.New("commit or stash working tree changes first"))
	}
	return command(ctx, dir, "git", "rev-parse", "HEAD")
}

func States(dir string) (map[string]string, error) {
	if _, err := fs.Stat(os.DirFS(dir), "gobatt.toml"); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	m, err := load(dir)
	if err != nil {
		return nil, err
	}
	states := map[string]string{}
	for _, n := range m.Installed {
		states[n] = "installed"
	}
	for _, n := range m.Removed {
		states[n] = "removed"
	}
	return states, nil
}
