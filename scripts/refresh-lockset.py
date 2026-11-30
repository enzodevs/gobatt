"""Prepare a release candidate. The workflow publishes only after the real matrix passes."""

import concurrent.futures
import datetime
import json
import os
import tempfile
import re
import shutil
import subprocess
from pathlib import Path
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[1]
CAT = ROOT / "internal/catalog"


def go_latest(module):
    return module, subprocess.check_output(
        ["go", "list", "-m", "-f", "{{.Version}}", module + "@latest"],
        cwd=ROOT,
        text=True,
    ).strip()


def tags(repo, pattern):
    url = f"https://hub.docker.com/v2/repositories/{repo}/tags?page_size=100&ordering=last_updated"
    matches = []
    for _ in range(5):
        with urlopen(url, timeout=30) as response:
            page = json.load(response)
        for entry in page["results"]:
            tag = entry["name"]
            if result := re.fullmatch(pattern, tag):
                matches.append((tuple(map(int, result.groups())), tag))
        if matches or not page.get("next"):
            break
        url = page["next"]
    if not matches:
        raise RuntimeError(f"No compatible tagged image for {repo} {pattern}")
    return repo + ":" + max(matches)[1]


def refresh_node(source, old, dest):
    with tempfile.TemporaryDirectory() as directory:
        work = Path(directory)
        files = ["package.json", "pnpm-lock.yaml"]
        for name in files:
            shutil.copyfile(source / name, work / name)
        deps = json.loads((work / "package.json").read_text())["dependencies"]
        subprocess.run(
            ["pnpm", "update", "--latest", "--save-exact", "--lockfile-only", *deps],
            cwd=work,
            check=True,
        )
        for name in files:
            original = (source / name).read_bytes()
            if (work / name).read_bytes() == original:
                continue
            overlay = CAT / "locksets" / old / "overlays" / dest / name
            overlay.parent.mkdir(parents=True, exist_ok=True)
            overlay.write_bytes(original)
            shutil.copyfile(work / name, source / name)
        return json.loads((work / "package.json").read_text())["dependencies"]


def refresh():
    source = CAT / "catalog.go"
    code = source.read_text()
    old = re.search(r'Current\s*=\s*"([^"]+)"', code)[1]
    old_version = re.search(r'Version\s*=\s*"([^"]+)"', code)[1]
    version = (
        old_version.rsplit(".", 1)[0]
        + "."
        + str(int(old_version.rsplit(".", 1)[1]) + 1)
    )
    month = datetime.datetime.now(datetime.timezone.utc).strftime("%Y.%m")
    releases = list((CAT / "locksets").glob(month + ".*.json"))
    new = (
        month
        + "."
        + str(1 + max((int(p.stem.rsplit(".", 1)[1]) for p in releases), default=0))
    )
    previous = json.loads((CAT / "locksets" / (old + ".json")).read_text())
    candidate = previous.copy()
    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        candidate["modules"] = dict(pool.map(go_latest, sorted(previous["modules"])))
    with urlopen("https://go.dev/dl/?mode=json", timeout=30) as response:
        candidate["go"] = next(
            v["version"].removeprefix("go") for v in json.load(response) if v["stable"]
        )
    # D2 verified major 19 with both extensions and River. Test the same
    # supported release line on subsequent weekly runs before promoting it.
    postgres = tags("library/postgres", r"(19)\.(\d+)-alpine")
    candidate["postgres"] = postgres.rsplit(":", 1)[1].split("-", 1)[0]
    images = dict(previous["images"])
    images.update(
        postgres=postgres.removeprefix("library/"),
        pgvector=tags("pgvector/pgvector", r"(\d+)\.(\d+)\.(\d+)-pg19-bookworm"),
        tika=tags("apache/tika", r"(\d+)\.(\d+)\.(\d+)-(\d+)"),
    )
    images["tika-ingress"] = tags(
        "library/haproxy", r"(3)\.(\d+)\.(\d+)-alpine(\d+)\.(\d+)"
    ).removeprefix("library/")
    images["mailpit"] = tags("axllent/mailpit", r"v(\d+)\.(\d+)\.(\d+)")
    candidate["images"] = images
    services = dict(previous["services"])
    services["gotenberg"] = tags("gotenberg/gotenberg", r"(\d+)\.(\d+)\.(\d+)")
    services["postgis"] = tags("postgis/postgis", r"(19)-(\d+)\.(\d+)")
    candidate["services"] = services
    control = subprocess.check_output(
        [
            "docker",
            "run",
            "--rm",
            "--entrypoint",
            "cat",
            services["postgis"],
            "/usr/share/postgresql/19/extension/postgis.control",
        ],
        text=True,
    )
    postgis = re.search(r"(?m)^default_version\s*=\s*'([^']+)'", control)[1]
    candidate["extensions"] = dict(
        previous["extensions"],
        vector=images["pgvector"].rsplit(":", 1)[1].split("-")[0],
        postgis=postgis,
    )
    reducer = refresh_node(
        CAT / "batteries/chat/files/tools/reducer", old, "tools/reducer"
    )
    refresh_node(CAT / "core/tools/schema", old, "tools/schema")
    candidate["streamReducer"] = "ai@" + reducer["ai"]
    candidate["id"] = new
    candidate["toolkit"] = version
    (CAT / "locksets" / (new + ".json")).write_text(
        json.dumps(candidate, indent=2) + "\n"
    )
    target = CAT / "locksets" / new
    target.mkdir()
    for ext in ["mod", "sum"]:
        shutil.copyfile(
            CAT / "locksets" / old / ("graph." + ext), target / ("graph." + ext)
        )
    source.write_text(
        code.replace(f'"{old_version}"', f'"{version}"', 1).replace(
            f'"{old}"', f'"{new}"', 1
        )
    )
    subprocess.run(["go", "mod", "edit", "-go", candidate["go"]], cwd=ROOT, check=True)
    for doc in (CAT / "batteries").glob("*/recipes/*.md"):
        original = doc.read_text()
        updated = original
        for module, pin in previous["modules"].items():
            updated = updated.replace(
                module + "@" + pin, module + "@" + candidate["modules"][module]
            )
        if updated != original:
            name = doc.parents[1].name
            overlay = (
                CAT
                / "locksets"
                / old
                / "overlays/.agents/skills/gobatt/recipes"
                / name
                / doc.name
            )
            overlay.parent.mkdir(parents=True, exist_ok=True)
            overlay.write_text(original)
            doc.write_text(updated)
    subprocess.run(["git", "add", "internal/catalog", "go.mod"], cwd=ROOT, check=True)
    subprocess.run(["scripts/embed.sh"], cwd=ROOT, check=True)
    # The workflow also verifies an edited project from the immediately preceding release.
    if os.getenv("GITHUB_ENV"):
        with open(os.environ["GITHUB_ENV"], "a") as env:
            env.write(f"GOBATT_PREVIOUS_LOCKSET={old}\n")
    print(f"Prepared {new} for gobatt v{version}")


if __name__ == "__main__":
    refresh()
