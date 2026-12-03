import type {GameState, Competition} from './types';

// The engine stores play-ins, groups and finals separately. Keep a participant's
// whole tournament visible, including later rounds after elimination.
export function competitionFamily(c: Competition): string {
  if (typeof c.meta?.family === 'string') return c.meta.family;
  if (c.league !== '국제' && !c.meta?.national) return `${c.league}:${c.stage}`;
  if (c.id === 'First-Clash' || c.id.startsWith('FST-')) return 'First-Clash';
  if (c.id === 'MSC' || c.id.startsWith('MSC-')) return 'MSC';
  if (c.id === 'Zenith' || c.id.startsWith('Zenith-')) return 'Zenith';
  return c.id;
}

export function participatingCompetitions(g: GameState, nationalOnly = false) {
  const teams = new Set([...(nationalOnly ? [] : [g.club]), ...(g.national ? ['national:' + g.national] : [])]);
  const fixtureEntries = new Set(g.fixtures.filter(f => teams.has(f.home) || teams.has(f.away)).map(f => f.comp));
  const families = new Set(g.competitions.filter(c => {
    // Main-event direct seeds have confirmed entry before the play-in finishes.
    const direct = Array.isArray(c.meta?.direct) ? c.meta.direct : [];
    const fixed = Array.isArray(c.meta?.fixed) ? c.meta.fixed : [];
    return [...c.teams, ...direct, ...fixed].some(id => teams.has(id)) || fixtureEntries.has(c.id);
  }).map(competitionFamily));
  return g.competitions.filter(c => (!nationalOnly || !!c.meta?.national) && families.has(competitionFamily(c)));
}
