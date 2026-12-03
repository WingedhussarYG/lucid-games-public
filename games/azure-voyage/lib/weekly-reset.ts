import {z} from 'zod';
import type {Game} from './game.ts';

export const WEEK_MS=7*86400000;
// Monday 00:00 Asia/Seoul (Sunday 15:00 UTC), independent of server locale.
const WEEK_EPOCH=Date.UTC(1970,0,4,15);
export const weekNumber=(now:number)=>Math.floor((now-WEEK_EPOCH)/WEEK_MS);
export const weekStartAt=(now:number)=>WEEK_EPOCH+weekNumber(now)*WEEK_MS;
export const nextWeeklyReset=(now:number)=>weekStartAt(now)+WEEK_MS;

export const weeklyResetFields={weeklyResetVersion:z.union([z.literal(0),z.literal(1)]).default(0)};
export function migrateWeeklyReset(s:Game,now:number){
 if(s.weeklyResetVersion===1)return;
 // Preserve saved balances at the one-time transition. Replaying the old
 // anniversaries as well as Mondays would charge the same period twice.
 const epoch=weekStartAt(now),next=nextWeeklyReset(now);
 for(const key of new Set([...Object.keys(s.invested),...Object.keys(s.investmentClocks)])){
  const old=s.investmentClocks[key];
  s.investmentClocks[key]={epoch,weeks:0,aiStartAt:old?.aiStartAt??(s.diplomacyStartedAt||now)};
 }
 for(const ledger of Object.values(s.automaticInvestments)){ledger.at=now;ledger.nextDecayAt=next;}
 s.aiSurgeHour=Math.floor(now/3600000);
 // Active legacy occupations join the next common reset; expired ones must
 // still settle their original deadline and must never be revived.
 for(const o of s.occupations)if(o.expiresAt>now)o.expiresAt=next;
 s.weeklyResetVersion=1;
}
