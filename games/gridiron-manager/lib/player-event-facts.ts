import type {Game, Player, Team} from './football-types';
import {retirementFact, recordPromotion, promotionFacts, type PromotionHistory, type PlayerEventFact} from './player-event';

type ClubGame = Game & PromotionHistory;

export function noteActiveAGLRoster(g: ClubGame, team: Team, p: Player) {
  if (team.league === 'AGL' && team.id === g.career.job && p.team === team.id && p.status === 'practice')
    recordPromotion(g, g.day, team.id, team.name, p.id, p.name);
}
export function playerEventFacts(g: ClubGame, before?: ClubGame): PlayerEventFact[] {
  const previous = before && new Set((before.management?.retired || []).map(p => p.id));
  const retirees = (g.management?.retired || [])
    // Free agents who never found a club (hundreds a season) retire without a news item.
    .filter(p => p.year === g.year && p.team && p.team !== 'FA' && !previous?.has(p.id))
    .map(p => retirementFact(p.day ?? p.year + '-08-01', p.team ?? '', p.id, p.name));
  return [...retirees, ...promotionFacts(g, g.year + '-01-01', g.day, before)];
}
