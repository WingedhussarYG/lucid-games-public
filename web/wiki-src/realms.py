# -*- coding: utf-8 -*-
"""World of Realms pages."""
import collections
import re

from lib import esc, table, kv, ul, h2, h3, p, median, TABS, cheat_section
from texts import TX

GAME = 'realms'
RES = ['식량', '나무', '금', '석재']

# Korean UI strings whose own in-game translations the wiki reuses (checked against the source by gen.py)
EXTRA = ["플레이어", "게임 모드", "지도", "시작 위치", "지도 크기", "난이도", "시작 자원", "시작 시대", "인구 한도", "지도 공개", "게임 속도",
         "휴전", "기술 트리", "문명 묶음", "지휘 모드", "샌드박스", "일반", "고대 문명", "문명별", "문명 제한 해제", "없음", "무작위",
         "고정 (고른 원형 배치)", "고정 (역사 속 자리)",
         "고정: 지도 가운데를 둘러싼 원 위에 고른 간격으로 시작합니다(같은 팀은 이웃하게).",
         "고정: 지도에 정해진 역사 속 자리에서 플레이어 순서대로 시작합니다.",
         "무작위: 매 게임 지도 위 아무 곳이나 새로 골라 시작합니다. 팀전이면 같은 팀은 서로 가까이 모입니다.",
         "모든 진영을 직접 지휘합니다. AI와 자동 승패가 꺼지며, Tab으로 지휘 진영을 바꿉니다. 기술 트리를 '문명 제한 해제'로 바꾸면 문명별 건설·생산·연구 제한이 풀립니다.",
         "전진기지", "보급 거점", "전략 거점", "승리 거점", "신병", "숙련", "정예", "최정예"]

# numbers written into the prose of texts.py: (file glob, regex that must still be in the code, what it backs)
FACTS = [
    ('modes.go', r'20000, 20000, 10000, 5000', 'deathmatch starting resources'),
    ('modes.go', r'3000, 3000, 2000, 5000', 'defend-the-wonder defender resources'),
    ('modes.go', r'5000, 5000, 4000, 1000', 'defend-the-wonder attacker resources'),
    ('modes.go', r'd := 8 \+ g\.rng\.Float64\(\)\*4', 'wonder placed 8-12 tiles away'),
    ('modes.go', r'n\*0\.72-g\.Time\*n\*0\.0009', 'battle royale zone shrink'),
    ('modes.go', r'minR := n \* 0\.08', 'battle royale final zone 8%'),
    ('modes.go', r'e\.HP -= 6 \* dt', 'battle royale 6 HP/s'),
    ('modes.go', r'i < 14 && len\(pool\) > 0', 'battle royale 14 units'),
    ('modes.go', r'SpawnUnit\(p\.ID, 125,', 'battle royale support unit'),
    ('ai.go', r'\[\]int\{8, 12, 18, 22\}\[clampi\(a\.Diff, 0, 3\)\] \+ p\.Age\*2', 'AI attack wave size'),
    ('campaign.go', r'PopLimit: 200, Speed: 1,', 'campaign population limit and speed'),
    ('tactical.go', r'1\+0\.15\*float64\(sides\[0\]\.n-1\)', 'tactical capture +15% per extra unit'),
    ('tactical.go', r'case m\.W >= 200:\s+k = 4\s+case m\.W >= 144:\s+k = 3', 'tactical points per player by map size'),
    ('tactical.go', r'1\+len\(hqs\)\*k > 9', 'tactical at most 9 points'),
    ('tactical.go', r'if g\.S\.Treaty <= g\.Time \{', 'tactical no drain during treaty'),
    ('tactical_squad.go', r'lo, hi := 3, 6', 'squad size 3-6'),
    ('tactical_squad.go', r'lo, hi = 2, 4', 'squad size 2-4'),
    ('tactical_squad.go', r'lo, hi = 1, 2', 'squad size 1-2'),
    ('tactical_squad.go', r'u\.HP >= 220', 'squad size cap for 220 HP'),
    ('tactical_squad.go', r'case "siege", "ship", "monk", "villager", "other", "herdable":\s+return 1', 'single-unit squads'),
]

MIL_WORDS = ['공격', '방어', '체력', '사거리', '보병', '궁병', '궁수', '기병', '기마', '공성', '군함', '전함', '코끼리', '낙타', '창병', '화약',
             '망루', '성벽', '요새', '전투', '수군', '함선', '전차', '투석']
CIV_SLUG = {0: 'wor-civs', 1: 'wor-civs-ancient'}


class Model:
    def __init__(self, data, report):
        d = self.d = data['realms']
        self.version = data.get('realms_version', '')
        self.rules = d.get('ancientRules', {})
        self.tac = data.get('realms_tac')
        self.cheat = data.get('realms_cheat')
        self.tc = data.get('tac_consts')
        self.tnotes = data.get('tac_notes') or []
        self.U = {int(k): v for k, v in d['units'].items()}
        self.T = {int(k): v for k, v in d['techs'].items()}
        self.civs = d['civs']
        self.pools = [[c for c in self.civs if not c['ancient']], [c for c in self.civs if c['ancient']]]
        self.anc = {c['key'] for c in self.pools[1]}
        self.B = {b['k']: b for b in d['buildings']}
        self.bk = d['bk']
        self.maps = {m['key']: m for m in d['maps']}          # every map, for looking up names (campaigns use older ones)
        self.pick = [m for m in d['maps'] if not m.get('legacy')]   # the maps the setup screen lists
        self.used = collections.Counter()
        self.forms = collections.defaultdict(list)
        self.campaign_forms = collections.defaultdict(dict)
        for campaign in d['campaigns']:
            for mission in campaign['ms']:
                for uid, form in mission.get('forms', {}).items():
                    key = (form['name'], form['desc'])
                    campaigns = self.campaign_forms[int(uid)].setdefault(key, [])
                    if campaign['name'] not in campaigns:
                        campaigns.append(campaign['name'])
        self.research = [set(), set()]
        self.buildings = [set(), set()]
        self.up = {}
        ups = {int(k): v for k, v in d.get('upgrades', {}).items()}
        for c in self.civs:
            pool = int(bool(c['ancient']))
            self.research[pool].update(c['techs'])
            self.buildings[pool].update(b['k'] for b in c['blds'])
            for uid, form in c.get('forms', {}).items():
                self.forms[int(uid)].append((c, form))
            ids = set()
            for l in c['lines']:
                ids.update(l['ids'])
                for uid, up in zip(l['ids'], l.get('ups') or []):
                    if up and up in ups and uid not in self.up:
                        self.up[uid] = ups[up]
            for x in c['uu'] or []:
                ids.add(x['id'])
                if x.get('elite'):
                    ids.add(x['elite'])
            for i in ids:
                self.used[i] += 1
        # production line statistics per civilisation set
        self.linestat = []
        for pool in self.pools:
            maxlen, cnt, first, lens = {}, collections.Counter(), {}, {}
            for c in pool:
                for l in c['lines']:
                    k = l['key']
                    if ':' in k:
                        continue
                    cnt[k] += 1
                    maxlen[k] = max(maxlen.get(k, 0), len(l['ids']))
                    lens.setdefault(k, []).append(len(l['ids']))
                    first.setdefault(k, collections.Counter())[l['ids'][0]] += 1
            navy = [self.navy(c) for c in pool]
            self.linestat.append({'max': maxlen, 'cnt': cnt, 'first': {k: v.most_common(1)[0][0] for k, v in first.items()},
                                  'n': len(pool), 'navy': median(navy), 'med': {k: median(v) for k, v in lens.items()}})
        nm = sum(len(c['ms']) for c in d['campaigns'])
        self.counts = {'civilisations': len(self.civs), 'general': len(self.pools[0]), 'ancient_only': len(self.pools[1]),
                       'units': len(self.U), 'buildings': len(self.B), 'technologies': len(self.T), 'modes': len(d['modes']),
                       'campaigns': len(d['campaigns']), 'missions': nm, 'maps': len(self.pick), 'hidden_maps': len(d['maps']) - len(self.pick),
                       'tactical_maps': len(self.tac['maps']) if self.tac else None}
        cmds = {(tuple(self.U[c['commander']]['cost']), self.U[c['commander']]['time']) for c in self.civs if c['commander'] in self.U}
        if len(cmds) != 1:
            report['warnings'].append('realms: commanders no longer share one cost; the overview states a single cost')

    def navy(self, c):
        n = 0
        for l in c['lines']:
            u = self.U.get(l['ids'][0])
            if l['bld'] == self.bk['dock'] and u and u['cat'] == 'ship' and u['atk'] > 0:
                n += 1
        return n

    def glance(self, ctx):
        t, k = ctx.t, self.counts
        return [(t('n_civs'), esc(t('n_civs_v', n=k['civilisations'], a=k['general'], b=k['ancient_only']))),
                (t('n_units'), str(k['units'])), (t('n_modes'), str(k['modes'])),
                (t('n_camps'), esc(t('n_camps_v', n=k['campaigns'], m=k['missions']))), (t('n_maps'), str(k['maps'])),
                (t('version'), esc(self.version))]


# ---------------------------------------------------------------- helpers
def G(ctx, s):
    return ctx.g(GAME, s)


def uname(ctx, M, uid, owner=None):
    form = (owner or {}).get('forms', {}).get(str(uid), M.U[uid])
    return G(ctx, form['name'])


def ulink(ctx, M, uid, owner=None):
    u = M.U.get(uid)
    if not u:
        return ''
    return '<a href="wor-ref.html#u-%d">%s</a>' % (uid, esc(uname(ctx, M, uid, owner)))


def wonder(ctx, record):
    text = esc(G(ctx, record['wonder']))
    if record.get('wonderNote'):
        text += ' <small>· %s</small>' % esc(G(ctx, record['wonderNote']))
    return text


def research_site(ctx, M, tech):
    """Show the building and age as each applicable pool sees them."""
    if not tech.get('bld'):
        return '', ''
    tid = tech['id']
    sites, ages = [], []
    if tid in M.research[0]:
        sites.append(tech['bld'])
        ages.append(M.d['ages'][tech['age']])
    if tid in M.research[1]:
        sites.append(tech.get('ancBld', tech['bld']))
        ages.append(M.d['ancientAges'][tech['age']])
    return tuple(' / '.join(esc(G(ctx, s)) for s in dict.fromkeys(items)) for items in (sites, ages))


def ancient_rules(ctx, M):
    if not M.rules:
        return ''
    tid = M.rules['archery']
    tech = M.T[tid]
    site, age = research_site(ctx, M, tech)
    blocked = [G(ctx, M.T[i]['name']) for i in M.rules['blockedResearch']]
    blocked.append(G(ctx, M.B[M.rules['blockedBuilding']]['name']))
    return kv([(ctx.t('research'), '%s · %s · <a href="wor-ref.html#t-%d">%s</a> — %s' % (
        age, site, tid, esc(G(ctx, tech['name'])), esc(G(ctx, tech['desc'])))),
        (ctx.t('wor_no_ancient'), esc(ctx.join(blocked)))])


def cost(ctx, c):
    return ctx.cost(GAME, c, RES)


def age2(ctx, M, i):
    """Age name for both civilisation sets."""
    a, b = M.d['ages'], M.d['ancientAges']
    return '%s / %s' % (G(ctx, a[i]), G(ctx, b[i])) if i < len(b) else G(ctx, a[i])


def age_names(M, c):
    return M.d['ancientAges'] if c['ancient'] else M.d['ages']


def statline(ctx, u):
    t = ctx.t
    bits = ['%s %s' % (t('hp'), ctx.num(u['hp'])), '%s %s' % (t('atk'), ctx.num(u['atk']))]
    if u['rng'] > 1.5:
        bits.append('%s %s' % (t('range'), ctx.num(u['rng'])))
    bits.append('%s %s' % (t('speed'), ctx.num(u['spd'])))
    return esc(' · '.join(bits))


def catname(ctx, cat):
    return ctx.t('cat_' + cat) if ('cat_' + cat) in TX else cat


# ---------------------------------------------------------------- overview
def overview(ctx, M):
    t, d = ctx.t, M.d
    toc, b = [], []

    def sec(i, title):
        toc.append((i, title, 2))
        b.append(h2(i, title))
    sec('glance', t('at_a_glance'))
    b.append(kv(M.glance(ctx)))
    sec('resources', t('resources'))
    b.append(p(esc(t('res_note'))))
    rows = []
    for i, r in enumerate(RES):
        drops = [esc(G(ctx, x['name'])) for x in d['buildings'] if x.get('drop') and x['drop'][i]]
        rows.append(([esc(G(ctx, r)), ctx.join(drops)], ''))
    b.append(table([t('resources'), t('drop')], rows))
    sec('ages', t('ages'))
    b.append(p(esc(t('ages_note'))))
    rows = []
    for i, a in enumerate(d['ages']):
        up = M.T.get(100 + i) if i else None
        rows.append(([str(i + 1), esc(G(ctx, a)), esc(G(ctx, d['ancientAges'][i])) if i < len(d['ancientAges']) else '',
                      (cost(ctx, up['cost']) + ' · ' + esc(t('seconds', n=ctx.num(up['time'])))) if up else esc(t('start'))], ''))
    b.append(table(['#', t('age_general'), t('age_ancient'), t('age_cost')], rows))
    sec('controls', t('controls'))
    b.append(p(esc(t('controls_note')), 'note'))
    b.append(ul(esc(G(ctx, x)) for x in d['help']))
    cheats = M.cheat
    if M.rules and cheats:
        intro = dict(cheats.get('intro') or {})
        intro[ctx.lang] = (intro.get(ctx.lang, '') + ' ' + G(ctx, M.rules['reserves'])).strip()
        cheats = dict(cheats, intro=intro)
    cheat_section(ctx, cheats, sec, b)
    sec('research', t('research'))
    b.append(p(esc(t('studies_note'))))
    prim, seco = collections.Counter(c['fields'][0] for c in M.civs), collections.Counter(c['fields'][1] for c in M.civs)
    rows = []
    for s in d['studies']:
        tk = M.T.get(s['id'])
        if not tk:
            continue
        f = s['field']
        site, age = research_site(ctx, M, tk)
        rows.append(([esc(t('field%d' % f)) if f < 5 else str(f), str(s['stage'] + 1), esc(G(ctx, tk['name'])), esc(G(ctx, tk['desc'])),
                      cost(ctx, tk['cost']), ctx.num(tk['time']), site, age,
                      '—' if f == 0 else '%d / %d' % (prim[f], seco[f])], 'class="it"'))
    b.append(table([t('field'), t('step'), t('name'), t('effect'), t('cost'), t('time'), t('built_at'), t('age'), t('civ_count')], rows, num=(5,)))
    sec('commanders', t('commanders'))
    c0 = M.civs[0]
    cu = M.U[c0['commander']]
    cl = [l for l in c0['lines'] if l['hero'] and l['ids'][0] == c0['commander']]
    txt = t('commanders_note', castle=G(ctx, M.B[cl[0]['bld']]['name']) if cl else '', age=G(ctx, d['ages'][cl[0]['ages'][0]]) if cl else '',
            cost='{COST}', time=ctx.num(cu['time']), n=sum(1 for c in M.civs if c['admiral']), dock=G(ctx, M.B[M.bk['dock']]['name']))
    b.append(p(esc(txt).replace('{COST}', cost(ctx, cu['cost']))))
    sec('more', t('more_pages'))
    b.append(ul('<a href="%s.html">%s</a>' % (s, esc(t(k))) for s, k in TABS[GAME][1:]))
    ctx.page('wor', GAME, 'wor', ctx.titles[GAME], esc(t('wor_lead')), ''.join(b), toc=toc)


# ---------------------------------------------------------------- civilisations
def line_name(ctx, M, st, key):
    return G(ctx, M.U[st['first'][key]]['name']) if st['first'].get(key) in M.U else key


def civ_notes(ctx, M, c, pi):
    t, st = ctx.t, M.linestat[pi]
    notes = []
    mil = [x for x in c['bonuses'] or [] if any(w in x for w in MIL_WORDS)]
    eco = [x for x in c['bonuses'] or [] if x not in mil]
    if mil:
        notes.append(t('h_mil', x=' / '.join(G(ctx, x) for x in mil)))
    if eco:
        notes.append(t('h_eco', x=' / '.join(G(ctx, x) for x in eco)))
    full, short, have = [], [], set()
    for l in c['lines']:
        k = l['key']
        if ':' in k:
            continue
        have.add(k)
        u0 = M.U.get(l['ids'][0])
        if not u0 or u0['cat'] in ('villager', 'herdable', 'other') or u0['atk'] <= 0 or st['max'][k] < 2:
            continue
        last = uname(ctx, M, l['ids'][-1], c)
        if len(l['ids']) >= st['max'][k]:
            full.append(last)
        elif len(l['ids']) < st['med'][k]:
            short.append('%s (%d/%d)' % (last, len(l['ids']), st['max'][k]))
    if full:
        notes.append(t('h_full', n=len(full), x=ctx.join(full)))
    if short:
        notes.append(t('h_short', x=ctx.join(short)))
    missing = [line_name(ctx, M, st, k) for k, n in st['cnt'].items() if k not in have and n >= 0.75 * st['n']]
    if missing:
        notes.append(t('h_missing', x=ctx.join(missing)))
    uus = []
    for l in c['lines']:
        if l['key'].startswith('uu:') and l['ids'][0] in M.U:
            uus.append('%s — %s, %s' % (uname(ctx, M, l['ids'][0], c), G(ctx, l['bldName']), t('from_age', age=G(ctx, age_names(M, c)[l['ages'][0]]))))
    if uus:
        notes.append(t('h_uu', x='; '.join(uus)))
    nv = M.navy(c)
    if nv > st['navy']:
        notes.append(t('h_navy_many', n=nv, m=st['navy']))
    elif nv < st['navy']:
        notes.append(t('h_navy_few', n=nv, m=st['navy']))
    guns = []
    for l in c['lines']:
        u = M.U.get(l['ids'][-1])
        # The Hunnic oil boats and East Asian crossbows share a base ID
        # with gunpowder equipment, but carry a different weapon in service.
        if u and u.get('regularOnly') and str(u['id']) not in c.get('forms', {}):
            guns.append(G(ctx, u['name']))
    if not c['ancient']:
        notes.append(t('h_gun', x=ctx.join(guns)) if guns else t('h_nogun'))
    return notes


def civ_card(ctx, M, c, pi):
    t = ctx.t
    ages = age_names(M, c)
    name = G(ctx, c['name'])
    out = ['<section class="card it" id="c-%s"><h2>%s <small>%s</small></h2>' % (esc(c['key']), esc(name), esc(G(ctx, c['type'])))]
    rows = [(t('bonuses'), ul(esc(G(ctx, x)) for x in c['bonuses'] or [])), (t('team_bonus'), esc(G(ctx, c['team']))),
            (gname(ctx, '대기념물', 'wonder'), wonder(ctx, c))]
    uu = []
    for x in c['uu'] or []:
        u = M.U.get(x['id'])
        if not u:
            continue
        s = '%s <small>(%s)</small> — %s' % (ulink(ctx, M, x['id'], c), esc(G(ctx, x['kind'])), statline(ctx, u))
        if x.get('elite') and x['elite'] in M.U:
            s += ' → ' + ulink(ctx, M, x['elite'], c)
        uu.append(s)
    if uu:
        rows.append((t('uu'), ul(uu)))
    if c['ut']:
        rows.append((t('ut'), ul('<b>%s</b>: %s' % (esc(G(ctx, x['name'])), esc(G(ctx, x['effect']))) for x in c['ut'])))
    for key in ('commander', 'admiral'):
        if c.get(key) and c[key] in M.U:
            rows.append((t(key), '%s — %s' % (ulink(ctx, M, c[key], c), statline(ctx, M.U[c[key]]))))
    f = c.get('fields') or []
    if len(f) == 2:
        rows.append((t('fields'), esc(t('fields_v', a=t('field%d' % f[0]), b=t('field%d' % f[1])))))
    var = [esc('%s (%s)' % (G(ctx, x['name']), t('replaces', a=G(ctx, M.B[x['k']]['name'])))) for x in c['blds'] if x.get('variant') and x['k'] in M.B]
    if var:
        rows.append((t('unique_blds'), ctx.join(var)))
    out.append(kv(rows))
    by = collections.OrderedDict()
    for l in c['lines']:
        chain = ' → '.join('%s <small>(%s)</small>' % (ulink(ctx, M, uid, c), esc(G(ctx, ages[a]))) for uid, a in zip(l['ids'], l['ages']) if uid in M.U)
        by.setdefault(l['bldName'], []).append(chain)
    out.append('<details><summary>%s</summary><p class="note">%s</p>%s</details>' % (
        esc(t('roster')), esc(t('roster_note')), table([t('built_at'), t('roster')], [([esc(G(ctx, k)), '<br>'.join(v)], '') for k, v in by.items()])))
    out.append('<h4>%s</h4>%s' % (esc(t('howto')), ul(esc(x) for x in civ_notes(ctx, M, c, pi))))
    out.append('</section>')
    ctx.add_search(name, '%s · %s' % (ctx.titles[GAME], t('p_civs')), '%s.html#c-%s' % (CIV_SLUG[pi], c['key']))
    ctx.add_search(G(ctx, c['wonder']), '%s · %s' % (name, t('wonder')), '%s.html#c-%s' % (CIV_SLUG[pi], c['key']))
    return ''.join(out)


def civs(ctx, M, pi):
    t = ctx.t
    pool = sorted(M.pools[pi], key=lambda c: G(ctx, c['name']))
    slug = CIV_SLUG[pi]
    intro = G(ctx, M.rules['roster']) if pi and M.rules else t('civs_pool_ancient' if pi else 'civs_pool_general', n=len(pool))
    lead = esc(intro) + ' ' + esc(t('civs_lead'))
    body = [ancient_rules(ctx, M) if pi else '', p(esc(t('howto_note')), 'note')]
    body += [civ_card(ctx, M, c, pi) for c in pool]
    toc = [('c-' + c['key'], G(ctx, c['name']), 2) for c in pool]
    ctx.page(slug, GAME, slug, t('p_civs_anc' if pi else 'p_civs'), lead, ''.join(body), toc=toc, filt=True)


# ---------------------------------------------------------------- modes
def mode_rules(ctx, M, key):
    t, d, s = ctx.t, M.d, M.d['setup']
    ys = s['yearSec']
    mname = {m['key']: G(ctx, m['name']) for m in d['modes']}

    def B(k):
        return G(ctx, M.B[M.bk[k]]['name'])
    out = []
    if key == 'random':
        out += [t('m_random_wor', relic=mname.get('relic', 'relic'), wonderrace=mname.get('wonderrace', 'wonderrace'), years=s['wonderYears']), t('m_conquest')]
    elif key == 'regicide':
        out.append(t('m_regicide', castle=B('castle')))
    elif key == 'deathmatch':
        out.append(t('m_deathmatch', res='{R}'))
    elif key == 'sudden':
        out.append(t('m_sudden', tc=B('tc')))
    elif key == 'wonderrace':
        out.append(t('m_wonderrace', wonder=B('wonder')))
    elif key == 'defendwonder':
        out.append(t('m_defend', age=age2(ctx, M, 3), wonder=B('wonder'), dres='{D}', ares='{A}', min=ctx.num(s['defendSec'] / 60), sec=s['defendSec']))
    elif key == 'relic':
        out.append(t('m_relic', mon=B('monastery'), years=s['ctrYears'], sec=ctx.num(s['ctrYears'] * ys)))
    elif key == 'battleroyale':
        out.append(t('m_br', monk=G(ctx, d.get('brUnit') or ''), age=age2(ctx, M, 2)))
    elif key == 'tactical':
        out.append(t('tac_lead'))
    rep = {'{R}': cost(ctx, [20000, 20000, 10000, 5000]), '{D}': cost(ctx, [3000, 3000, 2000, 5000]), '{A}': cost(ctx, [5000, 5000, 4000, 1000]),
           '{S0}': cost(ctx, s['startRes'][0]), '{S1}': cost(ctx, s['startRes'][1])}
    html_ = []
    for x in out:
        x = esc(x)
        for k, v in rep.items():
            x = x.replace(k, v)
        html_.append(x)
    if key == 'tactical':
        html_.append('<a href="#tactical">%s</a>: %s' % (esc(t('p_tactical')), esc(t('m_tac_link'))))
    return html_


def setup_table(ctx, M):
    t, d, s = ctx.t, M.d, M.d['setup']

    def g(x):
        return esc(G(ctx, x))
    sep = ' · '
    rows = [
        (g('플레이어'), esc(t('s_players_v')), ''),
        (g('문명 묶음'), '%s (%d) · %s (%d)' % (g('일반'), len(M.pools[0]), g('고대 문명'), len(M.pools[1])), g(M.rules.get('roster'))),
        (g('게임 모드'), sep.join(g(m['name']) for m in d['modes']), '<a href="#modes">%s</a>' % esc(t('modes'))),
        (g('지도'), esc(t('s_map_v', n=len(M.pick), cats=ctx.join(G(ctx, c) for c in s['mapCats']))), '<a href="wor-ref.html#maps">%s</a>' % esc(t('maps'))),
        (g('시작 위치'), sep.join([g('고정 (고른 원형 배치)'), g('고정 (역사 속 자리)'), g('무작위')]),
         '<br>'.join([g('고정: 지도 가운데를 둘러싼 원 위에 고른 간격으로 시작합니다(같은 팀은 이웃하게).'), g('고정: 지도에 정해진 역사 속 자리에서 플레이어 순서대로 시작합니다.'),
                      g('무작위: 매 게임 지도 위 아무 곳이나 새로 골라 시작합니다. 팀전이면 같은 팀은 서로 가까이 모입니다.')])),
        (g('지도 크기'), '<br>'.join('%s — %s' % (g(x['name']), esc(t('s_side', n=x['n']))) for x in s['sizes']), ''),
        (g('난이도'), sep.join(g(x) for x in s['diff']), ''),
        (g('시작 자원'), '<br>'.join('%s: %s' % (g(n), cost(ctx, r)) for n, r in zip(s['res'], s['startRes'])), ''),
        (g('시작 시대'), '<br>'.join('%s / %s' % (g(a), g(b)) for a, b in zip(d['ages'], d['ancientAges'])), ''),
        (g('인구 한도'), sep.join(str(x) for x in s['pop']), ''),
        (g('지도 공개'), sep.join(g(x) for x in s['reveal']), ''),
        (g('게임 속도'), sep.join('×' + ctx.num(x) for x in s['speed']), ''),
        (g('휴전'), sep.join(g('없음') if not x else esc(t('minutes', n=x)) for x in s['treaty']), esc(t('m_treaty'))),
        ('%s (%s)' % (g('지휘 모드'), g('샌드박스')), '%s: %s · %s' % (g('기술 트리'), g('문명별'), g('문명 제한 해제')),
         g("모든 진영을 직접 지휘합니다. AI와 자동 승패가 꺼지며, Tab으로 지휘 진영을 바꿉니다. 기술 트리를 '문명 제한 해제'로 바꾸면 문명별 건설·생산·연구 제한이 풀립니다.")),
    ]
    return table([t('option'), t('choices'), t('notes')], [(list(r), '') for r in rows])


TAC_RES = (('보급 물자', 'tac_supply'), ('전략 물자', 'tac_strategic'), ('지휘력', 'tac_command'))


def gname(ctx, ko, key):
    """The game's own word when its catalogue has one, else the wiki's."""
    v = G(ctx, ko)
    return ctx.t(key) if (v == ko and ctx.lang != 'ko') else v


def tcost(ctx, c):
    """A cost in tactical-combat resources (F: supply, G: strategic material, S: command)."""
    v = [c[0] + c[1], c[2], c[3]]
    parts = ['%s %s' % (esc(gname(ctx, ko, k)), ctx.num(x)) for (ko, k), x in zip(TAC_RES, v) if x]
    return ' · '.join(parts) or esc(ctx.t('free'))


def tactical(ctx, M, toc):
    t, K, tac = ctx.t, M.tc, M.tac
    out = [h2('tactical', t('p_tactical'))]
    toc.append(('tactical', t('p_tactical'), 2))
    if not K:
        return ''.join(out) + p(esc(t('tac_missing')), 'note warn')
    n = ctx.num

    def pct(x):
        return n(x * 100)

    def g(x):
        return esc(G(ctx, x))

    def k(name, default=0):
        return K.get(name, default)
    pn = (tac or {}).get('pointNames') or ['보급 거점', '전략 거점', '승리 거점']
    vet = (tac or {}).get('vetNames') or ['신병', '숙련', '정예', '최정예']

    def sub(i, title):
        toc.append((i, title, 3))
        out.append(h3(i, title))
    out.append(p(esc(t('tac_lead'))))
    sub('tac-notes', t('tac_setup'))
    if M.tnotes:
        out.append(ul(g(x) for x in M.tnotes))
    if tac:
        out.append(p(esc(t('tac_setup2', n=len(tac['maps'])))))
        out.append('<p><b>%s</b>: %s</p>' % (esc(t('tac_maps')), ctx.join(
            '<a href="wor-ref.html#map-%s">%s</a>' % (esc(x), g(M.maps[x]['name'])) for x in tac['maps'] if x in M.maps)))
    sub('tac-victory', t('tac_victory'))
    out.append(ul([esc(t('tac_v1', start=n(k('tacScoreStart')))), esc(t('tac_v2', vp=n(k('tacDrainPerVP')), maj=n(k('tacDrainMajority'))))]))
    sub('tac-hq', t('tac_hq'))
    out.append(ul([esc(t('tac_hq1', hp=n(k('tacHQHPMul')), arm=n(k('tacHQArmor')), dmg=pct(k('tacHQDamageMul')), atk=n(k('tacHQAtk')), rng=n(k('tacHQRange')), arrows=n(k('tacHQArrows')))),
                   esc(t('tac_hq2', n=n(k('tacHQTowers')), hp=n(k('tacTowerHPMul')), atk=n(k('tacTowerAtkMul')), rng=n(k('tacTowerRangeAdd')), arrows=n(k('tacTowerArrows')), arm=n(k('tacTowerArmor')))),
                   esc(t('tac_start', n=n(k('tacStartSquads'))))]))
    sub('tac-points', t('tac_points'))
    out.append(ul([esc(t('tac_p1')), esc(t('tac_p2', r=n(k('tacCaptureRadius')), sec=n(k('tacCaptureSec')), max=n(k('tacCaptureMaxMul')), enemy=n(k('tacEnemyCapMul')),
                                          neu=pct(k('tacNeutralizeFrac')), decay=n(k('tacDecaySec'))))]))
    sub('tac-res', t('tac_res'))
    out.append(p(esc(t('tac_r1', ai=' / '.join(n(x) for x in k('tacAIIncome', []))))))
    rows = [
        ([esc(gname(ctx, TAC_RES[0][0], 'tac_supply')), n(k('tacStartSupply')), n(k('tacBaseSupply')),
          esc(t('tac_res_pt', kind=G(ctx, pn[0]), n=n(k('tacPointSupply')))) + '<br>' + esc(t('tac_res_pt', kind=G(ctx, pn[2]), n=n(k('tacVPSupply'))))], ''),
        ([esc(gname(ctx, TAC_RES[1][0], 'tac_strategic')), n(k('tacStartStrategic')), n(k('tacBaseStrategic')), esc(t('tac_res_pt', kind=G(ctx, pn[1]), n=n(k('tacPointStrategic'))))], ''),
        ([esc(gname(ctx, TAC_RES[2][0], 'tac_command')), n(k('tacStartCommand')), n(k('tacBaseCommand')), esc(t('tac_res_any', n=n(k('tacPointCommand'))))], ''),
    ]
    out.append(table([t('resources'), t('tac_res_h_start'), t('tac_res_h_base'), t('tac_res_h_point')], rows, num=(1, 2)))
    sub('tac-build', t('tac_build'))
    out.append(p(esc(t('tac_b1', hq=n(k('tacBuildRadiusHQ')), pt=n(k('tacBuildRadiusPt')), per=n(k('tacMaxPerBuilding')), tw=n(k('tacMaxTowers')), fwd=n(k('tacMaxFwdBases'))))))
    if tac:
        rows = []
        for m in tac['menu']:
            sec = k('tacTowerBuildSec') if m['k'] == M.bk['tower'] else k('tacFwdBuildSec') if m['k'] == M.bk['tc'] else k('tacBuildSec')
            rows.append(([g(m['name']), tcost(ctx, m['cost']), str(m['tier']), n(sec)], ''))
        out.append(table([t('buildings'), t('cost'), t('tac_tier'), t('tac_build_sec')], rows, num=(2, 3)))
    sub('tac-squads', t('tac_squads'))
    out.append(ul([esc(t('tac_s1', budget=n(k('tacSquadBudget')))), esc(t('tac_s2', mul=n(k('tacSquadCostMul')), base=n(k('tacSquadTrainBase')), per=n(k('tacSquadTrainPer')))),
                   esc(t('tac_s3', base=n(k('tacSquadCapBase')), tier=n(k('tacSquadCapTier')), max=n(k('tacSquadCapMax'))))]))
    sub('tac-retreat', t('tac_rr'))
    out.append(ul([esc(t('tac_rr1', spd=n(k('tacRetreatSpeed')), dmg=pct(k('tacRetreatDamage')), max=n(k('tacRetreatMaxSec')))),
                   esc(t('tac_rr2', r=n(k('tacBaseRadius')), mul=n(k('tacReinforceMul')), sec=n(k('tacReinforceSec')), heal=n(k('tacBaseHeal') * 100)))]))
    sub('tac-vet', t('tac_vet'))
    out.append(p(esc(t('tac_vet1', bld=pct(k('tacXPBldMul')), hp=pct(k('tacVetHP')), atk=pct(k('tacVetAtk')), rel=pct(k('tacVetReload'))))))
    xp = [0] + list(k('tacVetXP', []))
    rows = [([g(vet[i]) if i < len(vet) else str(i), n(x), '+%s%%' % pct(k('tacVetHP') * i), '+%s%%' % pct(k('tacVetAtk') * i), '−%s%%' % pct(k('tacVetReload') * i)], '')
            for i, x in enumerate(xp)]
    out.append(table([t('tac_rank'), t('tac_xp'), t('hp'), t('atk'), t('reload')], rows, num=(1, 2, 3, 4)))
    sub('tac-tiers', t('tac_tiers'))
    out.append(p(esc(t('tac_t1'))))
    rows = [([str(i + 2), tcost(ctx, c), n(k('tacTier%dSec' % (i + 2)))], '') for i, c in enumerate(k('tacTierCost', []))]
    if rows:
        out.append(table([t('tac_tier'), t('cost'), t('time')], rows, num=(0, 2)))
    cc = k('tacCommanderCost', [])
    if cc:
        out.append(p(esc(t('tac_t2', cost='{C}', sec=n(k('tacCommanderSec')))).replace('{C}', tcost(ctx, cc[0]))))
    if tac:
        seen = {}
        for c in tac['civs'].values():
            for l in c['lines']:
                for x in l['tiers']:
                    if x['id'] in M.U:
                        seen.setdefault(x['id'], x)
        rows = []
        for uid, x in sorted(seen.items(), key=lambda e: (M.U[e[0]]['cat'], G(ctx, M.U[e[0]]['name']))):
            names = [ulink(ctx, M, uid)] + [ulink(ctx, M, uid, c) for c, _ in M.forms[uid]]
            rows.append(([' / '.join(dict.fromkeys(names)), esc(catname(ctx, M.U[uid]['cat'])), str(x['size']), n(x['sec'])], 'class="it"'))
        out.append('<details class="m grp" id="tac-units"><summary>%s <small>%d</small></summary><p class="note">%s</p>%s</details>' % (
            esc(t('tac_units')), len(rows), esc(t('tac_units_note')), table([t('units'), t('kind'), t('tac_size'), t('time')], rows, num=(2, 3))))
    rows = [(['<code>%s</code>' % esc(a), n(v, 4)], 'class="it"') for a, v, _ in k('_order', [])]
    out.append('<details class="m grp" id="tac-tuning"><summary>%s <small>%d</small></summary><p class="note">%s</p>%s</details>' % (
        esc(t('tac_tuning')), len(rows), esc(t('tac_tuning_note')), table([t('name'), t('value')], rows, num=(1,))))
    ctx.add_search(t('p_tactical'), '%s · %s' % (ctx.titles[GAME], t('p_modes')), 'wor-modes.html#tactical')
    return ''.join(out)


def modes(ctx, M):
    t, d, s = ctx.t, M.d, M.d['setup']
    toc, b = [('modes', t('modes'), 2)], [h2('modes', t('modes'))]
    for m in d['modes']:
        rules = mode_rules(ctx, M, m['key'])
        name = G(ctx, m['name'])
        toc.append(('m-' + m['key'], name, 3))
        b.append('<section class="card it" id="m-%s"><h3>%s</h3>%s%s</section>' % (
            esc(m['key']), esc(name), kv([(t('game_text'), esc(G(ctx, m['desc'])))]),
            ('<h4>%s</h4>%s' % (esc(t('as_coded')), ul(rules))) if rules else ''))
        ctx.add_search(name, '%s · %s' % (ctx.titles[GAME], t('modes')), 'wor-modes.html#m-' + m['key'])
    toc.append(('common', t('common_rules'), 2))
    b.append(h2('common', t('common_rules')))
    waves = ' · '.join('%s %d' % (G(ctx, a), v) for a, v in zip(s['diff'], (8, 12, 18, 22)))
    b.append(ul(esc(x) for x in [t('m_year', s=ctx.num(s['yearSec'])), t('m_conquest'), t('m_allies'), t('m_treaty'), t('m_ai_wave', x=waves)]))
    toc.append(('setup', t('setup'), 2))
    b.append(h2('setup', t('setup')))
    b.append(setup_table(ctx, M))
    b.append(tactical(ctx, M, toc))
    ctx.page('wor-modes', GAME, 'wor-modes', t('p_modes'), esc(t('modes_lead')), ''.join(b), toc=toc, filt=True)


# ---------------------------------------------------------------- campaigns
def era_start(c):
    """Sort key of a campaign: the first year of its period, then the last ('기원전 N' = BC, 'N세기' = century)."""
    def year(s, bc):
        m = re.search(r'(\d+)\s*세기', s)
        if m:
            return (int(m.group(1)) - 1) * 100 + 1
        m = re.search(r'\d+', s)
        if not m:
            return None
        return -int(m.group()) if bc else int(m.group())
    parts = re.split(r'[–—-]', c['era'])
    bc = '기원전' in parts[0]
    a = year(parts[0], bc)
    if a is None and c['ms']:
        a = year(str(c['ms'][0].get('year') or ''), '기원전' in str(c['ms'][0].get('year') or ''))
    z = None
    if len(parts) > 1:
        z = year(parts[-1], bc and '서기' not in parts[-1] or '기원전' in parts[-1])
    return (a if a is not None else 99999, z if z is not None else (a or 0))


def campaigns(ctx, M):
    t, d = ctx.t, M.d
    by = collections.OrderedDict((c, []) for c in d['continents'])
    # historical order: by the first year of the period each campaign covers (the game's own menu order is unchanged)
    chrono = sorted(enumerate(d['campaigns']), key=lambda x: (era_start(x[1]), x[0]))
    for i, c in chrono:
        by.setdefault(c['cont'], []).append((i, c))
    nm = M.counts['missions']
    lead = esc(t('camp_lead', n=len(d['campaigns']), m=nm))
    toc = [('rules', t('camp_rules'), 2), ('list', t('camp_index'), 2), ('chrono', t('camp_chrono'), 3), ('conts', t('camp_bycont'), 3)]
    b = [h2('rules', t('camp_rules')), ul([esc(t('camp_rules1')), esc(t('camp_rules2')), esc(t('camp_hist'))]), h2('list', t('camp_index'))]
    slugs = {}
    for ci, (cont, items) in enumerate(by.items()):
        if items:
            slugs[cont] = 'wor-camp-%d' % (ci + 1)
    rows = []
    for i, c in chrono:
        slug = slugs[c['cont']]
        rows.append((['<a href="%s.html#k-%d">%s</a>' % (slug, i, esc(G(ctx, c['name']))), esc(G(ctx, c['era'])),
                      '<a href="%s.html">%s</a>' % (slug, esc(G(ctx, c['cont']))), esc(G(ctx, c['civName'])), str(len(c['ms'])),
                      esc(G(ctx, c['desc']))], 'class="it"'))
    b.append('<section class="grp">%s%s</section>' % (
        h3('chrono', t('camp_chrono')),
        table([t('p_campaigns'), t('era'), t('camp_cont'), t('civ'), t('missions'), t('desc')], rows, num=(4,))))
    b.append(h3('conts', t('camp_bycont')) + '<p>%s</p>' % ' '.join(
        '<a class="btn alt" href="%s.html">%s — %s</a>' % (slugs[cont], esc(G(ctx, cont)), esc(t('missions_n', n=sum(len(c['ms']) for _, c in items))))
        for cont, items in by.items() if items))
    ctx.page('wor-campaigns', GAME, 'wor-campaigns', t('p_campaigns'), lead, ''.join(b), toc=toc, filt=True)
    for cont, items in by.items():
        if not items:
            continue
        slug, cn = slugs[cont], G(ctx, cont)
        toc, b = [], [p(esc(t('camp_rules2')), 'note')]
        for i, c in items:
            name = G(ctx, c['name'])
            toc.append(('k-%d' % i, name, 2))
            b.append('<section class="grp">' + h2('k-%d' % i, name))
            civ = ''
            if c['civName']:
                civ = '<a href="%s.html#c-%s">%s</a>' % (CIV_SLUG[1 if c['civ'] in M.anc else 0], esc(c['civ']), esc(G(ctx, c['civName'])))
            b.append(kv([(t('civ'), civ), (t('era'), esc(G(ctx, c['era']))), (t('desc'), esc(G(ctx, c['desc'])))]))
            ctx.add_search(name, '%s · %s · %s' % (ctx.titles[GAME], t('p_campaigns'), cn), '%s.html#k-%d' % (slug, i))
            for mi, m in enumerate(c['ms']):
                title = G(ctx, m['title'])
                mid = 'k-%d-%d' % (i, mi + 1)
                # The campaign selects the era, even for a civilisation
                # originally drawn from the standard skirmish roster.
                ages = M.d['ancientAges'] if cont == '고대 문명' else M.d['ages']
                mp = ctx.atlas_link(GAME, 'm%d-%d' % (i + 1, mi + 1), G(ctx, M.maps[m['map']]['name'])) + ' · ' if m['map'] in M.maps else ''
                info = [(t('civ'), esc(G(ctx, m.get('periodCivName', m['civName'])))), (t('map'), mp + esc(t('s_side', n=m['size']))),
                        (t('start_age'), esc(G(ctx, ages[min(max(m['age'], 0), len(ages) - 1)])))]
                if m.get('wonder'):
                    info.append((t('wonder'), wonder(ctx, m)))
                    ctx.add_search(G(ctx, m['wonder']), '%s · %s' % (name, title), '%s.html#%s' % (slug, mid))
                if m.get('forms'):
                    by_desc = collections.defaultdict(list)
                    for uid, form in m['forms'].items():
                        link = ulink(ctx, M, int(uid), m) or esc(G(ctx, form['name']))
                        by_desc[form['desc']].append(link)
                    info.append((t('units'), '<br>'.join(ctx.join(names) + ' — ' + esc(G(ctx, desc))
                                                         for desc, names in by_desc.items())))
                for key in ('allies', 'enemies', 'neutrals'):
                    if m.get(key):
                        info.append((t(key), ctx.join(esc(G(ctx, x)) for x in m[key])))
                objs = []
                for o in m['obj'] or []:
                    cls = 'p' if o['protect'] else 'o' if o['opt'] else ''
                    marks = [t(a) for a, on in (('optional', o['opt']), ('protect', o['protect']), ('later', o['hidden'])) if on]
                    objs.append('<li%s>%s%s</li>' % (' class="%s"' % cls if cls else '', esc(G(ctx, o['text'])),
                                                    ' <small>(%s)</small>' % esc(ctx.join(marks)) if marks else ''))
                b.append('<details class="m it" id="%s"><summary>%d. %s%s</summary>%s%s<h4>%s</h4><ul class="obj">%s</ul>%s</details>' % (
                    mid, mi + 1, esc(title), ' <small>%s</small>' % esc(G(ctx, str(m['year']))) if m.get('year') else '',
                    ''.join(p(esc(G(ctx, x))) for x in m['brief'] or []), kv(info), esc(t('objectives')), ''.join(objs),
                    ('<h4>%s</h4>%s' % (esc(t('tips')), ul(esc(G(ctx, x)) for x in m['guide']))) if m.get('guide') else ''))
                ctx.add_search(title, '%s · %s' % (name, t('missions')), '%s.html#%s' % (slug, mid))
            b.append('</section>')
        ctx.page(slug, GAME, 'wor-campaigns', '%s — %s' % (t('p_campaigns'), cn), lead, ''.join(b), toc=toc, filt=True,
                 crumbs=[(t('p_campaigns'), 'wor-campaigns.html'), (cn, '')])


# ---------------------------------------------------------------- reference
def unit_names(ctx, M, uid, u):
    names = ['<b>%s</b>' % esc(G(ctx, u['name']))]
    if u.get('regularOnly'):
        names.append('<small>%s</small>' % esc(ctx.t('wor_no_ancient')))
    if u.get('desc'):
        names.append('<small>%s</small>' % esc(G(ctx, u['desc'])))
    if uid in (9242, 9243):
        names.append('<small>%s</small>' % esc(ctx.t('wor_gaema_lance')))
    for c, form in M.forms[uid]:
        alias = G(ctx, form['name'])
        civ = G(ctx, c['name'])
        names.append('<b>%s</b> · <a href="%s.html#c-%s">%s</a>' % (
            esc(alias), CIV_SLUG[int(bool(c['ancient']))], esc(c['key']), esc(civ)))
        if form.get('desc'):
            names.append('<small>%s</small>' % esc(G(ctx, form['desc'])))
        ctx.add_search(alias, '%s · %s' % (civ, ctx.t('units')), 'wor-ref.html#u-%d' % uid)
    for (alias, desc), campaigns in M.campaign_forms[uid].items():
        titles = ctx.join(esc(G(ctx, s)) for s in campaigns)
        names.append('<b>%s</b> · %s' % (esc(G(ctx, alias)), titles))
        if desc:
            names.append('<small>%s</small>' % esc(G(ctx, desc)))
    return '<br>'.join(names)


def reference(ctx, M):
    t, d = ctx.t, M.d
    n = ctx.num
    toc, b = [], []
    toc.append(('units', t('units'), 2))
    b.append(h2('units', t('units')) + p(esc(t('units_note')), 'note'))
    order = ['villager', 'infantry', 'archer', 'gunner', 'cavalry', 'horsearcher', 'camel', 'elephant', 'siege', 'monk', 'ship', 'herdable', 'other']
    cats = collections.OrderedDict((c, []) for c in order)
    for uid, u in M.U.items():
        cats.setdefault(u['cat'], []).append((uid, u))
    heads = [t('name'), t('cost'), t('time'), t('hp'), t('atk'), t('armor'), t('range'), t('speed'), t('reload'), t('los'), t('upgrade'), t('used_by')]
    for cat, us in cats.items():
        if not us:
            continue
        cn = catname(ctx, cat)
        toc.append(('units-' + cat, cn, 3))
        rows = []
        for uid, u in sorted(us, key=lambda x: G(ctx, x[1]['name'])):
            nm = G(ctx, u['name'])
            up = M.up.get(uid)
            rng = n(u['rng']) if u['rng'] > 0 else '—'
            if u.get('minr'):
                rng = '%s–%s' % (n(u['minr']), rng)
            rows.append(([unit_names(ctx, M, uid, u), cost(ctx, u['cost']), n(u['time']),
                          n(u['hp']), n(u['atk']), '%s / %s' % (n(u['ma']), n(u['pa'])), rng, n(u['spd']), n(u['reload']), n(u['los']),
                          (cost(ctx, up['cost']) + ' · ' + esc(t('seconds', n=n(up['time'])))) if up else '', str(M.used.get(uid, 0))], 'class="it" id="u-%d"' % uid))
            ctx.add_search(nm, '%s · %s · %s' % (ctx.titles[GAME], t('units'), cn), 'wor-ref.html#u-%d' % uid)
        b.append('<section class="grp">%s%s</section>' % (h3('units-' + cat, '%s (%d)' % (cn, len(us))), table(heads, rows, num=(2, 3, 4, 6, 7, 8, 9, 11))))
    toc.append(('buildings', t('buildings'), 2))
    rows = []
    for x in d['buildings']:
        marks = [t(a) for a, on in (('military', x['military']), ('on_water', x['water'])) if on]
        if x.get('pop'):
            marks.append('%s +%d' % (t('pop'), x['pop']))
        if x.get('garrison'):
            marks.append('%s %d' % (t('garrison'), x['garrison']))
        if x.get('req'):
            marks.append('%s: %s' % (t('requires'), G(ctx, x['req'])))
        if x['k'] not in M.buildings[1]:
            marks.append(t('wor_no_ancient'))
        nm = G(ctx, x['name'])
        label = esc(nm)
        if x['k'] in M.buildings[1]:
            names = {b['name'] for c in M.pools[1] for b in c['blds'] if b['k'] == x['k'] and not b['variant']}
            for name in sorted(names - {x['name']}):
                label += ' / ' + esc(G(ctx, name))
                ctx.add_search(G(ctx, name), '%s · %s' % (t('age_ancient'), t('buildings')), 'wor-ref.html#b-%d' % x['k'])
        age = age2(ctx, M, x['age']) if x['k'] in M.buildings[1] else G(ctx, d['ages'][x['age']])
        rows.append((['<b>%s</b>%s' % (label, '<br><small>%s</small>' % esc(G(ctx, x['desc'])) if x.get('desc') else ''), esc(age),
                      cost(ctx, x['cost']), n(x['time']), n(x['hp']), n(x['atk']) if x['atk'] else '—', n(x['rng']) if x['rng'] else '—',
                      '%d×%d' % (x['size'], x['size']), esc(ctx.join(marks))], 'class="it" id="b-%d"' % x['k']))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('buildings')), 'wor-ref.html#b-%d' % x['k'])
    for vid, x in sorted(d.get('variants', {}).items()):
        rows.append((['<b>%s</b>%s' % (esc(G(ctx, x['name'])), '<br><small>%s</small>' % esc(G(ctx, x['desc'])) if x.get('desc') else ''), '', cost(ctx, x['cost']), '',
                      n(x['hp']), '', '', '', esc(t('replaces', a=G(ctx, x['of'])))], 'class="it"'))
    b.append('<section class="grp">%s%s</section>' % (h2('buildings', t('buildings')), table(
        [t('name'), t('age'), t('cost'), t('time'), t('hp'), t('atk'), t('range'), t('size'), t('notes')], rows, num=(3, 4, 5, 6))))
    toc.append(('techs', t('techs'), 2))
    rows = []
    for tid, x in sorted(M.T.items()):
        nm = G(ctx, x['name'])
        if x.get('ancName'):
            nm += ' / ' + G(ctx, x['ancName'])
        req = M.T.get(x.get('req') or 0)
        site, age = research_site(ctx, M, x)
        label = esc(nm)
        if tid not in M.research[0] or tid not in M.research[1]:
            availability = 'wor_no_ancient' if tid in M.research[0] else 'age_ancient' if tid in M.research[1] else 'wor_no_roster'
            label += '<br><small>%s</small>' % esc(t(availability))
        rows.append(([label, esc(G(ctx, x['desc'])), cost(ctx, x['cost']), n(x['time']), site, age,
                      esc(G(ctx, req['name'])) if req else ''], 'class="it" id="t-%d"' % tid))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('techs')), 'wor-ref.html#t-%d' % tid)
    b.append('<section class="grp">%s%s%s</section>' % (h2('techs', t('techs')), ancient_rules(ctx, M), table(
        [t('name'), t('effect'), t('cost'), t('time'), t('built_at'), t('age'), t('requires')], rows, num=(3,))))
    ut = []
    for c in M.civs:
        for x in c['ut'] or []:
            ut.append(([esc(G(ctx, x['name'])), esc(G(ctx, c['name'])), esc(G(ctx, x['effect']))], 'class="it"'))
    if ut:
        toc.append(('ut', t('ut'), 3))
        b.append('<section class="grp">%s%s</section>' % (h3('ut', t('ut')), table([t('name'), t('civ'), t('effect')], ut)))
    toc.append(('maps', t('maps'), 2))
    tm = set(M.tac['maps']) if M.tac else set()
    rows = []
    for m in M.pick:
        fl = [t(a) for a, on in (('f_naval', m['naval']), ('f_island', m['island']), ('f_nomad', m['nomad']), ('f_nolink', m['nolink']), ('f_real', m['real']),
                                 ('f_tac', m['key'] in tm)) if on]
        nm = G(ctx, m['name'])
        rows.append(([ctx.atlas_link(GAME, m['key'], nm), esc(G(ctx, m['cat'])), esc(ctx.join(fl)), esc(G(ctx, m['desc']))], 'class="it" id="map-%s"' % esc(m['key'])))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('maps')), 'wor-ref.html#map-%s' % m['key'])
    b.append('<section class="grp">%s%s%s</section>' % (h2('maps', t('maps')), p(esc(t('maps_note')), 'note'), table([t('name'), t('category'), t('traits'), t('desc')], rows)))
    ctx.page('wor-ref', GAME, 'wor-ref', t('p_ref'), esc(t('ref_lead')), ''.join(b), toc=toc, filt=True)


def render(ctx, M):
    overview(ctx, M)
    civs(ctx, M, 0)
    civs(ctx, M, 1)
    modes(ctx, M)
    campaigns(ctx, M)
    reference(ctx, M)
