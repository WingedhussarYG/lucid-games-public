import type {Driver, Game, Team} from './types';
import {retirementFact, recordPromotion, promotionFacts, type PromotionHistory, type PlayerEventFact} from './player-event';

type FormerDriver = Driver & {retiredTeamId?: string};
type RacingGame = Game & PromotionHistory & {partnerRetirements?: {id: string; name: string; team: string; date: string}[]};

export function recordRaceSeat(g: RacingGame, team: Team, d: Driver) {
  if (team.id === g.teamId && d.team === team.id && d.role === 'reserve' && !d.retiredYear)
    recordPromotion(g, g.day, team.id, team.name, d.id, d.name);
}
export function rememberRetiringTeam(driver: FormerDriver) {
  driver.retiredTeamId = driver.team || '';
}
export function recordPartnerRetirement(g: RacingGame, team: string, driver: {id: string; name: string}) {
  const notes = g.partnerRetirements ||= [];
  if (!notes.some(n => n.id === driver.id)) notes.push({id: driver.id, name: driver.name, team, date: g.day});
  if (notes.length > 300) notes.splice(0, notes.length - 300);
}

export function playerEventFacts(g: RacingGame, before?: RacingGame): PlayerEventFact[] {
  const past = new Set(before?.drivers.filter(p => p.retiredYear).map(p => p.id));
  for (const note of [...before?.partnerRetirements || [], ...before?.population?.retired || []]) past.add(note.id);
  const drivers = g.drivers as FormerDriver[];
  const facts: PlayerEventFact[] = drivers.filter(d => d.retiredYear === g.year && !past.has(d.id)).map(d => {
    const club = d.retiredTeamId ?? before?.drivers.find(p => p.id === d.id)?.team ?? '';
    return retirementFact(g.year + '-02-16', club, d.id, d.name);
  });
  for (const r of g.population?.retired || [])
    if (r.year === g.year && r.day && !past.has(r.id)) facts.push(retirementFact(r.day, '', r.id, r.name));
  for (const p of g.partnerRetirements || [])
    if (p.date.startsWith(g.year + '-') && !past.has(p.id)) facts.push(retirementFact(p.date, p.team, p.id, p.name));
  return [...facts, ...promotionFacts(g, g.year + '-01-01', g.day, before)];
}
