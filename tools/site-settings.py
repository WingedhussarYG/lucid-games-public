"""Print the build settings (site origin, repository, versions) as key=value lines, or lint the tree for hard-coded addresses.

  python3 tools/site-settings.py          # origin=… repository=… tag=… repositoryPublished=… releasesPublished=… googleClientId=… desktop=… mobile=…
  python3 tools/site-settings.py --lint   # fail when a source file names a site address or a repository outside site.config.json,
                                          # or when the launchers' built-in defaults differ from it
"""
from pathlib import Path
import json, os, re, subprocess, sys

ROOT = Path(__file__).resolve().parents[1]

def flag(cfg, key, env):
    v = os.environ.get(env, '').strip().lower()
    return v in ('1', 'true', 'yes') if v else cfg.get(key) is True

def settings():
    cfg = json.loads((ROOT / 'site.config.json').read_text())
    return {'origin': (os.environ.get('LUCID_PUBLIC_ORIGIN') or cfg['siteOrigin']).rstrip('/'),
            'repository': os.environ.get('LUCID_PUBLIC_REPOSITORY') or cfg['repository'],
            'tag': os.environ.get('LUCID_PUBLIC_RELEASE_TAG') or cfg['releaseTag'],
            'repositoryPublished': str(flag(cfg, 'repositoryPublished', 'LUCID_PUBLIC_REPOSITORY_PUBLISHED')).lower(),
            'releasesPublished': str(flag(cfg, 'releasesPublished', 'LUCID_PUBLIC_RELEASES_PUBLISHED')).lower(),
            'googleClientId': '' if (g := (os.environ.get('LUCID_PUBLIC_GOOGLE_CLIENT_ID') or cfg.get('googleClientId') or '').strip()) == 'off' else g,
            'desktop': json.loads((ROOT / 'launcher-desktop/app/package.json').read_text())['version'],
            'mobile': re.search(r'^version:\s*([0-9.]+)', (ROOT / 'launcher-mobile/pubspec.yaml').read_text(), re.M).group(1)}

def lint():
    own = ('web/', 'launcher-desktop/', 'launcher-mobile/', 'tools/', '.github/', 'desktop-release/')
    names = subprocess.run(['git', 'ls-files', '-z', '--cached', '--others', '--exclude-standard'], cwd=ROOT, capture_output=True, check=True).stdout.decode().split('\0')
    banned = re.compile(rb'[a-z0-9-]+\.chatgpt\.site|(?<!example)\.workers\.dev|[a-z0-9-]+\.pages\.dev|github\.com/(?!electron/|OWNER/)[A-Za-z0-9-]+/[A-Za-z0-9._-]+/releases')
    cfg = json.loads((ROOT / 'site.config.json').read_text())
    bad = []; host = re.sub(r'^https?://', '', cfg['siteOrigin']).rstrip('/')
    own_release = f"github.com/{cfg['repository']}/releases".encode()
    for n in names:
        p = ROOT / n
        if not n.startswith(own) or not p.is_file() or p.suffix in {'.png', '.webp', '.ico', '.icns', '.ttf', '.woff2', '.jar', '.lock'} or n == 'tools/site-settings.py': continue
        data = p.read_bytes()
        for m in banned.finditer(data):
            # the configured origin itself may appear as a default (desktop site.json, mobile common.dart)
            if m[0] == own_release: continue
            if not (m[0].startswith(b'.workers.dev') and m.end() >= len(host) and data[m.end() - len(host):m.end()] == host.encode()):
                bad.append(f'{n}: {m[0].decode()}'); break
    # the launchers carry the configured values as defaults; they must not drift from site.config.json
    desk = json.loads((ROOT / 'launcher-desktop/app/site.json').read_text())
    if desk != {'origin': cfg['siteOrigin'].rstrip('/'), 'repository': cfg['repository']}: bad.append('launcher-desktop/app/site.json: differs from site.config.json')
    dart = (ROOT / 'launcher-mobile/lib/common.dart').read_text()
    for name, value in (('LUCID_PUBLIC_ORIGIN', cfg['siteOrigin'].rstrip('/')), ('LUCID_PUBLIC_REPOSITORY', cfg['repository'])):
        if f"String.fromEnvironment('{name}', defaultValue: '{value}')" not in dart: bad.append(f'launcher-mobile/lib/common.dart: default {name} differs from site.config.json')
    if bad: sys.exit('Hard-coded address found (use site.config.json):\n  ' + '\n  '.join(bad))
    print('No hard-coded site address or repository outside site.config.json')

if __name__ == '__main__':
    if '--lint' in sys.argv: lint()
    else: print('\n'.join(f'{k}={v}' for k, v in settings().items()))
