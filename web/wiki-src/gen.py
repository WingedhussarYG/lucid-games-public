#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""Strategy wiki generator for the Lucid Games public edition (standard library only).

    python3 gen.py                       # export game data, write the wiki to ../../../scratch/wiki/out
    python3 gen.py --out DIR             # another output folder
    python3 gen.py --no-go               # skip the Go export and reuse wiki-src/.cache/*.json
    python3 gen.py --keep-work           # keep the scratch copy of the game sources

How it works
  1. Each game's source folder is COPIED to a scratch work folder (the game source is never
     touched). The export tests in dump/ are dropped into the copy and run with `go test`;
     they write the tables the game really uses, and the game's own translations, as JSON.
  2. The JSON is cached in wiki-src/.cache/. If Go is missing or a game does not compile at
     the moment, the cached export is used and the report says so.
  3. The tactical-combat sections read each game's tactical balance file and tactical*.go
     directly from the live source, so it follows that mode as it is at the time of the run.
  4. Pages are written for the seven site languages; report.json lists counts, untranslated
     game strings (also partly translated ones, and any Korean left in a foreign-language page,
     under untranslated_html) and facts in the wiki prose that no longer match the code.

Then include the wiki in the site build:  python3 build.py --modules <modules> --wiki <out folder>
"""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
ROOT = os.path.normpath(os.path.join(HERE, '..', '..', '..'))
GAMES = os.path.abspath(os.path.join(HERE, '..', '..', 'games'))
CACHE = os.path.join(HERE, '.cache')
DUMP = os.path.join(HERE, 'dump')

import lib      # noqa: E402
import realms   # noqa: E402
import cw       # noqa: E402

GAME_DIRS = {'realms': 'world-of-realms', 'cw': 'colliding-worlds'}
TAC_GLOB = {'realms': 'tactical*.go', 'cw': 'm71*_tactical*.go'}
SKIP_TOP = {'build', 'packaging', 'tools', '.git', 'dist', 'node_modules'}


def log(*a):
    print('[wiki]', *a, flush=True)


def copy_source(game, work):
    src = os.path.join(GAMES, GAME_DIRS[game])
    dst = os.path.join(work, game)
    if os.path.isdir(dst):
        shutil.rmtree(dst)

    def ignore(d, names):
        if os.path.abspath(d) == os.path.abspath(src):
            return [n for n in names if n in SKIP_TOP or n.startswith('zz_wikidump')]
        return []
    shutil.copytree(src, dst, ignore=ignore, symlinks=True)
    return dst


def go_test(cwd, run, env_extra, timeout=1500):
    env = dict(os.environ)
    env.update({'GOFLAGS': '-mod=vendor', 'GOPROXY': 'off'})
    env.update(env_extra)
    go = shutil.which('go') or '/usr/local/go/bin/go'
    try:
        p = subprocess.run([go, 'test', '-vet=off', '-count=1', '-run', run, '.'], cwd=cwd, env=env,
                           capture_output=True, text=True, timeout=timeout)
    except (OSError, subprocess.TimeoutExpired) as e:
        return False, str(e)
    return p.returncode == 0, (p.stdout + p.stderr)[-3000:]


def harvest_korean(files):
    """Korean string literals of Go files (used to ask the game for its own translations)."""
    out = []
    for f in files:
        try:
            src = open(f, encoding='utf-8').read()
        except OSError:
            continue
        for s in re.findall(r'"((?:[^"\\\n]|\\.)*)"', src):
            if re.search(r'[가-힣]', s) and '%' not in s and '\\' not in s:
                out.append(s)
    return sorted(set(out))


def export(game, work, report, use_go):
    """Return {name: data} for the game's exports, from a fresh run or from the cache."""
    os.makedirs(CACHE, exist_ok=True)
    src = os.path.join(GAMES, GAME_DIRS[game])
    outs = {'realms': {'realms': 'WIKI_DUMP', 'realms_tac': 'WIKI_DUMP_TAC', 'realms_cheat': 'WIKI_DUMP_CHEAT'},
            'cw': {'cw': 'WIKI_DUMP', 'cw_tac': 'WIKI_DUMP_TAC', 'cw_cheat': 'WIKI_DUMP_CHEAT'}}[game]
    tests = {'realms': {'realms_wikidump_test.go': 'zz_wikidump_test.go', 'realms_wikidump_tac_test.go': 'zz_wikidump_tac_test.go',
                        'realms_wikidump_cheat_test.go': 'zz_wikidump_zzcheat_test.go'},
             'cw': {'cw_wikidump_test.go': 'zz_wikidump_test.go', 'cw_wikidump_tac_test.go': 'zz_wikidump_zztac_test.go',
                    'cw_wikidump_cheat_test.go': 'zz_wikidump_zzcheat_test.go'}}[game]
    fresh = {}
    if use_go:
        t0 = time.time()
        dst = copy_source(game, work)
        extra = list((realms if game == 'realms' else cw).EXTRA)
        import glob
        tfiles = [f for f in sorted(glob.glob(os.path.join(src, TAC_GLOB[game]))) if not f.endswith('_test.go')]
        extra += harvest_korean(tfiles)
        extra_path = os.path.join(work, game + '_extra.json')
        json.dump(sorted(set(extra)), open(extra_path, 'w', encoding='utf-8'), ensure_ascii=False)
        for a, b in tests.items():
            shutil.copy(os.path.join(DUMP, a), os.path.join(dst, b))
        env = {'WIKI_EXTRA': extra_path}
        tmp = {}
        for name, var in outs.items():
            tmp[name] = os.path.join(work, name + '.json')
            if os.path.exists(tmp[name]):
                os.remove(tmp[name])
            env[var] = tmp[name]
        ok, msg = go_test(dst, '^TestWikiDump', env)
        if not ok:
            # the tactical mode or the cheat list is being worked on: retry without those exports so the rest survives
            report['warnings'].append(game + ': export with the tactical/cheat files failed, retried without them: ' + msg[-600:])
            for f in ('zz_wikidump_tac_test.go', 'zz_wikidump_zztac_test.go', 'zz_wikidump_zzcheat_test.go'):   # (the cw one sorts after the main export, which loads the data)
                if os.path.exists(os.path.join(dst, f)):
                    os.remove(os.path.join(dst, f))
            ok, msg = go_test(dst, '^TestWikiDump$', env)
        if not ok:
            report['warnings'].append('%s: Go export failed, cached data used. %s' % (game, msg[-800:]))
        for name in outs:
            if os.path.exists(tmp[name]) and os.path.getsize(tmp[name]) > 500:
                shutil.copy(tmp[name], os.path.join(CACHE, name + '.json'))
                fresh[name] = True
        log('%s export: %s in %.0f s' % (game, 'ok' if ok else 'FAILED', time.time() - t0))
    data = {}
    for name in outs:
        p = os.path.join(CACHE, name + '.json')
        if os.path.exists(p):
            data[name] = json.load(open(p, encoding='utf-8'))
            if not fresh.get(name):
                report['warnings'].append('%s: using cached export from %s' % (name, time.strftime('%Y-%m-%d %H:%M', time.localtime(os.path.getmtime(p)))))
        else:
            data[name] = None
    return data


def parse_go_consts(path):
    """name -> (value, comment) for simple `name = number // comment` lines, plus the raw text."""
    out, order = {}, []
    try:
        src = open(path, encoding='utf-8').read()
    except OSError:
        return None
    for m in re.finditer(r'^\s*(tac\w+)\s*=\s*(-?[0-9][0-9.]*)\s*(?://\s*(.*))?$', src, re.M):
        v = float(m.group(2))
        out[m.group(1)] = v
        order.append((m.group(1), v, (m.group(3) or '').strip()))
    for m in re.finditer(r'^var\s+(tac\w+)\s*=\s*\[\d+\](?:float64|int)\{([^}]*)\}', src, re.M):
        out[m.group(1)] = [float(x) for x in m.group(2).split(',') if x.strip()]
    for m in re.finditer(r'^var\s+(tac\w+)\s*=\s*(?:\[\d+\])?Cost\{(.*)\}\s*$', src, re.M):
        costs = []
        for c in (re.findall(r'\{([^{}]*)\}', m.group(2)) or [m.group(2)]):
            d = {'F': 0, 'W': 0, 'G': 0, 'S': 0}
            for k, v in re.findall(r'([FWGS]):\s*([0-9.]+)', c):
                d[k] = float(v)
            costs.append([d['F'], d['W'], d['G'], d['S']])
        out[m.group(1)] = costs
    out['_order'] = order
    return out


def tac_setup_notes(path):
    """The lines the game shows on the setup screen when tactical combat is selected."""
    try:
        src = open(path, encoding='utf-8').read()
    except OSError:
        return []
    m = re.search(r'func \(a \*App\) drawTacSetupNote\(.*?notes := \[\]string\{(.*?)\n\t\}', src, re.S)
    return re.findall(r'"((?:[^"\\]|\\.)*)"', m.group(1)) if m else []


def cw_role_names(base):
    """Role constant names in declaration order (index = role number in the export)."""
    import glob
    for f in sorted(glob.glob(os.path.join(base, '*.go'))):
        src = open(f, encoding='utf-8').read()
        m = re.search(r'\n\t(R\w+) Role = iota\n(.*?)\n\tNumRoles\n', src, re.S)
        if m:
            return [m.group(1)] + re.findall(r'^\t(R\w+)', m.group(2), re.M)
    return []


def check_extra(report):
    """The UI strings the wiki borrows must still exist in the game source."""
    import glob
    for game, mod in (('realms', realms), ('cw', cw)):
        src = ''
        for f in glob.glob(os.path.join(GAMES, GAME_DIRS[game], '*.go')):
            if not f.endswith('_test.go'):
                src += open(f, encoding='utf-8').read()
        gone = [s for s in mod.EXTRA if ('"%s"' % s) not in src and s not in src]
        if gone:
            report['warnings'].append('%s: UI strings no longer in the source: %s' % (game, ' | '.join(gone)))


def fact_checks(report):
    """Numbers written into the wiki prose (texts.py) that are not read from data: check that
    the code still says the same, and report the ones that changed."""
    bad = []
    for game, mod in (('realms', realms), ('cw', cw)):
        base = os.path.join(GAMES, GAME_DIRS[game])
        cache = {}
        for fname, pattern, what in mod.FACTS:
            if fname not in cache:
                import glob
                txt = ''
                for f in sorted(glob.glob(os.path.join(base, fname))):
                    if not f.endswith('_test.go'):
                        txt += open(f, encoding='utf-8').read()
                cache[fname] = txt
            if not re.search(pattern, cache[fname]):
                bad.append('%s/%s: %s (pattern %s not found)' % (GAME_DIRS[game], fname, what, pattern))
    report['fact_checks_failed'] = bad
    report['fact_checks_total'] = len(realms.FACTS) + len(cw.FACTS)


def new_report():
    return {'warnings': [], 'untranslated': {}, 'counts': {}, 'notes': []}


def add_source_data(data, report):
    tac_src = os.path.join(GAMES, GAME_DIRS['realms'])
    data['tac_consts'] = parse_go_consts(os.path.join(tac_src, 'tactical_balance.go'))
    data['tac_notes'] = tac_setup_notes(os.path.join(tac_src, 'tactical_hud.go'))
    cw_src = os.path.join(GAMES, GAME_DIRS['cw'])
    data['cw_tac_consts'] = parse_go_consts(os.path.join(cw_src, 'm714_tactical_balance.go'))
    data['cw_tac_notes'] = tac_setup_notes(os.path.join(cw_src, 'm713_tactical_hud.go'))
    data['cw_roles'] = cw_role_names(os.path.join(GAMES, GAME_DIRS['cw']))
    if not data['cw_roles']:
        report['warnings'].append('cw: role constants not found in the source; unit roles are grouped by category only')
    check_extra(report)
    try:
        data['cw_version'] = open(os.path.join(GAMES, GAME_DIRS['cw'], 'VERSION'), encoding='utf-8').read().strip()
        data['realms_version'] = open(os.path.join(GAMES, GAME_DIRS['realms'], 'VERSION'), encoding='utf-8').read().strip()
    except OSError:
        pass
    fact_checks(report)


def render(data, report, out, langs):
    if os.path.isdir(out):
        shutil.rmtree(out)
    os.makedirs(out)
    for f in ('wiki.css', 'wiki.js'):
        shutil.copy(os.path.join(HERE, 'assets', f), os.path.join(out, f))
    site = lib.Site(out, report)
    R = realms.Model(data, report)
    C = cw.Model(data, report)
    for lang in langs:
        ctx = lib.Ctx(site, lang)
        ctx.tr = {'realms': (data['realms'].get('tr') or {}).get(lang, {}), 'cw': (data['cw'].get('tr') or {}).get(lang, {})}
        ctx.trciv = (data['realms'].get('trciv') or {}).get(lang, {})
        ctx.titles = {'realms': ctx.g('realms', data['realms']['title']), 'cw': ctx.g('cw', data['cw']['title'])}
        lib.hub(ctx, R, C)
        realms.render(ctx, R)
        cw.render(ctx, C)
        site.write_search(ctx)
        report['untranslated'][lang] = {g: sorted(v) for g, v in ctx.missing.items()}
        log(lang, 'pages:', ctx.npages)
    uh = report.pop('untranslated_html', {})
    report['untranslated_html'] = {l: [{'text': t, 'pages': sorted(p)} for t, p in sorted(uh.get(l, {}).items())]
                                   for l in langs if l != 'ko'}
    report['counts'] = {'realms': R.counts, 'cw': C.counts, 'files': site.nfiles, 'bytes': site.nbytes, 'largest': sorted(site.sizes, reverse=True)[:5]}


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--out', default=os.path.join(ROOT, 'scratch', 'wiki', 'out'))
    ap.add_argument('--work', default=os.path.join(ROOT, 'scratch', 'wiki', 'work'))
    ap.add_argument('--no-go', action='store_true')
    ap.add_argument('--keep-work', action='store_true')
    ap.add_argument('--langs', default=','.join(lib.LANGS))
    a = ap.parse_args()
    report = new_report()
    os.makedirs(a.work, exist_ok=True)
    data = {}
    for game in ('realms', 'cw'):
        data.update(export(game, a.work, report, not a.no_go))
    if not data.get('realms') or not data.get('cw'):
        log('no export data available; run without --no-go on a machine with Go')
        for w in report['warnings']:
            log('warning:', w)
        return 1
    add_source_data(data, report)
    render(data, report, a.out, a.langs.split(','))
    json.dump(report, open(os.path.join(a.work, 'report.json'), 'w', encoding='utf-8'), ensure_ascii=False, indent=1)
    if not a.keep_work:
        for game in ('realms', 'cw'):
            shutil.rmtree(os.path.join(a.work, game), ignore_errors=True)
    log('wrote %d files, %.1f MB to %s' % (report['counts']['files'], report['counts']['bytes'] / 1e6, a.out))
    for w in report['warnings']:
        log('warning:', w[:400])
    for w in report['fact_checks_failed']:
        log('FACT CHANGED:', w)
    log('untranslated game strings per language:', {l: sum(len(v) for v in m.values()) for l, m in report['untranslated'].items()})
    log('Korean text left in foreign-language pages:', {l: len(v) for l, v in report['untranslated_html'].items()})
    for l, v in report['untranslated_html'].items():
        for x in v[:5]:
            log('  %s: %s (%s)' % (l, x['text'][:120], ', '.join(x['pages'][:3])))
    log('report:', os.path.join(a.work, 'report.json'))
    return 0


if __name__ == '__main__':
    sys.exit(main())
