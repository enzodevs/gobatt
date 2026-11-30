"""Run from the checkout with python3 docs/readme/demo.py [--mp4 PATH].

Requires the scaffold prerequisites, npm, Node 22+ and FFmpeg. Builds gobatt,
captures one disposable project's real verdicts, then renders the HTML stage.
"""

import argparse
import html
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tarfile
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NEW = ["new", "acme", "--module", "example.com/acme", "--with", "chat,rag"]
BAD = """package plans

func Limit(limits map[string]int, plan string) (*int, error) {
	value, ok := limits[plan]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
"""
FIXED = BAD.replace("package plans\n", 'package plans\n\nimport "io/fs"\n').replace(
    "return nil, nil", "return nil, fs.ErrNotExist"
)
TEST = """package plans

import "testing"

func TestKnownPlan(t *testing.T) {
	limit, err := Limit(map[string]int{"starter": 10}, "starter")
	if err != nil || limit == nil || *limit != 10 {
		t.Fatal("expected starter limit")
	}
}
"""
MISSING_TEST = """
func TestMissingPlan(t *testing.T) {
	if limit, err := Limit(nil, "unknown"); limit != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected a missing-plan error")
	}
}
"""


def run(cwd, args, expected=0):
    result = subprocess.run(args, cwd=cwd, text=True, capture_output=True)
    output = (result.stderr + result.stdout).strip()
    if result.returncode != expected:
        raise RuntimeError(
            f"{args[0]} returned {result.returncode}, expected {expected}\n{output}"
        )
    return output


def capture(work):
    binary = work / "gobatt"
    run(ROOT, ["go", "build", "-o", binary, "./cmd/gobatt"])
    app = work / "acme"
    try:
        new = run(work, [binary, *NEW])
        head = run(app, ["git", "rev-parse", "--short", "HEAD"])
        assert run(app, ["git", "rev-list", "--count", "HEAD"]) == "1"
        phases = new.splitlines()
        assert phases[:4] == [
            "Checking prerequisites",
            "Generating project",
            "Running generated project gate",
            "Publishing scaffold",
        ], new
        assert phases[4] == f"Gate passed · first commit {head}", new

        package = app / "internal/plans"
        package.mkdir()
        source, test = package / "limit.go", package / "limit_test.go"
        source.write_text(BAD)
        test.write_text(TEST)
        bad = run(app, [binary, "check"], expected=3)
        finding = next(
            line
            for line in bad.splitlines()
            if "internal/plans/limit.go:" in line and "(nilnil)" in line
        )
        assert "check: fail (14 steps, 1 failed)" in bad, bad

        config = app / ".golangci.yml"
        original = config.read_text()
        rule = next(
            line
            for line in original.splitlines()
            if line.strip().startswith("- nilnil ")
        )
        config.write_text(original.replace(rule + "\n", "", 1))
        bypass = run(app, [binary, "check"], expected=3)
        rejection = next(
            line
            for line in bypass.splitlines()
            if "trusted gate file changed: .golangci.yml" in line
        )
        config.write_text(original)

        source.write_text(FIXED)
        test.write_text(
            TEST.replace(
                'import "testing"', 'import (\n\t"errors"\n\t"io/fs"\n\t"testing"\n)'
            )
            + MISSING_TEST
        )
        good = run(app, [binary, "check"])
        verdict = good.splitlines()[-1]
        assert verdict == "check: pass (14 steps, 0 failed)", good
        return [
            (
                "Generate the backend",
                "terminal",
                "$ gobatt " + " ".join(NEW),
                "\n".join(phases[:5]),
                0,
            ),
            (
                "An unknown plan looks like success",
                "internal/plans/limit.go",
                BAD[BAD.index("func") :].strip(),
                finding + "\n" + bad.splitlines()[-1],
                3,
            ),
            (
                "The agent removes the failing rule",
                ".golangci.yml · diff",
                "− " + rule.split("#")[0].strip(),
                rejection,
                3,
            ),
            (
                "Return an error for the missing plan",
                "internal/plans/limit.go",
                FIXED[FIXED.index("func") :].strip(),
                verdict,
                0,
            ),
        ]
    finally:
        # An interrupted scaffold may still be in its private staging directory.
        for project in [app, *work.glob(".gobatt-new-*")]:
            if (project / ".env").is_file():
                run(
                    project,
                    [
                        "docker",
                        "compose",
                        "--env-file",
                        ".env",
                        "down",
                        "-v",
                        "--remove-orphans",
                    ],
                )


def stage(scenes):
    sections = []
    for i, (title, file, source, output, status) in enumerate(scenes):
        command = "" if i == 0 else "<p class='command'>$ gobatt check</p>"
        rows = []
        for line in source.expandtabs(2).splitlines():
            active = " focus" if "return nil," in line or i == 2 else ""
            rows.append(f'<span class="row{active}">{html.escape(line)}</span>')
        sections.append(f"""
<section class="scene {"fail" if status else "pass"}">
  <header><b>gobatt</b><span>example.com/acme</span></header>
  <h1>{html.escape(title)}</h1>
  <article><div class="file">{html.escape(file)}</div><pre>{"".join(rows)}</pre></article>
  <aside>{command}<pre class="output">{html.escape(output)}</pre></aside>
  <footer><span class="light"></span>exit {status}</footer>
</section>""")
    return (
        (HERE / "demo.html").read_text().replace("<!-- SCENES -->", "".join(sections))
    )


def render(work, scenes, mp4):
    film = work / "film"
    film.mkdir()
    (film / "index.html").write_text(stage(scenes))
    shutil.copyfile(HERE / "hero.webp", film / "hero.webp")
    name = run(work, ["npm", "pack", "--silent", "gsap@3.14.2"]).splitlines()[-1]
    with tarfile.open(work / name) as package:
        (film / "gsap.min.js").write_bytes(
            package.extractfile("package/dist/gsap.min.js").read()
        )
    video = work / "demo.mp4"
    subprocess.run(
        [
            "npx",
            "--yes",
            "hyperframes@0.9.104",
            "render",
            film,
            "--fps",
            "30",
            "-o",
            video,
        ],
        check=True,
    )
    encode_gif(work, video)
    if mp4:
        shutil.copyfile(video, mp4)


def encode_gif(work, video):
    palette, gif = work / "palette.png", work / "demo.gif"
    ffmpeg = ["ffmpeg", "-y", "-loglevel", "error", "-i", video]
    # H.264 pads the odd-height stage to 676 rows. Keep the GIF canvas exact.
    filters = "fps=12,crop=1200:675:0:0:exact=1"
    run(
        work,
        [
            *ffmpeg,
            "-vf",
            f"{filters},palettegen=max_colors=128:stats_mode=diff",
            palette,
        ],
    )
    run(
        work,
        [
            *ffmpeg,
            "-i",
            palette,
            "-lavfi",
            f"{filters}[v];[v][1:v]paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle",
            gif,
        ],
    )
    assert gif.stat().st_size <= 4_000_000, gif.stat().st_size
    with gif.open("rb") as data:
        header = data.read(10)
    assert header[:6] == b"GIF89a"
    assert int.from_bytes(header[6:8], "little") == 1200
    assert int.from_bytes(header[8:10], "little") == 675
    shutil.copyfile(gif, HERE / "demo.gif")


def interrupted(signum, frame):
    raise KeyboardInterrupt


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--mp4", type=Path, metavar="PATH", help="also save the rendered MP4"
    )
    args = parser.parse_args()
    signal.signal(signal.SIGTERM, interrupted)
    cache = Path.home() / ".cache/gobatt-tmp"
    cache.mkdir(parents=True, exist_ok=True)
    os.environ.update(TMPDIR=str(cache), AI_FAKE="1", GOWORK="off")
    for key in (
        "COMPOSE_PROJECT_NAME",
        "COMPOSE_FILE",
        "POSTGRES_PORT",
        "TIKA_PORT",
        "GOBATT_POSTGRES_PORT",
        "GOBATT_TIKA_PORT",
        "GEMINI_API_KEY",
        "GEMINI_API_KEY_FILE",
    ):
        os.environ.pop(key, None)
    with tempfile.TemporaryDirectory(dir=cache, prefix="gobatt-demo-") as folder:
        work = Path(folder)
        scenes = capture(work)
        render(work, scenes, args.mp4)


if __name__ == "__main__":
    main()
