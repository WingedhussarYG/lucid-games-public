import type {State} from './empire-game';
import {footballDate, seededRandom, type FootballPlayer, type FootballTeam} from './football-rules';
import {retirementFact, type PlayerEventFact} from './player-event';

// A retired player keeps only id, name and week; job is set when the player joined the former club's staff instead.
type ClubTeam = FootballTeam & {retirementRecords?: {week: number; id: string; name: string; job?: string}[]};

const JOBS = ['코치', '스카우트', '프런트', '운영 스태프'];
/** About 10% of leaving players become staff. Drawn from the save's run id and the player id, so a reload gives the same result. */
export function formerPlayerJob(game: string, id: string) {
  const draw = seededRandom(game + ':' + id + ':staff');
  return draw() < .1 ? JOBS[Math.floor(draw() * JOBS.length)] : undefined;
}
export function recordFootballRetirement(team: ClubTeam, week: number, player: Pick<FootballPlayer, 'id' | 'name'>, job?: string) {
  const notes = team.retirementRecords ||= [];
  if (!notes.some(n => n.id === player.id)) notes.push({week, id: player.id, name: player.name, ...(job ? {job} : {})});
  if (notes.length > 80) notes.splice(0, notes.length - 80);
}
export function playerEventFacts(g: State, before?: State): PlayerEventFact[] {
  const events: PlayerEventFact[] = [];
  const clubs = new Set(g.clubs.filter(c => !c.expired).map(c => c.id));
  for (const season of Object.values(g.football?.leagues || {})) {
    if (!season) continue;
    for (const t of Object.values(season.teams) as ClubTeam[]) {
      if (!clubs.has(t.id)) continue;
      const old = before?.football?.leagues?.[season.league]?.teams[t.id] as ClubTeam | undefined;
      const previous = new Set(old?.retirementRecords?.map(n => n.id));
      const structured = new Set((t.retirementRecords || []).map(r => r.week + ':' + r.name));
      // Pre-update saves have only the original transaction text. A contract
      // expiry uses a different suffix and does not establish a retirement.
      const legacy = t.transactions.filter(n => n.text.endsWith(' · 은퇴') && n.week <= g.week && n.week >= g.week - 52);
      const oldLegacy = new Set(old?.transactions.filter(n => n.text.endsWith(' · 은퇴')).map(n => n.week + ':' + n.text));
      const seen = new Map<string, number>();
      for (const entry of legacy) {
        const name = entry.text.slice(0, -5);
        const key = entry.week + ':' + name;
        if (structured.has(key) || oldLegacy.has(entry.week + ':' + entry.text)) continue;
        const count = (seen.get(key) || 0) + 1;
        seen.set(key, count);
        events.push(retirementFact(footballDate(entry.week), t.id, 'legacy:' + t.id + ':' + key + ':' + count, name));
      }
      for (const record of t.retirementRecords || []) {
        if (record.week > g.week || record.week < g.week - 52 || previous.has(record.id)) continue;
        events.push(retirementFact(footballDate(record.week), t.id, record.id, record.name));
      }
    }
  }
  return events;
}
