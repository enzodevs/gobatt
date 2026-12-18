package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
)

func gateModule(t *testing.T) string {
	t.Helper()
	stubCommands(t)
	dir := t.TempDir()
	if err := write(dir, "go.mod", []byte("module example.test/plain\n\ngo 1.26\n")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGateAloneInAnyModule(t *testing.T) {
	dir := gateModule(t)
	const mine = "# Mine\n\nKeep this line.\n"
	if err := write(dir, "AGENTS.md", []byte(mine)); err != nil {
		t.Fatal(err)
	}
	summary, err := InstallGate(dir)
	if err != nil || !strings.Contains(summary, "installed at lockset "+catalog.Current) {
		t.Fatal(summary, err)
	}
	m, err := load(dir)
	if err != nil || m.Kind != catalog.GateKind || m.Module != "example.test/plain" || len(m.Installed) != 0 {
		t.Fatal(m, err)
	}
	// No backend arrives with the gate.
	for _, absent := range []string{"cmd", "internal", "compose.yaml", "scripts/gen.sh", "scripts/e2e.sh", ".gobatt"} {
		if _, err := os.Stat(filepath.Join(dir, absent)); !os.IsNotExist(err) {
			t.Fatalf("%s installed with the gate: %v", absent, err)
		}
	}
	if err := Check(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	if gate, err := GateOnly(dir); err != nil || !gate {
		t.Fatal(gate, err)
	}

	// A changed gate file is a finding, and a refresh brings the release's file back.
	if err := write(dir, ".golangci.yml", []byte("linters: {}\n")); err != nil {
		t.Fatal(err)
	}
	if err := Check(t.Context(), dir); Code(err) != 3 || !strings.Contains(err.Error(), ".golangci.yml") {
		t.Fatalf("changed lint config passed: %v", err)
	}
	if _, err := Doctor(t.Context(), dir); Code(err) != 3 {
		t.Fatalf("doctor accepted a changed gate: %v", err)
	}
	summary, err = InstallGate(dir)
	if err != nil || !strings.Contains(summary, "refreshed to lockset") {
		t.Fatal(summary, err)
	}
	if err := Check(t.Context(), dir); err != nil {
		t.Fatal(err)
	}
	note, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil || !strings.HasPrefix(string(note), mine+"\n# gobatt:begin gate\n") || strings.Count(string(note), "# gobatt:begin gate") != 1 {
		t.Fatalf("AGENTS.md after two installs: %q, %v", note, err)
	}
	report, err := Doctor(t.Context(), dir)
	if err != nil || !strings.Contains(report, "gate only") || !strings.Contains(report, "go.mod asks for go 1.26") || !strings.Contains(report, "golangci-lint on PATH is not the tested") {
		t.Fatal(report, err)
	}
	// With the pinned tools on PATH the report names none.
	lock, err := catalog.Lock(catalog.Current)
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	for name, line := range map[string]string{
		"golangci-lint": strings.TrimPrefix(lock.Modules["github.com/golangci/golangci-lint/v2"], "v"),
		"govulncheck":   "Go: go1.27.5\nScanner: govulncheck@" + lock.Modules["golang.org/x/vuln"] + "\nDB: https://vuln.go.dev",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nprintf '%s\\n' '"+strings.ReplaceAll(line, "\n", "' '")+"'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if report, err = Doctor(t.Context(), dir); err != nil || strings.Contains(report, "on PATH is not") {
		t.Fatal(report, err)
	}
	// A refresh from a renamed folder keeps the recorded name.
	moved := filepath.Join(t.TempDir(), "renamed")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallGate(moved); err != nil {
		t.Fatal(err)
	}
	if after, err := load(moved); err != nil || after.App != m.App {
		t.Fatal(after, err)
	}
}

func TestGateNoteLeavesTheOwnersLines(t *testing.T) {
	for name, tc := range map[string]struct{ before, after string }{
		"absent":         {"", gateNote},
		"no newline":     {"# Mine", "# Mine\n\n" + gateNote},
		"block inside":   {"top\n# gobatt:begin gate\nold\n# gobatt:end gate\nbottom\n", "top\n" + gateNote + "bottom\n"},
		"end unfinished": {"top\n# gobatt:begin gate\nold\n# gobatt:end gate", "top\n" + gateNote},
		"never closed":   {"# gobatt:begin gate\nmine\n", "# gobatt:begin gate\nmine\n\n" + gateNote},
		"other block":    {"# gobatt:begin gate\nmine\n# gobatt:begin core\nx\n# gobatt:end core\n# gobatt:end gate\n", "# gobatt:begin gate\nmine\n# gobatt:begin core\nx\n# gobatt:end core\n# gobatt:end gate\n\n" + gateNote},
	} {
		dir := t.TempDir()
		if tc.before != "" {
			if err := write(dir, "AGENTS.md", []byte(tc.before)); err != nil {
				t.Fatal(err)
			}
		}
		for range 2 {
			if err := noteGate(dir); err != nil {
				t.Fatal(name, err)
			}
			if name == "never closed" || name == "other block" {
				break // the second run finds the block it appended after the owner's
			}
		}
		if got, err := os.ReadFile(filepath.Join(dir, "AGENTS.md")); err != nil || string(got) != tc.after {
			t.Fatalf("%s: %q, %v", name, got, err)
		}
	}
}

func TestGateRefusesWhatIsNotItsOwn(t *testing.T) {
	dir := gateModule(t)
	if err := write(dir, ".golangci.yml", []byte("linters: {}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallGate(dir); Code(err) != 2 || !strings.Contains(err.Error(), ".golangci.yml") {
		t.Fatalf("replaced the owner's lint config: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, ".golangci.yml")); err != nil || string(data) != "linters: {}\n" {
		t.Fatal(string(data), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "gobatt.toml")); !os.IsNotExist(err) {
		t.Fatal("a refused install left a manifest")
	}
	if _, err := InstallGate(t.TempDir()); Code(err) != 2 || !strings.Contains(err.Error(), "go.mod") {
		t.Fatalf("installed outside a module: %v", err)
	}

	backend := filepath.Join(t.TempDir(), "app")
	if _, err := New(t.Context(), backend, "example.test/backend", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallGate(backend); Code(err) != 2 || !strings.Contains(err.Error(), "gobatt upgrade") {
		t.Fatalf("installed the bare gate over a backend: %v", err)
	}
	if gate, err := GateOnly(backend); err != nil || gate {
		t.Fatal(gate, err)
	}
}
