package main

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/gobatt/gobatt/internal/catalog"
	"github.com/gobatt/gobatt/internal/project"
)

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
	if len(args) > 1 {
		return result{Code: usage, Summary: "list accepts at most one battery"}
	}
	if len(args) == 1 {
		idx := slices.IndexFunc(entries, func(b catalog.Battery) bool { return b.Name == args[0] })
		if idx < 0 {
			return result{Code: usage, Summary: "unexpected catalog name: " + args[0]}
		}
		b := entries[idx]
		paths, err := fs.Glob(catalog.Files, "batteries/"+b.Name+"/recipes/*.md")
		if err != nil {
			return result{Code: failed, Summary: err.Error()}
		}
		var lines []string
		for _, p := range paths {
			data, e := catalog.Files.ReadFile(p)
			if e != nil {
				return result{Code: failed, Summary: e.Error()}
			}
			lines = append(lines, string(data))
		}
		review, err := catalog.Files.ReadFile("batteries/" + b.Name + "/curation.md")
		if err != nil {
			return result{Code: failed, Summary: err.Error()}
		}
		return result{Summary: b.Name + " · " + b.Kind + " · " + b.Status + "\n" + strings.Join(lines, "\n") + "\n" + string(review), Batteries: []catalog.Battery{b}}
	}
	var lines []string
	for _, b := range entries {
		state := b.Installation
		if state != "" {
			state = " · " + state
		}
		lines = append(lines, fmt.Sprintf("%-15s %-11s %s%s  requires=%s  %s (%s)", b.Name, b.Kind, b.Status, state, strings.Join(b.Requires, ","), b.Summary, b.License))
	}
	return result{Summary: strings.Join(lines, "\n"), Batteries: entries}
}
