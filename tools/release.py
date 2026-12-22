"""Assemble the public release folder: game modules, launcher catalog, launchers, the collection ZIP, the source ZIP and checksums.

Every file written here becomes one GitHub release asset. The website (web/build.py) links to them by name.
  python3 tools/release.py --modules ../out --desktop /path/to/desktop-zips --mobile /path/to/mobile-files --output /path/to/release
Nothing is uploaded by this tool.
"""
from pathlib import Path
import argparse, io, gzip, hashlib, json, os, re, shutil, struct, subprocess, zipfile

ROOT = Path(__file__).resolve().parents[1]
STATIC = {'world-of-realms', 'colliding-worlds'}
SKIP_DIRS = {'.git', 'node_modules', '.pnpm-store', '.dart_tool', '__pycache__', 'portable-build', '.next', '.wrangler', 'Pods'}
SKIP_PATHS = ('web/dist/', 'launcher-mobile/build/', 'launcher-mobile/android/.gradle/')
SKIP_SUFFIX = {'.lgm', '.apk', '.aab', '.ipa', '.keystore', '.jks', '.p12', '.pfx', '.pem', '.mobileprovision', '.pyc', '.tsbuildinfo'}
FIXED = (2026, 1, 1, 0, 0, 0)

def sha256(path):
    with open(path, 'rb') as f: return hashlib.file_digest(f, 'sha256').hexdigest()

def check_module(path, kind):
    """Read the whole module once: confirms the gzip stream, the member list and the entry page."""
    names = set()
    with gzip.open(path, 'rb') as g:
        while True:
            n = struct.unpack('>I', g.read(4))[0]
            if n == 0: break
            if n > 65536: raise ValueError(f'{path.name}: invalid header')
            h = json.loads(g.read(n)); names.add(h['path']); left = h['size']
            while left:
                b = g.read(min(1 << 20, left))
                if not b: raise ValueError(f'{path.name}: truncated')
                left -= len(b)
    entry = 'index.html' if kind == 'static' else 'www/index.html'
    if entry not in names: raise ValueError(f'{path.name}: {entry} is missing')
    return entry

def modules(folders, games):
    """Newest module per game: versions compare with numbers as numbers (v83-public.10 after v83-public.9)."""
    natural = lambda v: [int(x) if x.isdigit() else x for x in re.split(r'(\d+)', v)]
    found = {}
    for folder in folders:
        for path in Path(folder).rglob('*.lgm'):
            m = re.fullmatch(r'([a-z0-9-]+?)-(v?\d[A-Za-z0-9._-]*)\.lgm', path.name)
            if not m or m[1] not in games: raise ValueError(f'Unexpected module file: {path}')
            if 'public' not in m[2]: raise ValueError(f'{path.name}: a public version is required')
            if m[1] not in found or natural(m[2]) > natural(found[m[1]][1]): found[m[1]] = (path, m[2])
    return found

def source_files():
    """Tracked files when this is a git checkout, otherwise every file outside build output folders."""
    try:
        out = subprocess.run(['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard'], cwd=ROOT, capture_output=True, check=True).stdout
        names = [n for n in out.decode().split('\0') if n and (ROOT / n).is_file()]
    except (OSError, subprocess.CalledProcessError):
        names = [p.relative_to(ROOT).as_posix() for p in ROOT.rglob('*') if p.is_file()]
    keep = []
    for n in sorted(set(names)):
        p = Path(n)
        if set(p.parts[:-1]) & SKIP_DIRS or n.startswith(SKIP_PATHS) or p.suffix.lower() in SKIP_SUFFIX or (ROOT / n).is_symlink(): continue
        keep.append(n)
    return keep

def place(src, dst, link):
    """Copy src to dst, or hard-link it when asked (falls back to a copy across file systems)."""
    if link:
        try: os.link(src, dst); return
        except OSError: pass
    shutil.copyfile(src, dst)

def write_zip(target, members, compress=zipfile.ZIP_DEFLATED):
    """members: (archive name, source path). Fixed timestamps keep the archive reproducible."""
    with zipfile.ZipFile(target, 'w', compress, compresslevel=9 if compress == zipfile.ZIP_DEFLATED else None) as z:
        for name, path in members:
            info = zipfile.ZipInfo(name, FIXED); info.compress_type = compress
            info.external_attr = (0o755 if os.access(path, os.X_OK) else 0o644) << 16
            with open(path, 'rb') as src, z.open(info, 'w', force_zip64=True) as dst: shutil.copyfileobj(src, dst, 1 << 20)

def add_court_extras(archive, module):
    """Generate offline files from the exact module bundled with the launcher."""
    edition = "public"
    required = {'config.json', 'mod-template.json', 'www/index.html', 'www/_portable/game.js'}
    data = {}
    with gzip.open(module, 'rb') as src:
        while True:
            size, = struct.unpack('>I', src.read(4))
            if not size:
                break
            if size > 65536:
                raise ValueError('Invalid module header')
            header = json.loads(src.read(size))
            key, length = header['path'], header['size']
            if not 0 <= length <= 64 * 1024 * 1024:
                raise ValueError('Invalid Court Manager file size')
            content = src.read(length)
            if len(content) != length or key in data:
                raise ValueError('Incomplete or duplicated Court Manager file')
            if key in required:
                data[key] = content
    config = json.loads(data['config.json'])
    if config['edition'] != edition or config['slug'] != 'court-manager' or module.name != 'court-manager-' + config['releaseTag'] + '.lgm':
        raise ValueError('Wrong Court Manager edition or release')
    page = data['www/index.html']
    boot = b'<script>/*PORTABLE_BOOT*/</script><script type="module" src="/_portable/game.js"></script>'
    if page.count(boot) != 1:
        raise ValueError('Review the updated Court Manager standalone template')
    script = data['www/_portable/game.js'].replace(b'</script', br'<\/script')
    standalone = page.replace(boot, b'<script>' + script + b'</script>')
    template = json.loads(data['mod-template.json'])
    if template.pop('game') != 'court-manager' or template.pop('schema') != 1:
        raise ValueError('Unexpected names template')
    names = json.dumps(dict(format='lucid-mod', schema=1, id='court-names', version='1.0.0',
                            name='Court Names', author='Lucid Games', permissions=['names'],
                            games={'court-manager': template}), ensure_ascii=False, separators=(',', ':')).encode()
    def put(z, name, content):
        info = zipfile.ZipInfo(name, FIXED)
        info.external_attr = 0o100644 << 16
        z.writestr(info, content, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
    mod = io.BytesIO()
    with zipfile.ZipFile(mod, 'w') as z:
        put(z, 'mod.json', names)
    prefix = 'Extras/Court-Manager/'
    with zipfile.ZipFile(archive, 'a') as z:
        if any(key.startswith(prefix) for key in z.namelist()):
            raise ValueError('Duplicate offline game files')
        put(z, prefix + 'Court-Manager-' + edition + '.html', standalone)
        put(z, prefix + 'Court-Names-' + edition + '.json', names)
        put(z, prefix + 'Court-Names-' + edition + '.zip', mod.getvalue())


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument('--modules', action='append', default=[], type=Path, help='folder searched for <game>-<version>.lgm (repeatable)')
    p.add_argument('--desktop', type=Path, help='folder with the four desktop launcher ZIP files')
    p.add_argument('--mobile', type=Path, help='folder with the Android APK/AAB and the unsigned iOS IPA')
    p.add_argument('--output', type=Path, required=True)
    p.add_argument('--require-all', action='store_true', help='fail unless all twelve modules and four desktop launchers are present')
    p.add_argument('--no-source', action='store_true')
    p.add_argument('--no-collection', action='store_true', help='skip the collection ZIP (modules + launchers in one file, about as large as both together)')
    p.add_argument('--link', action='store_true', help='hard-link modules and launchers into the output instead of copying them (same file system; saves disk space)')
    p.add_argument('--manifest', type=Path, help='also write the release manifest here (normally web/release-manifest.json): web/build.py links downloads and the launchers\' catalog to these files only')
    p.add_argument('--ready-only', action='store_true', help='leave out modules of games that web/catalog.json does not mark "ready", and require approvedSha256 to match where it is set')
    a = p.parse_args()
    games = json.loads((ROOT / 'web/catalog.json').read_text())['games']
    out = a.output.resolve(); out.mkdir(parents=True, exist_ok=True)
    if any(out.iterdir()): raise SystemExit('Choose an empty output folder')
    rows = []; collection = []
    for gid, (path, version) in sorted(modules(a.modules, games).items()):
        if a.ready_only and games[gid].get('status') != 'ready': print(f'skipped (not ready in catalog.json): {path.name}'); continue
        pin = games[gid].get('approvedSha256')
        if a.ready_only and pin and sha256(path) != pin: raise SystemExit(f'{path.name}: checksum differs from approvedSha256 in web/catalog.json')
        kind = 'static' if gid in STATIC else 'portable'
        entry = check_module(path, kind); name = f'{gid}-{version}.lgm'
        place(path, out / name, a.link)
        rows.append({'edition': 'public', 'id': gid, 'title': games[gid]['en'], 'version': version, 'kind': kind, 'entry': entry,
                     'bytes': (out / name).stat().st_size, 'sha256': sha256(out / name), 'file': name})
        collection.append(('Lucid Public Content/' + name, out / name))
    if a.require_all and len(rows) != len(games): raise SystemExit(f'Only {len(rows)} of {len(games)} modules were found')
    (out / 'catalog.json').write_text(json.dumps({'format': 1, 'edition': 'public', 'modules': rows}, ensure_ascii=False, indent=2) + '\n')
    collection.insert(0, ('Lucid Public Content/catalog.json', out / 'catalog.json'))
    launchers = []
    for folder, pattern in ((a.desktop, r'lucid-games-public-[0-9.]+-(windows-x64|linux-x64|macos-arm64|macos-x64)\.zip'), (a.mobile, r'lucid-games-public-[0-9.]+-(android\.apk|android-test\.apk|android\.aab|ios-unsigned\.ipa)')):
        if not folder: continue
        for path in sorted(folder.iterdir()):
            if re.fullmatch(pattern, path.name): place(path, out / path.name, a.link); launchers.append(path.name)
    desktop = [n for n in launchers if n.endswith('.zip')]
    if a.require_all and len(desktop) != 4: raise SystemExit('Four desktop launchers are required')
    for name in ('LICENSE', 'CONTENT-LICENSE', 'THIRD-PARTY-NOTICES.txt', 'README.md'):
        if (ROOT / name).is_file(): collection.append((name, ROOT / name))
    collection += [('Launchers/' + n, out / n) for n in launchers if not n.endswith('.aab')]
    if not a.no_collection:
        archive = out / 'Lucid-Games-Public-Collection.zip'
        write_zip(archive, collection, zipfile.ZIP_STORED)
        for row in rows:
            if row['id'] == 'court-manager':
                add_court_extras(archive, out / row['file'])
    if not a.no_source:
        write_zip(out / 'Lucid-Games-Public-Source.zip', [('lucid-games-public/' + n, ROOT / n) for n in source_files()])
    sums = [f'{sha256(f)}  {f.name}' for f in sorted(out.iterdir()) if f.is_file()]
    (out / 'SHA256SUMS.txt').write_text('\n'.join(sums) + '\n')
    for f in sorted(out.iterdir()): print(f'{f.stat().st_size:>12}  {f.name}')
    if a.manifest:
        tag = json.loads((ROOT / 'site.config.json').read_text())['releaseTag']
        note = json.loads(a.manifest.read_text()).get('notes', '') if a.manifest.is_file() else ''
        a.manifest.write_text(json.dumps({'format': 1, 'edition': 'public', 'tag': os.environ.get('LUCID_PUBLIC_RELEASE_TAG') or tag, **({'notes': note} if note else {}),
            'modules': rows, 'files': sorted(f.name for f in out.iterdir() if f.is_file())}, ensure_ascii=False, indent=1) + '\n')
        print(f'release manifest: {a.manifest}')

if __name__ == '__main__': main()
