import type {Game} from './game.ts';

// Captured when the player prepares one specific encounter. A delayed or
// repeated entry cannot silently turn into the next weekly attempt.
export type RaidEntry={bossId:string;port:number;week:number;attempt:number;previousRaidId:string|null};
type EntryState=Pick<Game,'port'|'raidWeek'|'raidAttempts'|'lastRaid'>;
export function prepareRaidEntry(s:EntryState,bossId:string):RaidEntry{
 return {bossId,port:s.port,week:s.raidWeek,attempt:s.raidAttempts,previousRaidId:s.lastRaid?.id??null};
}
export function matchesRaidEntry(s:EntryState,bossId:string,entry:unknown):entry is RaidEntry{
 if(!entry||typeof entry!=='object')return false;
 const e=entry as Partial<RaidEntry>;
 // The reward counter stops at three; the last encounter still changes after
 // every extra challenge, so a used confirmation cannot start another raid.
 return e.bossId===bossId&&e.port===s.port&&e.week===s.raidWeek&&e.attempt===s.raidAttempts&&e.previousRaidId===(s.lastRaid?.id??null);
}
