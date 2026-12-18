package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/enzodevs/gobatt/internal/catalog"
)

const gateNote = `# gobatt:begin gate
Run ` + "`gobatt check`" + ` before committing: format, lint, NilAway, race tests with coverage minimums and govulncheck. Fix the code it names. ` + "`.golangci.yml`, `.guardrails/`" + ` and the gate scripts are checksummed: do not edit them, ` + "`gobatt gate`" + ` refreshes them. Silence a finding only with ` + "`//nolint:<linter> // <reason>`" + `.
# gobatt:end gate
`

// GateOnly reports whether the project in dir has the gate and no backend.
func GateOnly(dir string) (bool, error) {
	m, err := load(dir)
	return m.Kind == catalog.GateKind, err
}

func gateTools() error {
	for name := range strings.FieldsSeq("go golangci-lint govulncheck rg jq python3") {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("install missing prerequisite %s: %w", name, err)
		}
	}
	return nil
}

// InstallGate writes this release's quality gate into the Go module in dir, or
// refreshes a gate installed before. It commits nothing: code that never met
// the gate rarely passes it at once, so the owner fixes the findings first.
func InstallGate(dir string) (string, error) {
	mod, err := readMod(dir, "go.mod")
	if errors.Is(err, fs.ErrNotExist) {
		return "", pre(errors.New("no go.mod here: run `gobatt gate` at the root of a Go module"))
	}
	if err != nil {
		return "", pre(err)
	}
	if mod.Module == nil {
		return "", pre(errors.New("go.mod names no module"))
	}
	files, err := catalog.RenderGate(catalog.Current)
	if err != nil {
		return "", err
	}
	var stale []string
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	app := filepath.Base(abs)
	_, err = fs.Stat(os.DirFS(dir), "gobatt.toml")
	fresh := errors.Is(err, fs.ErrNotExist)
	switch {
	case fresh:
		if taken, e := occupied(dir, files); e != nil {
			return "", e
		} else if len(taken) > 0 {
			return "", pre(fmt.Errorf("the gate brings its own %s: delete or move yours, then run `gobatt gate` again", strings.Join(taken, ", ")))
		}
	case err != nil:
		return "", err
	default:
		m, e := load(dir)
		if e != nil {
			return "", e
		}
		if m.Kind != catalog.GateKind {
			return "", pre(errors.New("this project is a gobatt backend: `gobatt upgrade` brings its gate"))
		}
		app = m.App
		old, e := catalog.RenderGate(m.Lockset)
		if e != nil {
			return "", e
		}
		for p := range old {
			if _, kept := files[p]; !kept {
				stale = append(stale, p)
			}
		}
	}
	if err := gateTools(); err != nil {
		return "", pre(err)
	}
	// The owner's file first: if it cannot be written, nothing else was.
	if err := noteGate(dir); err != nil {
		return "", err
	}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := write(dir, p, files[p]); err != nil {
			return "", err
		}
	}
	for _, p := range stale {
		if err := removeFile(dir, p); err != nil {
			return "", err
		}
	}
	m := Manifest{Module: mod.Module.Mod.Path, App: app, Version: catalog.Version, Lockset: catalog.Current, Kind: catalog.GateKind}
	if err := saveManifest(dir, m); err != nil {
		return "", err
	}
	verb := "refreshed to"
	if fresh {
		verb = "installed at"
	}
	return fmt.Sprintf("Gate %s lockset %s: %d files and a note in AGENTS.md, nothing committed.\nRun `gobatt check`, fix what it names, then commit.", verb, catalog.Current, len(files)+1), nil
}

// occupied lists the gate's paths that already hold something else.
func occupied(dir string, files map[string][]byte) ([]string, error) {
	var taken []string
	for _, p := range slices.Sorted(maps.Keys(files)) {
		data, err := fs.ReadFile(os.DirFS(dir), p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(data, files[p]) {
			taken = append(taken, p)
		}
	}
	return taken, nil
}

// noteGate keeps one paragraph in AGENTS.md, so an agent meets the gate's
// rules before it meets its findings. The rest of the file is the owner's.
func noteGate(dir string) error {
	current, err := fs.ReadFile(os.DirFS(dir), "AGENTS.md")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	text := string(current)
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	const begin, end = "# gobatt:begin gate\n", "# gobatt:end gate\n"
	start := strings.Index("\n"+text, "\n"+begin)
	if start >= 0 {
		// A block is ours only when it closes before any other block opens:
		// an unclosed marker must not take the owner's lines with it.
		body := text[start+len(begin):]
		if stop := strings.Index("\n"+body, "\n"+end); stop >= 0 && !strings.Contains("\n"+body[:stop], "\n# gobatt:begin ") {
			return write(dir, "AGENTS.md", []byte(text[:start]+gateNote+body[stop+len(end):]))
		}
	}
	if text != "" {
		text = strings.TrimRight(text, "\n") + "\n\n"
	}
	return write(dir, "AGENTS.md", []byte(text+gateNote))
}

// toolDrift names the gate tools on PATH that are not the ones the lockset
// tested: another linter release finds other things.
func toolDrift(ctx context.Context, dir string, lock catalog.Lockset) []string {
	var lines []string
	for _, tool := range []struct{ name, module, install string }{
		{"golangci-lint", "github.com/golangci/golangci-lint/v2", "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"},
		{"govulncheck", "golang.org/x/vuln", "golang.org/x/vuln/cmd/govulncheck"},
	} {
		pin := lock.Modules[tool.module]
		installed := ""
		if tool.name == "govulncheck" {
			// It prints "Scanner: govulncheck@v1.2.3" among other lines.
			out, err := command(ctx, dir, tool.name, "-version")
			if _, after, found := strings.Cut(out, "govulncheck@"); err == nil && found {
				installed, _, _ = strings.Cut(after, "\n")
			}
		} else if out, err := command(ctx, dir, tool.name, "version", "--short"); err == nil {
			installed = "v" + out
		}
		if strings.TrimSpace(installed) == pin {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s on PATH is not the tested %s: go install %s@%s", tool.name, pin, tool.install, pin))
	}
	return lines
}

func gateDoctor(ctx context.Context, dir string, m Manifest) (string, error) {
	lock, err := catalog.Lock(m.Lockset)
	if err != nil {
		return "", err
	}
	if err := gateTools(); err != nil {
		return "", pre(err)
	}
	if err := integrity(dir, m); err != nil {
		return "", err
	}
	mod, err := readMod(dir, "go.mod")
	if err != nil {
		return "", pre(err)
	}
	if mod.Module == nil || mod.Module.Mod.Path != m.Module {
		return "", pre(errors.New("manifest module disagrees with go.mod"))
	}
	if err := vulnerabilities(ctx, dir); err != nil {
		return "", err
	}
	lines := []string{fmt.Sprintf("gate only · lockset %s · gate integrity verified · no called vulnerabilities", m.Lockset)}
	if m.Lockset != catalog.Current {
		lines = append(lines, fmt.Sprintf("this gobatt carries lockset %s: run `gobatt gate` to refresh", catalog.Current))
	}
	if mod.Go == nil || mod.Go.Version != lock.Go {
		asked := "no Go version"
		if mod.Go != nil {
			asked = "go " + mod.Go.Version
		}
		lines = append(lines, fmt.Sprintf("go.mod asks for %s; the lockset was tested with go %s", asked, lock.Go))
	}
	return strings.Join(append(lines, toolDrift(ctx, dir, lock)...), "\n"), nil
}
