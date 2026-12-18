package catalog

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProductRecipes(t *testing.T) {
	for p, wants := range map[string][]string{
		"batteries/web/recipes/pages.md":                      {"HideWorkspaceRoutes", "retarget both", "positive", "craft.md", "staticData"},
		"core/.agents/skills/gobatt/recipes/core/dev-data.md": {"internal/testkit", "a test of its own"},
		"batteries/signed-links/recipes/download-links.md":    {"huma.Resolver", "ctx.URL().RawQuery", "huma.ErrorWithHeaders"},
	} {
		t.Run(p, func(t *testing.T) {
			data, err := Files.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range wants {
				if !strings.Contains(string(data), want) {
					t.Errorf("missing %q", want)
				}
			}
		})
	}
}

func TestFailedAcceptanceSummary(t *testing.T) {
	backend, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "test-policy.py")
	if err := os.WriteFile(script, backend["scripts/test-policy.py"], 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".guardrails"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "web"), 0o700); err != nil {
		t.Fatal(err)
	}
	for p, data := range map[string]string{
		"go.mod":                       "module example.test/app\n\ngo 1.27.4\n",
		"web/app.go":                   "package web\n",
		".guardrails/e2e-required.txt": "web TestBuiltApp\n",
		"events": `{"Action":"pass","Package":"example.test/app/web","Test":"TestHandler"}
{"Action":"output","Package":"example.test/app/web","Test":"TestBuiltApp","Output":"=== RUN   TestBuiltApp\n"}
{"Action":"output","Package":"example.test/app/web","Test":"TestBuiltApp","Output":"    web_test.go:42: pnpm: exit status 1\n"}
{"Action":"output","Package":"example.test/app/web","Test":"TestBuiltApp","Output":"error: unknown utility class\n"}
{"Action":"fail","Package":"example.test/app/web","Test":"TestBuiltApp"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(t.Context(), "python3", script, "profile", "events")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "acceptance case failed: web/TestBuiltApp: error: unknown utility class") {
		t.Fatalf("%s: %v", out, err)
	}
}
