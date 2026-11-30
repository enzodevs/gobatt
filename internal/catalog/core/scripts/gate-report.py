"""Print bounded findings and retain a complete private log on failure."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile

with tempfile.NamedTemporaryFile(prefix="gobatt-gate-", suffix=".log", delete=False) as log:
    with tempfile.NamedTemporaryFile(prefix="gobatt-steps-", mode="r") as events:
        run = subprocess.run(
            ["bash", "scripts/gate-check.sh", *sys.argv[1:]],
            stdout=log, stderr=subprocess.STDOUT,
            env=os.environ | {"GOBATT_GATE_LOG": log.name, "GOBATT_GATE_STEPS": events.name},
        )
        steps = [(int(offset), name, status) for offset, name, status in
                 (line.split() for line in events)]

path = Path(log.name)
failed = sum(status == "fail" for _, _, status in steps)
if run.returncode and not failed:
    steps.append((path.stat().st_size, "gate", "fail"))
    failed = 1
if failed:
    with path.open("rb") as raw:
        for i, (offset, name, status) in enumerate(steps):
            if status != "fail":
                continue
            end = steps[i + 1][0] if i + 1 < len(steps) else path.stat().st_size
            raw.seek(offset)
            lines = raw.read(end - offset).decode(errors="replace").splitlines()
            print(f"{name:<12} fail")
            for line in lines[1:20]:
                print(line[:500])
    print(f"Full log: {path}")
else:
    path.unlink()
if "fast" in sys.argv[1:]:
    print("Partial gate (govulncheck skipped)")
print(f"check: {'fail' if failed else 'pass'} ({len(steps)} steps, {failed} failed)")
sys.exit(int(bool(failed)))
