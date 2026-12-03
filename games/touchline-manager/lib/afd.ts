import type { Fixture, Game, Match, Team } from './game';

export type AfdStage = 'wildcard' | 'round1' | 'semifinal' | 'conference-final' | 'cup';
export type AfdState = { version: 1; regularRounds: number; phase: 'regular' | AfdStage | 'complete'; eastSeeds: string[]; westSeeds: string[]; shield: string | null; champion: string | null };
// AFD 2026 conference membership.
const EAST = new Set(['18418','9720','21300','182','183','193','18267','20232','18986','189','17606','12011','10739','190','7318']);
export const afdConference = (team: Team) => EAST.has(team.id) ? 'east' : 'west';
export const AFD_STAGE: Record<AfdStage, string> = { wildcard: '와일드카드', round1: '라운드 1', semifinal: '컨퍼런스 준결승', 'conference-final': '컨퍼런스 결승', cup: 'AFD 컵 결승' };
export const initialAfd = (): AfdState => ({ version: 1, regularRounds: 34, phase: 'regular', eastSeeds: [], westSeeds: [], shield: null, champion: null });
const fixture = (h: string, a: string): Fixture => ({ h, a, hg: null, ag: null });

/** 28 conference games + six distinct cross-conference opponents; 17 home/17 away. */
export function afdSchedule(teams: Team[], roundRobin: (ids: string[]) => Fixture[][]): Fixture[][] {
  const east = teams.filter(t => afdConference(t) === 'east').map(t => t.id);
  const west = teams.filter(t => afdConference(t) === 'west').map(t => t.id);
  if (east.length !== 15 || west.length !== 15) throw Error('AFD 2026은 동부·서부 각 15개 구단이 필요합니다.');
  const er = roundRobin(east), wr = roundRobin(west), rounds: Fixture[][] = [];
  const used = new Set<string>();
  const bye = (ids: string[], matches: Fixture[]) => ids.find(id => !matches.some(f => f.h === id || f.a === id))!;
  for (let half = 0; half < 2; half++) for (let r = 0; r < 15; r++) {
    const e = er[r + half * 15], w = wr[((r + half) % 15) + half * 15];
    const a = bye(east, e), b = bye(west, w);
    used.add(a + ':' + b);
    rounds.push([...e, ...w, half ? fixture(b, a) : fixture(a, b)]);
  }
  // Each unused cross-conference graph is regular, so a perfect matching exists.
  for (let r = 0; r < 4; r++) {
    const match = new Map<string, string>();
    const visit = (e: string, seen: Set<string>): boolean => {
      for (const w of west) if (!used.has(e + ':' + w) && !seen.has(w)) {
        seen.add(w);
        if (!match.has(w) || visit(match.get(w)!, seen)) { match.set(w, e); return true; }
      }
      return false;
    };
    for (const e of east) if (!visit(e, new Set())) throw Error('AFD 교차 일정을 구성할 수 없습니다.');
    rounds.push([...match].map(([w, e]) => { used.add(e + ':' + w); return r % 2 ? fixture(w, e) : fixture(e, w); }));
  }
  return rounds;
}

type Row = { team: Team; points: number; w: number; gf: number; ga: number };
export function sortAfdRows<T extends Row>(g: Game, rows: T[]): T[] {
  const fixtures = (g.schedules['usa.1'] || []).flat().filter(f => !f.stage && f.hg !== null);
  const stats = (id: string, group: Set<string>) => {
    let hp = 0, hd = 0, dp = 0, agf = 0, aga = 0, hgf = 0, hga = 0;
    for (const f of fixtures) {
      if (f.h !== id && f.a !== id) continue;
      const home = f.h === id, gf = (home ? f.hg : f.ag)!, ga = (home ? f.ag : f.hg)!;
      if (group.has(home ? f.a : f.h)) { hp += gf > ga ? 3 : gf === ga ? 1 : 0; hd += gf - ga; }
      dp += home ? f.discipline?.[0] || 0 : f.discipline?.[1] || 0;
      if (home) { hgf += gf; hga += ga; } else { agf += gf; aga += ga; }
    }
    return { hp, hd, dp, agf, aga, hgf, hga };
  };
  const primary = (a: T, b: T) => b.points - a.points || b.w - a.w || (b.gf - b.ga) - (a.gf - a.ga) || b.gf - a.gf;
  const ordered = [...rows].sort(primary), result: T[] = [];
  while (ordered.length) {
    const tied = ordered.filter(r => primary(r, ordered[0]) === 0);
    // Reapply the hierarchy after each selected club, as specified by AFD.
    const intraconference = tied.every(r => afdConference(r.team) === afdConference(tied[0].team));
    const ids = new Set(tied.map(r => r.team.id)), map = new Map(tied.map(r => [r.team.id, stats(r.team.id, ids)]));
    const lot = (id: string) => { let n = g.year; for (const c of id) n = Math.imul(n ^ c.charCodeAt(0), 16777619); return n >>> 0; };
    tied.sort((a, b) => {
      const x = map.get(a.team.id)!, y = map.get(b.team.id)!;
      return (intraconference ? y.hp - x.hp || y.hd - x.hd : 0) || x.dp - y.dp || (y.agf - y.aga) - (x.agf - x.aga) || y.agf - x.agf || (y.hgf - y.hga) - (x.hgf - x.hga) || y.hgf - x.hgf || lot(a.team.id) - lot(b.team.id) || a.team.id.localeCompare(b.team.id);
    });
    result.push(tied[0]); ordered.splice(ordered.indexOf(tied[0]), 1);
  }
  return result;
}
export function fixtureWinner(f: Fixture): string | null {
  if (f.hg === null || f.ag === null) return null;
  if (f.hg !== f.ag) return f.hg > f.ag ? f.h : f.a;
  return f.pens ? (f.pens[0] > f.pens[1] ? f.h : f.a) : null;
}
export function shootout(rnd: () => number): [number, number] {
  let h = 0, a = 0;
  for (let i = 0; i < 5; i++) {
    if (rnd() < .76) h++;
    if (h > a + 5 - i || a > h + 4 - i) return [h, a];
    if (rnd() < .76) a++;
    if (h > a + 4 - i || a > h + 4 - i) return [h, a];
  }
  for (let i = 0; h === a && i < 100; i++) { if (rnd() < .76) h++; if (rnd() < .76) a++; }
  // Extremely unlikely safety bound; preserves a decisive result with deterministic RNG.
  if (h === a) { if (rnd() < .5) h++; else a++; }
  return [h, a];
}
export function finishKnockoutMinute(m: Match, f: Fixture | undefined, rnd: () => number): void {
  if (!f?.stage || m.minute < 90) return;
  const extra = !['wildcard','round1'].includes(f.stage);
  if (m.minute === 90 && extra && m.hg === m.ag) {
    m.finished = false;
    m.events.unshift({ minute: 90, text: '무승부입니다. 연장전 30분을 진행합니다.', kind: 'info' });
    return;
  }
  if (m.minute > 90 && m.minute < 120) { m.finished = false; return; }
  if (m.hg === m.ag) {
    m.pens = shootout(rnd);
    m.events.unshift({ minute: m.minute, text: `승부차기 ${m.pens[0]} : ${m.pens[1]} · ${m.pens[0] > m.pens[1] ? '홈' : '원정'} 승리`, kind: 'info' });
  }
}
export function resolveSimulatedKnockout(f: Fixture, rnd: () => number): Fixture {
  if (!f.stage || f.hg === null || f.hg !== f.ag) return f;
  let hg = f.hg, ag = f.ag!;
  if (!['wildcard','round1'].includes(f.stage)) {
    // Extra time is modelled separately; it is never counted in regular-season standings.
    for (let i = 0; i < 30; i++) { if (rnd() < .015) hg++; if (rnd() < .015) ag++; }
  }
  return { ...f, hg, ag, ...(hg === ag ? { pens: shootout(rnd) } : {}) };
}

export function advanceAfd(g: Game, table: (g: Game, league: string) => Row[]): Game {
  if (!g.afd || g.afd.phase === 'complete') return g;
  const rounds = g.schedules['usa.1'];
  if (!rounds || g.round < rounds.length) return g;
  const state = { ...g.afd }, completed = rounds.flat(), fixtures: Fixture[] = [];
  const add = (h: string, a: string, stage: AfdStage, tie: string, leg = 1) => fixtures.push({ ...fixture(h, a), stage, tie, leg });
  const bracket = (phase: AfdStage) => completed.filter(f => f.stage === phase);
  const winner = (id: string, phase: AfdStage) => {
    const wins = new Map<string, number>();
    for (const f of bracket(phase).filter(f => f.tie === id)) { const w = fixtureWinner(f); if (w) wins.set(w, (wins.get(w) || 0) + 1); }
    return [...wins].sort((a, b) => b[1] - a[1])[0]?.[0];
  };
  if (state.phase === 'regular') {
    const ranked = table(g, 'usa.1');
    state.eastSeeds = ranked.filter(r => afdConference(r.team) === 'east').map(r => r.team.id);
    state.westSeeds = ranked.filter(r => afdConference(r.team) === 'west').map(r => r.team.id);
    // Conference tiebreaks must be evaluated within that conference, not filtered from the overall table.
    state.eastSeeds = sortAfdRows(g, ranked.filter(r => afdConference(r.team) === 'east')).map(r => r.team.id);
    state.westSeeds = sortAfdRows(g, ranked.filter(r => afdConference(r.team) === 'west')).map(r => r.team.id);
    state.shield = ranked[0].team.id;
    for (const [prefix, seeds] of [['E', state.eastSeeds], ['W', state.westSeeds]] as const) add(seeds[7], seeds[8], 'wildcard', prefix + 'WC');
    state.phase = 'wildcard';
  } else if (state.phase === 'wildcard') {
    for (const [prefix, seeds] of [['E', state.eastSeeds], ['W', state.westSeeds]] as const) {
      const pairs = [[seeds[0], winner(prefix + 'WC', 'wildcard')!], [seeds[3], seeds[4]], [seeds[2], seeds[5]], [seeds[1], seeds[6]]];
      pairs.forEach(([h, a], i) => add(h, a, 'round1', prefix + (i + 1)));
    }
    state.phase = 'round1';
  } else if (state.phase === 'round1') {
    const first = bracket('round1').filter(f => f.leg === 1);
    for (const f of first) {
      const played = bracket('round1').filter(x => x.tie === f.tie), w = winner(f.tie!, 'round1');
      const wins = played.filter(x => fixtureWinner(x) === w).length;
      if (wins < 2) { const leg = played.length + 1; add(leg === 2 ? f.a : f.h, leg === 2 ? f.h : f.a, 'round1', f.tie!, leg); }
    }
    if (!fixtures.length) {
      for (const [prefix, seeds] of [['E', state.eastSeeds], ['W', state.westSeeds]] as const) for (let i = 0; i < 2; i++) {
        const pair = [winner(prefix + (i * 2 + 1), 'round1')!, winner(prefix + (i * 2 + 2), 'round1')!].sort((a, b) => seeds.indexOf(a) - seeds.indexOf(b));
        add(pair[0], pair[1], 'semifinal', prefix + 'SF' + (i + 1));
      }
      state.phase = 'semifinal';
    }
  } else if (state.phase === 'semifinal') {
    for (const [prefix, seeds] of [['E', state.eastSeeds], ['W', state.westSeeds]] as const) {
      const pair = [winner(prefix + 'SF1', 'semifinal')!, winner(prefix + 'SF2', 'semifinal')!].sort((a, b) => seeds.indexOf(a) - seeds.indexOf(b));
      add(pair[0], pair[1], 'conference-final', prefix + 'F');
    }
    state.phase = 'conference-final';
  } else if (state.phase === 'conference-final') {
    const order = table(g, 'usa.1').map(r => r.team.id);
    const pair = [winner('EF', 'conference-final')!, winner('WF', 'conference-final')!].sort((a, b) => order.indexOf(a) - order.indexOf(b));
    add(pair[0], pair[1], 'cup', 'CUP'); state.phase = 'cup';
  } else {
    state.champion = winner('CUP', 'cup')!; state.phase = 'complete';
  }
  return { ...g, afd: state, schedules: { ...g.schedules, 'usa.1': fixtures.length ? [...rounds, fixtures] : rounds } };
}
