# -*- coding: utf-8 -*-
"""The Colliding Worlds pages."""
import collections

from lib import ATLAS, PLANET_MAPS, esc, table, kv, ul, h2, h3, p, TABS, cheat_section
from texts import TX

GAME = 'cw'

EXTRA = ["플레이어", "게임 모드", "지도", "시작 위치", "지도 크기", "난이도", "시작 자원", "시작 기술 레벨", "인구 한도", "지도 공개", "게임 속도", "휴전",
         "진영 계열", "샌드박스 모드", "판타지", "없음", "무작위", "끔", "켬", "고정 (고른 원형 배치)", "고정 (역사 속 자리)",
         "SF와 판타지는 별도로 대전합니다. 킹덤 본 함대는 양쪽에서 선택할 수 있습니다.",
         "컴퓨터가 끼어들지 않습니다. 모든 진영을 내가 조종합니다.",
         "모든 지도를 선택할 수 있으며, 통합 진영의 모든 병종을 함께 생산할 수 있습니다.",
         "게임 중 위쪽 '진영 전환' 단추(또는 Tab)로 조종할 진영을 바꿉니다.",
         "쉬움", "보통", "어려움", "매우 어려움", "은하 정복 (행성 개척)", "대륙 정복 (판타지)", "캠페인"]

FACTS = [
    ('m053_modes.go', r'20000, 20000, 10000, 5000', 'deathmatch starting resources'),
    ('m053_modes.go', r'3000, 3000, 2000, 5000', 'defender resources'),
    ('m053_modes.go', r'5000, 5000, 4000, 1000', 'attacker resources'),
    ('m053_modes.go', r'g\.near\(h\.X, h\.Y, 4\.5,', 'king-of-the-hill radius'),
    ('m053_modes.go', r'n\*0\.72-g\.Time\*n\*0\.0009', 'battle royale zone'),
    ('m053_modes.go', r'e\.HP -= 6 \* dt', 'battle royale 6 HP/s'),
    ('m053_modes.go', r'i < 14 && len\(pool\) > 0', 'battle royale 14 units'),
    ('m001_ai.go', r'\[\]int\{8, 12, 18, 22\}\[clampi\(a\.Diff, 0, 3\)\] \+ p\.Age\*2', 'AI attack wave size'),
    ('m102_sf_colony_sim.go', r'450 \* n \* n, 70 \* n \* n', 'research cost'),
    ('m102_sf_colony_sim.go', r'\[\]float64\{0, 250, 350, 600\}', 'diplomacy costs'),
    ('m102_sf_colony_sim.go', r'money, army, fleet = 700, 6, 1', 'expedition cost, unowned region'),
    ('m102_sf_colony_sim.go', r'money, army, fleet = 850, 12, 3', 'expedition cost, enemy region'),
    ('m102_sf_colony_sim.go', r'22 \+ math\.Min\(70, army\)\*\.35 \+ math\.Min\(20, fleet\)\*2', 'auto-resolve attack'),
    ('m102_sf_colony_sim.go', r'10 \+ c\.Army\*\.5 \+ c\.Fleet\*1\.8 \+ colonyCityCount\(c, cbDefense\)\*12 \+ c\.Population\*\.015', 'auto-resolve defence'),
    ('m102_sf_colony_sim.go', r'return 8 \+ float64\(reg\.Value\)\*2', 'defence of a region without a city'),
    ('m102_sf_colony_sim.go', r'Population = 80', 'new city population'),
    ('m102_sf_colony_sim.go', r'math\.Min\(c\.Happiness, 45\)', 'captured city happiness'),
    ('m102_sf_colony_sim.go', r'need < \.75 \|\| c\.Happiness < 35', 'population decline'),
    ('m102_sf_colony_sim.go', r'happiness -= 12', 'empty treasury'),
    ('m102_sf_colony_sim.go', r'c\.Army < 80 && c\.Alloys >= 2 && budget >= 18', 'army recruiting'),
    ('m102_sf_colony_sim.go', r'c\.Fleet < 24', 'fleet cap'),
    ('m102_sf_colony_sim.go', r'500 \+ n\[cbWarehouse\]\*500 \+ n\[cbOrbitalLift\]\*1000', 'stock cap'),
    ('m102_sf_colony_sim.go', r'farmMul = 1\.35', 'food bonus'),
    ('m102_sf_colony_sim.go', r'oreMul = 1\.4', 'ore bonus'),
    ('m283_sf_galaxy.go', r'0\.7\*float64\(gx\.totalRegions\(\)\)', '70% of regions wins'),
    ('m283_sf_galaxy.go', r'MapSize: 96, Difficulty: gx\.Diff, PopLimit: 150', 'campaign battle settings'),
    ('m283_sf_galaxy.go', r'nr := 4 \+ r\.Intn\(4\)', '4-7 regions per planet'),
    ('m710_tactical.go', r'1\+0\.15\*float64\(sides\[0\]\.n-1\)', 'tactical capture +15% per extra unit'),
    ('m710_tactical.go', r'case m\.W >= 200:\s+k = 4\s+case m\.W >= 144:\s+k = 3', 'tactical points per player by map size'),
    ('m710_tactical.go', r'1\+len\(hqs\)\*k > tacPointsMax', 'tactical point total capped'),
    ('m714_tactical_balance.go', r'tacPointsMax\s+= 9\b', 'tactical at most 9 points'),
    ('m710_tactical.go', r'if g\.S\.Treaty <= g\.Time \{', 'tactical no drain during treaty'),
    ('m710_tactical.go', r'pt\.Prog -= dt / tacCaptureSec \* 2', 'owner wipes progress at double speed'),
    ('m710_tactical.go', r'o\.Flies\(\) \|\| o\.IsShip\(\) \|\| o\.Ab != nil && \(o\.Ab\.Illu \|\| o\.Ab\.Bur == burDown\)', 'flyers, ships, illusions, burrowed units do not capture'),
    ('m710_tactical.go', r'o\.In != 0 \|\| o\.tacRet \|\| !o\.IsMilitary\(\)', 'carried, retreating, non-military units do not capture'),
    ('m710_tactical.go', r's\.Atk, s\.Rng, s\.MinR, s\.Reload = tacHQAtk, tacHQRange, 0, 2', 'HQ reload 2 s'),
    ('m710_tactical.go', r'func tacHitsAll\(a \*Ent\) bool \{ return a != nil && a\.T == EBuilding && a\.TacRole == tacRoleHQ \}', 'HQ hits ground and air'),
    ('m710_tactical.go', r'd\.Naval \|\| d\.NoLink \|\| d\.Nomad \|\| d\.Mask != nil \|\| tacMapDeny\[key\]', 'tactical map rule'),
    ('m710_tactical.go', r's\.StartAge, s\.Turbo, s\.RandStart, s\.Sandbox = 0, false, false, false', 'tactical fixed settings'),
    ('m710_tactical.go', r'e\.TacRole != tacRoleHQTower && \(e\.BK == k \|\| isTower\(k\) && isTower\(e\.BK\)\)', 'tower limit shared, HQ defences excluded'),
    ('m711_tactical_squad.go', r'case tacClsFoot:\s+lo, hi = 3, 6\s+case tacClsElite, tacClsFast:\s+lo, hi = 2, 4\s+case tacClsHeavy:\s+lo, hi = 1, 2', 'squad size ranges'),
    ('m711_tactical_squad.go', r'case RTrooper, RHeavyInf, RAntiArmor, RAntiAir, RSniper, RMelee, RSuicide:\s+cls = tacClsFoot', 'infantry class roles'),
    ('m711_tactical_squad.go', r'case RElite, RDuelist, RCaster, RMedic:\s+cls = tacClsElite', 'elite class roles'),
    ('m711_tactical_squad.go', r'case RScout, RMounted, RBeast, RLightVeh, RFighter, RGunship:\s+cls = tacClsFast', 'mobile class roles'),
    ('m711_tactical_squad.go', r'case RTank, RWalker, RArtillery, RMobileAA, RBomber:\s+cls = tacClsHeavy', 'heavy class roles'),
    ('m711_tactical_squad.go', r'case RAssault, RSuper, RCapital, RHero, RLeader:\s+cls = tacClsHuge', 'very large class roles'),
    ('m711_tactical_squad.go', r'if v <= 0 \{\s+v = 80', 'free unit counts as 80 for squad size'),
    ('m711_tactical_squad.go', r'return r == RTrooper \|\| r == RMelee', 'basic foot pays supply only'),
    ('m711_tactical_squad.go', r'return Cost\{F: c\.F \+ c\.W, G: c\.G \+ c\.S\}', 'cost conversion'),
    ('m711_tactical_squad.go', r'case u\.Fly:\s+k = BAirbase\s+case tacClass\(u\) == tacClsFast:\s+k = BStable\s+case tacClass\(u\) == tacClsHeavy \|\| tacClass\(u\) == tacClsHuge:\s+k = BSiege', 'production building by role'),
    ('m711_tactical_squad.go', r'foot && \(!hasRole \|\| r == RHero\) && l\.Bld == BCastle:\s+rank = 0', 'commander preference'),
    ('m711_tactical_squad.go', r'case RTrooper:\s+return 0\s+case RMelee:\s+return 1', 'starting squad order'),
    ('m711_tactical_squad.go', r'anyBld && \(o\.Bld == BSiege \|\| o\.Bld == BAirbase\)', 'starting squads only from basic buildings'),
    ('m711_tactical_squad.go', r'g\.Time-sq\.hurtT > 4', 'heal near base only out of combat'),
]

# role constants (names parsed from the source by gen.py) -> the wiki's role groups
ROLE_GROUP = {
    'RWorker': 'eco', 'RTrader': 'eco', 'RHerd': 'eco', 'RHarvester': 'eco', 'RFisher': 'eco',
    'RTrooper': 'inf', 'RHeavyInf': 'inf', 'RAntiArmor': 'inf', 'RAntiAir': 'inf', 'RSniper': 'inf', 'RMelee': 'inf', 'RElite': 'inf', 'RDuelist': 'inf', 'RSuicide': 'inf',
    'RCaster': 'support', 'RMedic': 'support', 'RDetector': 'support', 'RLeader': 'support',
    'RScout': 'fast', 'RMounted': 'fast', 'RBeast': 'fast', 'RLightVeh': 'fast',
    'RTank': 'armor', 'RWalker': 'armor', 'RAssault': 'armor', 'RSuper': 'armor', 'RMobileAA': 'armor',
    'RArtillery': 'arty',
    'RFighter': 'air', 'RBomber': 'air', 'RGunship': 'air', 'RAirTrans': 'air', 'RCapital': 'air',
    'RNavalLight': 'naval', 'RNaval': 'naval', 'RNavalHeavy': 'naval', 'RNavalAA': 'naval', 'RTransport': 'naval',
    'RHero': 'hero',
}
GROUPS = ['inf', 'support', 'fast', 'armor', 'arty', 'air', 'naval', 'hero', 'eco']
FAM_KEY = {'sf': 'fam_sf', 'fantasy': 'fam_fantasy', 'both': 'fam_both'}
PAGE_MAX = 8   # factions per faction page


class Model:
    def __init__(self, data, report):
        d = self.d = data['cw']
        self.version = (d.get('version') or '').strip()
        self.F = d['factions']
        self.rnames = data.get('cw_roles') or []
        self.roles = {r['role']: r for r in d.get('roles', [])}
        self.bk = d['bk']
        self.tac = data.get('cw_tac')
        self.cheat = data.get('cw_cheat')
        self.tc = data.get('cw_tac_consts')
        self.tnotes = data.get('cw_tac_notes') or []
        self.tmaps = set(self.tac['maps']) if self.tac else set()
        self.base = {}
        for f in self.F:
            for b in f['blds']:
                self.base.setdefault(b['k'], b)
        # faction pages: one or more per faction group, in the order of the game's own list (by novel, then by people or age)
        groups = collections.OrderedDict((g, []) for g in d.get('groups') or [])
        for f in self.F:
            groups.setdefault(f['group'], []).append(f)
        self.pages = []
        for g, fs in groups.items():
            if not fs:
                continue
            n = (len(fs) + PAGE_MAX - 1) // PAGE_MAX
            per = (len(fs) + n - 1) // n
            for i in range(n):
                self.pages.append({'slug': 'cw-f-%d' % (len(self.pages) + 1), 'group': g, 'part': (i + 1, n), 'factions': fs[i * per:(i + 1) * per]})
        self.fpage = {f['key']: pg['slug'] for pg in self.pages for f in pg['factions']}
        for f in self.F:
            f['_mix'] = collections.Counter(self.rgroup(u) for u in f['units'])
        self.famstat = {}
        for fam in ('sf', 'fantasy'):
            fs = [f for f in self.F if f['family'] in (fam, 'both')]
            self.famstat[fam] = {g: sorted(f['_mix'].get(g, 0) for f in fs) for g in GROUPS}
        nu = sum(len(f['units']) for f in self.F)
        fam = collections.Counter(f['family'] for f in self.F)
        self.counts = {'factions': len(self.F), 'sf': fam['sf'], 'fantasy': fam['fantasy'], 'both': fam['both'], 'groups': len(groups),
                       'units': nu, 'heroes': sum(1 for f in self.F for u in f['units'] if u['hero']),
                       'units_with_abilities': sum(1 for f in self.F for u in f['units'] if u['abs']),
                       'modes': len(d['modes']), 'campaign_modes': 2, 'scripted_missions': 0, 'maps': len(d['maps']), 'planets': len(d['planets']),
                       'tactical_maps': len(self.tac['maps']) if self.tac else None,
                       'shared_techs': len(d['sharedTechs']), 'faction_pages': len(self.pages)}
        if d.get('menuUnits') and d['menuUnits'] != nu:
            report['notes'].append('cw: the unit catalogue has %d entries, the faction rosters %d' % (d['menuUnits'], nu))

    def rgroup(self, u):
        name = self.rnames[u['role']] if u['role'] < len(self.rnames) else ''
        g = ROLE_GROUP.get(name)
        if u['hero']:
            return 'hero'
        if g:
            return g
        return {'ship': 'naval', 'air': 'air', 'vehicle': 'armor', 'siege': 'arty', 'villager': 'eco', 'herdable': 'eco'}.get(u['cat'], 'inf')

    def glance(self, ctx):
        t, k = ctx.t, self.counts
        return [(t('n_factions'), esc(t('n_factions_v', n=k['factions'], a=k['sf'], b=k['fantasy'], c=k['both']))),
                (t('n_cw_units'), str(k['units'])), (t('n_modes'), str(k['modes'])), (t('n_cw_camp'), str(k['campaign_modes'])),
                (t('n_maps'), str(k['maps'])), (t('version'), esc(self.version))]


def G(ctx, s):
    return ctx.g(GAME, s)


def cost(ctx, M, c):
    return ctx.cost(GAME, c, M.d['res'])


def catname(ctx, cat):
    return ctx.t('cat_' + cat) if ('cat_' + cat) in TX else cat


def strip_prefix(s, prefix):
    for sep in (' · ', '·'):
        if prefix and s.startswith(prefix + sep):
            return s[len(prefix) + len(sep):]
    return s


def level(ctx, M, i):
    a = M.d['ages']
    return G(ctx, a[min(max(i, 0), len(a) - 1)])


# ---------------------------------------------------------------- overview
def overview(ctx, M):
    t, d = ctx.t, M.d
    toc, b = [], []

    def sec(i, title):
        toc.append((i, title, 2))
        b.append(h2(i, title))
    sec('glance', t('at_a_glance'))
    b.append(kv(M.glance(ctx)))
    sec('families', t('families'))
    b.append(p(esc(G(ctx, 'SF와 판타지는 별도로 대전합니다. 킹덤 본 함대는 양쪽에서 선택할 수 있습니다.'))))
    rows = []
    for fam in ('sf', 'fantasy', 'both'):
        fs = [f for f in M.F if f['family'] == fam]
        if fs:
            rows.append(([esc(t(FAM_KEY[fam])), str(len(fs)), ctx.join(sorted({esc(G(ctx, f['group'])) for f in fs}))], ''))
    b.append(table([t('family'), t('n_factions'), t('group')], rows, num=(1,)))
    sec('resources', t('resources'))
    b.append(p(esc(ctx.join(G(ctx, r) for r in d['res']))))
    sec('levels', t('levels'))
    b.append(p(esc(t('levels_note'))))
    rows = []
    for i, a in enumerate(d['ages']):
        up = d['ageUp'][i - 1] if i and i - 1 < len(d['ageUp']) else None
        rows.append(([esc(G(ctx, a)), (cost(ctx, M, up['cost']) + ' · ' + esc(t('seconds', n=ctx.num(up['time'])))) if up else esc(t('start'))], ''))
    b.append(table([t('level'), t('age_cost')], rows))
    sec('controls', t('controls'))
    b.append(p(esc(t('controls_note')), 'note'))
    b.append(ul(esc(G(ctx, x)) for x in d['help'] if not (M.cheat and x.startswith('[치트]'))))
    cheat_section(ctx, M.cheat, sec, b)
    sec('more', t('more_pages'))
    b.append(ul('<a href="%s.html">%s</a>' % (s, esc(t(k))) for s, k in TABS[GAME][1:]))
    ctx.page('cw', GAME, 'cw', ctx.titles[GAME], esc(t('cw_lead')), ''.join(b), toc=toc)


# ---------------------------------------------------------------- factions
def page_title(ctx, M, pg):
    s = G(ctx, pg['group'])
    return '%s (%d/%d)' % (s, pg['part'][0], pg['part'][1]) if pg['part'][1] > 1 else s


def factions_index(ctx, M):
    t = ctx.t
    toc, b = [], []
    for fam in ('sf', 'fantasy'):
        toc.append((fam, t(FAM_KEY[fam]), 2))
        b.append(h2(fam, t(FAM_KEY[fam])))
        for pg in M.pages:
            fs = [f for f in pg['factions'] if f['family'] in (fam, 'both')]
            if not fs:
                continue
            pid = '%s-%s' % (fam, pg['slug'])
            toc.append((pid, page_title(ctx, M, pg), 3))
            rows = []
            for f in fs:
                name = G(ctx, f['name'])
                rows.append((['<a href="%s.html#f-%s"><b>%s</b></a>%s' % (pg['slug'], esc(f['key']), esc(name), ' <small>(%s)</small>' % esc(t('fam_both')) if f['family'] == 'both' else ''),
                              str(len(f['units'])), str(sum(1 for u in f['units'] if u['hero'])), esc(G(ctx, f['desc']))], 'class="it"'))
            b.append('<section class="grp">%s<p><a class="btn alt" href="%s.html">%s</a></p>%s</section>' % (
                h3(pid, page_title(ctx, M, pg)), pg['slug'], esc(page_title(ctx, M, pg)), table([t('p_factions'), t('units'), t('rc_hero'), t('desc')], rows, num=(1, 2))))
    ctx.page('cw-factions', GAME, 'cw-factions', t('p_factions'), esc(t('factions_lead', n=len(M.F))), ''.join(b), toc=toc, filt=True)


def faction_notes(ctx, M, f):
    t, n = ctx.t, ctx.num
    fam = 'fantasy' if f['family'] == 'fantasy' else 'sf'
    st, mix = M.famstat[fam], f['_mix']
    strong, weak = [], []
    for g in GROUPS:
        if g in ('eco', 'hero'):
            continue
        xs, v = st[g], mix.get(g, 0)
        if not xs:
            continue
        q1, q3 = xs[len(xs) // 4], xs[(3 * len(xs)) // 4]
        if v > q3:
            strong.append('%s (%d)' % (t('rc_' + g), v))
        elif v == 0 or v < q1:
            weak.append('%s (%d)' % (t('rc_' + g), v))
    notes = []
    if strong:
        notes.append(t('fh_strong', x=ctx.join(strong)))
    if weak:
        notes.append(t('fh_weak', x=ctx.join(weak)))
    aa = sum(1 for u in f['units'] if u['aa'])
    notes.append(t('fh_aa', n=aa) if aa else t('fh_noaa'))
    us = [u for u in f['units'] if u['atk'] > 0]
    if us:
        a = max(us, key=lambda u: u['hp'])
        notes.append(t('fh_tough', x=G(ctx, a['name']), n=n(a['hp'])))
        r = max(us, key=lambda u: u['rng'])
        if r['rng'] > 1:
            notes.append(t('fh_reach', x=G(ctx, r['name']), n=n(r['rng'])))
        gr = [u for u in us if not u['fly'] and u['cat'] != 'ship']
        if gr:
            s = max(gr, key=lambda u: u['spd'])
            notes.append(t('fh_fast', x=G(ctx, s['name']), n=n(s['spd'])))
    notes.append(t('fh_heroes', n=sum(1 for u in f['units'] if u['hero']), m=sum(1 for u in f['units'] if u['abs'])))
    return notes


def ability(ctx, a):
    name = G(ctx, a['name'])
    lines = [x.strip() for x in G(ctx, a['desc']).split('\n')]
    lines = [x for x in lines[:-1] if x]      # the last line is the game's source credit
    s = '<b>%s</b>' % esc(name)
    if a.get('passive'):
        s += ' <small>(%s)</small>' % esc(ctx.t('tag_passive'))
    if lines:
        s += ': ' + esc(' · '.join(lines))
    return s


def tierup(ctx, M, f):
    """Tech level-up requirements: research (at which building) and the building condition,
    as the game checks them (AgeReady / sfAgeReq in the game source)."""
    t = ctx.t
    rows = []
    for a in f.get('ageReq') or []:
        res = []
        for r in a['techs'] or []:
            rn = G(ctx, r['name'])
            res.append(t('tierup_res', b=G(ctx, r['bld']), r=rn) if r['bld'] else t('tierup_res_nob', r=rn))
        blds = []
        if len(a['need']) >= 2:
            blds.append(t('tierup_two', x=ctx.join(G(ctx, x) for x in a['need'])))
            if a['castle']:
                blds.append(t('tierup_or', x=G(ctx, a['castle'])))
        elif a['castle']:     # fewer than two of the listed buildings exist for this faction: only the castle route is left
            blds.append(t('tierup_one', x=G(ctx, a['castle'])))
        elif a['need']:
            blds.append(t('tierup_two', x=ctx.join(G(ctx, x) for x in a['need'])))
        rows.append(([esc(level(ctx, M, a['age'])), '<br>'.join(esc(x) for x in res) or esc(G(ctx, '없음')), '<br>'.join(esc(x) for x in blds) or '—'], ''))
    if not rows:
        return ''
    return '<h4>%s</h4><p class="note">%s</p>%s' % (esc(t('tierup')), esc(t('tierup_note')),
                                                    table([t('level'), t('tierup_col_res'), t('tierup_col_bld')], rows))


def faction_card(ctx, M, f, slug):
    t, n = ctx.t, ctx.num
    name = G(ctx, f['name'])
    sub = f['nameEn'] if ctx.lang == 'ko' and f.get('nameEn') else ''
    out = ['<section class="card grp" id="f-%s"><h2>%s%s</h2>' % (esc(f['key']), esc(name), ' <small>%s</small>' % esc(sub) if sub else ''),
           p(esc(G(ctx, f['desc'])))]
    mix = f['_mix']
    rows = [(t('family'), esc(t(FAM_KEY[f['family']]))), (t('group'), esc(G(ctx, f['group']))),
            (t('fac_bonuses'), ul(esc(G(ctx, x)) for x in f['bonuses'] or [])), (t('team_bonus'), esc(G(ctx, f['team']))),
            (G(ctx, M.base[M.bk['wonder']]['base']), esc(G(ctx, f['wonder']))),
            (t('mix'), esc(' · '.join('%s %d' % (t('rc_' + g), mix[g]) for g in GROUPS if mix.get(g))))]
    tc = (M.tac or {}).get('civs', {}).get(f['key'])
    tu = tc['units'] if tc else {}
    if tc:
        cu = next((u for u in f['units'] if u['id'] == tc['commander']), None)
        bits = []
        if cu:
            bits.append('%s: <a href="#u-%d">%s</a>' % (esc(t('commander')), cu['id'], esc(G(ctx, cu['name']))))
        bits.append('%s: %s' % (esc(t('cwt_hqaa')), esc(t('yes')) if tc['aa'] else '—'))
        bits.append('%s: %s' % (esc(t('buildings')), esc(ctx.join(tbld(ctx, M, b) for b in tc['prod']))))
        rows.append(('<a href="cw-modes.html#tactical">%s</a>' % esc(t('p_tactical')), ' · '.join(bits)))
    out.append(kv(rows))
    out.append('<h4>%s</h4>%s' % (esc(t('howto')), ul(esc(x) for x in faction_notes(ctx, M, f))))
    out.append(tierup(ctx, M, f))
    if f['supers']:
        srows = [([esc(strip_prefix(G(ctx, s['name']), name)), esc(G(ctx, s['desc'])), cost(ctx, M, s['cost']), n(s['cool']), n(s['dmg']), n(s['radius']),
                   esc(G(ctx, s['bldName'])), esc(level(ctx, M, s['age']))], 'class="it"') for s in f['supers']]
        out.append('<h4>%s</h4>%s' % (esc(t('supers')), table([t('name'), t('effect'), t('cost'), t('cooldown'), t('damage'), t('radius'), t('built_at'), t('level')], srows, num=(3, 4, 5))))
    if f['techs']:
        trows = [([esc(G(ctx, x['name'])), esc(G(ctx, x['desc'])), cost(ctx, M, x['cost']), n(x['time']), esc(G(ctx, x['bldName'])), esc(level(ctx, M, x['age']))], 'class="it"')
                 for x in f['techs']]
        out.append('<details><summary>%s (%d)</summary>%s</details>' % (esc(t('doctrines')), len(trows), table(
            [t('name'), t('effect'), t('cost'), t('time'), t('built_at'), t('level')], trows, num=(3,))))
    bl = ['%s <small>(%s)</small>' % (esc(G(ctx, x['name'])), esc(G(ctx, x['base']))) for x in f['blds'] if x['name'] != x['base']]
    if bl:
        out.append('<details><summary>%s (%d)</summary><p class="note">%s</p><p>%s</p></details>' % (esc(t('fac_blds')), len(bl), esc(t('fac_blds_note')), ' · '.join(bl)))
    urows = []
    for u in sorted(f['units'], key=lambda u: (u['age'], GROUPS.index(M.rgroup(u)), u['id'])):
        un = G(ctx, u['name'])
        desc = strip_prefix(G(ctx, u['desc']), name)
        tg = [t(k) for k, on in (('tag_hero', u['hero']), ('tag_air', u['fly']), ('tag_aa', u['aa']))if on]
        if u['relics']:
            tg.append(t('tag_relics', n=u['relics']))
        ab = '<br>'.join(ability(ctx, a) for a in u['abs'] or [])
        extra = esc(ctx.join(tg)) + ('<br>' if tg and ab else '') + ab
        urows.append((['<b>%s</b><br><small>%s</small>' % (esc(un), esc(desc)), esc(t('rc_' + M.rgroup(u))), esc(G(ctx, u['bldName'])), str(u['age'] + 1),
                       cost(ctx, M, u['cost']), n(u['time']), n(u['hp']), n(u['atk']), '%s / %s' % (n(u['ma']), n(u['pa'])), n(u['rng']) if u['rng'] else '—', n(u['spd'])] +
                      ([esc(t('cwt_col_v', n=tu[str(u['id'])]['size'], tier=tu[str(u['id'])]['tier'])) if str(u['id']) in tu else '—'] if tc else []) + [extra],
                      'class="it" id="u-%d"' % u['id']))
        ctx.add_search(un, '%s · %s' % (ctx.titles[GAME], name), '%s.html#u-%d' % (slug, u['id']))
    out.append('<details open><summary>%s (%d)</summary><p class="note">%s</p>%s</details>' % (esc(t('units')), len(urows), esc(t('cw_units_note') + (' ' + t('cwt_col_note') if tc else '')), table(
        [t('name'), t('role'), t('built_at'), t('level'), t('cost'), t('time'), t('hp'), t('atk'), t('armor'), t('range'), t('speed')] + ([t('cwt_col')] if tc else []) + [t('abilities')],
        urows, num=(3, 5, 6, 7, 9, 10))))
    out.append('</section>')
    ctx.add_search(name, '%s · %s' % (ctx.titles[GAME], t('p_factions')), '%s.html#f-%s' % (slug, f['key']))
    return ''.join(out)


def faction_pages(ctx, M):
    t = ctx.t
    for pg in M.pages:
        title = page_title(ctx, M, pg)
        toc = [('f-' + f['key'], G(ctx, f['name']), 2) for f in pg['factions']]
        body = [p(esc(t('howto_note')), 'note')] + [faction_card(ctx, M, f, pg['slug']) for f in pg['factions']]
        ctx.page(pg['slug'], GAME, 'cw-factions', '%s — %s' % (t('p_factions'), title), esc(t('group_lead', g=G(ctx, pg['group']), n=len(pg['factions']))),
                 ''.join(body), toc=toc, filt=True, crumbs=[(t('p_factions'), 'cw-factions.html'), (title, '')])


# ---------------------------------------------------------------- modes
def mode_rules(ctx, M, key):
    t, d, s = ctx.t, M.d, M.d['setup']
    ys = s['yearSec']
    mname = {m['key']: G(ctx, m['name']) for m in d['modes']}

    def B(k):
        return G(ctx, M.base[M.bk[k]]['base'])
    out = []
    if key == 'random':
        out += [t('m_random_cw', relic=mname.get('relic', ''), wonderrace=mname.get('wonderrace', '')), t('m_conquest')]
    elif key == 'regicide':
        out.append(t('m_regicide', castle=B('castle')))
    elif key == 'deathmatch':
        out.append(t('m_deathmatch', res='{R}'))
    elif key == 'sudden':
        out.append(t('m_sudden', tc=B('tc')))
    elif key == 'wonderrace':
        out.append(t('m_wonderrace', wonder=B('wonder')))
    elif key == 'defendwonder':
        out.append(t('m_defend', age=level(ctx, M, 3), wonder=B('wonder'), dres='{D}', ares='{A}', min=ctx.num(s['defendSec'] / 60), sec=s['defendSec']))
    elif key == 'relic':
        out.append(t('m_relic', mon=B('monastery'), years=s['ctrYears'], sec=ctx.num(s['ctrYears'] * ys)))
    elif key == 'battleroyale':
        out.append(t('m_br', monk=G(ctx, d.get('brUnit') or ''), age=level(ctx, M, 2)))
    elif key == 'tactical':
        out.append(t('cwt_lead'))
    rep = {'{R}': cost(ctx, M, [20000, 20000, 10000, 5000]), '{D}': cost(ctx, M, [3000, 3000, 2000, 5000]), '{A}': cost(ctx, M, [5000, 5000, 4000, 1000]),
           '{S0}': cost(ctx, M, s['startRes'][0]), '{S1}': cost(ctx, M, s['startRes'][1])}
    res = []
    for x in out:
        x = esc(x)
        for k, v in rep.items():
            x = x.replace(k, v)
        res.append(x)
    if key == 'tactical':
        res.append('<a href="#tactical">%s</a>: %s' % (esc(t('p_tactical')), esc(t('m_tac_link'))))
    return res


TAC_RES = ('tac_supply', 'tac_strategic', 'tac_command')
TAC_PROD = {'barracks': 'cwt_pr_inf', 'stable': 'cwt_pr_fast', 'siege': 'cwt_pr_heavy', 'airbase': 'cwt_pr_air', 'tower': 'cwt_pr_tw', 'defair': 'cwt_pr_aa', 'tc': 'cwt_pr_fwd'}
TAC_RANGE = ['3–6', '2–4', '2–4', '1–2', '1']   # checked against the code by FACTS


def tres(ctx, M, i):
    """Name of a tactical resource: the game's own word when it has a translation."""
    ko = ((M.tac or {}).get('resNames') or ['보급 물자', '전략 물자', '지휘력'])[i]
    v = G(ctx, ko)
    return ctx.t(TAC_RES[i]) if (v == ko and ctx.lang != 'ko') else v


def tcost(ctx, M, c):
    """A cost in tactical-combat resources (F: supply, G: strategic material, S: command)."""
    v = [c[0] + c[1], c[2], c[3]]
    parts = ['%s %s' % (esc(tres(ctx, M, i)), ctx.num(x)) for i, x in enumerate(v) if x]
    return ' · '.join(parts) or esc(ctx.t('free'))


def tbld(ctx, M, k, fallback=''):
    b = M.base.get(k)
    return G(ctx, b['base'] if b else fallback)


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
    bkn = {v: a for a, v in M.bk.items()}

    def sub(i, title):
        toc.append((i, title, 3))
        out.append(h3(i, title))
    out.append(p(esc(t('cwt_lead'))))
    sub('tac-notes', t('tac_setup'))
    if M.tnotes:
        out.append(ul(g(x) for x in M.tnotes))
    if tac:
        maps = {m['key']: m for m in M.d['maps']}
        out.append(p(esc(t('cwt_setup2', n=len(tac['maps']), d=len(tac.get('denied') or [])))))
        out.append('<p><b>%s</b>: %s</p>' % (esc(t('tac_maps')), ctx.join(
            '<a href="cw-ref.html#map-%s">%s</a>' % (esc(x), g(maps[x]['name'])) for x in tac['maps'] if x in maps)))
    sub('tac-victory', t('tac_victory'))
    out.append(ul([esc(t('tac_v1', start=n(k('tacScoreStart')))), esc(t('tac_v2', vp=n(k('tacDrainPerVP')), maj=n(k('tacDrainMajority'))))]))
    sub('tac-hq', t('tac_hq'))
    out.append(ul([esc(t('cwt_hq1', wonder=tbld(ctx, M, M.bk['wonder']), hp=n(k('tacHQHPMul')), arm=n(k('tacHQArmor')), dmg=pct(k('tacHQDamageMul')), atk=n(k('tacHQAtk')),
                         rng=n(k('tacHQRange')), shots=n(k('tacHQShots')))),
                   esc(t('cwt_hq2', n=n(k('tacHQTowers')), aa=n(k('tacHQAATowers')), hp=n(k('tacTowerHPMul')), atk=n(k('tacTowerAtkMul')), rng=n(k('tacTowerRangeAdd')),
                         shots=n(k('tacTowerShots')), arm=n(k('tacTowerArmor')))),
                   esc(t('cwt_start', n=n(k('tacStartSquads'))))]))
    sub('tac-points', t('tac_points'))
    out.append(ul([esc(t('tac_p1')), esc(t('cwt_p2', r=n(k('tacCaptureRadius')), sec=n(k('tacCaptureSec')), max=n(k('tacCaptureMaxMul')), enemy=n(k('tacEnemyCapMul')),
                                           neu=pct(k('tacNeutralizeFrac')), decay=n(k('tacDecaySec'))))]))
    sub('tac-res', t('tac_res'))
    out.append(p(esc(t('tac_r1', ai=' / '.join(n(x) for x in k('tacAIIncome', []))))))
    rows = [
        ([esc(tres(ctx, M, 0)), n(k('tacStartSupply')), n(k('tacBaseSupply')),
          esc(t('tac_res_pt', kind=G(ctx, pn[0]), n=n(k('tacPointSupply')))) + '<br>' + esc(t('tac_res_pt', kind=G(ctx, pn[2]), n=n(k('tacVPSupply'))))], ''),
        ([esc(tres(ctx, M, 1)), n(k('tacStartStrategic')), n(k('tacBaseStrategic')), esc(t('tac_res_pt', kind=G(ctx, pn[1]), n=n(k('tacPointStrategic'))))], ''),
        ([esc(tres(ctx, M, 2)), n(k('tacStartCommand')), n(k('tacBaseCommand')), esc(t('tac_res_any', n=n(k('tacPointCommand'))))], ''),
    ]
    out.append(table([t('resources'), t('tac_res_h_start'), t('tac_res_h_base'), t('tac_res_h_point')], rows, num=(1, 2)))
    sub('tac-build', t('tac_build'))
    out.append(p(esc(t('cwt_b1', hq=n(k('tacBuildRadiusHQ')), pt=n(k('tacBuildRadiusPt')), per=n(k('tacMaxPerBuilding')), tw=n(k('tacMaxTowers')), fwd=n(k('tacMaxFwdBases'))))))
    if tac:
        rows = []
        for m in tac['menu']:
            kind = bkn.get(m['k'], '')
            sec = k('tacFwdBuildSec') if kind == 'tc' else k('tacBuildSec') if m.get('prod') else k('tacTowerBuildSec')
            name = g(m['name']) if kind == 'tc' else esc(tbld(ctx, M, m['k'], m['name']))
            role = TAC_PROD.get(kind, '')
            rows.append(([name, esc(t(role)) if role else '', tcost(ctx, M, m['cost']), str(m['tier']), n(sec)], ''))
        out.append(table([t('buildings'), t('cwt_produces'), t('cost'), t('tac_tier'), t('tac_build_sec')], rows, num=(3, 4)))
    sub('tac-squads', t('tac_squads'))
    out.append(ul([esc(t('cwt_s1', budget=n(k('tacSquadBudget')), big=n(k('tacBigHP')), huge=n(k('tacHugeHP')), rad=n(k('tacHugeRadius')))),
                   esc(t('cwt_s2', mul=n(k('tacSquadCostMul')), solo=n(k('tacSoloCostMul')), min=pct(k('tacMinSupplyFrac')), hpv=n(k('tacFreeUnitPerHP')), minv=n(k('tacFreeUnitMin')),
                         base=n(k('tacSquadTrainBase')), per=n(k('tacSquadTrainPer')), hugeadd=n(k('tacHugeTrainAdd')))),
                   esc(t('cwt_huge', tier=n(k('tacHugeTier')), max=n(k('tacMaxHuge')))),
                   esc(t('tac_s3', base=n(k('tacSquadCapBase')), tier=n(k('tacSquadCapTier')), max=n(k('tacSquadCapMax'))))]))
    cnt = collections.Counter()
    if tac:
        for c in tac['civs'].values():
            for u in c['units'].values():
                cnt[u['cls']] += 1
    rows = [([esc(t('cwt_c%d' % i)), TAC_RANGE[i], esc(t('cwt_r%d' % i))] + ([str(cnt.get(i, 0))] if tac else []), '') for i in range(5)]
    out.append(table([t('cwt_cls'), t('cwt_range'), t('cwt_cls_roles')] + ([t('cwt_cls_n')] if tac else []), rows, num=(1, 3)))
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
    rows = [([str(i + 2), tcost(ctx, M, c), n(k('tacTier%dSec' % (i + 2)))], '') for i, c in enumerate(k('tacTierCost', []))]
    if rows:
        out.append(table([t('tac_tier'), t('cost'), t('time')], rows, num=(0, 2)))
    out.append(p(esc(t('cwt_cmd', castle=tbld(ctx, M, M.bk['castle'])))))
    cc = k('tacCommanderCost', [])
    if cc:
        out.append(p(esc(t('tac_t2', cost='{C}', sec=n(k('tacCommanderSec')))).replace('{C}', tcost(ctx, M, cc[0]))))
    if tac:
        prod = [m['k'] for m in tac['menu'] if m.get('prod')]
        rows = []
        for f in M.F:
            c = tac['civs'].get(f['key'])
            if not c:
                continue
            un = {u['id']: u for u in f['units']}
            cu = un.get(c['commander'])
            cmd = '<a href="%s.html#u-%d">%s</a>' % (M.fpage[f['key']], cu['id'], g(cu['name'])) if cu else '—'
            per = collections.Counter(u['bld'] for u in c['units'].values())
            rows.append((['<a href="%s.html#f-%s">%s</a>' % (M.fpage[f['key']], esc(f['key']), g(f['name'])), cmd, esc(t('yes')) if c['aa'] else '—'] +
                         [str(per[b]) if b in c['prod'] else '—' for b in prod] + [str(sum(1 for u in c['units'].values() if u['huge']))], 'class="it"'))
        out.append('<details class="m grp" id="tac-factions"><summary>%s <small>%d</small></summary><p class="note">%s</p>%s</details>' % (
            esc(t('cwt_fac')), len(rows), esc(t('cwt_fac_note')), table(
                [t('faction'), t('commander'), t('cwt_hqaa')] + [tbld(ctx, M, b) for b in prod] + [t('cwt_c4')], rows, num=tuple(range(3, 4 + len(prod))))))
    rows = [(['<code>%s</code>' % esc(a), n(v, 4)], 'class="it"') for a, v, _ in k('_order', [])]
    out.append('<details class="m grp" id="tac-tuning"><summary>%s <small>%d</small></summary><p class="note">%s</p>%s</details>' % (
        esc(t('tac_tuning')), len(rows), esc(t('tac_tuning_note')), table([t('name'), t('value')], rows, num=(1,))))
    ctx.add_search(t('p_tactical'), '%s · %s' % (ctx.titles[GAME], t('p_modes')), 'cw-modes.html#tactical')
    return ''.join(out)


def modes(ctx, M):
    t, d, s = ctx.t, M.d, M.d['setup']

    def g(x):
        return esc(G(ctx, x))
    toc, b = [('modes', t('modes'), 2)], [h2('modes', t('modes'))]
    for m in d['modes']:
        rules = mode_rules(ctx, M, m['key'])
        name = G(ctx, m['name'])
        toc.append(('m-' + m['key'], name, 3))
        b.append('<section class="card it" id="m-%s"><h3>%s</h3>%s%s</section>' % (
            esc(m['key']), esc(name), kv([(t('game_text'), esc(G(ctx, m['desc'])))]),
            ('<h4>%s</h4>%s' % (esc(t('as_coded')), ul(rules))) if rules else ''))
        ctx.add_search(name, '%s · %s' % (ctx.titles[GAME], t('modes')), 'cw-modes.html#m-' + m['key'])
    toc.append(('common', t('common_rules'), 2))
    b.append(h2('common', t('common_rules')))
    waves = ' · '.join('%s %d' % (G(ctx, a), v) for a, v in zip(s['diff'], (8, 12, 18, 22)))
    b.append(ul(esc(x) for x in [t('m_year', s=ctx.num(s['yearSec'])), t('m_conquest'), t('m_allies'), t('m_treaty'), t('m_ai_wave', x=waves)]))
    toc.append(('setup', t('setup'), 2))
    b.append(h2('setup', t('setup')))
    sep = ' · '
    rows = [
        (g('플레이어'), esc(t('s_players_cw')), ''),
        (g('진영 계열'), '%s · %s' % (esc(t('fam_sf')), g('판타지')), g('SF와 판타지는 별도로 대전합니다. 킹덤 본 함대는 양쪽에서 선택할 수 있습니다.')),
        (g('게임 모드'), sep.join(g(m['name']) for m in d['modes']), '<a href="#modes">%s</a>' % esc(t('modes'))),
        (g('지도'), esc(t('s_map_v', n=len(d['maps']), cats=ctx.join(G(ctx, c) for c in s['mapCats']))), '<a href="cw-ref.html#maps">%s</a>' % esc(t('maps'))),
        (g('시작 위치'), sep.join([g('고정 (고른 원형 배치)'), g('고정 (역사 속 자리)'), g('무작위')]), ''),
        (g('지도 크기'), '<br>'.join('%s — %s' % (g(x['name']), esc(t('s_side', n=x['n']))) for x in s['sizes']), ''),
        (g('난이도'), sep.join(g(x) for x in s['diff']), ''),
        (g('시작 자원'), '<br>'.join('%s: %s' % (g(a), cost(ctx, M, r)) for a, r in zip(s['res'], s['startRes'])), ''),
        (g('시작 기술 레벨'), sep.join(g(a) for a in d['ages']), ''),
        (g('인구 한도'), sep.join(str(x) for x in s['pop']), ''),
        (g('지도 공개'), sep.join(g(x) for x in s['reveal']), ''),
        (g('게임 속도'), sep.join('×' + ctx.num(x) for x in s['speed']), ''),
        (g('휴전'), sep.join(g('없음') if not x else esc(t('minutes', n=x)) for x in s['treaty']), esc(t('m_treaty'))),
        (g('샌드박스 모드'), '%s · %s' % (g('끔'), g('켬')), '<br>'.join([g('컴퓨터가 끼어들지 않습니다. 모든 진영을 내가 조종합니다.'),
                                                                 g('모든 지도를 선택할 수 있으며, 통합 진영의 모든 병종을 함께 생산할 수 있습니다.'),
                                                                 g("게임 중 위쪽 '진영 전환' 단추(또는 Tab)로 조종할 진영을 바꿉니다.")])),
    ]
    b.append(table([t('option'), t('choices'), t('notes')], [(list(r), '') for r in rows]))
    b.append(tactical(ctx, M, toc))
    ctx.page('cw-modes', GAME, 'cw-modes', t('p_modes'), esc(t('modes_lead')), ''.join(b), toc=toc, filt=True)


# ---------------------------------------------------------------- campaign
def campaign(ctx, M):
    t, d, n = ctx.t, M.d, ctx.num
    col = d['colony']
    toc, b = [], []

    def g(x):
        return esc(G(ctx, x))

    def sec(i, title, lv=2):
        toc.append((i, title, lv))
        b.append((h2 if lv == 2 else h3)(i, title))
    sec('modes', t('cq_modes'))
    b.append(ul(['<b>%s</b> — %s' % (ctx.atlas_link(GAME, 'galaxy', G(ctx, '은하 정복 (행성 개척)')), esc(t('fam_sf'))), '<b>%s</b> — %s' % (ctx.atlas_link(GAME, 'land1', G(ctx, '대륙 정복 (판타지)')), esc(t('fam_fantasy')))]))
    b.append(p(esc(t('no_missions')), 'note'))
    sec('new', t('cq_setup'))
    b.append(ul([esc(t('cq_setup1', sf=col['sfCount'], fa=col['fantasyCount'])),
                 esc(t('cq_setup2', kinds=ctx.join(G(ctx, x) for x in col['continentKinds']), sizes=' / '.join(str(x) for x in col['continentSizes'])))]))
    sec('map', t('cq_map'))
    b.append(ul([esc(t('cq_map1')), esc(t('cq_map2'))]))
    sec('win', t('cq_win'))
    b.append(p(esc(t('cq_win1'))))
    sec('battle', t('cq_battle'))
    b.append(ul([esc(t('cq_battle1')), esc(t('cq_battle2')), esc(t('cq_battle3')), esc(t('cq_battle4'))]))
    sec('city', t('cq_city'))
    b.append(ul([esc(t('cq_city1')), esc(t('cq_city2')), esc(t('cq_city3'))]))
    sec('policy', t('cq_policy'), 3)
    b.append(table([t('cq_policy'), t('effect')], [([g(x), esc(t('cq_policy%d' % i)) if i < 4 else ''], '') for i, x in enumerate(col['policies'])]))
    sec('research', t('cq_research'), 3)
    b.append(p(esc(t('cq_research1'))))
    b.append(ul(g(x) for x in col['research']))
    sec('diplomacy', t('cq_diplo'), 3)
    b.append(p(esc(t('cq_diplo1'))))
    sec('buildings', t('cq_blds'))
    heads = [t('name'), t('desc'), t('cost'), t('upkeep'), t('unlock')]
    for key, lab, note in (('build', 'cq_blds_sf', ''), ('fantasyBuild', 'cq_blds_fa', 'cq_blds_fa_note')):
        rows = [([g(x['name']), g(x['desc']), n(x['cost']), n(x['upkeep']), str(x['unlock'])], 'class="it"') for x in col.get(key) or [] if x['name']]
        if rows:
            i = 'b-' + key.lower()
            toc.append((i, t(lab), 3))
            b.append('<section class="grp">%s%s%s</section>' % (h3(i, t(lab)), p(esc(t(note)), 'note') if note else '', table(heads, rows, num=(2, 3, 4))))
    rows = [([g(x['name']), g(x['desc']), n(x['cost']), n(x['upkeep']), str(x['tech'])], 'class="it"') for x in col.get('orbit') or []]
    if rows:
        toc.append(('orbit', t('cq_orbit'), 3))
        b.append('<section class="grp">%s%s</section>' % (h3('orbit', t('cq_orbit')), table(heads, rows, num=(2, 3, 4))))
    sec('planets', t('planets'))
    b.append(p(esc(t('cq_planets_note'))) + p('<a href="cw-ref.html#planets">%s</a>' % esc(t('planets'))))
    ctx.page('cw-campaign', GAME, 'cw-campaign', t('p_conquest'), esc(t('cq_lead')), ''.join(b), toc=toc, filt=True)


# ---------------------------------------------------------------- reference
def reference(ctx, M):
    t, d, n = ctx.t, M.d, ctx.num
    toc, b = [], []

    def g(x):
        return esc(G(ctx, x))
    toc.append(('roles', t('roles'), 2))
    cnt = collections.Counter(u['role'] for f in M.F for u in f['units'])
    rows = []
    for r in d.get('roles', []):
        tg = [t(k) for k, on in (('tag_air', r['fly']), ('tag_aa', r['aa'])) if on]
        rows.append(([g(r.get('desc') or ''), esc(catname(ctx, r['cat'])), cost(ctx, M, r['cost']), n(r['time']), n(r['hp']), n(r['atk']), '%s / %s' % (n(r['ma']), n(r['pa'])),
                      n(r['rng']) if r['rng'] else '—', n(r['spd']), n(r['reload']), esc(ctx.join(tg)), str(cnt.get(r['role'], 0))], 'class="it"'))
    b.append('<section class="grp">%s%s%s</section>' % (h2('roles', t('roles')), p(esc(t('roles_note')), 'note'), table(
        [t('role'), t('kind'), t('cost'), t('time'), t('hp'), t('atk'), t('armor'), t('range'), t('speed'), t('reload'), t('notes'), t('count')], rows, num=(3, 4, 5, 7, 8, 9, 11))))
    toc.append(('techs', t('shared_techs'), 2))
    rows = []
    for x in d['sharedTechs']:
        nm = G(ctx, x['name'])
        rows.append(([esc(nm), g(x['desc']), cost(ctx, M, x['cost']), n(x['time']), g(x['bldName']), esc(level(ctx, M, x['age']))], 'class="it" id="t-%d"' % x['id']))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('shared_techs')), 'cw-ref.html#t-%d' % x['id'])
    b.append('<section class="grp">%s%s</section>' % (h2('techs', t('shared_techs')), table([t('name'), t('effect'), t('cost'), t('time'), t('built_at'), t('level')], rows, num=(3,))))
    toc.append(('buildings', t('base_blds'), 2))
    rows = []
    for k, x in sorted(M.base.items()):
        rows.append(([g(x['base']), esc(level(ctx, M, x['age'])), cost(ctx, M, x['cost']), n(x['time']), n(x['hp']), n(x['atk']) if x['atk'] else '—', n(x['rng']) if x['rng'] else '—'], 'class="it"'))
    b.append('<section class="grp">%s%s%s</section>' % (h2('buildings', t('base_blds')), p(esc(t('base_blds_note')), 'note'), table(
        [t('name'), t('level'), t('cost'), t('time'), t('hp'), t('atk'), t('range')], rows, num=(3, 4, 5, 6))))
    notes = {k[5:]: dict(zip('ko en ja zh es fr de'.split(), words))[ctx.lang]
             for k, *words in (line.split('|') for line in (ATLAS / 'labels.txt').read_text(encoding='utf-8').splitlines())
             if k.startswith('site_')}
    toc.append(('maps', t('maps'), 2))
    rows = []
    for m in d['maps']:
        fl = [t(a) for a, on in (('f_naval', m['naval']), ('f_island', m['island']), ('f_nomad', m['nomad']), ('f_nolink', m['nolink']), ('f_real', m['real']),
                                 ('f_tac', m['key'] in M.tmaps)) if on]
        nm = G(ctx, m['name'])
        desc = g(m['desc'])
        if m['key'] in notes:
            desc += '<br><span class="site-note">%s</span>' % esc(notes[m['key']])
        rows.append(([ctx.atlas_link(GAME, m['key'], nm), g(m['cat']), esc(ctx.join(fl)), desc], 'class="it" id="map-%s"' % esc(m['key'])))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('maps')), 'cw-ref.html#map-%s' % m['key'])
    b.append('<section class="grp">%s%s%s</section>' % (h2('maps', t('maps')), p(esc(t('maps_note')), 'note'), table([t('name'), t('category'), t('traits'), t('desc')], rows)))
    toc.append(('planets', t('planets'), 2))
    rows = []
    for m in d['planets']:
        nm = G(ctx, m['name'])
        rows.append(([ctx.atlas_link(GAME, PLANET_MAPS[m['key']], nm), g(m['cat']), g(m['desc'])], 'class="it" id="planet-%s"' % esc(m['key'])))
        ctx.add_search(nm, '%s · %s' % (ctx.titles[GAME], t('planets')), 'cw-ref.html#planet-%s' % m['key'])
    b.append('<section class="grp">%s%s%s</section>' % (h2('planets', t('planets')), p(esc(t('cwt_planets_note')), 'note'), table([t('name'), t('category'), t('desc')], rows)))
    ctx.page('cw-ref', GAME, 'cw-ref', t('p_ref'), esc(t('cw_ref_lead')), ''.join(b), toc=toc, filt=True)


def render(ctx, M):
    overview(ctx, M)
    factions_index(ctx, M)
    faction_pages(ctx, M)
    modes(ctx, M)
    campaign(ctx, M)
    reference(ctx, M)
