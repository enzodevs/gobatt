package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/enzodevs/gobatt/internal/catalog"
)

func offlineReady(ctx context.Context, id string, order []catalog.Battery) error {
	if os.Getenv("GOBATT_OFFLINE") != "1" {
		return nil
	}
	lock, err := catalog.Lock(id)
	if err != nil {
		return err
	}
	files, err := catalog.Render("example.test/offline", "offline", lock.ID, order)
	if err != nil {
		return err
	}
	if err := cachedModules(ctx, files["go.mod"], files["go.sum"]); err != nil {
		return err
	}
	images := []string{lock.Images["postgres"]}
	if slices.ContainsFunc(order, func(b catalog.Battery) bool { return b.Name == "rag" }) {
		images = []string{lock.Images["pgvector"], lock.Images["tika"], lock.Images["tika-ingress"]}
	}
	for _, image := range images {
		if _, err := command(ctx, "", "docker", "image", "inspect", "--format", "{{.Id}}", image); err != nil {
			return fmt.Errorf("missing image %s; run `gobatt prefetch`: %w", image, err)
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if _, err := fs.Stat(os.DirFS(filepath.Join(cache, "gobatt", "vulndb")), "index/db.json"); err != nil {
		return fmt.Errorf("missing vulnerability database; run `gobatt prefetch`: %w", err)
	}
	return nil
}

// selections returns every distinct installable code-battery selection, dependencies first.
// Minimal version selection can pick older indirect modules for a subset than for the whole
// catalog, so offline readiness has to be warmed per selection rather than once for the union.
func selections(entries []catalog.Battery) ([][]catalog.Battery, error) {
	var code []string
	for _, b := range entries {
		if b.Kind == "code" {
			code = append(code, b.Name)
		}
	}
	if len(code) > 16 {
		return nil, fmt.Errorf("too many code batteries to enumerate: %d", len(code))
	}
	seen := map[string]bool{}
	var result [][]catalog.Battery
	for mask := range 1 << len(code) {
		var names []string
		for i, name := range code {
			if mask&(1<<i) != 0 {
				names = append(names, name)
			}
		}
		order, err := catalog.Resolve(entries, names)
		if err != nil {
			continue // conflicting selections cannot be installed
		}
		key := make([]string, 0, len(order))
		for _, b := range order {
			key = append(key, b.Name)
		}
		slices.Sort(key)
		if k := strings.Join(key, ","); !seen[k] {
			seen[k] = true
			result = append(result, order)
		}
	}
	return result, nil
}

// prefetchSelections downloads the module graph of every installable selection.
func prefetchSelections(ctx context.Context, id string) error {
	entries, err := catalog.List()
	if err != nil {
		return err
	}
	all, err := selections(entries)
	if err != nil {
		return err
	}
	for _, order := range all {
		files, err := catalog.Render("example.test/prefetch", "prefetch", id, order)
		if err != nil {
			return err
		}
		if err := downloadGraph(ctx, files["go.mod"], files["go.sum"]); err != nil {
			return err
		}
	}
	return nil
}

func downloadGraph(ctx context.Context, goMod, goSum []byte) (err error) {
	dir, err := os.MkdirTemp("", "gobatt-prefetch-graph-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if err := write(dir, "go.mod", goMod); err != nil {
		return err
	}
	if err := write(dir, "go.sum", goSum); err != nil {
		return err
	}
	_, err = command(ctx, dir, "go", "mod", "download", "all")
	return err
}

func cachedModules(ctx context.Context, goMod, goSum []byte) (err error) {
	dir, err := os.MkdirTemp("", "gobatt-offline-graph-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	if err := write(dir, "go.mod", goMod); err != nil {
		return err
	}
	if err := write(dir, "go.sum", goSum); err != nil {
		return err
	}
	cache, err := command(ctx, dir, "go", "env", "GOMODCACHE")
	if err != nil {
		return err
	}
	proxy := url.URL{Scheme: "file", Path: filepath.Join(cache, "cache", "download")}
	// A file-only proxy preserves Go's missing module/version in diagnostics.
	if output, err := command(ctx, dir, "env", "GOPROXY="+proxy.String(), "GOSUMDB=off", "GONOPROXY=none", "GOVCS=*:off", "go", "mod", "download", "all"); err != nil {
		for line := range strings.SplitSeq(output, "\n") {
			if diagnostic, ok := strings.CutPrefix(line, "go: "); ok {
				dependency, _, _ := strings.Cut(diagnostic, ": ")
				return fmt.Errorf("offline dependency graph: %s; run `gobatt prefetch` while online\n%w", dependency, err)
			}
		}
		return fmt.Errorf("incomplete cached dependency graph; run `gobatt prefetch` while online: %w", err)
	}
	return nil
}
