package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Git pathspecs are relative to the project cwd. Only worktree roots and
// repository-wide metadata need the explicit prefix (empty at the root).
func gitPrefix(ctx context.Context, dir string) (string, error) {
	return command(ctx, dir, "env", "LC_ALL=C", "git", "rev-parse", "--show-prefix")
}

// Even restore runs post-checkout. Hooks expect the complete checkout, not
// the partial tree used to prepare a candidate.
func worktreeGit(ctx context.Context, dir string, args ...string) (string, error) {
	return command(ctx, dir, "git", append([]string{"-c", "core.hooksPath=" + os.DevNull}, args...)...)
}

// Materialize only the project, keeping the rest of HEAD in the private index.
func projectWorktree(ctx context.Context, dir, temp, head string) (string, func() error, error) {
	prefix, err := gitPrefix(ctx, dir)
	if err != nil {
		return "", nil, err
	}
	root := filepath.Join(temp, "project")
	if _, err := worktreeGit(ctx, dir, "worktree", "add", "-q", "--detach", "--no-checkout", root, head); err != nil {
		return "", nil, err
	}
	cleanup := func() error {
		_, e := worktreeGit(context.WithoutCancel(ctx), dir, "worktree", "remove", "--force", root)
		return e
	}
	stage := filepath.Join(root, prefix)
	if err := os.MkdirAll(stage, 0o750); err != nil {
		return "", nil, errors.Join(err, cleanup())
	}
	if _, err := worktreeGit(ctx, stage, "read-tree", head); err != nil {
		return "", nil, errors.Join(err, cleanup())
	}
	if _, err := worktreeGit(ctx, stage, "restore", "--worktree", "--", "."); err != nil {
		return "", nil, errors.Join(err, cleanup())
	}
	return stage, cleanup, nil
}

// An empty directory can still contain tracked files deleted by the owner.
func emptyGitTarget(ctx context.Context, dest string) error {
	dir, base := filepath.Split(dest)
	path := ":(literal)" + base
	tracked, err := command(ctx, dir, "git", "ls-files", "-z", "--", path)
	if err != nil {
		return err
	}
	if tracked != "" {
		return pre(errors.New("target already has tracked files"))
	}
	if _, err := command(ctx, dir, "git", "diff", "--cached", "--quiet", "--", path); err != nil {
		return pre(err)
	}
	return nil
}

func gitCommit(ctx context.Context, dir, message string) error {
	return commitProject(ctx, dir, message, false)
}

func worktreeCommit(ctx context.Context, dir, message string) error {
	return commitProject(ctx, dir, message, true)
}

func commitProject(ctx context.Context, dir, message string, temporary bool) error {
	args := []string{"-c", "user.name=gobatt", "-c", "user.email=gobatt@localhost"}
	args = append(args, "commit", "-qm", message)
	if temporary {
		args = append(args, "--no-verify")
	}
	args = append(args, "--only", "--", ".")
	if !temporary {
		_, err := command(ctx, dir, "git", args...)
		return err
	}
	_, err := worktreeGit(ctx, dir, args...)
	return err
}

// Give Git a private worktree with the destination's exact repository path.
// This keeps anchored ignore patterns (including info/exclude) independent of
// the temporary name. Only ancestor .gitignore files are needed from outside.
func scaffoldStage(ctx context.Context, temp, dest string) (string, []string, error) {
	parent, base := filepath.Split(dest)
	prefix, err := gitPrefix(ctx, parent)
	if err != nil {
		if !strings.Contains(err.Error(), "not a git repository") {
			return "", nil, err
		}
		_, err = command(ctx, temp, "git", "init", "-q")
		return temp, nil, err
	}
	if err := emptyGitTarget(ctx, dest); err != nil {
		return "", nil, err
	}
	if _, err := command(ctx, parent, "git", "check-ignore", "-q", "--no-index", "--", "./"+base+"/"); err == nil {
		return "", nil, pre(fmt.Errorf("target %s is ignored by Git; check ignore rules", dest))
	} else if exit, ok := errors.AsType[*exec.ExitError](err); !ok || exit.ExitCode() != 1 {
		return "", nil, err
	}
	gitDir, err := command(ctx, parent, "git", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", nil, err
	}
	tree := filepath.Join(temp, "tree")
	stage := filepath.Join(tree, prefix, base)
	if err := os.MkdirAll(stage, 0o750); err != nil {
		return "", nil, err
	}
	src, err := filepath.EvalSymlinks(parent)
	if err != nil {
		return "", nil, err
	}
	for dir := filepath.Dir(stage); ; dir = filepath.Dir(dir) {
		p := filepath.Join(src, ".gitignore")
		if info, err := os.Lstat(p); err == nil && info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return "", nil, err
			}
			if err := write(dir, ".gitignore", data); err != nil {
				return "", nil, err
			}
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", nil, err
		}
		if dir == tree {
			break
		}
		src = filepath.Dir(src)
	}
	return stage, []string{"GIT_INDEX_FILE=" + filepath.Join(temp, "index"), "GIT_DIR=" + gitDir, "GIT_WORK_TREE=" + tree, "git"}, nil
}
