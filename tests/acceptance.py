"""Exercise the installed command against real disposable Go repositories."""

import concurrent.futures
import contextlib
import json
import os
from pathlib import Path
import shutil
import shlex
import re
import subprocess
import tempfile
import time
import tomllib
import zipfile

ROOT = Path(__file__).resolve().parents[1]
CACHE = Path.home() / ".cache" / "gobatt-tmp"
CACHE.mkdir(parents=True, exist_ok=True)
os.environ["TMPDIR"] = str(CACHE)
tempfile.tempdir = str(CACHE)
for key in (
    "COMPOSE_PROJECT_NAME",
    "COMPOSE_FILE",
    "POSTGRES_PORT",
    "TIKA_PORT",
    "GEMINI_API_KEY",
    "GEMINI_API_KEY_FILE",
    "GOBATT_POSTGRES_PORT",
    "GOBATT_TIKA_PORT",
):
    os.environ.pop(key, None)
os.environ["AI_FAKE"] = "1"


def run(args, cwd, want=0, env=None):
    result = subprocess.run(
        list(map(str, args)),
        cwd=cwd,
        env=os.environ | (env or {}),
        text=True,
        stdin=subprocess.DEVNULL,
        start_new_session=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if result.returncode != want:
        raise RuntimeError(
            f"{cwd}: {args} returned {result.returncode}, expected {want}\n{result.stderr}{result.stdout}"
        )
    return (result.stdout if "--json" in args and want == 0 else result.stderr + result.stdout).strip()


def commit(cwd, msg):
    run(["git", "add", "."], cwd)
    run(
        [
            "git",
            "-c",
            "user.name=acceptance",
            "-c",
            "user.email=test@localhost",
            "commit",
            "-qm",
            msg,
        ],
        cwd,
    )


def status(cwd):
    assert run(["git", "status", "--porcelain"], cwd) == ""
    return run(["git", "rev-parse", "HEAD"], cwd), (cwd / "go.mod").read_bytes()


def stop(cwd):
    if (cwd / ".env").exists():
        run(["docker", "compose", "down", "--volumes", "--remove-orphans"], cwd)


@contextlib.contextmanager
def services(cwd):
    try:
        if (cwd / ".env").exists():
            run(["docker", "compose", "up", "-d", "--wait"], cwd)
        else:
            run(["python3", "scripts/local-services.py"], cwd)
            run(["docker", "compose", "up", "-d", "--wait"], cwd)
        yield
    finally:
        stop(cwd)


def shell(cwd, script):
    return run(
        ["bash", "-ec", "set -a; source .env.example; source .env; set +a; " + script],
        cwd,
    )


def clone(src, dest):
    run(["git", "clone", "--quiet", "--local", src, dest], src)
    return dest


def new(binary, dest, extra, env=None, limited=True):
    start = time.monotonic()
    out = run(
        [binary, "new", dest, "--module", "example.test/acceptance", *extra, "--json"],
        ROOT,
        env=env,
    )
    sec = time.monotonic() - start
    assert json.loads(out)["code"] == 0 and status(dest)[0]
    if limited:
        assert sec <= 180, f"warm generation exceeded 180 seconds: {sec:.1f}"
    print(f"new {' '.join(extra)}: {sec:.1f}s", flush=True)
    return sec


def selection(app):
    return tuple(
        sorted(tomllib.loads((app / "gobatt.toml").read_text()).get("installed") or [])
    )


def lifecycle(binary, core, battery):
    with tempfile.TemporaryDirectory(prefix="gobatt-cycle-") as tmp:
        app = clone(core, Path(tmp) / "app")
        run([binary, "add", battery], app)
        status(app)
        covered = selection(app)
        if battery == "auth-password":
            assert "required by" in run([binary, "remove", "mail"], app, want=2)
        run([binary, "remove", battery], app)
        status(app)
        manifest = tomllib.loads((app / "gobatt.toml").read_text())
        assert battery in covered, f"{battery} was never installed"
        assert battery not in (manifest.get("installed") or []), f"{battery} still installed"
        assert battery in manifest.get("removed", []), f"{battery} missing from removed"
        owner = ROOT / "internal/catalog/batteries" / battery / "files"
        packages = {p.parent.relative_to(owner) for p in owner.glob("internal/**/*.go.tmpl")}
        assert packages, f"{battery} has no owned package to verify"
        for package in packages:
            assert not (app / package).exists(), f"{battery} retained {package}"
        print(f"add/remove {battery}: passed", flush=True)
        return [covered, selection(app)]


def noop_removal(installed_app, scratch):
    noop = scratch / "noop-gobatt"
    noop.write_text("#!/bin/sh\nexit 0\n")
    noop.chmod(0o700)
    try:
        lifecycle(noop, installed_app, "jobs")
    except AssertionError as error:
        assert "jobs" in str(error), error
    else:
        raise AssertionError("lifecycle counted a no-op jobs removal")


def probes(binary, all_app, batteries):
    # Each mutation gets a clean checkout. Use the candidate's real gate, and
    # independently require the named regression test to fail on that mutation.
    lint_probes = {
        "musttag": """package httpx

import "encoding/json"

func MarshalProbe() ([]byte, error) {
	return json.Marshal(struct{ Value int }{Value: 1})
}
""",
        "nilnil": """package httpx

func PointerProbe() (*int, error) { return nil, nil }
""",
        "recvcheck": """package httpx

type ReceiverProbe int

func (r ReceiverProbe) Value() int { return int(r) }

func (r *ReceiverProbe) Set(value int) { *r = ReceiverProbe(value) }
""",
    }
    for battery in [*batteries, "nilaway", "sumtype", *lint_probes]:
        with tempfile.TemporaryDirectory(prefix="gobatt-probe-") as tmp:
            app = clone(all_app, Path(tmp) / "app")
            for folder in ["schema", "reducer"]:
                run(
                    [
                        "pnpm",
                        "--dir",
                        "tools/" + folder,
                        "install",
                        "--frozen-lockfile",
                    ],
                    app,
                )
            with services(app):
                if battery in lint_probes:
                    (app / "internal/platform/httpx/lintprobe.go").write_text(lint_probes[battery])
                elif battery == "sumtype":
                    p = app / "internal/chat/admission.go"
                    src = p.read_text()
                    marker = 'case interrupted:\n\t\t\tstate = "interrupted"'
                    assert src.count(marker) == 1
                    p.write_text(src.replace(marker, ""))
                elif battery == "nilaway":
                    p = app / "internal/platform/httpx/nilprobe.go"
                    p.write_text(
                        'package httpx\n\nfunc nilProbe(m map[string]*int) int { return *m["absent"] }\n'
                    )
                else:
                    probe = json.loads(
                        (
                            ROOT
                            / "internal/catalog/batteries"
                            / battery
                            / "probes/regression.json"
                        ).read_text()
                    )
                    p = app / probe["path"]
                    src = p.read_text()
                    assert src.count(probe["old"]) == 1, (battery, probe["old"])
                    p.write_text(src.replace(probe["old"], probe["new"]))
                    out = run(
                        [
                            "bash",
                            "-ec",
                            'set -a; source .env; set +a; go test -count=1 -run "$1" "$2"',
                            "probe",
                            probe["test"],
                            "./" + str(p.parent.relative_to(app)),
                        ],
                        app,
                        want=1,
                    )
                    assert "--- FAIL: " + probe["test"] in out, out
                    if battery == "chat":
                        assert "corrupt" in out and (
                            "pinned reducer:" in out or "persisted parts differ" in out
                        ), out
                out = run(["scripts/check.sh", "fast"], app, want=1)
                if battery in lint_probes:
                    assert "lint         fail" in out and "lintprobe.go" in out and f"({battery})" in out, out
                elif battery == "sumtype":
                    assert "lint         fail" in out and "gochecksumtype" in out and "interrupted" in out, out
                else:
                    assert ("nilaway      fail" if battery == "nilaway" else "test         fail") in out, out
                print(f"defect {battery}: rejected", flush=True)


def validator_schema(core, scratch):
    # Stop at the first external check so this exercises only the diff criterion.
    shim = scratch / "validator-bin"
    shim.mkdir()
    (shim / "gobatt").write_text("#!/bin/sh\nexit 42\n")
    (shim / "gobatt").chmod(0o700)
    env = {"PATH": str(shim) + os.pathsep + os.environ["PATH"]}
    for kind in ["migrations", "queries"]:
        app = clone(core, scratch / ("validator-" + kind))
        baseline = status(app)[0]
        folder = Path("internal/db") / kind
        owned = folder / "app" / "1000000_bookmarks.sql"
        misplaced = folder / "core" / owned.name
        (app / owned).write_text("-- product SQL\n")
        commit(app, "Add app SQL")
        args = [ROOT / "tests/validator.sh", app, baseline]
        run(args, app, want=42, env=env)
        run(["git", "mv", owned, misplaced], app)
        commit(app, "Put product SQL under core")
        out = run(args, app, want=1, env=env)
        assert str(misplaced) in out and str(folder / "app") in out, out
    print("validator diff accepts app SQL and rejects gobatt-owned destinations", flush=True)


def validator_code(rich, scratch):
    app = clone(rich, scratch / "validator-code")
    baseline = status(app)[0]
    path = Path("internal/jobs/jobs.go")
    hook = app / "cmd/server/app.go"
    hook.write_text(hook.read_text() + "\n// Product registration.\n")
    product = app / "internal/bookmarks/bookmarks.go"
    product.parent.mkdir()
    product.write_text("package bookmarks\n")
    commit(app, "Register product service")
    args = [ROOT / "tests/validator.sh", app, baseline]
    env = {"PATH": str(scratch / "validator-bin") + os.pathsep + os.environ["PATH"]}
    run(args, app, want=42, env=env)
    (app / path).write_text((app / path).read_text() + "\n// Product-specific change.\n")
    commit(app, "Edit jobs service")
    out = run(args, app, want=1, env=env)
    assert str(path) in out, out
    print("validator diff accepts product Go and rejects an edited jobs file", flush=True)


def validator_evidence(core, scratch):
    # Exercise the real diff and Git trailer parser. Stop at the subsequent Go tests.
    app = clone(core, scratch / "validator-evidence")
    baseline = status(app)[0]
    (app / ".env").touch()
    shim = scratch / "evidence-bin"
    shim.mkdir()
    for name, script in {"gobatt": "echo 'untested drift: example.test/phone'",
                         "go": "exit 42"}.items():
        (shim / name).write_text("#!/bin/sh\n" + script + "\n")
        (shim / name).chmod(0o700)
    env = {"PATH": str(shim) + os.pathsep + os.environ["PATH"]}
    args = [ROOT / "tests/validator.sh", app, baseline]
    hook = app / "cmd/server/app.go"

    def decision(message):
        with hook.open("a") as file:
            file.write("\n// DefineScoped product tool\n")
        commit(app, message)

    evidence = ["Dependency-Role: phone parsing", "Dependency-License: MIT",
                "Dependency-Maintenance: monthly metadata releases",
                "Dependency-Alternative: static regexp lacks country metadata",
                "Dependency-Risks: metadata can lag national plans"]

    def rejected():
        assert "Dependency-Risks:" in run(args, app, want=1, env=env)

    decision("Consider license, maintenance, alternatives and risks")
    rejected()
    decision("Choose phone library\n\n" + "\n".join(evidence[:-1]))
    decision("Record metadata lag\n\n" + evidence[-1])
    rejected()
    decision("Empty value\n\n" + "\n".join([*evidence[:-1], "Dependency-Risks:"]))
    rejected()
    decision("Choose maintained numbering metadata\n\n" + "\n".join(evidence))
    run(args, app, want=42, env=env)
    print("validator requires five nonempty curation trailers in one commit", flush=True)


def restore(binary, core, scratch):
    app = clone(core, scratch / "rollback")
    before = status(app)
    shim = scratch / "failure-bin"
    shim.mkdir()
    (shim / "govulncheck").write_text(
        '#!/bin/sh\nif test -d internal/password; then echo planted-candidate-failure;exit 1;fi\nexec ' + shlex.quote(shutil.which("govulncheck")) + ' "$@"\n'
    )
    (shim / "govulncheck").chmod(0o700)
    out = run(
        [binary, "add", "auth-password"],
        app,
        want=3,
        env={
            "PATH": str(shim) + os.pathsep + os.environ["PATH"],
        },
    )
    assert "planted-candidate-failure" in out and status(app) == before
    print("candidate rollback: passed", flush=True)


def data(binary, core, scratch):
    app = clone(core, scratch / "rows")
    run([binary, "add", "webhooks"], app)
    with services(app):
        shell(app, "go run ./cmd/migrate")

        def query(sql):
            return run(
                [
                    "docker",
                    "compose",
                    "exec",
                    "-T",
                    "postgres",
                    "psql",
                    "-v",
                    "ON_ERROR_STOP=1",
                    "-U",
                    "app",
                    "-d",
                    "app",
                    "-Atc",
                    sql,
                ],
                app,
            )

        wid = query("SELECT uuidv7()")
        query(
            f"INSERT INTO workspaces(id,name) VALUES('{wid}','retain'); INSERT INTO webhook_events(workspace_id,event_id,kind,payload) VALUES('{wid}','retained','test','test')"
        )
        run([binary, "remove", "--drop-data", "webhooks"], app)
        assert (app / ".gobatt/review/webhooks-down.sql").is_file()
        assert (
            query("SELECT count(*) FROM webhook_events WHERE event_id='retained'")
            == "1"
        )
        run([binary, "add", "webhooks"], app)
        shell(app, "go run ./cmd/migrate")
        assert (
            query("SELECT count(*) FROM webhook_events WHERE event_id='retained'")
            == "1"
        )
        assert (
            query(
                "SELECT count(*) FROM goose_db_version WHERE version_id=501 AND is_applied"
            )
            == "1"
        )
        path = app / "cmd/server/consumer.go"
        path.write_text(
            'package main\n\nimport _ "example.test/acceptance/internal/webhooks"\n'
        )
        commit(app, "Off-battery consumer")
        assert "consumer.go" in run([binary, "remove", "webhooks"], app, want=2)
    print("migration resume, retained row and external consumer: passed", flush=True)


def migration_collision(core, scratch):
    app = clone(core, scratch / "duplicate-migration")
    retained = app / "internal/db/migrations/retired/1_owner.sql"
    retained.parent.mkdir()
    retained.write_text("-- +goose Up\nSELECT 1;\n")
    # No server is reachable. Validation must finish before any SQL connection.
    out = run(["go", "run", "./cmd/migrate"], app, want=1,
              env={"DATABASE_URL": "postgres://localhost:1/missing?connect_timeout=1"})
    assert "core/00001_accounts.sql" in out and "retired/1_owner.sql" in out, out
    retained.unlink()
    for owner, version in [("app", 999999), ("core", 1000000)]:
        path = app / f"internal/db/migrations/{owner}/{version}_range.sql"
        path.parent.mkdir(exist_ok=True)
        path.write_text("-- +goose Up\nSELECT 1;\n")
        out = run(["go", "run", "./cmd/migrate"], app, want=1,
                  env={"DATABASE_URL": "postgres://localhost:1/missing?connect_timeout=1"})
        assert path.name in out and "1000000" in out, out
        path.unlink()
    print("duplicate migration and reserved ID violations: rejected", flush=True)


def dotenv_gate(core):
    env = core / ".env"
    original = env.read_bytes()
    marker = core / "dotenv-was-executed"
    try:
        env.write_bytes(original + b"\nCHAT_SYSTEM_PROMPT=$(touch dotenv-was-executed)\nexit 0\nPATH=/missing\n")
        with tempfile.TemporaryDirectory() as tmp:
            scanner = Path(tmp) / "govulncheck"
            scanner.write_text("#!/bin/sh\nseq 1 30\nexit 1\n")
            scanner.chmod(0o700)
            out = run(["scripts/check.sh"], core, want=1,
                      env={"PATH": tmp + os.pathsep + os.environ["PATH"]})
        assert not marker.exists() and out.endswith("check: fail (14 steps, 1 failed)"), out
        assert len(out.splitlines()) <= 22 and "vuln         fail" in out, out
        log = Path(re.search(r"(?m)^Full log: (.+)$", out)[1])
        raw = log.read_text()
        assert "30" in raw and "Go race test events" in raw and '"Action":"pass"' in raw, raw
        for step in ("drift", "compose", "generated", "coverage", "fmt", "lint", "nolint", "suppress",
                     "nilaway", "critical", "statements", "test", "e2e"):
            assert re.search(rf"(?m)^{step}\s+pass$", raw), raw
        log.unlink()
    finally:
        env.write_bytes(original)
        marker.unlink(missing_ok=True)
        stop(core)
    print("dotenv data: every gate step ran", flush=True)


def doctor(binary, core, scratch):
    app = clone(core, scratch / "health")
    assert "gate integrity verified" in run([binary, "doctor"], app)
    p = app / "scripts/check.sh"
    p.write_text(p.read_text() + "\n# changed\n")
    sums = app / ".guardrails/SHA256SUMS"
    import hashlib

    sums.write_text(
        "".join(
            f"{hashlib.sha256((app / path).read_bytes()).hexdigest()}  {path}\n"
            for path in [
                line.split("  ", 1)[1] for line in sums.read_text().splitlines()
            ]
        )
    )
    assert "scripts/check.sh" in run([binary, "doctor"], app, want=3)
    run(["git", "restore", "."], app)
    p = app / "go.mod"
    p.write_text(re.sub(r"(?m)^go [0-9.]+$", "go 1.26.3", p.read_text()))
    assert "toolchain mismatch" in run([binary, "doctor"], app, want=2)
    run(["git", "restore", "."], app)
    p = app / "gobatt.toml"
    p.write_text(
        re.sub(r"(?m)^gobatt_version = .*", "gobatt_version = '9.0.0'", p.read_text())
    )
    assert "go install" in run([binary, "doctor"], app, want=2)
    print("doctor tampering, toolchain and minimum binary version: passed", flush=True)


def core_product_hook(core, scratch):
    app = clone(core, scratch / "core-product")
    assert not selection(app)
    (app / "internal/db/migrations/app/1000000_status.sql").write_text(
        "-- +goose Up\nCREATE TABLE product_status (message text NOT NULL);\n"
        "INSERT INTO product_status VALUES ('online');\n")
    (app / "internal/db/queries/app/status.sql").write_text(
        "-- name: ProductStatus :one\nSELECT message FROM product_status LIMIT 1;\n")
    (app / "cmd/server/app.go").write_text("""package main

import (
    "errors"
    "net/http"
    "example.test/acceptance/internal/tenancy"
)

func configure(o *appOptions) {
    o.WorkspaceScope = func(t tenancy.Service) tenancy.Scope { return tenancy.Scope{Service: t, Implicit: true} }
}

func registerApp(r registries) error {
    if r.Pool == nil || r.Logger == nil || r.Auth == nil || r.Access.Service.Auth != r.Auth || !r.Access.Implicit {
        return errors.New("incomplete product dependencies")
    }
    r.Mux.HandleFunc("GET /product-status", func(w http.ResponseWriter, req *http.Request) {
        message, err := r.Queries.ProductStatus(req.Context())
        if err != nil {
            http.Error(w, "query failed", http.StatusInternalServerError)
            return
        }
        _, _ = w.Write([]byte(message))
    })
    return nil
}
""")
    run(["sqlc", "generate"], app)
    server = scratch / "product-server"
    run(["go", "build", "-o", server, "./cmd/server"], app)
    with services(app):
        shell(app, "go run ./cmd/migrate")
        out = shell(app, shlex.quote(str(server)) + """ serve >server.log 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true' EXIT
for ((i=0; i<100; i++)); do
    if ! kill -0 "$pid"; then cat server.log >&2; exit 1; fi
    if curl -fsS "$PUBLIC_URL/product-status" 2>/dev/null; then exit 0; fi
    sleep 0.1
done
cat server.log >&2
exit 1""")
        assert out == "online", out
    print("core-only product handler read app SQL through registerApp", flush=True)


def schema_upgrade(source, core, scratch):
    app = clone(core, scratch / "schema-upgrade")
    schema = Path("internal/db/migrations/app/1000000_bookmarks.sql")
    query = Path("internal/db/queries/app/bookmarks.sql")
    (app / schema).write_text("-- +goose Up\nCREATE TABLE bookmarks (id int PRIMARY KEY, workspace_id uuid REFERENCES workspaces, title text NOT NULL);\n")
    (app / query).write_text("-- name: BookmarkTitle :one\nSELECT title FROM bookmarks WHERE id = $1;\n")
    run(["sqlc", "generate"], app)
    generated = app / "internal/db/sqlc/bookmarks.sql.go"
    assert "BookmarkTitle" in generated.read_text()
    commit(app, "Add product bookmarks")
    before = status(app)[0]

    # Build the next lockset only in the disposable source checkout. Archive the
    # actual tested templates, including tracked candidate edits in a CI build.
    manifest = tomllib.loads((app / "gobatt.toml").read_text())
    old = manifest["lockset"]
    prefix, patch = old.rsplit(".", 1)
    new_id = f"{prefix}.{int(patch) + 1}"
    catalog = source / "internal/catalog"
    locks = catalog / "locksets"
    archive = locks / old / "templates.zip"
    with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as templates:
        for path in run(["git", "ls-files", "-z", "--", "core", "batteries"], catalog).split("\x00"):
            if path:
                templates.write(catalog / path, path)
    lock = json.loads((locks / (old + ".json")).read_text())
    lock["id"] = new_id
    candidate = locks / (new_id + ".json")
    candidate.write_text(json.dumps(lock, indent=2) + "\n")
    (locks / new_id).mkdir()
    graphs = [locks / new_id / ("graph." + ext) for ext in ("mod", "sum")]
    for graph in graphs:
        shutil.copyfile(locks / old / graph.name, graph)
    code = catalog / "catalog.go"
    text = code.read_text().replace(f'Current = "{old}"', f'Current = "{new_id}"')
    code.write_text(text.replace('if id != "2026.11.1"', f'if id != "{old}" && id != "2026.11.1"'))
    shipped = [*catalog.glob("core/internal/db/migrations/*/*.sql"), *catalog.glob("batteries/*/migrations/*.sql")]
    used_ids = {int(path.name.split("_", 1)[0]) for path in shipped}
    core_id = next(version for version in range(1, 1000000) if version not in used_ids)
    core_migration = Path(f"internal/db/migrations/core/{core_id:05d}_upgrade_probe.sql")
    fixture = catalog / "core" / core_migration
    fixture.write_text("-- +goose Up\nCREATE TABLE core_upgrade_probe (id int PRIMARY KEY);\n")
    run(["git", "add", "--", archive, candidate, fixture, *graphs], source)
    run(["scripts/embed.sh"], source)
    future = scratch / "schema-gobatt"
    run(["go", "build", "-o", future, "./cmd/gobatt"], source)

    def sql(statement):
        return run(["docker", "compose", "exec", "-T", "postgres", "psql",
                    "-v", "ON_ERROR_STOP=1", "-U", "app", "-d", "app", "-Atc", statement], app)

    with services(app):
        shell(app, "go run ./cmd/migrate")
        sql("INSERT INTO bookmarks(id,title) VALUES (1,'kept')")
        assert str(core_migration) in run([future, "upgrade", "--check"], app)
        run([future, "upgrade"], app)
        status(app)
        assert run(["git", "diff", "--name-only", before, "HEAD", "--", schema.parent, query.parent], app) == ""
        assert not (app / ".gobatt/base" / schema.parent).exists()
        assert not (app / ".gobatt/base" / query.parent).exists()
        assert "BookmarkTitle" in generated.read_text()
        shell(app, "go run ./cmd/migrate")
        shell(app, "go run ./cmd/migrate")
        assert sql("SELECT title FROM bookmarks WHERE id=1") == "kept"
        assert sql("SELECT to_regclass('core_upgrade_probe') IS NOT NULL") == "t"
        assert sql(f"SELECT count(*) FROM goose_db_version WHERE version_id IN ({core_id},1000000) AND is_applied") == "2"
    print("new core migration upgraded alongside preserved product schema, queries and data", flush=True)


def suite(scratch):
    checkout = clone(ROOT, scratch / "source")
    # Include tracked candidate edits when run before the green-step commit.
    patch = scratch / "candidate.patch"
    run(["git", "diff", "--binary", "--output=" + str(patch), "HEAD"], ROOT)
    if patch.stat().st_size:
        run(["git", "apply", "--index", patch], checkout)
    sentinel = checkout / "internal/catalog/core/untracked-sentinel"
    sentinel.write_text("must stay local")
    binary = scratch / "gobatt"
    run(["go", "build", "-o", binary, "./cmd/gobatt"], checkout)
    core = scratch / "core"
    rich = scratch / "rich"
    all_app = scratch / "all"
    shim = scratch / "unborn-bin"
    shim.mkdir()
    (shim / "govulncheck").write_text(
        '#!/bin/sh\nif git rev-parse --verify HEAD >/dev/null 2>&1; then echo premature-commit;exit 1;fi\nexec ' + shlex.quote(shutil.which("govulncheck")) + ' "$@"\n'
    )
    (shim / "govulncheck").chmod(0o700)
    env = {
        "PATH": str(shim) + os.pathsep + os.environ["PATH"],
    }
    if os.getenv("GOBATT_WARMUP") == "1":
        new(binary, scratch / "warm-core", ["--core-only"], limited=False)
        new(binary, scratch / "warm-rich", ["--with", "ai,rag"], limited=False)
    new(binary, core, ["--core-only"], env)
    # Exercise pnpm install and the generated gate with CI set and no terminal.
    new(binary, rich, ["--with", "ai,rag"], env | {"CI": "true"})
    assert not (core / "untracked-sentinel").exists() and not (rich / "web").exists()
    assert "non-empty" in run(
        [binary, "new", core, "--module", "example.test/again"], scratch, want=2
    )
    configs = [
        dict(
            line.split("=", 1)
            for line in (p / ".env").read_text().splitlines()
            if "=" in line and not line.startswith("#")
        )
        for p in [core, rich]
    ]
    for key in ["COMPOSE_PROJECT_NAME", "POSTGRES_PORT", "TIKA_PORT", "HTTP_ADDR"]:
        assert configs[0][key] != configs[1][key], key
    saved = (core / "api/openapi.json").read_bytes()
    (core / "api/openapi.json").write_text("{}\n")
    run(["scripts/generated-drift.sh"], core, want=1)
    (core / "api/openapi.json").write_bytes(saved)
    entries = json.loads(run([binary, "list", "--json"], scratch))["batteries"]
    batteries = [b["name"] for b in entries if b["kind"] == "code"]
    new(binary, all_app, ["--with", ",".join(batteries)], limited=False)
    noop_removal(all_app, scratch)
    covered = {selection(app) for app in [core, rich, all_app]}
    core_product_hook(core, scratch)
    dotenv_gate(core)
    validator_schema(core, scratch)
    validator_code(rich, scratch)
    validator_evidence(core, scratch)
    migration_collision(core, scratch)
    doctor(binary, core, scratch)
    tasks = [(lifecycle, (binary, core, b)) for b in batteries] + [
        (restore, (binary, core, scratch)),
        (data, (binary, core, scratch)),
        (probes, (binary, all_app, batteries)),
    ]
    # Shared Docker hosts may have fewer free subnets than the CI runner.
    workers = int(os.environ.get("GOBATT_ACCEPTANCE_WORKERS", "3"))
    if not 1 <= workers <= 3:
        raise ValueError("GOBATT_ACCEPTANCE_WORKERS must be 1, 2 or 3")
    with concurrent.futures.ThreadPoolExecutor(max_workers=workers) as pool:
        futures = [pool.submit(fn, *args) for fn, args in tasks]
        for f in concurrent.futures.as_completed(futures):
            try:
                rows = f.result()
            except Exception as failure:
                print(failure, flush=True)
                raise
            if rows:
                covered.update(rows)
    run([ROOT / "tests/upgrade.sh"], ROOT)
    print("upgrade: passed", flush=True)
    print(run([ROOT / "tests/postgres.sh", all_app], ROOT), flush=True)
    by_name = {b["name"]: b for b in entries}

    def closure(names):
        resolved = set(names)
        for name in names:
            resolved.update(closure(by_name[name]["requires"] or []))
        return tuple(sorted(resolved))

    for name in batteries:
        assert closure([name]) in covered
        detail = json.loads(run([binary, "show", name, "--json"], scratch))["battery"]
        for other in detail.get("interacts", []):
            pair = closure([name, other])
            if pair not in covered:
                pair_app = scratch / ("pair-" + name + "-" + other)
                new(
                    binary,
                    pair_app,
                    ["--core-only", "--with", name + "," + other],
                    limited=False,
                )
                covered.add(selection(pair_app))
    lockset = tomllib.loads((all_app / "gobatt.toml").read_text())["lockset"]
    lockpath = ROOT / "internal/catalog/locksets" / (lockset + ".json")
    lock = json.loads(lockpath.read_text())
    matrix = [list(row) for row in sorted(covered)]
    hashes = {
        path: sha
        for sha, path in (
            line.split("  ", 1)
            for line in (core / ".guardrails/SHA256SUMS").read_text().splitlines()
        )
    }
    if os.getenv("GOBATT_RECORD_GRAPH") == "1":
        for ext in ["mod", "sum"]:
            shutil.copyfile(
                all_app / ("go." + ext), lockpath.parent / lockset / ("graph." + ext)
            )
        lock.update(matrix=matrix, coreGateSHA256=hashes)
        lockpath.write_text(json.dumps(lock, indent=2) + "\n")
    else:
        assert hashes == lock["coreGateSHA256"] and matrix == lock["matrix"], (
            "release evidence differs from matrix"
        )
    schema_upgrade(checkout, core, scratch)
    print("SPEC §9 items 1–10 passed", flush=True)


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="gobatt-accept-") as tmp:
        suite(Path(tmp))
