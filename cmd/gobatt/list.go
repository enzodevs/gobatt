package main

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/enzodevs/gobatt/internal/catalog"
	"github.com/enzodevs/gobatt/internal/project"
)

type listing struct {
	Name     string   `json:"name"`
	Kind     string   `json:"kind"`
	Status   string   `json:"status"`
	Requires []string `json:"requires"`
}
type detail struct {
	catalog.Battery
	Curation string            `json:"curation"`
	Versions map[string]string `json:"moduleVersions,omitempty"`
	Recipes  []string          `json:"recipes"`
	Files    []string          `json:"files"`
}

func show(b catalog.Battery) (result, error) {
	d := detail{Battery: b, Versions: map[string]string{}, Files: []string{}, Recipes: []string{}}
	if b.Name == "core" {
		paths, err := fs.Glob(catalog.Files, "core/.agents/skills/gobatt/recipes/core/*.md")
		if err != nil {
			return result{}, err
		}
		for _, p := range paths {
			d.Recipes = append(d.Recipes, strings.TrimPrefix(p, "core/"))
		}
		return result{Battery: &d, Summary: b.Summary + "\n" + strings.Join(d.Recipes, "\n")}, nil
	}
	lock, err := catalog.Lock(catalog.Current)
	if err != nil {
		return result{}, err
	}
	for _, m := range slices.Concat(b.Modules, b.Escalations) {
		d.Versions[m] = lock.Modules[m]
	}
	root := "batteries/" + b.Name
	review, err := catalog.Files.ReadFile(root + "/curation.md")
	if err != nil {
		return result{}, err
	}
	d.Curation = strings.TrimSpace(string(review))
	err = fs.WalkDir(catalog.Files, root, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		folder, name, _ := strings.Cut(strings.TrimPrefix(p, root+"/"), "/")
		switch folder {
		case "files", "tests":
			d.Files = append(d.Files, strings.TrimSuffix(name, ".tmpl"))
		case "migrations":
			d.Files = append(d.Files, path.Join("internal/db/migrations", b.Name, name))
		case "recipes":
			d.Recipes = append(d.Recipes, path.Join(".agents/skills/gobatt/recipes", b.Name, name))
		}
		return nil
	})
	if err != nil {
		return result{}, err
	}
	slices.Sort(d.Files)
	lines := []string{fmt.Sprintf("%s %s · %s · %s · %s", b.Name, b.Version, b.Kind, b.Status, b.License), b.Summary, "requires: " + strings.Join(b.Requires, ", ")}
	if b.Scaling != "" {
		lines = append(lines, "scaling: "+b.Scaling)
	}
	for _, module := range slices.Sorted(maps.Keys(d.Versions)) {
		prefix := ""
		if slices.Contains(b.Escalations, module) {
			prefix = "escalation (curated, not drift): "
		}
		lines = append(lines, prefix+module+" "+d.Versions[module])
	}
	lines = append(lines, d.Recipes...)
	lines = append(lines, d.Files...)
	lines = append(lines, d.Curation)
	return result{Summary: strings.Join(lines, "\n"), Battery: &d}, nil
}

func browse(args []string) result {
	entries, err := catalog.List()
	if err != nil {
		return result{Code: failed, Summary: err.Error()}
	}
	states, err := project.States(".")
	if err != nil {
		return result{Code: project.Code(err), Summary: err.Error()}
	}
	for i := range entries {
		entries[i].Installation = states[entries[i].Name]
	}
	// Core is always present, not a battery that can be added or removed.
	entries = append(entries, catalog.Battery{Name: "core", Version: catalog.Version, Kind: "recipe-only", Status: "always installed", Summary: "Core recipes (always installed)", Requires: []string{}})
	if len(args) > 1 {
		return result{Code: usage, Summary: "list accepts at most one battery"}
	}
	if len(args) == 1 {
		idx := slices.IndexFunc(entries, func(b catalog.Battery) bool { return b.Name == args[0] })
		if idx < 0 {
			return result{Code: usage, Summary: "unexpected catalog name: " + args[0]}
		}
		r, e := show(entries[idx])
		if e != nil {
			return result{Code: failed, Summary: e.Error()}
		}
		return r
	}
	var rows []listing
	var lines []string
	for _, b := range entries {
		status := b.Status
		if b.Installation != "" {
			status = b.Installation
		}
		requires := append([]string{}, b.Requires...)
		rows = append(rows, listing{b.Name, b.Kind, status, requires})
		lines = append(lines, fmt.Sprintf("%-15s %-11s %s %s", b.Name, b.Kind, status, strings.Join(requires, ",")))
	}
	return result{Summary: strings.Join(lines, "\n"), Batteries: rows}
}
