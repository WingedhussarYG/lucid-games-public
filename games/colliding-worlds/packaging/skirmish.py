"""Assemble the public map extension in a new build directory, without editing game sources."""
import hashlib
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MAPS = ROOT / '_skirmish'


def map_source(destination):
    dest = Path(destination).resolve()
    dest.mkdir(parents=True, exist_ok=False)
    for path in ROOT.glob('*.go'):
        if path.name != 'm066_public_landmarks.go':  # obsolete geometric stand-ins
            shutil.copyfile(path, dest / path.name)
    for name in ('go.mod', 'go.sum'):
        shutil.copyfile(ROOT / name, dest / name)
    for name in ('vendor', 'testdata', 'assets', 'web'):
        shutil.copytree(ROOT / name, dest / name)

    # Only the listed Go source deltas may be applied. Both versions are pinned.
    pins = json.loads((MAPS / 'bindings.json').read_text('utf-8'))
    def verify(side):
        for name, checksums in pins.items():
            if not re.fullmatch(r'm[0-9]{3}_[a-z0-9_]+\.go', name):
                raise ValueError(name)
            if hashlib.sha256((dest / name).read_bytes()).hexdigest() != checksums[side]:
                raise ValueError('Recheck skirmish map integration for ' + name)
    verify(0)
    for patch in ('landmarks.patch', 'map-hooks.patch'):
        data = (MAPS / patch).read_bytes()
        args = ['git', 'apply', '--no-index', '--whitespace=error']
        stat = subprocess.check_output(args + ['--numstat'], cwd=dest, input=data)
        if not all(line.split('\t')[-1] in pins for line in stat.decode().splitlines()):
            raise ValueError('Unexpected map binding in ' + patch)
        subprocess.run(args, cwd=dest, check=True, input=data)
    verify(1)
    for path in MAPS.glob('*.go'):
        if (dest / path.name).exists():
            raise FileExistsError(path.name)
        shutil.copyfile(path, dest / path.name)
    return dest


if __name__ == '__main__':
    if len(sys.argv) != 2:
        sys.exit('Usage: python3 packaging/skirmish.py NEW_DIRECTORY')
    print(map_source(sys.argv[1]))
