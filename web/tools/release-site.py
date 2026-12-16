"""Publish from public release assets using only the reviewed site and module pins."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
from urllib.parse import urlsplit

WEB = Path(__file__).resolve().parents[1]
os.chdir(WEB)
CONFIG = json.loads(Path('../site.config.json').read_text())
ORIGIN = CONFIG['siteOrigin'].rstrip('/')
WORKER = 'lucid-games-public'
REPO = CONFIG['repository']
TAG = CONFIG['releaseTag']
BASE = f'https://github.com/{REPO}/releases/download/{TAG}/'
ASSETS = Path('dist/assets')


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def get(url, dest):
    subprocess.run(['curl', '-fsSL', '--retry', '3', '--proto', '=https',
                    '--max-time', '180', url, '-o', str(dest)], check=True)


def sha(path):
    with path.open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def validate(catalog):
    games = json.loads(Path('catalog.json').read_text())['games']
    rows = catalog['modules']
    require(catalog['format'] == 1 and catalog['edition'] == 'public', 'Unexpected release format')
    require(len(rows) == len(games) and {r['id'] for r in rows} == set(games), 'Incomplete public catalog')
    for r in rows:
        game = games[r['id']]
        name = r['file']
        require(r['edition'] == 'public' and game['status'] == 'ready' and
                game['approvedSha256'] == r['sha256'] and
                name == f"{r['id']}-{r['version']}.lgm" and Path(name).name == name,
                f"Unapproved public module for {r['id']}")
    return rows


def build(tmp):
    require(os.environ.get('RELEASE_TAG', TAG) == TAG == 'public-latest', 'Use the configured public release')
    require(os.environ.get('GITHUB_REPOSITORY', REPO) == REPO, 'Wrong public repository')
    get(BASE + 'catalog.json', tmp/'catalog.json')
    rows = validate(json.loads((tmp/'catalog.json').read_text()))
    manifest = json.loads(Path('release-manifest.json').read_text())
    # Resolve and check only the current reviewed versions. Never include orphaned old downloads.
    files = []
    for r in rows:
        target = tmp/r['file']
        get(BASE + r['file'], target)
        require(target.stat().st_size == r['bytes'] and sha(target) == r['sha256'], target.name)
        files.append(target.name)
        print('Verified', r['id'], r['version'], flush=True)
    sys.path.insert(0, str(WEB))
    from build import versions
    for entry in json.loads(Path('catalog.json').read_text())['downloads']:
        if entry.get('status') == 'hold' or not entry.get('file'):
            continue
        name = entry['file'].format(**versions())
        subprocess.run(['curl','-fsSIL','--retry','3','--proto','=https','--max-time','45',
                        BASE + name, '-o', os.devnull], check=True)
        files.append(name)
    manifest.update(modules=rows, files=files, tag=TAG)
    (tmp/'manifest.json').write_text(json.dumps(manifest))
    subprocess.run([sys.executable, 'build.py', '--modules', str(tmp), '--require-all',
                    '--release-manifest', str(tmp/'manifest.json')], check=True)
    config = json.loads(Path('dist/wrangler.jsonc').read_text().split('\n', 1)[1])
    require(config['name'] == WORKER and config['main'] == 'worker.mjs' and
            config['assets']['directory'] == './assets' and not config.get('routes') and
            not config.get('route'), 'Unexpected Worker or routes')
    require(sha(Path('dist/worker.mjs')) == sha(Path('worker.mjs')), 'Worker changed')
    require(not any(p.is_symlink() for p in Path('dist').rglob('*')), 'Symlink in website')
    require(sum(p.is_file() for p in ASSETS.rglob('*')) <= 20000, 'Free static asset limit exceeded')
    data = json.loads((ASSETS/'_site/site-data.json').read_text())
    launcher = json.loads((ASSETS/'launcher/catalog.json').read_text())
    expected = {r['id']: (r['version'], r['sha256'], BASE + r['file']) for r in rows}
    actual = {r['id']: (r['version'], r['sha256'], r['url']) for r in launcher['modules']}
    require(expected == actual and all(r['edition']=='public' for r in launcher['modules']), 'Launcher mismatch')
    require(data['googleClientId'] == CONFIG['googleClientId'] and data['googleClientId'], 'Drive identity changed')
    require('launcher-theme' in (ASSETS/'index.html').read_text(), 'Missing launcher theme')
    for game, (version, _, _) in expected.items():
        require(data['games'][game]['status']=='ready' and data['games'][game]['version']==version and
                (ASSETS/'play'/game/'index.html').is_file(), 'Missing web game ' + game)
    print('Ready for', ORIGIN, len(expected), 'games')


def live():
    # Compare decoded bytes. Cloudflare can change compression on the wire.
    paths = ['launcher/catalog.json', '_site/site-data.json', 'index.html', 'saves/index.html',
             '_site/home.css', '_site/home.mjs',
             'wiki/index.html', 'wiki/search.json', 'wiki/wor-civs.html', 'wiki/cw-factions.html',
             'wiki/maps/world-of-realms/index.html', 'wiki/maps/colliding-worlds/index.html']
    games = json.loads((ASSETS/'launcher/catalog.json').read_text())['modules']
    paths += [f"play/{r['id']}/index.html" for r in games]
    for attempt in range(6):
        for item in list(paths):
            url = ORIGIN + '/' + item.removesuffix('index.html') + '?verify=' + str(time.time_ns())
            response = subprocess.run(['curl', '-fsSL', '--max-time', '20', '--compressed',
                                       '--proto', '=https', url], stdout=subprocess.PIPE)
            if response.returncode == 0 and response.stdout == (ASSETS/item).read_bytes():
                print('Live', item, flush=True)
                paths.remove(item)
        if not paths:
            return
        if attempt < 5:
            time.sleep(8)
    raise SystemExit('Live site differs from the build: ' + ', '.join(paths))


if __name__ == '__main__':
    require(urlsplit(ORIGIN).scheme == 'https' and urlsplit(ORIGIN).hostname.split('.')[0] == WORKER,
            'Unexpected public origin')
    if sys.argv[1:] == ['build']:
        with tempfile.TemporaryDirectory() as folder:
            build(Path(folder))
    elif sys.argv[1:] == ['live']:
        live()
    else:
        raise SystemExit('Use build or live')
