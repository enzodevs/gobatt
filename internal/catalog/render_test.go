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

// 0.8.2 shipped formatted wiring, so its merge base stays formatted after the
// release that follows it.
func TestArchivedServerKeepsItsFormat(t *testing.T) {
	files, err := Render("example.test/api", "API", "2026.12.24", nil)
	if err != nil {
		t.Fatal(err)
	}
	src := files["cmd/server/batteries_gen.go"]
	if formatted, err := format.Source(src); err != nil || !bytes.Equal(src, formatted) {
		t.Fatal("0.8.2 wiring lost its formatting", err)
	}
}

// A job worker keeps two connections of the pool, so a small one is refused.
func TestPoolRoom(t *testing.T) {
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
	if !bytes.Contains(files["internal/platform/db/db.go"], []byte("poolSize(cfg.MaxConns, set)")) || !bytes.Contains(files["internal/jobs/jobs.go"], []byte("size < minPool")) {
		t.Fatal("the pool lost its floor or the worker its check")
	}
	prior, err := Render("example.test/api", "API", "2026.12.24", order)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(prior["internal/platform/db/db.go"], []byte("minPool")) {
		t.Fatal("0.8.2 lost its archived pool")
	}
}

// The race tests run before two smaller steps are reported: their time belongs
// to the step named test, not to the first one printed after them.
func TestGateTimesItsSteps(t *testing.T) {
	files, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, functions, found := strings.Cut(string(files["scripts/gate-check.sh"]), "\nfail=0\n")
	functions, _, ended := strings.Cut(functions, "\n\n")
	if !found || !ended {
		t.Fatal("the gate no longer declares its steps first")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	stub := "fail=0\n" + functions + "\nstep drift pass\nsleep 0.4\nlap; testing=$took\nstep critical pass\nextra=$testing\nstep test pass\nstep vuln \"$1\"\nexit $fail\n"
	for name, data := range map[string][]byte{"gate-check.sh": []byte(stub), "gate-report.py": files["scripts/gate-report.py"]} {
		if err := os.WriteFile(filepath.Join(dir, "scripts", name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("TMPDIR", dir)
	for status, want := range map[string]string{"pass": "check: pass (4 steps, 0 failed)", "fail": "check: fail (4 steps, 1 failed)"} {
		cmd := exec.CommandContext(t.Context(), "python3", "scripts/gate-report.py", status)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		var drift, critical, test, vuln float64
		_, times, _ := strings.Cut(string(out), "seconds: ")
		if _, scan := fmt.Sscanf(times, "drift %f, critical %f, test %f, vuln %f", &drift, &critical, &test, &vuln); scan != nil || (err == nil) != (status == "pass") || !strings.Contains(string(out), want) {
			t.Fatalf("%s: %v %v\n%s", status, scan, err, out)
		}
		if test < 0.4 || critical >= test {
			t.Fatalf("the tests' time went to another step:\n%s", out)
		}
	}
}

// Only a checkout that goes away gives up the safety of its database.
func TestDisposableDatabase(t *testing.T) {
	files, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, setting := range []string{"fsync", "synchronous_commit", "full_page_writes"} {
		if !strings.Contains(string(files["compose.yaml"]), "- "+setting+"=${POSTGRES_FSYNC:-on}\n") {
			t.Error("not safe by default:", setting)
		}
	}
	if !strings.Contains(string(files["scripts/gate-env.py"]), " POSTGRES_FSYNC ") {
		t.Error("the gate would restart the database with other settings")
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())
	if err := os.Mkdir(filepath.Join(os.Getenv("HOME"), ".cache"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"--disposable"}} {
		dir := t.TempDir()
		for _, name := range []string{".env.example", "scripts/local-services.py"} {
			if err := os.WriteFile(filepath.Join(dir, path.Base(name)), files[name], 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.CommandContext(t.Context(), "python3", append([]string{"local-services.py"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		env, err := os.ReadFile(filepath.Join(dir, ".env"))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(env), "\nPOSTGRES_FSYNC=off\n"); got != (args != nil) {
			t.Fatalf("%v: database without fsync = %v", args, got)
		}
	}
}

// Two copies of a project in different directories must compile to the same
// entries of the build cache, whatever flags the host carries: every checkout
// of an agent once added its own copy of each package.
func TestGateSharesTheBuildCache(t *testing.T) {
	backend, err := Render("example.test/app", "app", Current, nil)
	if err != nil {
		t.Fatal(err)
	}
	gate, err := RenderGate(Current)
	if err != nil {
		t.Fatal(err)
	}
	// The gate reads HOME, and with it the flags of `go env -w`.
	cache, err := exec.CommandContext(t.Context(), "go", "env", "GOCACHE").Output()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", strings.TrimSpace(string(cache)))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	settings := filepath.Join(os.Getenv("HOME"), ".config", "go")
	if err := os.MkdirAll(settings, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settings, "env"), []byte("GOFLAGS=-skip=TestBroken\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOFLAGS", "-skip=TestBroken")
	module := map[string][]byte{
		"go.mod":       []byte("module example.test/app\n\ngo 1.27\n"),
		"app.go":       []byte("package app\n\nfunc One() int { return 1 }\n"),
		"app_test.go":  []byte("package app\n\nimport \"testing\"\n\nfunc TestBroken(t *testing.T) { t.Fatal(One()) }\n"),
		".env.example": nil, ".env": nil,
	}
	for name, script := range map[string][]byte{"backend": backend["scripts/gate-env.py"], "gate": gate["scripts/gate-env.py"]} {
		run := func(dir string, args ...string) (string, error) {
			cmd := exec.CommandContext(t.Context(), "python3", append([]string{"-I", "gate-env.py"}, args...)...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
		var entries [2]string
		for i := range entries {
			dir := t.TempDir()
			for file, data := range module {
				if err := os.WriteFile(filepath.Join(dir, file), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "gate-env.py"), script, 0o600); err != nil {
				t.Fatal(err)
			}
			// BuildID names the action and its content; Export is the file in the cache.
			for _, mode := range []string{"-test", "-cover"} { // go list does not take both
				out, err := run(dir, "go", "list", "-export", "-race", mode, "-f", "{{if .Export}}{{if not .Standard}}{{.ImportPath}} {{.BuildID}} {{.Export}}{{end}}{{end}}", "./...")
				if err != nil {
					t.Fatalf("%s: %v\n%s", name, err, out)
				}
				entries[i] += out
			}
			if i == 0 {
				if out, err := run(dir, "go", "test", "./..."); err == nil {
					t.Fatalf("%s: a flag of the host hid a failing test:\n%s", name, out)
				}
			}
		}
		if strings.Count(entries[0], "-d\n") != 4 || entries[0] != entries[1] {
			t.Errorf("%s: two directories, two sets of cache entries:\n%s\n%s", name, entries[0], entries[1])
		}
	}
}
