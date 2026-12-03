import type {Game} from './game';

export type CompetitionScope = 'all' | 'club' | 'national';

export function managedCompetitionTeams(g: Game, scope: CompetitionScope = 'all'): string[] {
  const club = g.career?.clubJob === undefined ? g.teamId : g.career.clubJob;
  const national = g.career?.nationalJob ? 'NT:' + g.career.nationalJob : null;
  return [scope !== 'national' && club && !club.startsWith('NT:') ? club : null,
    scope !== 'club' ? national : null].filter((id): id is string => !!id);
}

// Read participation from the current season, without changing the simulated world.
export function participatingCompetitions(g: Game, scope: CompetitionScope = 'all') {
  const teams = new Set(managedCompetitionTeams(g, scope));
  return Object.values(g.world?.competitions || {}).filter(c =>
    c.teams.some(id => teams.has(id)) ||
    (g.schedules[c.id] || []).some(round => round.some(f => teams.has(f.h) || teams.has(f.a))));
}
