package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gobatt/gobatt/internal/catalog"
)

const stateName = "gobatt-upgrade.json"

type upgradeState struct {
	Head      string
	Paths     []string
	Conflicts []string
}

func gitDir(ctx context.Context, dir string) (string, error) {
	return command(ctx, dir, "git", "rev-parse", "--absolute-git-dir")
}

func pending(ctx context.Context, dir string) (upgradeState, error) {
	var s upgradeState
	root, err := gitDir(ctx, dir)
	if err != nil {
		return s, err
	}
	data, err := fs.ReadFile(os.DirFS(root), stateName)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func savePending(ctx context.Context, dir string, state upgradeState) error {
	root, err := gitDir(ctx, dir)
	if err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	file, err := r.OpenFile(stateName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	closeErr := r.Close()
	if err != nil {
		return errors.Join(err, closeErr)
	}
	_, e := file.Write(data)
	return errors.Join(closeErr, e, file.Close())
}

func clearPending(ctx context.Context, dir string) error {
	root, err := gitDir(ctx, dir)
	if err != nil {
		return err
	}
	return removeFile(root, stateName)
}

// The original AI installation included chat. Preserve that capability when upgrading.
func upgradedManifest(m Manifest) Manifest {
	if (m.Lockset == "2026.10.0" || m.Lockset == "2026.11.1") && slices.Contains(m.Installed, "ai") && !slices.Contains(m.Installed, "chat") {
		m.Installed = append(slices.Clone(m.Installed), "chat")
	}
	m.Version = catalog.Version
	m.Lockset = catalog.Current
	return m
}

func upgradeReport(dir string, m Manifest) (string, error) {
	current, err := catalog.Lock(m.Lockset)
	if err != nil {
		return "", err
	}
	latest, err := catalog.Lock(catalog.Current)
	if err != nil {
		return "", err
	}
	lines := []string{m.Lockset + " → " + catalog.Current}
	for _, p := range slices.Sorted(maps.Keys(latest.Modules)) {
		if latest.Modules[p] != current.Modules[p] {
			lines = append(lines, fmt.Sprintf("%s %s → %s", p, current.Modules[p], latest.Modules[p]))
		}
	}
	order, err := ordered(m)
	if err != nil {
		return "", err
	}
	old, err := catalog.Render(m.Module, m.App, m.Lockset, order)
	if err != nil {
		return "", err
	}
	nextOrder, err := ordered(upgradedManifest(m))
	if err != nil {
		return "", err
	}
	next, err := catalog.Render(m.Module, m.App, catalog.Current, nextOrder)
	if err != nil {
		return "", err
	}
	for _, p := range slices.Sorted(maps.Keys(next)) {
		if !bytes.Equal(next[p], old[p]) {
			lines = append(lines, "changed: "+p)
		}
	}
	for _, p := range slices.Sorted(maps.Keys(old)) {
		if next[p] == nil {
			lines = append(lines, "removed: "+p)
		}
	}
	diffs, err := drift(dir, m)
	if err != nil {
		return "", err
	}
	return strings.Join(append(lines, diffs...), "\n"), nil
}

func Upgrade(ctx context.Context, dir, mode string) (string, error) {
	if mode == "--continue" || mode == "--abort" {
		return resume(ctx, dir, mode == "--abort")
	}
	m, err := load(dir)
	if err != nil {
		return "", err
	}
	if _, err := pending(ctx, dir); err == nil {
		return "", pre(errors.New("upgrade pending; resolve and run --continue or --abort"))
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	report, err := upgradeReport(dir, m)
	if err != nil {
		return "", err
	}
	if mode == "--check" || m.Lockset == catalog.Current {
		return report, nil
	}
	if err := integrity(dir, m); err != nil {
		return "", err
	}
	m = upgradedManifest(m)
	err = isolated(ctx, dir, func(stage, temp string) error {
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
		if err := saveManifest(stage, m); err != nil {
			return err
		}
		if len(conflicts) > 0 {
			return exposeConflicts(ctx, dir, stage, temp, conflicts)
		}
		return finishUpgrade(ctx, stage)
	})
	return report, err
}

func finishUpgrade(ctx context.Context, dir string) error {
	if err := regenerate(ctx, dir); err != nil {
		return err
	}
	if err := setupTest(ctx, dir); err != nil {
		return err
	}
	m, err := load(dir)
	if err != nil {
		return err
	}
	if err := saveDrift(dir, m); err != nil {
		return err
	}
	if err := Check(ctx, dir); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "git", "add", "-A"); err != nil {
		return err
	}
	return gitCommit(ctx, dir, "Upgrade to lockset "+catalog.Current)
}

func exposeConflicts(ctx context.Context, dir, stage, temp string, conflicts []string) error {
	if _, err := command(ctx, stage, "git", "add", "-A"); err != nil {
		return err
	}
	paths, err := command(ctx, stage, "git", "diff", "--cached", "--name-only", "-z", "HEAD")
	if err != nil {
		return err
	}
	patch := filepath.Join(temp, "conflicts.patch")
	if _, err := command(ctx, stage, "git", "diff", "--cached", "--binary", "--output="+patch, "HEAD"); err != nil {
		return err
	}
	head, err := clean(ctx, dir)
	if err != nil {
		return err
	}
	base, err := command(ctx, stage, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if base != head {
		return pre(errors.New("project changed during upgrade"))
	}
	state := upgradeState{Head: head, Paths: strings.Split(strings.TrimSuffix(paths, "\x00"), "\x00"), Conflicts: conflicts}
	if err := savePending(ctx, dir, state); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "git", "apply", "--index", "--binary", patch); err != nil {
		return errors.Join(err, clearPending(ctx, dir))
	}
	return &Error{Code: 4, Err: fmt.Errorf("resolve %s, then gobatt upgrade --continue (or --abort)", strings.Join(conflicts, ", "))}
}

func resume(ctx context.Context, dir string, abort bool) (summary string, err error) {
	state, err := pending(ctx, dir)
	if err != nil {
		return "", pre(fmt.Errorf("no resumable upgrade: %w", err))
	}
	head, err := command(ctx, dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if head != state.Head {
		return "", pre(errors.New("HEAD changed since upgrade began"))
	}
	if abort {
		args := append([]string{"restore", "--source=" + state.Head, "--staged", "--worktree", "--"}, state.Paths...)
		if _, err := command(ctx, dir, "git", args...); err != nil {
			return "", err
		}
		return "Upgrade aborted", clearPending(ctx, dir)
	}
	for _, p := range state.Conflicts {
		data, e := fs.ReadFile(os.DirFS(dir), p)
		if e != nil {
			return "", e
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if strings.HasPrefix(line, "<<<<<<<") || line == "=======" || strings.HasPrefix(line, ">>>>>>>") {
				return "", &Error{Code: 4, Err: fmt.Errorf("unresolved conflict: %s", p)}
			}
		}
	}
	temp, err := os.MkdirTemp("", "gobatt-resolve-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	patch := filepath.Join(temp, "resolved.patch")
	// Limit the verified change to the interrupted upgrade's paths.
	args := append([]string{"diff", "--binary", "--output=" + patch, "HEAD", "--"}, state.Paths...)
	if _, err := command(ctx, dir, "git", args...); err != nil {
		return "", err
	}
	stage := filepath.Join(temp, "project")
	if _, err := command(ctx, dir, "git", "worktree", "add", "-q", "--detach", stage, head); err != nil {
		return "", err
	}
	defer func() {
		cleanup := context.WithoutCancel(ctx)
		services := stopServices(cleanup, stage)
		_, e := command(cleanup, dir, "git", "worktree", "remove", "--force", stage)
		err = errors.Join(err, services, e)
	}()
	if _, err := command(ctx, stage, "git", "apply", "--index", patch); err != nil {
		return "", err
	}
	if err := finishUpgrade(ctx, stage); err != nil {
		return "", err
	}
	commit, err := command(ctx, stage, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	verify := filepath.Join(temp, "verify.patch")
	args[2] = "--output=" + verify
	if _, err := command(ctx, dir, "git", args...); err != nil {
		return "", err
	}
	before, err := fs.ReadFile(os.DirFS(temp), "resolved.patch")
	if err != nil {
		return "", err
	}
	now, err := fs.ReadFile(os.DirFS(temp), "verify.patch")
	if err != nil {
		return "", err
	}
	currentHead, e := command(ctx, dir, "git", "rev-parse", "HEAD")
	if e != nil {
		return "", e
	}
	if currentHead != head {
		return "", pre(errors.New("HEAD changed during gate"))
	}
	if !bytes.Equal(before, now) {
		return "", pre(errors.New("resolution changed during gate"))
	}
	// First restore only the pending changes. A fast-forward refuses to overwrite
	// unrelated work. Reapply the verified resolution if publication is refused.
	restore := append([]string{"restore", "--source=" + head, "--staged", "--worktree", "--"}, state.Paths...)
	if _, err := command(ctx, dir, "git", restore...); err != nil {
		return "", err
	}
	if _, err := command(ctx, dir, "git", "merge", "--ff-only", commit); err != nil {
		_, e := command(ctx, dir, "git", "apply", "--index", patch)
		return "", errors.Join(err, e)
	}
	return "Upgraded to " + catalog.Current, clearPending(ctx, dir)
}
