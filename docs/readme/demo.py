"""Run from the checkout with python3 docs/readme/demo.py [--mp4 PATH].

Requires the scaffold prerequisites, npm, Node 22+ and FFmpeg (with libaom-av1
for --mp4). Builds gobatt, captures one disposable project's real verdicts,
then renders the HTML stage.
"""

import argparse
from dataclasses import dataclass
import html
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tarfile
import tempfile
import textwrap

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
NEW = ["new", "acme", "--module", "example.com/acme", "--with", "chat,rag"]
# The renderer pads its H.264 video to an even height.
STAGE_CROP = "crop=1200:675:0:0:exact=1"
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


@dataclass
class Scene:
    title: str
    command: str
    output: list[str]
    status: int
    file: str = ""
    source: str = ""
    steps: int = 0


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
        passed = re.fullmatch(r"check: pass \((\d+) steps, 0 failed\)", verdict)
        assert passed and int(passed[1]) == 14, good
        return [
            Scene("Generate the backend", "gobatt " + " ".join(NEW), phases[:5], 0),
            Scene(
                "An unknown plan looks like success",
                "gobatt check",
                [finding, bad.splitlines()[-1]],
                3,
                "internal/plans/limit.go",
                BAD,
            ),
            Scene(
                "Removing the rule trips the integrity check",
                "gobatt check",
                [rejection],
                3,
                ".golangci.yml · diff",
                "− " + rule.split("#")[0].strip(),
            ),
            Scene(
                "Return an error for the missing plan",
                "gobatt check",
                [verdict],
                0,
                "internal/plans/limit.go",
                FIXED,
                int(passed[1]),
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
    for scene in scenes:
        editor = ""
        if scene.file:
            source = scene.source
            if scene.file.endswith(".go"):
                # Frame the lookup and its return paths inside Limit.
                body = source.split("(*int, error) {\n", 1)[1].rsplit("\n}", 1)[0]
                source = textwrap.dedent(body)
            rows = []
            for line in source.expandtabs(2).splitlines():
                focus = (
                    " focus" if "return nil," in line or line.startswith("−") else ""
                )
                rows.append(f'<span class="row{focus}">{html.escape(line)}</span>')
            assert sum('class="row focus"' in row for row in rows) == 1
            editor = f'<pre class="editor">{"".join(rows)}</pre>'
        output = "".join(
            f'<div class="line">{html.escape(line)}</div>' for line in scene.output
        )
        progress = ""
        if scene.steps:
            ticks = '<i class="tick"></i>' * scene.steps
            progress = f'<div class="progress"><span>Gate steps</span>{ticks}</div>'
        sections.append(f"""
<section class="scene {"fail" if scene.status else "pass"}">
  <h1>{html.escape(scene.title)}</h1>
  <article>
    <div class="bar"><span>{html.escape(scene.file or "terminal")}</span>
      <span class="badge">exit {scene.status}</span></div>
    {editor}
    <div class="terminal">
      <div class="command"><span class="prompt">$</span> <span class="typed">{html.escape(scene.command)}</span></div>
      {progress}<div class="output">{output}</div>
    </div>
  </article>
</section>""")
    return (
        (HERE / "demo.html").read_text().replace("<!-- SCENES -->", "".join(sections))
    )


def render(work, scenes, mp4):
    film = work / "film"
    film.mkdir()
    shutil.copy(ROOT / "brand/mascot-1-128.png", film)
    (film / "index.html").write_text(stage(scenes))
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
            "--low-memory-mode",
            "--fps",
            "30",
            "-o",
            video,
        ],
        check=True,
    )
    encode_outputs(work, video, mp4)


def encode_outputs(work, video, mp4):
    palette, gif = work / "palette.png", work / "demo.gif"
    ffmpeg = ["ffmpeg", "-y", "-loglevel", "error", "-i", video]
    filters = f"fps=12,{STAGE_CROP}"
    run(
        work,
        [
            *ffmpeg,
            "-vf",
            f"{filters},palettegen=max_colors=256:stats_mode=full",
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
    if mp4:
        # AV1 supports the odd canvas height with standard 4:2:0 chroma.
        export = work / "export.mp4"
        run(
            work,
            [
                *ffmpeg,
                "-vf",
                STAGE_CROP,
                "-c:v",
                "libaom-av1",
                "-cpu-used",
                "8",
                "-crf",
                "24",
                "-b:v",
                "0",
                "-threads",
                "2",
                "-movflags",
                "+faststart",
                export,
            ],
        )
        shutil.copyfile(export, mp4)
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
