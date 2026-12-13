import {devAge} from './player-growth';
import {club} from './catalog';
import {STAFF_JOBS} from './rules';
import {medicalRole,staffCapacity} from './staff';
import {ageAt} from './people';
import {selectionHealthy} from './injury-status';
import type {GameState, Player, Role, Staff} from './types';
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
      typeof e.participantId === 'string' && typeof e.teamId === 'string' &&
      (e.kind !== 'retirement' || (e.job === undefined || typeof e.job === 'string' && e.job.length <= 80) &&
        (e.employer === undefined || typeof e.employer === 'string' && e.employer.length <= 200)) && typeof e.date === 'string' &&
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
  const rating = Math.round(62 + draw(seed + ':rating') * 15);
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

/** Take players out of the save with every reference to them: lineups, national lists, captains, form, health. */
export function removePlayers(g: Career, ids: Set<string>) {
  if (!ids.size) return;
  const gone = g.players.filter(p => ids.has(p.id));
  g.players = g.players.filter(p => !ids.has(p.id));
  for (const p of gone) updateLists(g, p, undefined, undefined);
  for (const r of Object.keys(g.nationalLineup) as Role[]) if (ids.has(g.nationalLineup[r])) delete g.nationalLineup[r];
}
/** About one leaving player in ten joins a staff; the rest retire with only their name kept. */
export const STAFF_SHARE = .1;
const ALUMNI_JOBS = ['코치', '아카데미 코치', '전력분석관', '팀 매니저'];
/** Builds a staff entry from a leaving player: the former club if it is an AI club with a free post, otherwise the staff market. */
function joinStaff(g: Career, p: RosterPlayer): Staff | undefined {
  const token = g.id + ':staff:' + p.id;
  if (draw(token) >= STAFF_SHARE || g.staff.some(x => x.id === 'alumni:' + p.id)) return;
  const job = ALUMNI_JOBS[Math.floor(draw(token + ':job') * ALUMNI_JOBS.length)];
  const former = p.team || p.lastClubId || '';
  const team = former && former !== g.club && club(former) && g.staff.filter(x => x.team === former && x.job === job).length < staffCapacity(job) ? former : '';
  const rating = Math.max(35, Math.min(85, Math.round(p.rating * .8 + draw(token + ':rating') * 10)));
  const cost = STAFF_JOBS.find(x => x.name === job)?.cost || 60000;
  const end = team ? (g.year + 1) + '-11-16' : null;
  const staff: Staff = {id: 'alumni:' + p.id, handle: p.handle, name: p.name, team, job, role: medicalRole(job), source: '선수 은퇴 후 전향',
    verified: false, rating, salary: Math.round(cost * (.6 + rating / 200) / 1000) * 1000, contractEnd: end, contractLabel: end || '자유계약',
    ...(p.countryCode ? {countryCode: p.countryCode} : {})};
  g.staff.push(staff);
  g.news.unshift({day: g.day, text: (p.handle || p.name) + ' 은퇴 · ' + job + ' 전향'}); g.news = g.news.slice(0, 100);
  return staff;
}
/** Records the departure (name only, plus the staff job for those who joined one). The caller removes the player. */
function leave(g: Career, p: RosterPlayer) {
  const staff = joinStaff(g, p);
  addFact(g, retirementFact(date(g), p.id, p.handle || p.name, staff));
}
const absolute = (g: GameState) => Math.floor(Date.UTC(g.year, 0, 1 + g.day) / 86400000);
export const FREE_AGENT_DAYS = 365;
/** Players the user holds through the national team they manage: today's lineup and the pinned, draft or confirmed lists. */
function heldByUser(g: Career) {
  const list = g.national ? g.managerFeatures?.national['national:' + g.national] : undefined;
  return new Set([...(g.national ? Object.values(g.nationalLineup || {}) : []), ...(list ? [...list.pinned, ...list.draft, ...list.confirmed] : [])]);
}
// Daily: a free agent is dated from the first day without a club (old saves: from the first review, so an upgrade
// never retires everyone at once). After FREE_AGENT_DAYS unsigned he leaves the player pool. The save keeps at least
// 300 players, as validateSave requires.
export function settleFreeAgents(g: Career) {
  const today = absolute(g), leaving: RosterPlayer[] = [];
  let held: Set<string> | undefined;
  for (const p of g.players as RosterPlayer[]) {
    if (p.team) { if (p.freeSince !== undefined) delete p.freeSince; continue; }
    if (p.freeSince === undefined) { p.freeSince = today; continue; }
    if (today - p.freeSince < FREE_AGENT_DAYS || p.loan || (held ??= heldByUser(g)).has(p.id)) continue;
    leaving.push(p);
  }
  const room = g.players.length - 300;
  if (!leaving.length || room <= 0) return;
  const out = leaving.sort((a, b) => a.freeSince! - b.freeSince! || (a.id < b.id ? -1 : 1)).slice(0, room);
  for (const p of out) leave(g, p);
  removePlayers(g, new Set(out.map(p => p.id)));
}
const RESERVE = 'medicalreserve:';
/** Medical reserves for AI clubs and national teams were never released, so every injury left one more player in the
 *  save. At the season rollover a reserve leaves once a real player covers the role (one reserve is kept otherwise).
 *  The user's club and national team keep theirs; they are recreated on demand by ensureNationalMatchDepth. */
function releaseReserves(g: Career) {
  const own = new Set([g.club, 'national:' + g.national]), held = heldByUser(g), covered = new Set<string>(), kept = new Set<string>(), ids = new Set<string>();
  // A legal lineup needs three local roles. Keep only the reserve slots
  // actually needed to cover missing roles or the remaining residency quota.
  const domestic = new Map<string, Set<string>>();
  for (const p of g.players) if (!p.id.startsWith(RESERVE)) {
    if (p.team) {
      if (!domestic.has(p.team)) domestic.set(p.team,new Set());
      if (p.native) domestic.get(p.team)!.add(p.role);
      covered.add(p.team + '|' + p.role);
    }
    if (p.nationality) covered.add('national:' + p.nationality + '|' + p.role);
  }
  for (const p of g.players.filter(p => p.id.startsWith(RESERVE)).sort((a, b) => b.rating - a.rating || (a.id < b.id ? -1 : 1))) {
    if (own.has(p.team) || held.has(p.id) || p.loan) continue;
    const key = p.team + '|' + p.role;
    const local=domestic.get(p.team);
    if (local && local.size<3 && !local.has(p.role) && p.native) {
      local.add(p.role); kept.add(key); continue;
    }
    if (covered.has(key) || kept.has(key)) ids.add(p.id); else kept.add(key);
  }
  removePlayers(g, ids);
}
/** Load-time and rollover compaction: retirement records keep no club, and title history keeps last season,
 *  this season and the user's own titles (the only entries anything reads). */
export function compactCareer(g: Career) {
  for (const e of g.playerCareerEvents?.events || []) if (e.kind === 'retirement') e.teamId = '';
  if (g.history?.length) g.history = g.history.filter(h => h.year >= g.year - 1 || h.winner === g.club);
  // Champion mastery of players who left the game (retired or released from the pool) is never read again.
  if(g.meta) g.meta.scrims = g.meta.scrims.filter(x=>x.y>=g.year-1).slice(0,8);
  const mastery = (g as { mastery?: Record<string, unknown> }).mastery;
  if (mastery && typeof mastery === 'object') {
    const ids = new Set(g.players.map(p => p.id));
    for (const id of Object.keys(mastery)) if (!ids.has(id)) delete mastery[id];
  }
  return g;
}

// Simulated career length for undated players uses their development clock only. No change to biography.
export function settleEsportsRetirements(g: Career) {
  if (g.year <= 2026 || g.day !== 0 || journal(g).lastRollover === g.year) return;
  const log = journal(g);
  log.lastRollover = g.year;
  const ids = new Set(g.players.map(p => p.id));
  let nextId = 0;
  for (const p of [...g.players] as RosterPlayer[]) {
    const age = devAge(g, p);
    if (p.id.startsWith(RESERVE) || p.loan || (p.team && !club(p.team))) continue;
    const signed = !!p.team;
    const minAge = 26;
    if (age < minAge) continue;
    const remainingContract = !!(signed && p.contractEnd && p.contractEnd >= date(g));
    const chance = age >= (signed ? 34 : 33) ? 1
      : Math.min(.85, (age - minAge + 1) * (signed ? .105 : .15)) * (remainingContract ? .45 : 1);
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
      const owner=club(p.team);
      if(owner && p.team!==g.club && !p.native && g.players.filter(q=>q.team===p.team&&q.native&&!q.id.startsWith(RESERVE)).length<4){
        successor.homeRegion=owner.league;successor.nationality=owner.nation;successor.residency=owner.nation;successor.native=true;
      }
      g.players.push(successor);
    }
    const alternate = other && (!successor || other.rating >= successor.rating) ? other : successor;
    updateLists(g, p, successor, alternate);
    leave(g, p);
    g.players.splice(g.players.indexOf(p), 1);
  }
  releaseReserves(g);
  compactCareer(g);
}
