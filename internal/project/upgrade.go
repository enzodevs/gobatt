package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/enzodevs/gobatt/internal/catalog"
)

const stateName = "gobatt-upgrade.json"

type upgradeState struct {
	Head      string   `json:"Head"`
	Paths     []string `json:"Paths"`
	Conflicts []string `json:"Conflicts"`
	Candidate string   `json:"Candidate"`
	Verified  string   `json:"Verified"`
	Exposing  bool     `json:"Exposing"`
}

func gitDir(ctx context.Context, dir string) (string, error) {
	root, err := command(ctx, dir, "git", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	prefix, err := gitPrefix(ctx, dir)
	if err != nil || prefix == "" {
		return root, err
	}
	root = filepath.Join(root, fmt.Sprintf("gobatt-%x", sha256.Sum256([]byte(prefix))))
	return root, os.MkdirAll(root, 0o700)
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
	f, err := os.CreateTemp(root, "gobatt-upgrade-")
	if err != nil {
		return err
	}
	name := f.Name()
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Sync(), f.Close()); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	if err := os.Rename(name, filepath.Join(root, stateName)); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	return nil
}

func pinCommit(ctx context.Context, dir, commit string) error {
	_, err := command(ctx, dir, "git", "update-ref", "refs/gobatt/pending/"+commit, commit)
	return err
}

func clearPending(ctx context.Context, dir string, state upgradeState) error {
	root, err := gitDir(ctx, dir)
	if err != nil {
		return err
	}
	if err := removeFile(root, stateName); err != nil {
		return err
	}
	for _, commit := range []string{state.Candidate, state.Verified} {
		if commit != "" {
			if _, err := command(ctx, dir, "git", "update-ref", "-d", "refs/gobatt/pending/"+commit); err != nil {
				return err
			}
		}
	}
	return nil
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
	old, err := catalog.RenderWidth(m.Module, m.App, m.Lockset, order, m.EmbeddingDimensions)
	if err != nil {
		return "", err
	}
	nextOrder, err := ordered(upgradedManifest(m))
	if err != nil {
		return "", err
	}
	next, err := catalog.RenderWidth(m.Module, m.App, catalog.Current, nextOrder, m.EmbeddingDimensions)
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

func Upgrade(ctx context.Context, dir, mode string) (summary string, err error) {
	if mode != "--check" {
		lock, e := mutationLock(ctx, dir)
		if e != nil {
			return "", e
		}
		defer func() {
			closeErr := lock.Close()
			if closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}()
	}
	if mode == "--continue" || mode == "--abort" {
		return resume(ctx, dir, mode == "--abort")
	}
	head, err := command(ctx, dir, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if mode != "--check" {
		head, err = clean(ctx, dir)
		if err != nil {
			return "", err
		}
	}
	m, err := manifestAt(ctx, dir, head)
	if err != nil {
		return "", err
	}
	if _, err := pending(ctx, dir); err == nil {
		return "", pre(errors.New("upgrade pending; resolve and run `gobatt upgrade --continue` or `gobatt upgrade --abort`"))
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
	squash := m.Lockset == "2026.11.1" || m.Lockset == "2026.11.2"
	m = upgradedManifest(m)
	err = isolated(ctx, dir, head, func(stage, temp string) error {
		phase(ctx, "Merging the new lockset")
		fresh := filepath.Join(temp, "pristine")
		if err := os.Mkdir(fresh, 0o750); err != nil {
			return err
		}
		next, err := pristine(ctx, fresh, m)
		if err != nil {
			return err
		}
		conflicts, err := reconcileFiles(ctx, stage, next, !squash)
		if err != nil {
			return err
		}
		if err := saveManifest(stage, m); err != nil {
			return err
		}
		if len(conflicts) > 0 {
			return exposeConflicts(ctx, dir, stage, conflicts, nil)
		}
		// A release may change an API the product calls. The merged project is
		// then left in the working copy for the owner to fix, like a conflict.
		if err := finishUpgrade(ctx, stage); err != nil {
			return exposeConflicts(ctx, dir, stage, nil, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return upgraded(ctx, dir, head)
}

// upgraded describes the upgrade published over the commit before.
func upgraded(ctx context.Context, dir, before string) (string, error) {
	done, err := committed(ctx, dir, before)
	if err != nil {
		return "", err
	}
	return "Upgraded to " + catalog.Current + ": " + done + staleSettings(ctx, dir, before), nil
}

// staleSettings names the variables whose default changed in .env.example
// since revision while .env still sets them: the old value keeps overriding
// the new default. Names only; values never leave the files.
func staleSettings(ctx context.Context, dir, revision string) string {
	settings := func(text string) map[string]string {
		out := map[string]string{}
		for line := range strings.SplitSeq(text, "\n") {
			if key, value, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(key, "#") {
				out[strings.TrimSpace(key)] = value
			}
		}
		return out
	}
	before, err := command(ctx, dir, "git", "show", revision+":./.env.example")
	if err != nil {
		return ""
	}
	after, err := fs.ReadFile(os.DirFS(dir), ".env.example")
	if err != nil {
		return ""
	}
	local, err := fs.ReadFile(os.DirFS(dir), ".env")
	if err != nil {
		return ""
	}
	old, mine := settings(before), settings(string(local))
	var stale []string
	for key, value := range settings(string(after)) {
		if was, existed := old[key]; existed && was != value {
			if _, set := mine[key]; set {
				stale = append(stale, key)
			}
		}
	}
	if len(stale) == 0 {
		return ""
	}
	slices.Sort(stale)
	return "\n.env still sets " + strings.Join(stale, ", ") + ": the default changed in this release; remove the line from .env to use it"
}

func finishUpgrade(ctx context.Context, dir string) error {
	phase(ctx, "Regenerating the resolved project")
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
	phase(ctx, "Running upgrade gate")
	if err := withServices(ctx, dir, func() error { return Check(ctx, dir) }); err != nil {
		return err
	}
	if _, err := worktreeGit(ctx, dir, "add", "-A", "--", "."); err != nil {
		return err
	}
	phase(ctx, "Preparing verified upgrade commit")
	return worktreeCommit(ctx, dir, "Upgrade to lockset "+catalog.Current)
}

// exposeConflicts leaves the merged project in the working copy as a pending
// upgrade: because files conflict, or because cause failed regeneration or the
// gate on the merged project.
func exposeConflicts(ctx context.Context, dir, stage string, conflicts []string, cause error) error {
	if _, err := worktreeGit(ctx, stage, "add", "-A", "--", "."); err != nil {
		return err
	}
	paths, err := command(ctx, stage, "git", "diff", "--cached", "--no-renames", "--relative", "--name-only", "-z", "HEAD", "--", ".")
	if err != nil {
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
	state.Paths = append(state.Paths, conflicts...)
	slices.Sort(state.Paths)
	state.Paths = slices.Compact(state.Paths)
	if err := worktreeCommit(ctx, stage, "Pending upgrade conflicts"); err != nil {
		return err
	}
	state.Candidate, err = command(ctx, stage, "git", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if err := pinCommit(ctx, dir, state.Candidate); err != nil {
		return err
	}
	state.Exposing = true
	if err := savePending(ctx, dir, state); err != nil {
		return err
	}
	if err := exposePending(ctx, dir, &state); err != nil {
		return err
	}
	if cause != nil {
		return &Error{Code: 4, Err: fmt.Errorf("the upgraded project does not pass yet: %w\nIt is in the working copy. Fix the product code (see the changelog for breaking changes), then run `gobatt upgrade --continue`, which runs the gate again; or `gobatt upgrade --abort`", cause)}
	}
	return &Error{Code: 4, Err: fmt.Errorf("resolve %s using the working copy or incoming .gobatt/base/ file, or remove the path; run `gobatt upgrade --continue` or `gobatt upgrade --abort`", strings.Join(conflicts, ", "))}
}

// Limit restoration to paths in the source or current index. A restarted
// publication may have already restored (and untracked) newly added files.
func restorePending(ctx context.Context, dir, revision string, paths []string) error {
	tracked, err := command(ctx, dir, "git", "ls-files", "-z")
	if err != nil {
		return err
	}
	tree, err := command(ctx, dir, "git", "ls-tree", "-rz", "--name-only", revision, "--", ".")
	if err != nil {
		return err
	}
	available := map[string]bool{}
	for _, list := range []string{tracked, tree} {
		for p := range strings.SplitSeq(list, "\x00") {
			available[p] = true
		}
	}
	args := []string{"restore", "--source=" + revision, "--staged", "--worktree", "--"}
	for _, p := range paths {
		if available[p] {
			args = append(args, ":(literal)"+p)
		} else if err := removeFile(dir, p); err != nil {
			return err
		}
	}
	if len(args) == 5 {
		return nil
	}
	_, err = command(ctx, dir, "git", args...)
	return err
}

func exposePending(ctx context.Context, dir string, state *upgradeState) error {
	if err := restorePending(ctx, dir, state.Candidate, state.Paths); err != nil {
		return err
	}
	state.Exposing = false
	return savePending(ctx, dir, *state)
}

func publishPending(ctx context.Context, dir string, state upgradeState) (string, error) {
	phase(ctx, "Restoring pending paths")
	if err := restorePending(ctx, dir, state.Head, state.Paths); err != nil {
		return "", err
	}
	if _, err := command(ctx, dir, "git", "merge", "--ff-only", state.Verified); err != nil {
		return "", err
	}
	if err := clearPending(ctx, dir, state); err != nil {
		return "", err
	}
	return upgraded(ctx, dir, state.Head)
}

// strays lists untracked files the upgrade did not create. Everything in the
// working copy becomes part of the upgrade commit, so a new file must be
// chosen with git add: it may be unrelated, or private.
func strays(ctx context.Context, dir string, state upgradeState) ([]string, error) {
	list, err := command(ctx, dir, "git", "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(strings.FieldsFunc(list, func(r rune) bool { return r == 0 }), func(p string) bool {
		return slices.Contains(state.Paths, p)
	}), nil
}

// Use a private index to capture the resolution: the upgrade's own paths,
// including a file the owner restored after deleting it locally, and every
// other change in the working copy, since a breaking release is resolved in
// product files. The owner's real index is left alone. It returns the paths
// the resolution changes.
func resolutionPatch(ctx context.Context, dir, temp, output string, state upgradeState) ([]string, error) {
	paths, err := resolutionPaths(ctx, dir, temp, output, state)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(paths, func(r rune) bool { return r == 0 }), nil
}

func resolutionPaths(ctx context.Context, dir, temp, output string, state upgradeState) (string, error) {
	env := "GIT_INDEX_FILE=" + filepath.Join(temp, "resolution.index")
	if err := resolutionIndex(ctx, dir, env, state); err != nil {
		return "", err
	}
	if _, err := command(ctx, dir, "env", env, "git", "diff", "--cached", "--binary", "--output="+output, state.Head, "--", "."); err != nil {
		return "", err
	}
	return command(ctx, dir, "env", env, "git", "diff", "--cached", "--no-renames", "--relative", "--name-only", "-z", state.Head, "--", ".")
}

func resolutionIndex(ctx context.Context, dir, env string, state upgradeState) error {
	if _, err := command(ctx, dir, "env", env, "git", "read-tree", state.Head); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "env", env, "git", "add", "-A", "--", "."); err != nil {
		return err
	}
	tracked, err := command(ctx, dir, "env", env, "git", "ls-files", "-z")
	if err != nil {
		return err
	}
	present := map[string]bool{}
	for path := range strings.SplitSeq(tracked, "\x00") {
		present[path] = true
	}
	args := []string{env, "git", "add", "-A", "-f", "--"}
	for _, p := range state.Paths {
		if !present[p] {
			if _, err := fs.Stat(os.DirFS(dir), p); errors.Is(err, fs.ErrNotExist) {
				continue
			} else if err != nil {
				return err
			}
		}
		args = append(args, ":(literal)"+p)
	}
	if len(args) > 6 {
		if _, err := command(ctx, dir, "env", args...); err != nil {
			return err
		}
	}
	return nil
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
	if head == state.Verified {
		return "Upgraded to " + catalog.Current, clearPending(ctx, dir, state)
	}
	if head != state.Head {
		// An unrelated commit does not change the baseline for restoring
		// pending paths. Never publish a resolution on a different HEAD.
		if !abort {
			return "", pre(fmt.Errorf("HEAD changed since upgrade began at %s; `gobatt upgrade --abort` discards your resolution on pending paths; back up your edits first", state.Head))
		}
		if _, err := command(ctx, dir, "git", "diff", "--quiet", state.Head, head, "--", "."); err != nil {
			return "", pre(fmt.Errorf("cannot safely abort: project changed since upgrade began at %s: %w", state.Head, err))
		}
	}
	if abort {
		phase(ctx, "Restoring pending paths")
		if err := restorePending(ctx, dir, state.Head, state.Paths); err != nil {
			return "", err
		}
		return "Upgrade aborted", clearPending(ctx, dir, state)
	}
	if state.Verified != "" {
		return publishPending(ctx, dir, state)
	}
	if state.Exposing {
		if err := exposePending(ctx, dir, &state); err != nil {
			return "", err
		}
		return "", &Error{Code: 4, Err: errors.New("pending conflicts restored; resolve before continuing")}
	}
	for _, p := range state.Conflicts {
		data, e := fs.ReadFile(os.DirFS(dir), p)
		if errors.Is(e, fs.ErrNotExist) {
			continue
		}
		if e != nil {
			return "", e
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if strings.HasPrefix(line, "<<<<<<<") || line == "=======" || strings.HasPrefix(line, ">>>>>>>") {
				return "", &Error{Code: 4, Err: fmt.Errorf("unresolved conflict: %s", p)}
			}
		}
	}
	stray, err := strays(ctx, dir, state)
	if err != nil {
		return "", err
	}
	if len(stray) > 0 {
		return "", pre(fmt.Errorf("untracked files would enter the upgrade commit: %s; `git add` the ones that belong to it, move or ignore the rest, then run `gobatt upgrade --continue`", strings.Join(boundedFindings(stray, "files"), ", ")))
	}
	temp, err := os.MkdirTemp("", "gobatt-resolve-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(temp)) }()
	patch := filepath.Join(temp, "resolved.patch")
	changed, err := resolutionPatch(ctx, dir, temp, patch, state)
	if err != nil {
		return "", err
	}
	stage, cleanup, err := projectWorktree(ctx, dir, temp, head)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, cleanup()) }()
	if _, err := worktreeGit(ctx, stage, "apply", "--allow-empty", "--index", patch); err != nil {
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
	if _, err := resolutionPatch(ctx, dir, temp, verify, state); err != nil {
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
	if err := pinCommit(ctx, dir, commit); err != nil {
		return "", err
	}
	// The verified commit holds the whole resolution, so publication may
	// replace every path it touched, product files included.
	mine := slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(state.Paths, p) })
	state.Paths = slices.Compact(slices.Sorted(slices.Values(slices.Concat(state.Paths, mine))))
	state.Verified = commit
	if err := savePending(ctx, dir, state); err != nil {
		return "", err
	}
	summary, err = publishPending(ctx, dir, state)
	if err == nil && len(mine) > 0 {
		summary += "\nThe commit includes your changes to " + strings.Join(boundedFindings(mine, "files"), ", ")
	}
	return summary, err
}
