import {club} from './catalog';
import {ageAt} from './people';
import {selectionHealthy} from './injury-status';
import type {GameState, Player} from './types';
import {callupFact, retirementFact, type PlayerEventFact} from './player-event';

export type EsportsPlayerEvents = {lastRollover: number; events: PlayerEventFact[]};
type Career = GameState & {playerCareerEvents?: EsportsPlayerEvents};
type RosterPlayer = Player & {lastClubId?: string};

export function validEsportsPlayerEvents(value: unknown) {
  if (value === undefined) return true;
  if (!value || typeof value !== 'object') return false;
  const item = value as EsportsPlayerEvents;
  return Number.isInteger(item.lastRollover) && item.lastRollover >= 0 &&
    Array.isArray(item.events) && item.events.length <= 500 && item.events.every(e =>
      e && (e.kind === 'retirement' || e.kind === 'callup') && typeof e.id === 'string' && e.id.length <= 500 &&
      typeof e.participantId === 'string' && typeof e.teamId === 'string' && typeof e.date === 'string' &&
      /^\d{4}-\d{2}-\d{2}$/.test(e.date) && Array.isArray(e.fields) && e.fields.length === (e.kind === 'retirement' ? 1 : 2) &&
      e.fields.every(s => typeof s === 'string' && s.length <= 200) &&
      (e.kind !== 'callup' || typeof e.nationalTeamId === 'string'));
}
function journal(g: Career): EsportsPlayerEvents {
  return g.playerCareerEvents ||= {lastRollover: 0, events: []};
}
function addFact(g: Career, fact: PlayerEventFact) {
  const events = journal(g).events;
  if (events.some(e => e.id === fact.id)) return;
  events.push(fact);
  if (events.length > 500) events.splice(0, events.length - 500);
}
function date(g: GameState) {
  return new Date(Date.UTC(g.year, 0, 1 + g.day)).toISOString().slice(0, 10);
}
export function playerEventFacts(g: Career, before?: Career): PlayerEventFact[] {
  const previous = new Set(before?.playerCareerEvents?.events.map(e => e.id));
  return (g.playerCareerEvents?.events || []).filter(e => e.date.startsWith(g.year + '-') && !previous.has(e.id));
}
export function rememberDepartingClub(p: RosterPlayer) {
  if (p.team) p.lastClubId = p.team;
}
export function recordEsportsCallups(g: Career, team: string, competition: string, players: Player[]) {
  if (!team.startsWith('national:')) return;
  const relevant = players.filter(p => p.team === g.club || team === 'national:' + g.national);
  if (!relevant.length) return;
  const c = g.competitions.find(c => c.id === competition);
  const window = g.year + ':' + (c?.meta?.family || c?.parent || competition);
  for (const p of relevant) {
    addFact(g, callupFact(date(g), p.team, team, window, p.id, p.handle || p.name, team.slice(9)));
  }
}

function draw(token: string) {
  let h = 2166136261;
  for (const ch of token) h = Math.imul(h ^ ch.charCodeAt(0), 16777619);
  h ^= h >>> 16;
  h = Math.imul(h, 0x85ebca6b);
  return ((h ^ (h >>> 13)) >>> 0) / 4294967296;
}
function newAcademyPlayer(g: Career, old: Player, sequence: number): Player {
  const stems = ['Orin', 'Nova', 'Zeph', 'Luma', 'Tavi', 'Nori', 'Vesa', 'Koda'];
  const tag = String(g.year).slice(-2) + sequence.toString(36).toUpperCase();
  const seed = g.id + ':' + g.year + ':' + old.id;
  const handle = stems[Math.floor(draw(seed + ':name') * stems.length)] + tag;
  const rating = Math.round(49 + draw(seed + ':rating') * 17);
  return {id: 'academy:' + g.year + ':' + sequence, name: handle, handle, fictional: true,
    birthDate: String(g.year - 18 - Math.floor(draw(seed + ':age') * 3)) + '-01-01',
    nationality: old.nationality, residency: old.residency, homeRegion: old.homeRegion, native: old.native,
    role: old.role, team: old.team, status: 'Active', source: 'Simulation reserve', confidence: 'generated',
    registered: true, contractEnd: (g.year + 1) + '-11-16', contractLabel: (g.year + 1) + '-11-16',
    salary: Math.max(30000, Math.min(old.salary, 55000)), buyout: 45000, observedStarter: false,
    fitness: 100, form: 75, morale: 75, growth: 0, injuredUntil: 0, availableDay: 0, rating,
    skills: {laning: rating, mechanics: rating, teamfight: rating, vision: rating, macro: rating, pool: rating},
    stats: {games: 0, wins: 0, winRate: 0, kda: 0, dpm: 0, cspm: 0, vision: 0, kp: 0,
      gd15: 0, champions: 0, lastPlayed: null, source: 'Simulation reserve'}};
}
function replaceSelection(ids: string[], old: string, next: string | undefined) {
  return [...new Set(ids.flatMap(id => id !== old ? [id] : next ? [next] : []))];
}
function updateLists(g: Career, old: Player, successor: Player | undefined, countryReplacement: Player | undefined) {
  if (g.lineup[old.role] === old.id) {
    const replacement = successor?.team === g.club ? successor : g.players.find(p => p.team === g.club && p.role === old.role && p.id !== old.id && selectionHealthy(g, p));
    if (replacement) g.lineup[old.role] = replacement.id;
    else delete (g.lineup as Partial<typeof g.lineup>)[old.role];
  }
  if (g.nationalLineup[old.role] === old.id && countryReplacement) g.nationalLineup[old.role] = countryReplacement.id;
  const features = g.managerFeatures;
  if (!features) return;
  for (const [team, ls] of Object.entries(features.national)) {
    const alternate = team === 'national:' + old.nationality ? countryReplacement?.id : undefined;
    ls.pool = replaceSelection(ls.pool, old.id, alternate);
    ls.recommended = replaceSelection(ls.recommended, old.id, alternate);
    ls.draft = replaceSelection(ls.draft, old.id, alternate);
    ls.confirmed = replaceSelection(ls.confirmed, old.id, alternate);
    ls.pinned = ls.pinned.filter(id => id !== old.id);
    ls.excluded = ls.excluded.filter(id => id !== old.id);
  }
  for (const [team, id] of Object.entries(features.captains)) if (id === old.id) delete features.captains[team];
  delete features.leadership[old.id]; delete features.form[old.id];
  if (features.health) { delete features.health.records[old.id]; delete features.health.loads[old.id]; }
}

// A simulated decision on January 1 only; lack of a public birth date is never
// interpreted as evidence of age or retirement. Real-world biographies stay intact.
export function settleEsportsRetirements(g: Career) {
  if (g.year <= 2026 || g.day !== 0 || journal(g).lastRollover === g.year) return;
  const log = journal(g);
  log.lastRollover = g.year;
  const ids = new Set(g.players.map(p => p.id));
  let nextId = 0;
  for (const p of [...g.players] as RosterPlayer[]) {
    const age = ageAt(p, g);
    if (age === null || p.loan || (p.team && !club(p.team))) continue;
    const signed = !!p.team;
    const minAge = signed ? 32 : 28;
    if (age < minAge) continue;
    const remainingContract = !!(signed && p.contractEnd && p.contractEnd >= date(g));
    const chance = age >= (signed ? 42 : 37) ? 1
      : Math.min(.85, (age - minAge + 1) * (signed ? .055 : .12)) * (remainingContract ? .45 : 1);
    if (draw(g.id + ':retirement:' + g.year + ':' + p.id) >= chance) continue;
    // Keep the last member of a real national role when a free agent would
    // leave it empty. A retiring contracted player has a like-for-like intake.
    const other = g.players.filter(q => q.id !== p.id && q.role === p.role && q.nationality === p.nationality
      && (q.availableDay || 0) <= g.day && selectionHealthy(g, q)).sort((a, b) => b.rating - a.rating)[0];
    if (!signed && (g.players.length <= 300 || (p.nationality && !other))) continue;
    let successor: Player | undefined;
    if (signed) {
      do { nextId++; } while (ids.has('academy:' + g.year + ':' + nextId));
      successor = newAcademyPlayer(g, p, nextId); ids.add(successor.id);
      g.players.push(successor);
    }
    const alternate = other && (!successor || other.rating >= successor.rating) ? other : successor;
    updateLists(g, p, successor, alternate);
    g.players.splice(g.players.indexOf(p), 1);
    addFact(g, retirementFact(date(g), p.team || p.lastClubId || '', p.id, p.handle || p.name));
  }
}
