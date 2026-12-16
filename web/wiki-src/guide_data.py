"""Inputs for the existing public strategy guides, usable in the web-only build."""
import json
import lzma
import re
from pathlib import Path

import gen

HERE = Path(__file__).resolve().parent
DATA = HERE / 'guide-data'
TRANSLATIONS = [lang for lang in gen.lib.LANGS if lang != 'ko']


def store(name, values):
    raw = json.dumps(values, ensure_ascii=False, separators=(',', ':')).encode('utf-8')
    (DATA / (name + '.json.xz')).write_bytes(lzma.compress(raw, preset=5))


def read(name):
    return json.loads(lzma.decompress((DATA / (name + '.json.xz')).read_bytes()))


def save(work, versions):
    """Called by atlas/refresh.py after both public game exports succeeded."""
    report = gen.new_report()
    data = {}
    for key, slug in gen.GAME_DIRS.items():
        for suffix in ('', '_tac', '_cheat'):
            name = key + suffix
            data[name] = json.loads((work / (name + '.json')).read_bytes())
        data[key + '_version'] = versions[slug]
    gen.add_source_data(data, report)
    if report['warnings'] or report['fact_checks_failed']:
        raise ValueError(report)
    DATA.mkdir(exist_ok=True)
    for key in gen.GAME_DIRS:
        translations = data[key].pop('tr')
        for lang in TRANSLATIONS:
            store(key + '-' + lang, translations[lang])
        fields = (key, key + '_version', key + '_tac', key + '_cheat')
        extra = ('cw_tac_consts', 'cw_tac_notes', 'cw_roles') if key == 'cw' else ('tac_consts', 'tac_notes')
        store(key, {k: v for k, v in data.items() if k in fields + extra})


def write(out):
    """Use the same templates, language strings and search engine as gen.py."""
    data = {}
    for key in gen.GAME_DIRS:
        data.update(read(key))
        data[key]['tr'] = {lang: read(key + '-' + lang) for lang in TRANSLATIONS}
    report = gen.new_report()
    gen.render(data, report, str(out), gen.lib.LANGS)
    return report['counts']


def check_site(root):
    """Fail a release that drops either original guide or the map pages."""
    required = [name + '.html' for group in gen.lib.TABS.values() for name, _ in group]
    for lang in gen.lib.LANGS:
        folder = root if lang == 'ko' else root / lang
        for name in ['index.html', 'search.json', *required]:
            if not (folder / name).is_file():
                raise ValueError('Incomplete wiki: ' + str(folder / name))
        search = json.loads((folder / 'search.json').read_bytes())
        if not search:
            raise ValueError('Missing wiki search index: ' + lang)
        for _, _, target in search:
            path = target.partition('#')[0]
            if path.endswith('.html') and not (folder / path).is_file():
                raise ValueError('Missing guide: ' + lang + '/' + path)
        links = set()
        for page in folder.glob('*.html'):
            text = page.read_text(encoding='utf-8')
            links.update(re.findall(r'href="(/wiki/maps/[^"?]+)', text))
        for slug in gen.GAME_DIRS.values():
            if '/wiki/maps/' + slug + '/' not in links:
                raise ValueError('Missing atlas link: ' + lang + '/' + slug)
        for url in links:
            if not (root / url.removeprefix('/wiki/') / 'index.html').is_file():
                raise ValueError('Unresolved atlas link: ' + url)
