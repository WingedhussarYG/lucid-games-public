import type {Game} from './game';

export function participatingLeagues(g: Game) {
  const club = g.teams.find(t => t.id === g.career.clubJob && t.league !== 'NAT');
  return g.leagues.filter(l => l.id === club?.league);
}

export function participatingNationalTournaments(g: Game) {
  const team = g.career.nationalJob;
  if (!team) return [];
  const played = new Set(g.fixtures.filter(f => f.tournament && (f.home === team || f.away === team)).map(f => f.tournament));
  return g.tournaments.filter(t => t.teams.includes(team) || played.has(t.id));
}
