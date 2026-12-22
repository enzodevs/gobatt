package catalog

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCoreTemplate(t *testing.T) {
	files, err := Render("example.test/app", "Core", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(files["cmd/server/batteries_gen.go"], []byte("Handler: accounts.Handler(mux, options.Middleware, log)")) {
		t.Fatal("server bypasses the shared handler chain or product middleware")
	}
	for _, path := range trustedPaths {
		sum := fmt.Sprintf("%x  %s", sha256.Sum256(files[path]), path)
		if !bytes.Contains(files[".guardrails/SHA256SUMS"], []byte(sum)) {
			t.Fatal(path)
		}
	}
	for p, data := range files {
		if bytes.Contains(data, []byte("example.com/stack")) || bytes.Contains(data, []byte("@@")) {
			t.Fatal(p)
		}
	}
}

// Secrets and local state stay out of the image builder, with or without the web app.
func TestBuildContextLeavesSecretsOut(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, names := range [][]string{nil, {"web"}} {
		order, err := Resolve(entries, names)
		if err != nil {
			t.Fatal(err)
		}
		files, err := Render("example.test/app", "app", Current, order)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"**/.env", ".env.*", "**/.var", ".git", "**/node_modules", "web/dist"} {
			if !strings.Contains("\n"+string(files[".dockerignore"]), "\n"+want+"\n") {
				t.Errorf("%v: %s reaches the image builder", names, want)
			}
		}
	}
}

func TestProductRegistries(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, field, value string }{{"mail", "Mail", "mailer"}, {"blobs", "Bucket", "bucket"}, {"signed-links", "SignedLinks", "ring"}, {"realtime", "Realtime", "realtimeService"}} {
		order, err := Resolve(entries, []string{tc.name})
		if err != nil {
			t.Fatal(err)
		}
		files, err := Render("example.test/app", "app", Current, order)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(files["cmd/server/batteries_gen.go"]), tc.field+": "+tc.value+",") {
			t.Errorf("%s not wired to constructed service", tc.name)
		}
	}
}

func TestAgentOwnsTheStream(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	for _, names := range [][]string{{"ai"}, {"retrieval"}} {
		order, err := Resolve(entries, names)
		if err != nil {
			t.Fatal(err)
		}
		files, err := Render("example.test/split", "split", Current, order)
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"internal/ai/agent.go", "internal/uistream/events.go", "tools/reducer/package.json"} {
			if _, ok := files[path]; !ok {
				t.Fatalf("%v misses %s", names, path)
			}
		}
		src := string(files["cmd/server/batteries_gen.go"])
		tool := strings.Index(src, "sources.RegisterTool(models")
		if (names[0] == "retrieval") != (tool > strings.Index(src, "models, err = ai.New(ctx)")) {
			t.Fatalf("%v: document tool wiring", names)
		}
	}
	if _, err := Resolve(entries, []string{"chat"}); err == nil {
		t.Fatal("chat is a recipe now")
	}
}

func TestSyntheticSchemaMatchesRelease(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range entries {
		if b.Kind == "code" {
			names = append(names, b.Name)
		}
	}
	order, err := Resolve(entries, names)
	if err != nil {
		t.Fatal(err)
	}
	release, err := Render("example.test/app", "app", Current, order)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := Render("example.test/app", "app", "2026.10.0", order)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]int{}
	for p, data := range release {
		if strings.HasPrefix(p, "internal/db/migrations/app/") || strings.HasPrefix(p, "internal/db/queries/app/") {
			t.Fatalf("catalog claims adopter SQL path %s", p)
		}
		if !strings.HasPrefix(p, "internal/db/migrations/") || !strings.HasSuffix(p, ".sql") {
			continue
		}
		owners[path.Dir(p)]++
		if !bytes.Equal(data, fixture[p]) {
			t.Fatal("fixture schema differs:", p)
		}
	}
	for owner, n := range owners {
		want := map[string]int{"webhooks": 3, "payments": 3, "notifications": 2, "auth-password": 2, "auth-code": 2, "auth-oidc": 3, "core": 5}[path.Base(owner)]
		if want == 0 {
			want = 1
		}
		if n != want {
			t.Fatalf("%s: %d migrations", owner, n)
		}
	}
}

func TestAgentContextBudget(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range entries {
		if b.Kind == "code" {
			names = append(names, b.Name)
		}
	}
	order, err := Resolve(entries, names)
	if err != nil {
		t.Fatal(err)
	}
	files, err := Render("example.test/budget", "budget", Current, order)
	if err != nil {
		t.Fatal(err)
	}
	skill := string(files[".agents/skills/gobatt/SKILL.md"])
	context := string(files["AGENTS.md"]) + "\n" + skill
	for _, guidance := range []string{context, string(files[".agents/skills/gobatt/recipes/ai/tool.md"])} {
		for _, term := range []string{"internal/db/migrations/app/", "internal/db/queries/app/", "1000000"} {
			if !strings.Contains(guidance, term) {
				t.Errorf("missing adopter SQL guidance: %s", term)
			}
		}
	}
	for _, doc := range []string{string(files["AGENTS.md"]), skill} {
		for _, term := range []string{"cmd/server/app.go", "internal/<product>", "battery-owned", "commit"} {
			if !strings.Contains(doc, term) {
				t.Errorf("missing product ownership guidance: %s", term)
			}
		}
	}
	for _, key := range []string{"Role", "License", "Maintenance", "Alternative", "Risks"} {
		if !strings.Contains(skill, "\nDependency-"+key+": ") {
			t.Errorf("missing off-catalog trailer template for %s", key)
		}
	}
	tokens := func(s string) int { return (13*len(strings.Fields(s)) + 9) / 10 }
	if n := tokens(context); n > 1200 {
		t.Errorf("default context: %d tokens", n)
	}
	for _, phrase := range []string{"gobatt list", "gobatt add", "recipe-only", "recipes/<battery>", "off-catalog", "commit message", "product-neutral", "gobatt check"} {
		if !strings.Contains(strings.ToLower(skill), phrase) {
			t.Fatal("missing guidance:", phrase)
		}
	}
	for p, data := range files {
		if strings.Contains(p, "/recipes/") && tokens(string(data)) > 700 {
			t.Fatalf("%s: %d tokens", p, tokens(string(data)))
		}
	}
}

func TestCoreProductRecipes(t *testing.T) {
	files, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"access-code", "bulk-sql", "business-customers", "callers", "console", "dev-data", "errors", "http", "pagination", "product-policy", "product-roles", "secrets", "sign-in", "verified-host"} {
		p := ".agents/skills/gobatt/recipes/core/" + name + ".md"
		_, checks, ok := strings.Cut(string(files[p]), "\n## Verification\n")
		if !ok || strings.TrimSpace(checks) == "" || strings.Contains(checks, "\n## ") {
			t.Fatalf("%s: missing final Verification section", p)
		}
	}
}

func TestPreviousBatteryRelease(t *testing.T) {
	const previous = "2026.11.3"
	prior, err := Render("example.test/app", "app", previous, nil)
	if err != nil {
		t.Fatal(err)
	}
	current, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The archived merge base predates formatting of generated wiring.
	old := prior["cmd/server/batteries_gen.go"]
	if formatted, err := format.Source(old); err != nil || bytes.Equal(formatted, old) {
		t.Fatal("archived wiring must retain its original formatting", err)
	}
	if bytes.Equal(prior["scripts/local-services.py"], current["scripts/local-services.py"]) {
		t.Fatal("previous release lost its original gate")
	}
}

func TestLexicalRetrieval(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	order, err := Resolve(entries, []string{"retrieval"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := Render("example.test/fts", "fts", Current, order)
	if err != nil {
		t.Fatal(err)
	}
	for p, content := range files {
		if strings.HasPrefix(p, "internal/db/migrations/") && (bytes.Contains(content, []byte("halfvec")) || bytes.Contains(content, []byte("EXTENSION IF NOT EXISTS vector"))) {
			t.Fatal("lexical schema includes vectors:", p)
		}
	}
	if !strings.Contains(string(files["internal/retrieval/tool.go"]), "[]Strategy{FullText}") {
		t.Fatal("lexical build must expose only fulltext")
	}
	prior, err := ListFor("2026.12.2")
	if err != nil {
		t.Fatal(err)
	}
	order, err = Resolve(prior, []string{"retrieval"})
	if err != nil || len(order) != 3 || order[1].Name != "vector" {
		t.Fatalf("previous release dependencies: %v %v", order, err)
	}
}

func TestInstallationVectorWidth(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	order, err := Resolve(entries, []string{"retrieval", "vector"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := RenderWidth("example.test/portal", "portal", Current, order, 768)
	if err != nil {
		t.Fatal(err)
	}
	for p, needle := range map[string]string{"internal/ai/models.go": "Dimensions = 768", "internal/db/migrations/retrieval_vector/00802_passage_embeddings.sql": "halfvec(768)"} {
		if !strings.Contains(string(files[p]), needle) {
			t.Fatalf("%s missing %s", p, needle)
		}
	}
	if _, err := RenderWidth("example.test/portal", "portal", Current, order, 4001); err == nil {
		t.Fatal("invalid HNSW halfvec width")
	}
}

// The password battery mails links to /account/<purpose>: with the web battery
// each has a public page, and without passwords none is installed.
func TestMailedLinksHavePages(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	render := func(names ...string) map[string][]byte {
		order, err := Resolve(entries, names)
		if err != nil {
			t.Fatal(err)
		}
		files, err := Render("example.test/app", "app", Current, order)
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	alone, both := render("web"), render("web", "auth-password")
	code := "web/src/routes/account.code.tsx"
	if page := render("web", "auth-code")[code]; !bytes.Contains(page, []byte(`createFileRoute("/account/code")({ staticData: { public: true }`)) || alone[code] != nil {
		t.Errorf("%s is not a public page of auth-code", code)
	}
	for _, purpose := range []string{"verify", "reset"} {
		p := "web/src/routes/account." + purpose + ".tsx"
		if !bytes.Contains(both["internal/password/tokens.go"], []byte(strconv.Quote(purpose))) {
			t.Errorf("no mail is sent for %s: remove its page", purpose)
		}
		want := `createFileRoute("/account/` + purpose + `")({ staticData: { public: true }`
		if !bytes.Contains(both[p], []byte(want)) {
			t.Errorf("%s is not a public page", p)
		}
		if alone[p] != nil {
			t.Errorf("%s installed without auth-password", p)
		}
	}
}

// The gate installed alone is the backend's gate minus the steps that need a
// database, generated code and a server, from the same template lines.
func TestGateAlone(t *testing.T) {
	gate, err := RenderGate(Current)
	if err != nil {
		t.Fatal(err)
	}
	backend, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	for p, data := range gate {
		text := string(data)
		for _, backendOnly := range []string{"gobatt:", "@@", "docker compose", "generated-drift", "e2e", "huma", "problem.Write", "internal/db", ".env.example", "AI_FAKE"} {
			if strings.Contains(text, backendOnly) {
				t.Fatalf("gate-only %s mentions %q", p, backendOnly)
			}
		}
		if strings.Contains(string(backend[p]), "gobatt:only") || strings.Contains(string(backend[p]), "gobatt:end-only") {
			t.Fatalf("backend %s keeps a marker", p)
		}
	}
	// Both renders must still be programs, and the gate's own policy must judge a module.
	for kind, files := range map[string]map[string][]byte{"gate": gate, "backend": backend} {
		dir := t.TempDir()
		for _, p := range gatePaths {
			if strings.HasPrefix(p, "scripts/") {
				if err := os.WriteFile(filepath.Join(dir, path.Base(p)), files[p], 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, check := range [][]string{{"bash", "-n", "check.sh"}, {"bash", "-n", "gate-check.sh"}, {"bash", "-n", "vuln.sh"}, {"python3", "-m", "py_compile", "gate-env.py", "gate-report.py", "test-policy.py"}} {
			cmd := exec.CommandContext(t.Context(), check[0], check[1:]...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s %v: %v\n%s", kind, check, err, out)
			}
		}
	}
	module := t.TempDir()
	for p, data := range map[string]string{
		"go.mod": "module example.test/plain\n\ngo 1.27.5\n", "a/a.go": "package a\n", "b/b.go": "package b\n", "profile": "mode: atomic\n",
		"policy.py": string(gate["scripts/test-policy.py"]),
		"pass":      `{"Action":"pass","Package":"example.test/plain/a","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"example.test/plain/b","Test":"TestB"}`,
		"untested":  `{"Action":"pass","Package":"example.test/plain/a","Test":"TestA"}`,
		"skipped":   `{"Action":"pass","Package":"example.test/plain/a","Test":"TestA"}` + "\n" + `{"Action":"skip","Package":"example.test/plain/b","Test":"TestB"}`,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(module, p)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(module, p), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for events, want := range map[string]string{"pass": "", "untested": "", "skipped": "skipped test: TestB"} {
		cmd := exec.CommandContext(t.Context(), "python3", "policy.py", "profile", events)
		cmd.Dir = module
		out, err := cmd.CombinedOutput()
		if (want == "") != (err == nil) || !strings.Contains(string(out), want) {
			t.Fatalf("gate policy on %s: %v\n%s", events, err, out)
		}
	}
	if len(gate) != len(gatePaths)+1 || !strings.Contains(string(gate[".guardrails/SHA256SUMS"]), "  scripts/test-policy.py\n") {
		t.Fatalf("gate files: %d", len(gate))
	}
	if !bytes.Equal(gate[".golangci.yml"], gate[".guardrails/golangci.yml"]) {
		t.Fatal("the lint config and its trusted copy differ")
	}
	lock, err := Lock(Current)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gate["scripts/gate-check.sh"]), "nilaway@"+lock.Modules["go.uber.org/nilaway"]) {
		t.Fatal("gate does not pin NilAway")
	}
	for _, kept := range []string{"docker compose", "scripts/e2e.sh", "internal/db/sqlc"} {
		if !strings.Contains(string(backend["scripts/gate-check.sh"]), kept) {
			t.Fatalf("backend gate lost %q", kept)
		}
	}
	if !strings.Contains(string(backend[".golangci.yml"]), "problem.Write") || !strings.Contains(string(backend["scripts/test-policy.py"]), "e2e-required.txt") {
		t.Fatal("backend gate lost its own rules")
	}
	// Vet-style steps run in both: the gate alone drops no check a plain module can run.
	for _, step := range []string{"step drift", "step coverage", "step fmt", "step lint", "step nolint", "step suppress", "step nilaway", "step critical", "step statements", "step test", "step vuln"} {
		if !strings.Contains(string(gate["scripts/gate-check.sh"]), step) {
			t.Fatalf("gate alone lost %q", step)
		}
	}
	if _, err := RenderGate("2026.12.21"); err == nil {
		t.Fatal("a release from before the gate could be installed alone rendered one")
	}
}

func TestFormattedServer(t *testing.T) {
	files, err := Render("example.test/api", "API", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	src := files["cmd/server/batteries_gen.go"]
	formatted, err := format.Source(src)
	if err != nil || !bytes.Equal(src, formatted) {
		t.Fatal("server needs gofmt", err)
	}
}

func TestShortJobPollingPolicy(t *testing.T) {
	entries, err := List()
	if err != nil {
		t.Fatal(err)
	}
	order, err := Resolve(entries, []string{"jobs"})
	if err != nil {
		t.Fatal(err)
	}
	files, err := Render("example.test/api", "API", Current, order)
	if err != nil {
		t.Fatal(err)
	}
	// Pin the queue configuration directly, not how fast a loaded CI runner can execute 24 jobs.
	jobs := string(files["internal/jobs/jobs.go"])
	if !strings.Contains(jobs, "pollInterval = 100 * time.Millisecond") || !strings.Contains(jobs, "dbos.WithQueueBasePollingInterval(pollInterval)") {
		t.Fatal("worker must refill free slots at the configured short interval")
	}
	prior, err := Render("example.test/api", "API", "2026.12.23", order)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(prior["internal/jobs/jobs_test.go"], []byte("func TestShortJobsStartWithoutWaitingForTheNextSecond(")) {
		t.Fatal("0.8.1 lost its archived jobs test")
	}
	tests := string(files["internal/jobs/jobs_test.go"])
	if !strings.Contains(tests, "func TestShortJobsDrainAcrossBatches(") || strings.Contains(tests, "time.After(3 * time.Second)") {
		t.Fatal("test queue progress without a three-second throughput target")
	}
}

func TestPostgresReadiness(t *testing.T) {
	files, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	compose := string(files["compose.yaml"])
	for _, want := range []string{"postgres:\n    init: true", "psql -XAtw -h 127.0.0.1", `-U "$${POSTGRES_USER}" -d "$${POSTGRES_DB}"`, `SELECT NOT pg_is_in_recovery()`, "grep -qx t"} {
		if !strings.Contains(compose, want) {
			t.Errorf("missing postgres readiness safeguard: %s", want)
		}
	}
	prior, err := Render("example.test/app", "app", "2026.12.23", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(prior["compose.yaml"], []byte("pg_isready")) {
		t.Fatal("prior release lost its original health check")
	}
}
