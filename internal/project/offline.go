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
	hint := prefetchCommand(order)
	if err := cachedModules(ctx, files["go.mod"], files["go.sum"], hint); err != nil {
		return err
	}
	images := []string{lock.Images["postgres"]}
	if slices.ContainsFunc(order, func(b catalog.Battery) bool { return b.Name == "vector" }) {
		images = []string{lock.Images["pgvector"]}
	}
	if slices.ContainsFunc(order, func(b catalog.Battery) bool { return b.Name == "extract" }) {
		images = append(images, lock.Images["tika"], lock.Images["tika-ingress"])
	}
	for _, image := range images {
		if _, err := command(ctx, "", "docker", "image", "inspect", "--format", "{{.Id}}", image); err != nil {
			return fmt.Errorf("missing image %s; run `%s`: %w", image, hint, err)
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if _, err := fs.Stat(os.DirFS(filepath.Join(cache, "gobatt", "vulndb")), "index/db.json"); err != nil {
		return fmt.Errorf("missing vulnerability database; run `%s`: %w", hint, err)
	}
	return nil
}

// prefetchCommand names the prefetch that warms exactly this selection.
func prefetchCommand(order []catalog.Battery) string {
	names := make([]string, 0, len(order))
	for _, b := range order {
		names = append(names, b.Name)
	}
	slices.Sort(names)
	if len(names) == 0 {
		return "gobatt prefetch --core-only"
	}
	return "gobatt prefetch --core-only --with " + strings.Join(names, ",")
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

func cachedModules(ctx context.Context, goMod, goSum []byte, hint string) (err error) {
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
				return fmt.Errorf("offline dependency graph: %s; run `%s` while online\n%w", dependency, hint, err)
			}
		}
		return fmt.Errorf("incomplete cached dependency graph; run `%s` while online: %w", hint, err)
	}
	return nil
}
