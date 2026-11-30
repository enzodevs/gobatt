package project

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/gobatt/gobatt/internal/catalog"
	"golang.org/x/mod/modfile"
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
	mod, err := modfile.Parse("go.mod", files["go.mod"], nil)
	if err != nil {
		return err
	}
	for _, r := range mod.Require {
		arg := r.Mod.Path + "@" + r.Mod.Version
		if _, err := command(ctx, "", "go", "mod", "download", arg); err != nil {
			return fmt.Errorf("missing cached module %s; run gobatt prefetch: %w", arg, err)
		}
	}
	images := []string{lock.Images["postgres"]}
	if slices.ContainsFunc(order, func(b catalog.Battery) bool { return b.Name == "rag" }) {
		images = []string{lock.Images["pgvector"], lock.Images["tika"], lock.Images["tika-ingress"]}
	}
	for _, image := range images {
		if _, err := command(ctx, "", "docker", "image", "inspect", "--format", "{{.Id}}", image); err != nil {
			return fmt.Errorf("missing image %s; run gobatt prefetch: %w", image, err)
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if _, err := fs.Stat(os.DirFS(filepath.Join(cache, "gobatt", "vulndb")), "index/db.json"); err != nil {
		return fmt.Errorf("missing vulnerability database; run gobatt prefetch: %w", err)
	}
	return nil
}
