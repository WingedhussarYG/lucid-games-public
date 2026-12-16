"""Refresh the atlas from the two public game trees without modifying either."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
WEB = HERE.parents[1]
sys.path.insert(0, str(HERE.parent))
import gen  # noqa: E402
import guide_data  # noqa: E402


def refresh(work):
    manifest = json.loads((WEB / 'release-manifest.json').read_bytes())
    if manifest.get('edition') != 'public':
        raise ValueError('Expected the public release manifest')
    versions = {m['id']: m['version'] for m in manifest['modules'] if m['edition'] == 'public'}
    sources = WEB.parent / 'games'
    games = work / 'games'
    games.mkdir()
    realms, cw = (gen.GAME_DIRS[k] for k in ('realms', 'cw'))
    (games / realms).symlink_to(sources / realms, target_is_directory=True)
    subprocess.run([sys.executable, sources / cw / 'packaging/skirmish.py', games / cw], check=True)
    gen.GAMES = str(games)
    gen.CACHE = str(work / 'cache')
    for key, name in [('realms', 'Realms'), ('cw', 'CW')]:
        report = {'warnings': []}
        gen.export(key, str(work), report, True)
        if report['warnings']:
            raise RuntimeError(report['warnings'])
        src = work / key
        shutil.copyfile(HERE.parent / 'dump' / (key + '_wikidump_maps_test.go'), src / 'zz_atlas_test.go')
        env = dict(os.environ, GOPROXY='off')
        env['WIKI_' + key.upper() + '_ATLAS'] = str(work / (key[0] + 'sample.json'))
        subprocess.run(['go', 'test', '-mod=vendor', '-buildvcs=false', '-vet=off', '-gcflags=realms=-l',
                        '-run', '^TestWikiDump' + name + 'Atlas$', '-count=1', '-timeout=10m', '.'],
                       cwd=src, env=env, check=True)
    guide_data.save(work, versions)
    subprocess.run([sys.executable, HERE / 'export.py', work, versions[realms], versions[cw]], check=True)


if __name__ == '__main__':
    with tempfile.TemporaryDirectory() as temp:
        refresh(Path(temp).resolve())
