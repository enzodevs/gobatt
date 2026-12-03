"""Check race-test events and union coverage blocks across test binaries."""
import json
from pathlib import Path
import subprocess
import re
import sys


def verify(profile, log):
    module = subprocess.check_output(['go', 'list', '-m'], text=True).strip()
    packages = set(subprocess.check_output(['go', 'list', './...'], text=True).splitlines())
    # Only exempt packages whose source still consists solely of a static embed.
    packages.discard(module + '/internal/db/sqlc')  # complete file set checked by generated-drift.sh
    for directory in ('internal/db/migrations',):
        gofiles = list(Path(directory).glob('*.go'))
        if len(gofiles) == 1:
            code = '\n'.join(line for line in gofiles[0].read_text().splitlines() if not line.lstrip().startswith('//'))
            if re.fullmatch(r'\s*package \w+\s+import "embed"\s+var \w+ embed\.FS\s*', code):
                packages.discard(module + '/' + directory)
    required = [(f'{module}/{pkg}', name) for pkg, name in (
        line.split() for line in Path('.guardrails/e2e-required.txt').read_text().splitlines()
        if line and not line.startswith('#'))]
    cases = set(required)
    failed, first, diagnostic = set(), {}, {}
    passed = set()
    for line in Path(log).read_text().splitlines():
        event = json.loads(line)
        test = event.get('Test', '')
        case = (event.get('Package'), test.partition('/')[0])
        if case in cases and event['Action'] == 'output':
            for msg in event['Output'].splitlines():
                msg = msg.strip()
                if msg and not msg.startswith(('===', '---')):
                    first.setdefault(case, msg)
                    if re.search(r'\b(error|panic|fatal)\b', msg, re.I):
                        diagnostic.setdefault(case, msg)
        if case in cases and event['Action'] == 'fail':
            failed.add(case)
        if event.get('Test') and event['Action'] == 'skip':
            raise ValueError('skipped test: ' + event['Test'])
        if event.get('Test') and event['Action'] == 'pass':
            passed.add((event['Package'], event['Test']))
    for pkg, name in required:
        case = (pkg, name)
        if case in failed:
            reason = diagnostic.get(case) or first.get(case, 'no test output')
            raise ValueError(f'acceptance case failed: {pkg.removeprefix(module + "/")}/{name}: {reason}')
    missing = packages - {p for p, _ in passed}
    if missing:
        raise ValueError('logic packages without passing tests: ' + ', '.join(sorted(missing)))
    for pkg, name in required:
        if (pkg, name) not in passed:
            raise ValueError(f'missing acceptance case: {pkg.removeprefix(module + "/")}/{name}')
    blocks = {}
    for line in Path(profile).read_text().splitlines()[1:]:
        key, statements, count = line.split()
        blocks[key] = (int(statements), int(count) > 0 or blocks.get(key, (0, False))[1])
    for pkg in ('auth','password','oidcauth','tenancy','chat','uistream','rag'):
        if f'{module}/internal/{pkg}' not in packages:
            continue
        prefix = f'{module}/internal/{pkg}/'
        owned = [v for k,v in blocks.items() if k.startswith(prefix) and '/' not in k[len(prefix):]]
        total = sum(n for n,_ in owned); covered = sum(n for n,hit in owned if hit)
        if not total or 100*covered < 70*total:
            raise ValueError(f'{pkg}: {covered}/{total} statements, below 70%')
        print(f'  {pkg}: {100*covered/total:.1f}%')

if __name__ == '__main__':
    try:
        verify(*sys.argv[1:])
    except (ValueError, OSError, subprocess.CalledProcessError) as exc:
        sys.exit(str(exc))
