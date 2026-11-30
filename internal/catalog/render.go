package catalog

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	slots   = regexp.MustCompile(`@@([a-z][a-z0-9]*)@@`)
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
		"tika": lock.Images["tika"], "proxy": lock.Images["tika-ingress"], "app": strconv.Quote(app), "postgres": lock.Images["postgres"],
	}
	mods := strings.Fields("github.com/alexedwards/scs/pgxstore github.com/alexedwards/scs/v2 github.com/caarlos0/env/v11 github.com/danielgtaylor/huma/v2 github.com/google/uuid github.com/gofrs/uuid/v5 github.com/jackc/pgx/v5 github.com/pressly/goose/v3 golang.org/x/time")
	names := []string{"core"}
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
		for _, folder := range []string{"files", "tests", "recipes", "migrations"} {
			prefix := ""
			switch folder {
			case "recipes":
				prefix = ".agents/skills/gobatt/recipes/" + b.Name + "/"
			case "migrations":
				prefix = "internal/db/migrations/" + b.Name + "/"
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
			value := string(data)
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
		if b.Name == "rag" {
			sections["postgres"] = lock.Images["pgvector"]
		}
	}
	if setup := sections["models"]; setup != "" {
		if slices.Contains(names, "rag") && !slices.Contains(names, "chat") {
			setup = "if options.Embedder == nil {\n" + setup + "}\n"
		}
		sections["models"] = "var models *ai.Models\n" + setup
	}
	// Optional integrations run after both constructors, in either selection order.
	if slices.Contains(names, "rag") && slices.Contains(names, "chat") {
		sections["construct"] += "chatService.Scope.Search = docs.Search\nchatService.Titles = docs.Titles\n"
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
	for _, n := range names {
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
		if bytes.Contains(data, []byte("@@")) {
			data = slots.ReplaceAllFunc(data, func(match []byte) []byte { return []byte(sections[string(match[2:len(match)-2])]) })
		}
		files[p] = bytes.ReplaceAll(data, []byte("example.com/stack"), []byte(module))
	}
	var sums strings.Builder
	for _, p := range trustedPaths {
		if _, ok := files[p]; !ok {
			continue
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(files[p]), p)
	}
	files[".guardrails/SHA256SUMS"] = []byte(sums.String())
	return files, nil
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
