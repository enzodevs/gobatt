package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/enzodevs/gobatt/internal/catalog"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args string
		code int
		want string
	}{{"list", 0, "auth-password"}, {"list", 0, `"name":"core"`}, {"show core", 0, ".agents/skills/gobatt/recipes/core/dev-data.md"}, {"version", 0, catalog.Version}, {"", 2, "usage"}, {"bad", 2, "unknown"}, {"help", 0, "prefetch"}, {"list stray", 2, "unexpected"}} {
		var out bytes.Buffer
		if got := run(t.Context(), append(strings.Fields(tc.args), "--json"), &out, &out); got != tc.code {
			t.Fatalf("%q exit %d", tc.args, got)
		}
		var r result
		if err := json.Unmarshal(out.Bytes(), &r); err != nil || !strings.Contains(out.String(), tc.want) || r.Code != tc.code {
			t.Fatalf("%q: %s", tc.args, &out)
		}
	}
	var out bytes.Buffer
	if run(t.Context(), []string{"version"}, &out, &out) != 0 || !strings.Contains(out.String(), "lockset") {
		t.Fatal(&out)
	}
}

func TestGateOnlyProjectRefusesBackendCommands(t *testing.T) {
	t.Chdir(t.TempDir())
	manifest := "module = 'example.test/plain'\napp = 'plain'\ngobatt_version = '" + catalog.Version + "'\nlockset = '" + catalog.Current + "'\nkind = 'gate'\ninstalled = []\n"
	if err := os.WriteFile("gobatt.toml", []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range []string{"add jobs", "remove jobs", "upgrade", "upgrade --check", "prefetch"} {
		var out, diagnostics bytes.Buffer
		if code := run(t.Context(), strings.Fields(args), &out, &diagnostics); code != 2 || !strings.Contains(diagnostics.String(), "only the gate") {
			t.Fatalf("%q exit %d: %s", args, code, &diagnostics)
		}
	}
}

func TestActionableCommandErrors(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range []string{"", "bogus", "new", "list unknown", "show unknown", "add", "remove", "doctor extra", "check extra", "prefetch extra", "gate", "gate extra", "upgrade --bad", "help extra", "version extra", "add jobs", "remove jobs", "check", "doctor", "upgrade"} {
		var out, diagnostics bytes.Buffer
		code := run(t.Context(), strings.Fields(args), &out, &diagnostics)
		lines := strings.Split(strings.TrimSpace(diagnostics.String()), "\n")
		if code != 2 || out.Len() != 0 || len(lines) > 3 {
			t.Fatalf("%q exit %d stdout=%q stderr=%q", args, code, out.String(), diagnostics.String())
		}
		for _, line := range lines {
			if !strings.Contains(line, "`") {
				t.Fatalf("%q has no actionable error: %q", args, line)
			}
		}
		if args == "add jobs" && !strings.Contains(diagnostics.String(), "no gobatt.toml") {
			t.Fatal(&diagnostics)
		}
	}
}

func TestListBudgetAndShowDetails(t *testing.T) {
	var out bytes.Buffer
	if run(t.Context(), []string{"list", "--json"}, &out, &out) != 0 || out.Len() > 3000 {
		t.Fatalf("list response: %d bytes", out.Len())
	}
	var list struct {
		Batteries []map[string]json.RawMessage `json:"batteries"`
	}
	if err := json.Unmarshal(out.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	for _, row := range list.Batteries {
		if len(row) != 4 || row["name"] == nil || row["kind"] == nil || row["status"] == nil || row["requires"] == nil {
			t.Fatal(row)
		}
	}
	out.Reset()
	if run(t.Context(), []string{"show", "ai", "--json"}, &out, &out) != 0 {
		t.Fatal(&out)
	}
	for _, want := range []string{"license", "version", "recipes", "files", "internal/ai/agent.go"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(want, &out)
		}
	}
}

func TestMultilineBadArgumentHasOneActionableDiagnostic(t *testing.T) {
	var out, diagnostics bytes.Buffer
	if code := run(t.Context(), []string{"bad\nname\nwith\na `quote"}, &out, &diagnostics); code != usage {
		t.Fatal(code)
	}
	if strings.Count(diagnostics.String(), "\n") != 1 || !strings.Contains(diagnostics.String(), "`gobatt help`") {
		t.Fatal(diagnostics.String())
	}
}

func TestPrefetchSelection(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		args string
		want string
	}{{"", "auth-password"}, {"--core-only", ""}, {"--with chat", "auth-password,chat"}, {"--core-only --with ai,rag", "ai,rag"}} {
		names, err := prefetchSelection(strings.Fields(tc.args))
		if err != nil || strings.Join(names, ",") != tc.want {
			t.Fatalf("%q: %v %v", tc.args, names, err)
		}
	}
	manifest := "gobatt_version = \"" + catalog.Version + "\"\nlockset = \"" + catalog.Current + "\"\ninstalled = [\"ai\", \"chat\"]\n"
	if err := os.WriteFile("gobatt.toml", []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if names, err := prefetchSelection(nil); err != nil || strings.Join(names, ",") != "ai,chat" {
		t.Fatalf("project selection: %v %v", names, err)
	}
}

func TestHelpSaysWhatIsCommitted(t *testing.T) {
	t.Chdir(t.TempDir())
	for command, want := range map[string]string{
		"add --help": "never contains your own changes", "add payments --help": "never contains your own changes",
		"remove -h": "commits the result itself", "upgrade --help": "refuses other untracked files",
		"new --help": "first commit", "doctor --help": "Changes nothing", "help": "--help",
	} {
		var out, diagnostics bytes.Buffer
		if code := run(t.Context(), strings.Fields(command), &out, &diagnostics); code != ok || !strings.Contains(out.String(), want) {
			t.Errorf("%q exit %d: %s%s", command, code, &out, &diagnostics)
		}
	}
}
