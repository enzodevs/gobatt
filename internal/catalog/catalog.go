// Package catalog contains the release assets installed into generated projects.
package catalog

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const (
	Module  = "github.com/enzodevs/gobatt"
	Version = "0.8.3"
	// UpgradeFloor is the oldest minor release `gobatt upgrade` accepts.
	UpgradeFloor = "0.2"
	Current      = "2026.12.25"
)

type Battery struct {
	Installation string   `json:"installation,omitempty" toml:"-"`
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Kind         string   `json:"kind"`
	Status       string   `json:"status"`
	Summary      string   `json:"summary"`
	License      string   `json:"license"`
	Requires     []string `json:"requires"`
	Modules      []string `json:"modules,omitempty"`
	Interacts    []string `json:"interacts,omitempty"`
	Conflicts    []string `json:"conflicts,omitempty"`
	// Scaling states the behaviour with several server instances and the horizontal exit.
	Scaling string `json:"scaling,omitempty"`
	// Escalations are the packages a recipe-only entry curates for when its
	// stdlib recipe stops fitting; the lockset pins them and adopting one at
	// that pin is not drift.
	Escalations []string `json:"escalations,omitempty"`
}
type Lockset struct {
	ID             string            `json:"id"`
	Toolkit        string            `json:"toolkit"`
	Matrix         [][]string        `json:"matrix,omitzero"`
	Goldens        map[string]string `json:"goldens"`
	Go             string            `json:"go"`
	Postgres       string            `json:"postgres"`
	Modules        map[string]string `json:"modules"`
	Images         map[string]string `json:"images"`
	Extensions     map[string]string `json:"extensions"`
	Synthetic      bool              `json:"synthetic,omitempty"`
	Services       map[string]string `json:"services"`
	StreamReducer  string            `json:"streamReducer"`
	CoreGateSHA256 map[string]string `json:"coreGateSHA256,omitzero"`
}

func Lock(id string) (Lockset, error) {
	var l Lockset
	data, err := Files.ReadFile("locksets/" + id + ".json")
	if err != nil {
		return l, err
	}
	err = json.Unmarshal(data, &l)
	return l, err
}

func releaseFiles(id string) (fs.FS, error) {
	switch id {
	case "2026.11.1", "2026.11.2", "2026.11.3", "2026.11.4", "2026.11.5", "2026.11.6", "2026.11.7", "2026.11.8", "2026.12.1", "2026.12.2", "2026.12.3", "2026.12.4", "2026.12.5", "2026.12.6", "2026.12.7", "2026.12.8", "2026.12.9", "2026.12.10", "2026.12.11", "2026.12.12", "2026.12.13", "2026.12.14", "2026.12.15", "2026.12.16", "2026.12.17", "2026.12.18", "2026.12.19", "2026.12.20", "2026.12.21", "2026.12.22", "2026.12.23", "2026.12.24":
	default:
		return Files, nil
	}
	data, err := Files.ReadFile("locksets/" + id + "/templates.zip")
	if err != nil {
		return nil, err
	}
	return zip.NewReader(bytes.NewReader(data), int64(len(data)))
}

// RetainedMigrations lists shipped SQL files that remain after battery removal.
func RetainedMigrations(id string, removed []string) ([]string, error) {
	source, err := releaseFiles(id)
	if err != nil {
		return nil, err
	}
	paths, err := fs.Glob(source, "batteries/*/migrations/*.sql")
	if err != nil {
		return nil, err
	}
	var retained []string
	for _, p := range paths {
		owner, _, _ := strings.Cut(strings.TrimPrefix(p, "batteries/"), "/")
		if slices.Contains(removed, owner) {
			retained = append(retained, path.Join("internal/db/migrations", owner, path.Base(p)))
		}
	}
	paths, err = fs.Glob(source, "batteries/*/with/*/migrations/*.sql")
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		parts := strings.Split(p, "/")
		owner, peer := parts[1], parts[3]
		if slices.Contains(removed, owner) || slices.Contains(removed, peer) {
			retained = append(retained, path.Join("internal/db/migrations", owner+"_"+peer, path.Base(p)))
		}
	}
	return retained, nil
}

func List() ([]Battery, error) { return ListFor(Current) }
func ListFor(id string) ([]Battery, error) {
	files, err := releaseFiles(id)
	if err != nil {
		return nil, err
	}
	return listFiles(files)
}

func listFiles(files fs.FS) ([]Battery, error) {
	paths, err := fs.Glob(files, "batteries/*/battery.toml")
	if err != nil {
		return nil, err
	}
	result := make([]Battery, 0, len(paths))
	for _, path := range paths {
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		var b Battery
		if err := toml.Unmarshal(data, &b); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		result = append(result, b)
	}
	return result, nil
}

// Resolve returns dependencies first and rejects cycles and conflicting selections.
func Resolve(entries []Battery, names []string) ([]Battery, error) {
	byName := make(map[string]Battery, len(entries))
	for _, b := range entries {
		byName[b.Name] = b
	}
	var order []Battery
	active, done := map[string]bool{}, map[string]bool{}
	var visit func(string) error
	visit = func(name string) error {
		if active[name] {
			return fmt.Errorf("cyclic requirement: %s", name)
		}
		if done[name] {
			return nil
		}
		b, ok := byName[name]
		if !ok || b.Kind != "code" {
			return fmt.Errorf("unavailable code battery: %s", name)
		}
		active[name] = true
		for _, dep := range b.Requires {
			if err := visit(dep); err != nil {
				return err
			}
		}
		delete(active, name)
		done[name] = true
		order = append(order, b)
		return nil
	}
	for _, name := range names {
		if err := visit(name); err != nil {
			return nil, err
		}
	}
	for _, b := range order {
		for _, conflict := range b.Conflicts {
			if slices.ContainsFunc(order, func(other Battery) bool { return other.Name == conflict }) {
				return nil, fmt.Errorf("%s conflicts with %s", b.Name, conflict)
			}
		}
	}
	return order, nil
}
