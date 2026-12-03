import type {Game, Player, Team, Tournament} from './baseball-types';
import {callupFact, retirementFact, recordPromotion, promotionFacts, type PromotionHistory, type CallupFact, type PlayerEventFact} from './player-event';

export type NationalCallup = {window: string; team: string; player: string; name: string; club: string; date: string};
type ClubGame = Game & PromotionHistory & {nationalCallups?: NationalCallup[]};

// Invoke only when the game actually registers the tournament roster. A selection
// recommendation is calculated on a disposable clone and never enters the save.
export function recordNationalCallups(g: ClubGame, tour: Tournament, team: string, chosen: Player[]) {
  const already = new Set(tour.rosters[team] || []);
  const ownClub = g.career.clubJob;
  const selected = chosen.filter(p => !already.has(p.id) && (p.team === ownClub || team === g.career.nationalJob));
  if (!selected.length) return;
  const notes = g.nationalCallups ||= [];
  for (const player of selected) {
    if (notes.some(n => n.window === tour.id && n.team === team && n.player === player.id)) continue;
    notes.push({window: tour.id, team, player: player.id, name: player.name, club: player.team, date: g.day});
  }
  if (notes.length > 800) notes.splice(0, notes.length - 800);
}

export function noteClubPromotion(g: ClubGame, team: Team, player: Player, old: Player['level']) {
  if (team.id !== g.career.clubJob || team.league === 'NAT' || !['AAA','AA','A','Rookie','reserve'].includes(old)) return;
  recordPromotion(g, g.day, team.id, team.name, player.id, player.name);
}

function callup(n: NationalCallup): CallupFact {
  const [, squad, country] = /^NAT_(?:(U23|U18|U15|U12|WOMEN)_)?([A-Z]{3})$/.exec(n.team) || [];
  const label = country ? country + (squad ? ' ' + squad : '') : n.team;
  return callupFact(n.date, n.club, n.team, n.window, n.player, n.name, label);
}

export function playerEventFacts(g: ClubGame, before?: ClubGame): PlayerEventFact[] {
  const previousRetirements = before && new Set((before.world?.retired || []).map(r => r.id));
  const previousCallups = before && new Set((before.nationalCallups || []).map(n => callup(n).id));
  const output: PlayerEventFact[] = (g.world?.retired || [])
    .filter(p => p.year === g.year && !previousRetirements?.has(p.id))
    .map(p => retirementFact(p.day || p.year + '-03-01', p.team || 'FA', p.id, p.name));
  for (const item of g.nationalCallups || []) {
    if (!item.date.startsWith(g.year + '-')) continue;
    const fact = callup(item);
    if (!previousCallups?.has(fact.id)) output.push(fact);
  }
  return [...output, ...promotionFacts(g, g.year + '-01-01', g.day, before)];
}
