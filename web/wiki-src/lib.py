# -*- coding: utf-8 -*-
"""Shared helpers of the wiki generator: translation context, HTML helpers, page shell, hub page."""
import html
import json
import os
import re

from texts import TX, LANGS, LANG_NAMES, HTML_LANG
from pathlib import Path

ATLAS = Path(__file__).resolve().parent / 'atlas'
ATLAS_TITLES = dict(zip('ko en ja zh es fr de'.split(), next(
    line.split('|')[1:] for line in (ATLAS / 'labels.txt').read_text(encoding='utf-8').splitlines()
    if line.startswith('h|'))))
PLANET_MAPS = {x['key']: x['map'] for x in json.loads((ATLAS / 'data/cw-index.json').read_bytes())['worlds']}

HANGUL = re.compile(r'[가-힣]')
COMMA_LANGS = {'es', 'fr', 'de'}

# top navigation: (slug, text key); sub pages name their parent tab
TABS = {
    'realms': [('wor', 'p_overview'), ('wor-civs', 'p_civs'), ('wor-civs-ancient', 'p_civs_anc'), ('wor-modes', 'p_modes'),
               ('wor-campaigns', 'p_campaigns'), ('wor-ref', 'p_ref')],
    'cw': [('cw', 'p_overview'), ('cw-factions', 'p_factions'), ('cw-modes', 'p_modes'), ('cw-campaign', 'p_conquest'), ('cw-ref', 'p_ref')],
}
PLAY = {'realms': '/play/world-of-realms', 'cw': '/play/colliding-worlds'}
ART = {'realms': '/_site/art/world-of-realms.svg', 'cw': '/_site/art/colliding-worlds.svg'}


def esc(s):
    return html.escape(str(s), quote=True)


class Site:
    def __init__(self, out, report):
        self.out, self.report = out, report
        self.nfiles = self.nbytes = 0
        self.sizes = []

    def write(self, rel, text):
        self.scan_hangul(rel, text)
        p = os.path.join(self.out, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        b = text.encode('utf-8')
        with open(p, 'wb') as f:
            f.write(b)
        self.nfiles += 1
        self.nbytes += len(b)
        self.sizes.append((len(b), rel))

    # Korean left in a foreign-language page: a game string the game's own translator could not
    # translate (it hands the Korean back), or wiki text that was never translated. Counted per
    # language in report['untranslated_html'] so a miss cannot hide behind a "translated" entry.
    def scan_hangul(self, rel, text):
        lang = rel.split('/', 1)[0] if '/' in rel else 'ko'
        if lang == 'ko' or lang not in LANGS:
            return
        if rel.endswith('.html'):
            body = re.sub(r'<(script|style)\b.*?</\1>', '', text, flags=re.S)
            frags = [html.unescape(m).strip() for m in re.findall(r'>([^<>]*[가-힣][^<>]*)<', body)]
            frags += [html.unescape(m) for m in re.findall(r'(?:content|title|alt|placeholder|aria-label)="([^"]*[가-힣][^"]*)"', body)]
        else:
            frags = re.findall(r'"([^"]*[가-힣][^"]*)"', text)
        frags = [f for f in frags if f and f != LANG_NAMES['ko']]
        if frags:
            miss = self.report.setdefault('untranslated_html', {}).setdefault(lang, {})
            for f in frags:
                miss.setdefault(f[:300], set()).add(rel.split('/', 1)[1])

    def write_search(self, ctx):
        self.write(ctx.prefix + 'search.json', json.dumps(ctx.search, ensure_ascii=False, separators=(',', ':')))


class Ctx:
    """One output language."""

    def __init__(self, site, lang):
        self.site, self.lang = site, lang
        self.i = LANGS.index(lang)
        self.tr, self.trciv, self.titles = {}, {}, {}
        self.missing = {'realms': set(), 'cw': set()}
        self.search = []
        self.npages = 0
        self.prefix = '' if lang == 'ko' else lang + '/'
        self.asset = '' if lang == 'ko' else '../'

    # the wiki's own prose
    def t(self, key, **kw):
        s = TX[key][self.i]
        return s.format(**kw) if kw else s

    # the game's own translation of a Korean game string
    def g(self, game, ko):
        if not ko:
            return ''
        if self.lang == 'ko':
            return ko
        v = self.tr.get(game, {}).get(ko)
        if v is None and game == 'realms':
            v = self.trciv.get(ko)
        if v is None:
            if HANGUL.search(ko):
                self.missing[game].add(ko)
            return ko
        if HANGUL.search(v):   # the game's translator only got part of it
            self.missing[game].add(ko)
        return v

    def num(self, x, d=2):
        if x is None:
            return ''
        if isinstance(x, bool):
            return self.t('yes') if x else ''
        if abs(x - round(x)) < 1e-9:
            return str(int(round(x)))
        s = ('%.*f' % (d, x)).rstrip('0').rstrip('.')
        return s.replace('.', ',') if self.lang in COMMA_LANGS else s

    def cost(self, game, c, names):
        parts = ['%s %s' % (esc(self.g(game, names[i])), self.num(v)) for i, v in enumerate(c) if v]
        return ' · '.join(parts) if parts else self.t('free')

    def join(self, items):
        return ('、' if self.lang in ('ja', 'zh') else ', ').join(items)

    def atlas_url(self, game, key=''):
        slug = PLAY[game].rsplit('/', 1)[-1]
        return '/wiki/maps/%s/%s?lang=%s' % (slug, key + '/' if key else '', self.lang)

    def atlas_link(self, game, key='', label=None):
        return '<a href="%s">%s</a>' % (esc(self.atlas_url(game, key)), esc(label or ATLAS_TITLES[self.lang]))

    def add_search(self, title, sub, url):
        self.search.append([title, sub, url])

    # ---------------------------------------------------------------- page shell
    def page(self, slug, game, tab, title, lead, body, toc=(), filt=False, crumbs=(), extra_head=''):
        t = self.t
        file = 'index.html' if slug == 'index' else slug + '.html'
        opts = []
        for l in LANGS:
            if l == self.lang:
                href = file if slug != 'index' else './'
            elif l == 'ko':
                href = '../' + (file if slug != 'index' else '')
            else:
                href = self.asset + l + '/' + (file if slug != 'index' else '')
            opts.append('<option value="%s" data-code="%s"%s>%s</option>' % (href, l, ' selected' if l == self.lang else '', esc(LANG_NAMES[l])))
        tabs = ['<a href="./"%s>%s</a>' % (' aria-current="page"' if slug == 'index' else '', esc(t('wiki')))]
        for gm in ('realms', 'cw'):
            tabs.append('<span class="sep"></span><b>%s</b>' % esc(self.titles[gm]))
            for s, key in TABS[gm]:
                tabs.append('<a href="%s.html"%s>%s</a>' % (s, ' aria-current="page"' if (game == gm and tab == s) else '', esc(t(key))))
            tabs.append(self.atlas_link(gm))
        toc_html = ''
        if toc:
            items = ''.join('<li class="l%d"><a href="#%s">%s</a></li>' % (lv, i, esc(lb)) for i, lb, lv in toc)
            toc_html = '<details class="toc" open><summary>%s</summary><ul>%s</ul></details>' % (esc(t('contents')), items)
        fl = ''
        if filt:
            fl = ('<div class="pfilter"><input id="pf" type="search" placeholder="%s" aria-label="%s"><span id="pfc" data-t="%s" aria-live="polite"></span></div>'
                  '<p id="pfn" class="note" hidden>%s</p>') % (esc(t('pfilter')), esc(t('pfilter')), esc(t('pcount')), esc(t('none')))
        cr = ''
        if crumbs:
            cr = '<p class="crumb">%s</p>' % ' › '.join('<a href="%s">%s</a>' % (u, esc(n)) if u else esc(n) for n, u in crumbs)
        play = ''
        if game:
            play = '<p><a class="btn" href="%s">%s</a></p>' % (PLAY[game], esc(t('play')))
        langs = ' '.join('<a href="%s" data-code="%s" lang="%s">%s</a>' % (re.search(r'value="([^"]*)"', o).group(1), l, HTML_LANG[l], esc(LANG_NAMES[l]))
                         for l, o in zip(LANGS, opts) if l != self.lang)
        full_title = '%s · %s · %s' % (title, t('wiki'), t('site')) if slug != 'index' else '%s · %s' % (t('wiki'), t('site'))
        doc = ('<!doctype html><html lang="{hl}"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
               '<title>{ft}</title><meta name="description" content="{dsc}"><link rel="icon" href="/_site/art/mark.svg">'
               '<script>try{{var t=localStorage.getItem("lgp.wiki.theme");if(t)document.documentElement.dataset.theme=t}}catch(e){{}}</script>{xh}'
               '<link rel="stylesheet" href="{a}wiki.css"></head><body data-base="">'
               '<header class="top"><div class="wrap"><a class="brand" href="./"><img src="/_site/art/mark.svg" alt="" width="28" height="28"><span>{site}<em>{wiki} · {ed}</em></span></a>'
               '<div class="gsearch"><input id="gs" type="search" placeholder="{gs}" aria-label="{gs}" data-none="{none}" autocomplete="off"><div id="gres" hidden></div></div>'
               '<div class="tools"><a class="tbtn" href="/" style="display:inline-flex;align-items:center;text-decoration:none">{home}</a>'
               '<select id="lang" aria-label="{lg}">{opts}</select>'
               '<button id="theme" class="tbtn" type="button" data-auto="{ta}" data-light="{tl}" data-dark="{td}">{ta}</button></div></div></header>'
               '<nav class="tabs" aria-label="{wiki}"><div class="wrap">{tabs}</div></nav>'
               '<div class="wrap layout{nt}">{toc}<main>{cr}<h1>{h1}</h1><p class="lead">{lead}</p>{play}{fl}{body}</main></div>'
               '<footer><div class="wrap"><p>{gen}</p><p class="langs">{ol}: {langs}</p><p><a href="/">{home}</a></p></div></footer>'
               '<script src="{a}wiki.js" defer></script></body></html>').format(
            hl=HTML_LANG[self.lang], ft=esc(full_title), dsc=esc(re.sub(r'<[^>]+>', '', lead))[:300], a=self.asset, xh=extra_head,
            site=esc(t('site')), wiki=esc(t('wiki')), ed=esc(t('edition')), gs=esc(t('gsearch')), none=esc(t('none')), home=esc(t('home')),
            lg=esc(t('language')), opts=''.join(opts), ta=esc(t('theme_auto')), tl=esc(t('theme_light')), td=esc(t('theme_dark')),
            tabs=''.join(tabs), nt='' if toc else ' notoc', toc=toc_html, cr=cr, h1=esc(title), lead=lead, play=play, fl=fl, body=body,
            gen=esc(t('generated')), ol=esc(t('other_langs')), langs=langs)
        self.site.write(self.prefix + file, doc)
        self.npages += 1
        self.add_search(title, (self.titles.get(game) or t('wiki')), './' if slug == 'index' else file)


# ---------------------------------------------------------------- small HTML helpers
_TAG = re.compile(r'<[^>]+>')


def table(heads, rows, num=()):
    """heads: list of labels; rows: list of (cells, attrs). num: indexes of right-aligned columns.
    Columns holding long text get a minimum width, so that on a narrow screen the table scrolls
    sideways inside its frame instead of squeezing every word onto its own line."""
    num = set(num)
    width = {}
    for cells, _ in rows:
        for i, c in enumerate(cells):
            if i not in num and len(c) > 22:
                n = max(len(x) for x in _TAG.sub('\n', c).split('\n'))
                if n > width.get(i, 0):
                    width[i] = n
    cls = {i: (' class="n"' if i in num else ' class="ww"' if width.get(i, 0) > 48 else ' class="w"' if width.get(i, 0) > 22 else '') for i in range(len(heads))}
    h = ''.join('<th%s>%s</th>' % (' class="n"' if i in num else '', esc(x)) for i, x in enumerate(heads))
    out = ['<div class="tw"><table><thead><tr>', h, '</tr></thead><tbody>']
    for cells, attrs in rows:
        out.append('<tr%s>' % (' ' + attrs if attrs else ''))
        for i, c in enumerate(cells):
            out.append('<td%s>%s</td>' % (cls.get(i, ''), c))
        out.append('</tr>')
    out.append('</tbody></table></div>')
    return ''.join(out)


def kv(pairs):
    return '<dl class="kv">%s</dl>' % ''.join('<dt>%s</dt><dd>%s</dd>' % (esc(k), v) for k, v in pairs if v)


def ul(items, cls=''):
    return '<ul%s>%s</ul>' % (' class="%s"' % cls if cls else '', ''.join('<li>%s</li>' % x for x in items))


def tags(items):
    return '<ul class="tags">%s</ul>' % ''.join('<li%s>%s</li>' % (' class="k"' if k else '', x) for x, k in items)


def h2(i, s):
    return '<h2 id="%s">%s</h2>' % (i, esc(s))


def h3(i, s):
    return '<h3 id="%s">%s</h3>' % (i, esc(s))


def p(s, cls=''):
    return '<p%s>%s</p>' % (' class="%s"' % cls if cls else '', s)


def median(xs):
    xs = sorted(xs)
    return xs[len(xs) // 2] if xs else 0


# ---------------------------------------------------------------- hub
def hub(ctx, R, C):
    t = ctx.t
    cards = []
    for game, M, lead in (('realms', R, t('wor_lead')), ('cw', C, t('cw_lead'))):
        links = ''.join('<li><a href="%s.html">%s</a></li>' % (s, esc(t(k))) for s, k in TABS[game])
        links += '<li>' + ctx.atlas_link(game) + '</li>'
        ctx.add_search(ATLAS_TITLES[ctx.lang], ctx.titles[game], ctx.atlas_url(game))
        cards.append('<section class="card"><img src="%s" alt="" width="640" height="360" loading="lazy"><div class="body"><h2 id="%s">%s</h2><p>%s</p>%s%s'
                     '<div class="acts"><a class="btn" href="%s.html">%s</a><a class="btn alt" href="%s">%s</a></div></div></section>' % (
                         ART[game], game, esc(ctx.titles[game]), esc(lead), kv(M.glance(ctx)), '<ul>%s</ul>' % links,
                         TABS[game][0][0], esc(t(TABS[game][0][1])), PLAY[game], esc(t('play'))))
    body = '<div class="hero">%s</div>' % ''.join(cards)
    redirect = ''
    if ctx.lang == 'ko':
        # the Korean hub is /wiki/: send readers of another site language to their copy
        redirect = ('<script>(function(){try{var l=new URLSearchParams(location.search).get("lang")||localStorage.getItem("lgp.lang");'
                    'if(!l){l=(navigator.language||"ko").slice(0,2).toLowerCase()}'
                    'if(["en","es","ja","zh","fr","de"].indexOf(l)>=0)location.replace(l+"/"+location.hash)}catch(e){}})()</script>')
    ctx.page('index', None, None, t('wiki'), esc(t('hub_lead')), body, extra_head=redirect)


def cheat_section(ctx, cheat, sec, b):
    """Cheat-code section of a game's overview page, from the game's own (already translated) help list."""
    if not cheat or not cheat.get('cheats'):
        return
    items = cheat['cheats'].get(ctx.lang) or cheat['cheats'].get('en') or []
    if not items:
        return
    sec('cheats', ctx.t('cheats'))
    b.append(p(esc(ctx.t('cheats_note'))))
    intro = (cheat.get('intro') or {}).get(ctx.lang)
    if intro:
        b.append(p(esc(intro), 'note'))
    rows = [(['<code>%s</code>' % esc(c), esc(d)], 'class="it"') for c, d in items]
    b.append(table([ctx.t('cheat_code'), ctx.t('effect')], rows))
