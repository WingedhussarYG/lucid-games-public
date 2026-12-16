"""Build the Lucid Games Public website into dist/ (static assets, a minimal Worker and wrangler.jsonc).

  python3 build.py                              home page only; every game and download shows as being prepared
  python3 build.py --modules ../../out          also publish the games marked "ready" in catalog.json
  cd dist && npx wrangler deploy                deploy (needs CLOUDFLARE_API_TOKEN and CLOUDFLARE_ACCOUNT_ID)

catalog.json decides what is open. Addresses, the repository name and the repositoryPublished / releasesPublished switches
come from ../site.config.json or the LUCID_PUBLIC_* environment variables (see the notes in that file). While a switch is off
the repository link is hidden and every download shows as being prepared.
googleClientId (env LUCID_PUBLIC_GOOGLE_CLIENT_ID; the value off builds without it) turns on the optional Google Drive copy of the
saves; empty leaves it out.
"""
import argparse, hashlib, json, os, re, shutil, sys, tempfile
from pathlib import Path
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE / 'tools'))
import lgm

LIMIT = 25 * 1024 * 1024          # Cloudflare static asset size limit per file
REQUIRES = ('keyboard-mouse',)        # catalog.json "requires": devices a game needs (runtime/device.js)
REGION = {'ko': 'ko-KR', 'en': 'en-GB', 'es': 'es-ES', 'ja': 'ja-JP', 'zh': 'zh-CN', 'de': 'de-DE', 'fr': 'fr-FR'}

def flag(cfg, key, env):
    """A true/false switch from the environment (true/false, 1/0, yes/no) or site.config.json."""
    v = os.environ.get(env, '').strip().lower()
    if v:
        if v not in ('1', '0', 'true', 'false', 'yes', 'no'): raise SystemExit(f'{env}: use true or false, not {v!r}')
        return v in ('1', 'true', 'yes')
    return cfg.get(key) is True

def settings():
    cfg = json.loads((HERE.parent / 'site.config.json').read_text())
    for key, env in (('siteOrigin', 'LUCID_PUBLIC_ORIGIN'), ('repository', 'LUCID_PUBLIC_REPOSITORY'), ('releaseTag', 'LUCID_PUBLIC_RELEASE_TAG')):
        if os.environ.get(env): cfg[key] = os.environ[env]
    cfg['siteOrigin'] = cfg['siteOrigin'].rstrip('/')
    # Google Drive saves (runtime/drive.mjs): an OAuth client ID is public, not a secret; empty leaves the feature out entirely
    cfg['googleClientId'] = (os.environ.get('LUCID_PUBLIC_GOOGLE_CLIENT_ID') or cfg.get('googleClientId') or '').strip()
    if cfg['googleClientId'] == 'off': cfg['googleClientId'] = ''       # LUCID_PUBLIC_GOOGLE_CLIENT_ID=off builds without it
    if cfg['googleClientId'] and not re.fullmatch(r'[A-Za-z0-9-]+\.apps\.googleusercontent\.com', cfg['googleClientId']):
        raise SystemExit(f"googleClientId: expected <number>-<id>.apps.googleusercontent.com, not {cfg['googleClientId']!r}")
    repo = cfg['repository']
    named = bool(re.fullmatch(r'[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+', repo)) and repo != 'OWNER/REPOSITORY'
    # Links are only written once the repository is public and the release is uploaded, so the site never links to a 404.
    repo_on, releases_on = flag(cfg, 'repositoryPublished', 'LUCID_PUBLIC_REPOSITORY_PUBLISHED'), flag(cfg, 'releasesPublished', 'LUCID_PUBLIC_RELEASES_PUBLISHED')
    cfg['hasRepository'] = named and repo_on
    cfg['hasReleases'] = cfg['hasRepository'] and releases_on
    cfg['releaseBase'] = f"https://github.com/{repo}/releases/download/{cfg['releaseTag']}/" if cfg['hasReleases'] else ''
    return cfg

def versions():
    desktop = json.loads((HERE.parent / 'launcher-desktop/app/package.json').read_text())['version']
    mobile = re.search(r'^version:\s*([0-9.]+)', (HERE.parent / 'launcher-mobile/pubspec.yaml').read_text(), re.M).group(1)
    return {'desktop': desktop, 'mobile': mobile}

def sha256(path):
    with open(path, 'rb') as f: return hashlib.file_digest(f, 'sha256').hexdigest()

def find_modules(folders, games):
    """Module per game id, by file name <id>-<version>.lgm. A game with "approvedSha256" in catalog.json gets exactly
    the module with that checksum (a rebuilt file with the same name is not published until it is approved);
    otherwise the newest version wins."""
    pinned = {}
    for folder in folders:
        for path in Path(folder).rglob('*.lgm'):
            for gid, game in games.items():
                if game.get('approvedSha256') and path.name.startswith(gid + '-') and sha256(path) == game['approvedSha256']:
                    pinned[gid] = (path, path.name[len(gid) + 1:-4])
    found = {}
    ids = sorted(games, key=len, reverse=True)
    for folder in folders:
        natural = lambda p: [int(x) if x.isdigit() else x for x in re.split(r'(\d+)', p.name)]
        for path in sorted(Path(folder).rglob('*.lgm'), key=natural):   # later versions win (v83-public.10 after .9)
            for gid in ids:
                if path.name.startswith(gid + '-'):
                    version = path.name[len(gid) + 1:-4]
                    if re.fullmatch(r'[0-9A-Za-z][0-9A-Za-z_.-]{0,80}', version): found[gid] = (path, version)
                    break
    for gid, game in games.items():
        if game.get('approvedSha256'):
            if gid in pinned: found[gid] = pinned[gid]
            elif game.get('status') == 'ready' and gid in found: raise SystemExit(f'{gid}: no module matches approvedSha256 in catalog.json (found {found[gid][0].name} with another checksum)')
            else: found.pop(gid, None)
    return found

def read_manifest(cfg, games, path):
    """release-manifest.json: the release's module rows (as in its catalog.json) and the names of all its files."""
    m = json.loads(path.read_text())
    if m.get('format') != 1 or m.get('edition') != 'public' or not isinstance(m.get('modules'), list) or not isinstance(m.get('files'), list): raise SystemExit('release-manifest.json: invalid format')
    if m.get('tag') != cfg['releaseTag']: raise SystemExit(f"release-manifest.json describes release {m.get('tag')!r}, site.config.json names {cfg['releaseTag']!r}")
    seen = set()
    for r in m['modules']:
        if r.get('id') not in games or r['id'] in seen or r.get('file') != f"{r['id']}-{r.get('version')}.lgm" or r['file'] not in m['files'] \
           or not re.fullmatch(r'[0-9a-f]{64}', r.get('sha256', '')) or not isinstance(r.get('bytes'), int) or r.get('kind') != games[r['id']]['kind']:
            raise SystemExit(f"release-manifest.json: invalid module row {r.get('id')!r}")
        seen.add(r['id'])
    return m

def boot_script(slug, game, base, locales=()):
    short = json.dumps(game.get('shortTags', []))
    region = dict(REGION, en=game.get('english', 'en-GB'))
    return ("(()=>{if(top===self){location.replace('../'+location.search);return}"
      f"const S={json.dumps(slug)},K={json.dumps(game['langKey'])},R={json.dumps(region)},short={short};"
      "const q=new URLSearchParams(location.search),mode=q.get('mode')==='sandbox'?'sandbox':'player',T=window.__LGP_TRANSFER__===true;"
      "const k='lgp.prefs.'+S+'.'+mode;let p={};try{p=JSON.parse(localStorage.getItem(k)||'{}')||{}}catch{}"
      "const c=window.lgpI18n.lang(),tag=short.includes(c)?c:R[c];"
      "if(p['lgp.lang']!==c||p[K]==null){p[K]=tag;p['lgp.lang']=c;try{localStorage.setItem(k,JSON.stringify(p))}catch{}}"
      "if(!T)document.documentElement.lang=p[K];"
      f"window.__PORTABLE__={{mode,slug:S,base:{json.dumps(base)},title:{json.dumps(game['ko'])},prefs:p,saveDirectory:'browser',key:'',transfer:T,locales:{json.dumps(locales)}}};"
      "})();").replace('<', '\\u003c')

def mod_api(cfg):
    """manifest.json "modApi": 1 for a game whose module reads user mods (its config.json says so)."""
    return {'modApi': 1} if cfg.get('modApi') == 1 else {}

def device_guard(slug):
    """For a game that needs a keyboard and a mouse: first thing in each of its pages. On a phone or tablet the page goes
    back to /play/<slug>/ (which explains why) and the rest of the document is not parsed, so nothing of the game loads.
    runtime/device.js is written into the page itself: while a parser waits for a script file, the browser already
    fetches the scripts further down."""
    home = json.dumps(f'/play/{slug}/')
    code = '\n'.join(l for l in (HERE / 'runtime/device.js').read_text('utf-8').splitlines() if not l.lstrip().startswith('//'))
    if '</' in code: raise SystemExit('runtime/device.js cannot be written into a page as it is')
    return ('<script>' + code + 'if(window.lgpDevice.handheld()){try{top.location.replace(' + home + ')}'
            'catch(e){location.replace(' + home + ')}document.write("<plaintext hidden>")}</script>')

def add_game(slug, game, path, version, assets, robots, client_id=''):
    """Unpack one module under /play/<slug>/ and return its catalog rows."""
    home = assets / 'play' / slug; app = home / 'app'; base = f'/play/{slug}/app'
    with tempfile.TemporaryDirectory() as tmp:
        lgm.extract(path, tmp); src = Path(tmp)
        portable = (src / 'www/index.html').is_file() and (src / 'routes.mjs').is_file()
        if portable != (game['kind'] == 'portable'): raise SystemExit(f'{path.name}: module kind does not match catalog.json')
        if portable:
            cfg = json.loads((src / 'config.json').read_text())
            if cfg.get('slug') != slug: raise SystemExit(f'{path.name}: config.json slug is {cfg.get("slug")!r}')
            shutil.copytree(src / 'www', app); shutil.copy(src / 'routes.mjs', home / 'routes.mjs')
            # root addresses in the game's style sheets (its fonts) point straight into its folder: otherwise every one is a
            # request to the Worker for a redirect (worker.mjs) before the file itself starts to load
            for sheet in app.rglob('*.css'):
                text = sheet.read_text('utf-8'); fixed = re.sub(r'url\((\s*["\']?)/(?!/|_site/|play/)', lambda m: 'url(' + m.group(1) + base + '/', text)
                if fixed != text: sheet.write_text(fixed, 'utf-8')
            # converter for saves from the previous edition (optional): served next to routes.mjs, with its data folder
            if (src / 'migrate-private.mjs').is_file(): shutil.copy(src / 'migrate-private.mjs', home / 'migrate-private.mjs')
            if (src / 'migrate').is_dir(): shutil.copytree(src / 'migrate', home / 'migrate')
            manifest = {'kind': 'portable', 'slug': slug, 'version': version, **mod_api(cfg), 'sandboxNotice': cfg.get('sandboxNotice', []),
                        'migrations': [{'name': p.name, 'sql': p.read_text('utf-8')} for p in sorted((src / 'migrations').glob('*.sql'))]}
            page = (app / 'index.html').read_text('utf-8'); (app / 'index.html').unlink()
            for needle in ('/*PORTABLE_BOOT*/', 'src="/_portable/game.js"'):
                if page.count(needle) != 1: raise SystemExit(f'{path.name}: www/index.html lacks {needle}')
            page = re.sub(r'<div id="portable-bar">.*?</div>', '', page, flags=re.S)
            page = re.sub(r"<script>document\.getElementById\('portable-mode-label'\).*?</script>", '', page, flags=re.S)
            page = page.replace('src="/_portable/game.js"', 'src="/_site/bridge.mjs"').replace('href="/', f'href="{base}/')
            page = page.replace('<script>/*PORTABLE_BOOT*/</script>', '<script src="/_site/i18n.js"></script><script src="/_site/swipe-guard.js"></script><script>/*PORTABLE_BOOT*/</script>')
            page = page.replace('/*PORTABLE_BOOT*/', boot_script(slug, game, base, sorted(p.stem for p in (src / 'www/locales').glob('*.json'))))
            # the runtime asks for these one after another (bridge.mjs, then sql.js, then the game's routes, then the game);
            # announced here, they all download and compile in parallel while the page starts
            locales = any((src / 'www/locales').glob('*.json'))
            preload = ('<link rel="modulepreload" href="/_site/bridge.mjs"><link rel="preload" href="/_site/sql-wasm.js" as="script">'
                       '<link rel="preload" href="/_site/sql-wasm.wasm" as="fetch" crossorigin>'
                       f'<link rel="modulepreload" href="/play/{slug}/routes.mjs"><link rel="modulepreload" href="{base}/_portable/game.js">'
                       + ('<link rel="preload" href="/_site/translate.js" as="script">' if locales else ''))
            page = page.replace('<head>', '<head>' + robots, 1)
            page = page.replace('<meta charset="utf-8">', '<meta charset="utf-8">' + preload, 1) if '<meta charset="utf-8">' in page else page.replace('<head>', '<head>' + preload, 1)
            # an icon the module does not ship (the page or the game would ask for it and get 404): use the site's art for the game
            if not (app / 'favicon.svg').is_file(): shutil.copy(HERE / 'art' / f'{slug}.svg', app / 'favicon.svg')
            for href in re.findall(r'<link[^>]*rel="(?:shortcut )?icon"[^>]*href="([^"]+)"', page):
                if href.startswith(base + '/') and not (app / href[len(base) + 1:]).is_file(): page = page.replace(f'href="{href}"', f'href="/_site/art/{slug}.svg"')
            (home / 'frame').mkdir(); (home / 'frame/index.html').write_text(page, 'utf-8')
            (home / 'transfer').mkdir()
            (home / 'transfer/index.html').write_text('<!doctype html><meta charset="utf-8">' + robots + '<title>transfer</title><script src="/_site/i18n.js"></script>'
                '<script>window.__LGP_TRANSFER__=true;' + boot_script(slug, game, base) + '</script><script type="module" src="/_site/bridge.mjs"></script>', 'utf-8')
        else:
            if not (src / 'index.html').is_file(): raise SystemExit(f'{path.name}: index.html is missing')
            # the desktop launcher's files (config.json, mod-template.json) stay out; config.json's modApi goes into
            # manifest.json: with it the game takes the visitor's own mods (runtime/mods.js, kept in the browser only)
            cfg = json.loads((src / 'config.json').read_text('utf-8')) if (src / 'config.json').is_file() else {}
            shutil.copytree(src, app, ignore=lambda d, names: [n for n in names if Path(d) == src and n in ('config.json', 'mod-template.json')])
            # the game runs in a frame: keep sideways swipes in it as on the site's own pages (runtime/swipe-guard.js)
            entry = app / 'index.html'; html = entry.read_text('utf-8')
            if html.count('</head>') != 1: raise SystemExit(f'{path.name}: index.html needs one </head>')
            # user mods: the game's inner page reads /api/mods only where its parent page has lucidRTSStorage (the desktop
            # launcher's window). When the play page holds mods of this visitor (pages/play.mjs: lgpModsManifest), the
            # game's outer page gets the same storage object it would take from the play page anyway, under that name.
            mods = '<script>try{if(top.lgpModsManifest&&top.lucidRTSStorage)window.lucidRTSStorage=top.lucidRTSStorage}catch(e){}</script>' if mod_api(cfg) else ''
            entry.write_text(html.replace('</head>', mods + '<script src="/_site/swipe-guard.js"></script></head>'), 'utf-8')
            manifest = {'kind': 'static', 'slug': slug, 'version': version, **mod_api(cfg)}
    (home / 'manifest.json').write_text(json.dumps(manifest, ensure_ascii=False))
    if game.get('requires'):
        # the game's own pages (not /transfer/: saves are still exported and imported on every device)
        for doc in [*app.rglob('*.html'), *(home / 'frame').glob('index.html')]:
            html = doc.read_text('utf-8')
            # after the character set declaration when the page starts with one (it has to stay near the top of the file)
            at = next((m for m in ('<head><meta charset="utf-8">', '<head>') if html.count(m) == 1), None)
            if not at: raise SystemExit(f'{path.name}: {doc.relative_to(home)} needs one <head>')
            doc.write_text(html.replace(at, at + device_guard(slug)), 'utf-8')
    info = {'slug': slug, 'kind': game['kind'], 'titles': {'ko': game['ko'], 'en': game['en']}, **({'requires': game['requires']} if game.get('requires') else {}), **({'googleClientId': client_id} if client_id else {})}
    english = ' data-english="English (US)"' if game.get('english') == 'en-US' else ''
    shell = (HERE / 'pages/play.html').read_text('utf-8').replace('__SLUG__', slug).replace('__TITLE__', game['ko']).replace('__ENGLISH__', english).replace('__GAME__', json.dumps(info, ensure_ascii=False).replace('<', '\\u003c')).replace('<head>', '<head>' + robots, 1)
    (home / 'index.html').write_text(shell, 'utf-8')
    return {'edition': 'public', 'id': slug, 'title': game['ko'], 'version': version, 'kind': game['kind'],
            'entry': 'www/index.html' if portable else 'index.html', 'bytes': path.stat().st_size, 'sha256': sha256(path), 'file': path.name, 'modApi': manifest.get('modApi', 0)}

def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--modules', type=Path, action='append', default=[], help='folder searched for reviewed <id>-<version>.lgm game modules')
    ap.add_argument('--wiki', type=Path, help='optional prebuilt strategy wiki (defaults to the public guides bundled with this site)')
    ap.add_argument('--out', type=Path, default=HERE / 'dist')
    ap.add_argument('--open', default='', help='testing only: comma-separated game ids (or "all") treated as ready, without the approvedSha256 pin, regardless of catalog.json')
    ap.add_argument('--release-manifest', type=Path, default=HERE / 'release-manifest.json', help='what the GitHub release holds (default: release-manifest.json next to this script)')
    ap.add_argument('--require-all', action='store_true', help='fail unless all eleven games are published')
    a = ap.parse_args()
    cfg = settings(); catalog = json.loads((HERE / 'catalog.json').read_text()); games = catalog['games']; ver = versions()
    manifest = read_manifest(cfg, games, a.release_manifest); held = set(manifest['files'])
    noindex = catalog.get('robots', 'noindex') != 'index'
    robots = '<meta name="robots" content="noindex,nofollow">' if noindex else ''
    out = a.out.resolve(); assets = out / 'assets'; site = assets / '_site'
    if out.exists(): shutil.rmtree(out)
    site.mkdir(parents=True)
    for f in ('i18n.js', 'device.js', 'swipe-guard.js', 'bridge.mjs', 'saves.mjs', 'transfer-worker.mjs', 'translate.js', 'rts-storage.js', 'save-folder.mjs', 'drive.mjs', 'mods.js', 'bar.css'): shutil.copy(HERE / 'runtime' / f, site / f)
    # user mods (runtime/mods.js): the service worker has to sit at the top of the site to answer the games' /api/mods and /__lucid_mods/
    shutil.copy(HERE / 'sw.js', assets / 'sw.js')
    for f in ('home.css', 'home.mjs', 'home-saves.mjs', 'home-mods.mjs', 'home-strings.js', 'play.mjs'): shutil.copy(HERE / 'pages' / f, site / f)
    shutil.copytree(HERE / 'art', site / 'art')
    notices = HERE.parent / 'THIRD-PARTY-NOTICES.txt'
    (site / 'THIRD-PARTY-NOTICES.txt').write_text(notices.read_text('utf-8') if notices.is_file() else 'See the source repository.\n', 'utf-8')
    for name in ('LICENSE', 'CONTENT-LICENSE'):      # the licence texts are served too, so the footer works before the repository is public
        if not (HERE.parent / name).is_file(): raise SystemExit(f'{name} is missing from the top of the tree')
        shutil.copy(HERE.parent / name, site / f'{name}.txt')
    (assets / 'index.html').write_text((HERE / 'pages/home.html').read_text('utf-8').replace('<head>', '<head>' + robots, 1), 'utf-8')
    for name in ('privacy', 'saves', 'ios'):       # the privacy policy and the page on how saves are kept
        (assets / name).mkdir(); (assets / name / 'index.html').write_text((HERE / f'pages/{name}.html').read_text('utf-8').replace('<head>', '<head>' + robots, 1), 'utf-8')
    # games
    for slug in (games if a.open == 'all' else filter(None, a.open.split(','))): games[slug]['status'] = 'ready'; games[slug].pop('approvedSha256', None)
    modules = find_modules(a.modules, games); rows = []; state = {}
    for slug, game in games.items():
        if game.get('requires') not in (None, *REQUIRES): raise SystemExit(f"catalog.json: {slug} requires {game['requires']!r}; known values: {', '.join(REQUIRES)}")
        ready = game.get('status') == 'ready' and slug in modules
        if game.get('status') == 'ready' and slug not in modules: print(f'note: {slug} is marked ready but no module was given; shown as being prepared')
        state[slug] = {'titles': {'ko': game['ko'], 'en': game['en']}, 'kind': game['kind'], 'status': 'ready' if ready else 'soon'}
        if game.get('requires'): state[slug]['requires'] = game['requires']
        if ready:
            row = add_game(slug, game, *modules[slug], assets, robots, cfg['googleClientId']); state[slug]['version'] = row['version']
            if row.pop('modApi'): state[slug]['modApi'] = 1
            rows.append(row)
    if a.require_all and len(rows) != len(games): raise SystemExit('Not all games are published: ' + ', '.join(s for s in games if state[s]['status'] != 'ready'))
    if any(r['kind'] == 'portable' for r in rows):
        sql = HERE / 'node_modules/sql.js/dist'
        if not (sql / 'sql-wasm.wasm').is_file(): raise SystemExit('Run "npm ci" in src/web first (sql.js is needed for the browser game runtime).')
        for f in ('sql-wasm.js', 'sql-wasm.wasm'): shutil.copy(sql / f, site / f)
        lic = sql.parent / 'LICENSE'
        if lic.is_file(): shutil.copy(lic, site / 'sql.js-LICENSE.txt')
    # downloads and the launcher catalog (module files themselves are release assets, not site files)
    downloads = []
    for d in catalog['downloads']:
        item = {k: d[k] for k in ('id', 'kind', 'label', 'labelKey') if k in d}
        name = d.get('file', '').format(**ver)
        # a launcher whose version in the source is ahead of the release keeps linking to the release's own file for that
        # platform until the release is replaced (and release-manifest.json with it)
        if name and name not in held and '{' in d.get('file', ''):
            same = re.compile(re.escape(d['file']).replace(r'\{desktop\}', '[0-9.]+').replace(r'\{mobile\}', '[0-9.]+') + '$')
            name = next((f for f in sorted(held) if same.match(f)), name)
        url = d.get('url') or (cfg['releaseBase'] + name if cfg['releaseBase'] and name else '')
        open_ = bool(url) and d.get('status') != 'hold'       # "hold" keeps one file closed even after the release is published
        item.update(status='ready' if open_ else 'soon', url=url if open_ else '')
        downloads.append(item)
    # module downloads and the launchers' catalog follow what the release holds (release-manifest.json), not the newest
    # approved module: /play may already run a newer version than the release, whose file would not exist there yet
    release = {m['id']: m for m in manifest['modules']}
    for r in rows:
        m = release.get(r['id']); url = cfg['releaseBase'] + m['file'] if cfg['releaseBase'] and m else ''
        downloads.append({'id': 'module-' + r['id'], 'kind': 'module', 'game': r['id'], 'version': m['version'] if m else r['version'], 'bytes': m['bytes'] if m else r['bytes'], 'status': 'ready' if url else 'soon', 'url': url})
    launcher = [{**{k: v for k, v in release[r['id']].items() if k != 'file'}, 'title': r['title'], 'url': cfg['releaseBase'] + release[r['id']]['file'],
                 **({'requires': games[r['id']]['requires']} if games[r['id']].get('requires') else {})} for r in rows if cfg['releaseBase'] and r['id'] in release]
    # every link into the release must name a file the release holds
    base = cfg['releaseBase']
    missing = [u for u in [d['url'] for d in downloads] + [m['url'] for m in launcher] if base and u.startswith(base) and u[len(base):] not in held]
    if missing: raise SystemExit('Download links to files that release-manifest.json does not list: ' + ', '.join(missing))
    (site / 'site-data.json').write_text(json.dumps({'groups': catalog['groups'], 'games': state, 'downloads': downloads,
        'repositoryUrl': f"https://github.com/{cfg['repository']}" if cfg['hasRepository'] else '', 'googleClientId': cfg['googleClientId']}, ensure_ascii=False))
    (assets / 'launcher').mkdir()
    (assets / 'launcher/catalog.json').write_text(json.dumps({'format': 1, 'edition': 'public', 'modules': launcher}, ensure_ascii=False, indent=1))
    # wiki
    wiki = assets / 'wiki'
    # The public website checkout contains web/, but not the Go engines.
    # Render the complete guides from their checked-in public data on every build.
    sys.path.insert(0, str(HERE / 'wiki-src'))
    import guide_data
    if a.wiki:
        shutil.copytree(a.wiki, wiki)
    else:
        guide_data.write(wiki)
    import runpy
    runpy.run_path(str(HERE / 'wiki-src/atlas/site.py'))['write'](wiki / 'maps')
    # A separate directory for the atlas. Never use it as the strategy wiki home.
    (wiki / 'maps/index.html').write_text((HERE / 'pages/wiki.html').read_text('utf-8').replace('<head>', '<head>' + robots, 1), 'utf-8')
    if not a.wiki:
        guide_data.check_site(wiki)
    (assets / 'robots.txt').write_text('User-agent: *\n' + ('Disallow: /\n' if noindex else 'Disallow: /play/\nAllow: /\n'))
    (assets / '_headers').write_text('/*\n  X-Content-Type-Options: nosniff\n  Referrer-Policy: same-origin\n' + ('  X-Robots-Tag: noindex, nofollow\n' if noindex else '')
        + '/_site/*\n  Cache-Control: no-cache\n/sw.js\n  Cache-Control: no-cache\n/launcher/*\n  Cache-Control: no-cache\n  Access-Control-Allow-Origin: *\n')
    files = [p for p in assets.rglob('*') if p.is_file()]
    big = [str(p.relative_to(assets)) for p in files if p.stat().st_size > LIMIT]
    if big: raise SystemExit('Files over the 25 MiB static asset limit: ' + ', '.join(big))
    if len(files) > 20000: print(f'warning: {len(files)} files; the Workers free plan allows 20,000 static assets per deployment')
    shutil.copy(HERE / 'worker.mjs', out / 'worker.mjs')
    (out / 'wrangler.jsonc').write_text('// Generated by build.py. Deploy with: npx wrangler deploy\n' + json.dumps({
        'name': cfg['workerName'], 'main': 'worker.mjs', 'compatibility_date': '2026-11-01', 'workers_dev': True, 'preview_urls': False,
        'assets': {'directory': './assets', 'html_handling': 'auto-trailing-slash', 'not_found_handling': 'none'}}, indent=2) + '\n')
    print(f"built {out}: {len(files)} files, {sum(p.stat().st_size for p in files) / 1e6:.1f} MB, games open: {len(rows)}/{len(games)}, robots: {'noindex' if noindex else 'index'}, "
          f"repository link: {'on' if cfg['hasRepository'] else 'off'}, release downloads: {'on' if cfg['hasReleases'] else 'off (shown as being prepared)'}, "
          f"Google Drive saves: {'on' if cfg['googleClientId'] else 'off (no googleClientId)'}")

if __name__ == '__main__': main()
