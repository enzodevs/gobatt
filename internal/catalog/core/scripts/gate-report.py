"""Print bounded findings and retain a complete private log on failure."""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

with (tempfile.NamedTemporaryFile(prefix="gobatt-gate-", suffix=".log", delete=False) as log,
      tempfile.NamedTemporaryFile(prefix="gobatt-test-events-") as test_events):
    with tempfile.NamedTemporaryFile(prefix="gobatt-steps-", mode="r") as events:
        run = subprocess.run(
            ["bash", "scripts/gate-check.sh", *sys.argv[1:]],
            stdout=log, stderr=subprocess.STDOUT,
            env=os.environ | {"GOBATT_GATE_LOG": log.name, "GOBATT_GATE_STEPS": events.name,
                              "GOBATT_TEST_EVENTS": test_events.name},
        )
        steps = [(int(offset), name, status, int(ms)) for offset, name, status, ms in
                 (line.split() for line in events)]

    report_end = log.tell()
    if run.returncode:
        log.write(b"\nGo race test events\n")
        shutil.copyfileobj(test_events, log)
path = Path(log.name)
failed = sum(status == "fail" for _, _, status, _ in steps)
if run.returncode and not failed:
    steps.append((report_end, "gate", "fail", 0))
    failed = 1
if failed:
    with path.open("rb") as raw:
        for i, (offset, name, status, _) in enumerate(steps):
            if status != "fail":
                continue
            end = steps[i + 1][0] if i + 1 < len(steps) else report_end
            raw.seek(offset)
            print(f"{name:<12} fail")
            raw.readline()  # The step heading was printed above.
            for _ in range(19):
                if raw.tell() >= end:
                    break
                print(raw.readline().decode(errors="replace").rstrip()[:500])
    print(f"Full log: {path}")
else:
    path.unlink()
print("seconds: " + ", ".join(f"{name} {ms / 1000:.1f}" for _, name, _, ms in steps))
if "fast" in sys.argv[1:]:
    print("Partial gate (govulncheck skipped)")
print(f"check: {'fail' if failed else 'pass'} ({len(steps)} steps, {failed} failed)")
sys.exit(int(bool(failed)))
