// A retired player keeps only a name: the record id (with the player id, so it is never reused), date and, for the
// one in ten who join a staff, the job and employer. teamId (the last club) is left empty; older saves are cleared on load.
export type RetirementFact = {
  id: string;
  kind: 'retirement';
  date: string;
  teamId: string;
  participantId: string;
  fields: [string];
  job?: string;
  employer?: string;
};
export type CallupFact = {
  id: string;
  kind: 'callup';
  date: string;
  teamId: string;
  nationalTeamId: string;
  participantId: string;
  fields: [string, string];
};
export type PlayerEventFact = RetirementFact | CallupFact | PromotionFact;

export function retirementFact(date: string, id: string, name: string, staff?: {job: string; team: string}): RetirementFact {
  const fact: RetirementFact = {id: 'retirement:' + id + ':' + date, kind: 'retirement', date, teamId: '', participantId: id, fields: [name]};
  if (staff) { fact.job = staff.job; if (staff.team) fact.employer = staff.team; }
  return fact;
}
export function callupFact(date: string, club: string, team: string, window: string,
                           id: string, name: string, country: string): CallupFact {
  return {id: ['callup', window, team, id].join(':'), kind: 'callup', date,
    teamId: club, nationalTeamId: team, participantId: id, fields: [name, country.replace(/ 대표팀$/, '')]};
}

export type PromotionFact = {id: string; kind: 'promotion'; date: string; teamId: string;
  participantId: string; fields: [string, string]};
export type PromotionHistory = {rosterPromotions?: PromotionFact[]};

export function recordPromotion(g: PromotionHistory, date: string, teamId: string, teamName: string,
                                playerId: string, playerName: string) {
  const events = g.rosterPromotions ||= [];
  const id = ['promotion', date, teamId, playerId].join(':');
  if (events.some(e => e.id === id)) return;
  events.push({id, kind: 'promotion', date, teamId, participantId: playerId, fields: [playerName, teamName]});
  if (events.length > 256) events.splice(0, events.length - 256);
}
export function promotionFacts(g: PromotionHistory, since: string, until: string, before?: PromotionHistory) {
  const seen = new Set(before?.rosterPromotions?.map(e => e.id));
  return (g.rosterPromotions || []).filter(e => e.date >= since && e.date <= until && !seen.has(e.id));
}
