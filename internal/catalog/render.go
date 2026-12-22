package catalog

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"
)

var (
	slots = regexp.MustCompile(`@@([a-z][a-z0-9]*)@@`)
	// A template marks the lines only one kind of project gets, so the gate a
	// backend runs and the gate installed alone come from the same file.
	only    = regexp.MustCompile(`(?m)^[ \t]*# gobatt:only (backend|gate)\n((?:.*\n)*?)[ \t]*# gobatt:end-only\n`)
	managed = map[string]bool{"agents": true, "env": true, "dockerfile": true, "ci": true, "required": true}
)

// Render returns the pristine file set for one installation. Base snapshots use
// these bytes independently of any modifications in a project's working tree.
func Render(module, app, id string, order []Battery) (map[string][]byte, error) {
	return RenderWidth(module, app, id, order, DefaultVectorWidth)
}

const DefaultVectorWidth = 3072

func RenderWidth(module, app, id string, order []Battery, width int) (map[string][]byte, error) {
	if width == 0 {
		width = DefaultVectorWidth
	} // Manifests written before this setting use the original width.
	if width < 1 || width > 4000 {
		return nil, errors.New("embedding dimensions must be between 1 and 4000")
	}
	lock, err := Lock(id)
	if err != nil {
		return nil, err
	}
	source, err := releaseFiles(id)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	if err := collect(source, files, "core", ""); err != nil {
		return nil, err
	}
	sections := map[string]string{
		"dimensions": strconv.Itoa(width), "toolkit": Module, "version": lock.Toolkit, "lockset": lock.ID, "toolchain": lock.Go,
		"lint": lock.Modules["github.com/golangci/golangci-lint/v2"], "sqlc": lock.Modules["github.com/sqlc-dev/sqlc"], "vuln": lock.Modules["golang.org/x/vuln"], "nilaway": lock.Modules["go.uber.org/nilaway"],
		"tika": lock.Images["tika"], "proxy": lock.Images["tika-ingress"], "app": strconv.Quote(app), "postgres": lock.Images["postgres"], "pgmajor": major(lock.Postgres),
	}
	mods := strings.Fields("github.com/alexedwards/scs/pgxstore github.com/alexedwards/scs/v2 github.com/danielgtaylor/huma/v2 github.com/google/uuid github.com/jackc/pgx/v5 github.com/pressly/goose/v3 golang.org/x/time")
	// Above what other modules ask for, to clear an advisory; locksets before
	// 2026.12.17 do not pin it, and `go mod tidy` drops it where nothing imports it.
	if _, ok := lock.Modules["golang.org/x/net"]; ok {
		mods = append(mods, "golang.org/x/net")
	}
	names := []string{"core"}
	var interactions []string // apply their migrations after both owners
	entries, err := listFiles(source)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Kind == "recipe-only" {
			if err := collect(source, files, "batteries/"+entry.Name+"/recipes", ".agents/skills/gobatt/recipes/"+entry.Name+"/"); err != nil {
				return nil, err
			}
		}
	}
	var agents strings.Builder
	for _, b := range order {
		root := "batteries/" + b.Name
		names = append(names, b.Name)
		fmt.Fprintf(&agents, "# gobatt:begin %s\nRecipes: .agents/skills/gobatt/recipes/%s/\n# gobatt:end %s\n", b.Name, b.Name, b.Name)
		roots := []string{root}
		for _, peer := range b.Interacts {
			if slices.ContainsFunc(order, func(other Battery) bool { return other.Name == peer }) {
				roots = append(roots, root+"/with/"+peer)
			}
		}
		partsByKey := map[string]string{}
		for _, root := range roots {
			for _, folder := range []string{"files", "tests", "recipes", "migrations"} {
				prefix := ""
				switch folder {
				case "recipes":
					prefix = ".agents/skills/gobatt/recipes/" + b.Name + "/"
				case "migrations":
					owner := b.Name
					if root != roots[0] {
						owner += "_" + path.Base(root)
						interactions = append(interactions, owner)
					}
					prefix = "internal/db/migrations/" + owner + "/"
				}
				if err := collect(source, files, root+"/"+folder, prefix); err != nil {
					return nil, err
				}
			}
			parts, err := fs.Glob(source, root+"/sections/*")
			if err != nil {
				return nil, err
			}
			for _, p := range parts {
				data, err := fs.ReadFile(source, p)
				if err != nil {
					return nil, err
				}
				key := path.Base(p)
				partsByKey[key] += string(data)
			}
		}
		for key, value := range partsByKey {
			if key == "modules" {
				mods = append(mods, strings.Fields(value)...)
				continue
			}
			if managed[key] {
				value = "# gobatt:begin " + b.Name + "\n" + value + "# gobatt:end " + b.Name + "\n"
			}
			sections[key] += value
		}
		if _, ok := files["compose.d/"+b.Name+".yaml"]; ok {
			if sections["includes"] == "" {
				sections["includes"] = "include:\n"
			}
			sections["includes"] += "  - compose.d/" + b.Name + ".yaml\n"
		}
		if b.Name == "vector" {
			sections["postgres"] = lock.Images["pgvector"]
		}
	}
	if setup := sections["models"]; setup != "" {
		sections["models"] = "var models *ai.Models\n" + setup
	}
	sections["agents"] += agents.String()
	for _, key := range []string{"imports", "dbimports"} {
		lines := strings.Split(strings.TrimSpace(sections[key]), "\n")
		slices.Sort(lines)
		sections[key] = strings.Join(slices.Compact(lines), "\n")
	}
	slices.Sort(mods)
	for _, m := range slices.Compact(mods) {
		pin, ok := lock.Modules[m]
		if !ok {
			return nil, fmt.Errorf("lockset missing %s", m)
		}
		sections["modules"] += m + " " + pin + "\n"
	}
	for _, n := range slices.Concat(names, interactions) {
		for _, p := range []string{"migrations", "queries"} {
			dir := "internal/db/" + p + "/" + n
			if !slices.ContainsFunc(slices.Collect(maps.Keys(files)), func(f string) bool { return strings.HasPrefix(f, dir+"/") }) {
				continue
			}
			if p == "migrations" {
				sections["migrationdirs"] += strconv.Quote(n) + ","
				sections["schemas"] += "      - " + dir + "\n"
			} else {
				sections["queries"] += "      - " + dir + "\n"
			}
		}
	}
	overlays := map[string][]byte{}
	if err := collect(Files, overlays, "locksets/"+id+"/overlays", ""); err != nil {
		return nil, err
	}
	for p, data := range overlays {
		if _, installed := files[p]; installed {
			files[p] = data
		}
	}
	for p, data := range files {
		files[p] = bytes.ReplaceAll(fill(data, "backend", sections), []byte("example.com/stack"), []byte(module))
	}
	// Releases before 2026.12.24 shipped this file unformatted; a merge base is what they shipped.
	if semver.Compare("v"+id, "v2026.12.24") >= 0 {
		const server = "cmd/server/batteries_gen.go"
		files[server], err = format.Source(files[server])
		if err != nil {
			return nil, fmt.Errorf("format %s: %w", server, err)
		}
	}
	files[".guardrails/SHA256SUMS"] = checksums(files)
	return files, nil
}

// GateKind is the manifest kind of a project that has the gate and nothing else.
const GateKind = "gate"

// gatePaths are the core files that make the quality gate of any Go module.
// A release that lacks one of them renders without it, so the set may change.
var gatePaths = []string{".golangci.yml", ".guardrails/golangci.yml", "scripts/check.sh", "scripts/gate-check.sh", "scripts/gate-env.py", "scripts/gate-report.py", "scripts/test-policy.py", "scripts/vuln.sh"}

// RenderGate returns the gate alone: the lint config and the scripts a backend
// runs, without the steps that need its database, generated code and server.
func RenderGate(id string) (map[string][]byte, error) {
	lock, err := Lock(id)
	if err != nil {
		return nil, err
	}
	source, err := releaseFiles(id)
	if err != nil {
		return nil, err
	}
	sections := map[string]string{"nilaway": lock.Modules["go.uber.org/nilaway"]}
	files := map[string][]byte{}
	for _, p := range gatePaths {
		data, err := fs.ReadFile(source, "core/"+p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		files[p] = fill(data, GateKind, sections)
	}
	// Releases before the gate could be installed alone have no marked lines.
	if script := files["scripts/gate-check.sh"]; script == nil || bytes.Contains(script, []byte("docker compose")) {
		return nil, fmt.Errorf("lockset %s cannot install the gate alone", id)
	}
	files[".guardrails/SHA256SUMS"] = checksums(files)
	return files, nil
}

// fill keeps the lines marked for kind, drops the other kind's and fills the slots.
func fill(data []byte, kind string, sections map[string]string) []byte {
	if bytes.Contains(data, []byte("# gobatt:only ")) {
		data = only.ReplaceAllFunc(data, func(block []byte) []byte {
			parts := only.FindSubmatch(block)
			if string(parts[1]) != kind {
				return nil
			}
			return parts[2]
		})
	}
	if bytes.Contains(data, []byte("@@")) {
		data = slots.ReplaceAllFunc(data, func(match []byte) []byte { return []byte(sections[string(match[2:len(match)-2])]) })
	}
	return data
}

func checksums(files map[string][]byte) []byte {
	var sums strings.Builder
	for _, p := range trustedPaths {
		if _, ok := files[p]; !ok {
			continue
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(files[p]), p)
	}
	return []byte(sums.String())
}

var trustedPaths = []string{".golangci.yml", ".guardrails/golangci.yml", ".guardrails/e2e-required.txt", "scripts/check.sh", "scripts/gate-check.sh", "scripts/gate-env.py", "scripts/gate-report.py", "scripts/gen.sh", "scripts/generated-drift.sh", "scripts/test-policy.py", "scripts/e2e.sh", "scripts/local-services.py", "scripts/vuln.sh"}

func collect(source fs.FS, dest map[string][]byte, root, prefix string) error {
	if _, err := fs.Stat(source, root); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	return fs.WalkDir(source, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		name := prefix + strings.TrimSuffix(strings.TrimPrefix(p, root+"/"), ".tmpl")
		if _, ok := dest[name]; ok {
			return fmt.Errorf("duplicate template path: %s", name)
		}
		data, err := fs.ReadFile(source, p)
		if err != nil {
			return err
		}
		dest[name] = data
		return nil
	})
}

// major names the local data volume: an image of one major version refuses to
// start on the data of another, so each gets a volume of its own.
func major(version string) string {
	m, _, _ := strings.Cut(version, ".")
	return m
}
