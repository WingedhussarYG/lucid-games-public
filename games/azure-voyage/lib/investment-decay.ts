import {investmentLevel} from './investment-rules.ts';
import {z} from 'zod';
import {activePorts} from './world.ts';
import type {Game} from './game.ts';
import {WEEK_MS,nextWeeklyReset,weekStartAt} from './weekly-reset.ts';
export const INVESTMENT_WEEK_MS=WEEK_MS;
export const investmentDecayFields={
 investmentClocks:z.record(z.object({epoch:z.number().nonnegative(),weeks:z.number().int().nonnegative(),aiStartAt:z.number().nonnegative()})).default({}),
 investmentTurnover:z.number().nonnegative().default(0),
 automaticInvestments:z.record(z.object({balance:z.number().int().nonnegative().max(10000000),remainder:z.number().int().min(0).max(2).default(0),at:z.number().nonnegative(),nextDecayAt:z.number().nonnegative()})).default({}),
};
export const AUTOMATIC_INVESTMENT_LIMIT=10000000,PLAYER_PROTECTION_THRESHOLD=1000000;
// Accept individual balances rather than a nation/world total: a future shared
// world can pass every player's holding without changing this protection rule.
export function automaticInvestmentCap(playerBalances:readonly number[]){const top=Math.max(0,...playerBalances);return top>=PLAYER_PROTECTION_THRESHOLD?Math.min(AUTOMATIC_INVESTMENT_LIMIT,Math.floor(top*.7)):AUTOMATIC_INVESTMENT_LIMIT;}
export const portAutomaticCap=(s:Game,port:number)=>automaticInvestmentCap([s.invested[port]||0]);
type AutomaticLedger=Game['automaticInvestments'][string];
function automaticLedgerAt(s:Game,port:number,now:number):AutomaticLedger {
 const clock=s.investmentClocks[port],start=s.diplomacyStartedAt||now;
 const capAt=(time:number)=>{let player=s.invested[port]||0;if(clock){const weeks=Math.max(0,Math.floor((time-clock.epoch)/INVESTMENT_WEEK_MS)-clock.weeks);for(let i=0;i<weeks&&player;i++)player=Math.floor(player*.9);}return automaticInvestmentCap([player]);};
 const old=s.automaticInvestments[port]??{balance:Math.min(capAt(start),1000000+(s.seed+port*7919)%2000001),remainder:0,at:start,nextDecayAt:nextWeeklyReset(start)};
 let {at,nextDecayAt}=old;let thirds=old.balance*3+old.remainder;
 if(now<=at)return old.balance>=capAt(now)?{...old,balance:capAt(now),remainder:0}:old;
 let playerNext=clock?clock.epoch+(Math.max(clock.weeks,Math.floor((at-clock.epoch)/INVESTMENT_WEEK_MS))+1)*INVESTMENT_WEEK_MS:Infinity;
 // One third of a ducat accrues per millisecond. Integer thirds avoid
 // poll-dependent floating-point drift; weekly deductions settle to whole D.
 // Process shared Monday boundaries chronologically, including a player's
 // fall below one million while offline. No uncapped reserve is accumulated.
 while(Math.min(nextDecayAt,playerNext)<=now){
  const event=Math.min(nextDecayAt,playerNext);
  thirds=Math.min(capAt(event-1)*3,thirds+Math.max(0,Math.floor(event-at)));
  if(event===nextDecayAt){thirds=Math.floor(thirds*3/10)*3;nextDecayAt+=INVESTMENT_WEEK_MS;}
  if(event===playerNext)playerNext+=INVESTMENT_WEEK_MS;
  thirds=Math.min(capAt(event)*3,thirds);at=event;
 }
 thirds=Math.min(capAt(now)*3,thirds+Math.max(0,Math.floor(now-at)));
 return {balance:Math.floor(thirds/3),remainder:thirds%3,at:now,nextDecayAt};
}
export function ensureInvestmentClock(s:Game,port:number,now:number){
 return s.investmentClocks[port]??=( {epoch:weekStartAt(now),weeks:0,aiStartAt:s.diplomacyStartedAt||now} );
}
export function investmentNextDecay(s:Game,port:number){const c=s.investmentClocks[port];return c?c.epoch+(c.weeks+1)*INVESTMENT_WEEK_MS:null;}
export function refreshInvestmentDecay(s:Game,now:number){
 // Settle automatic money before decaying player balances, then clamp to the
 // new player cap. This avoids applying the same week's 10% deduction twice.
 for(const key of Object.keys(s.invested))ensureInvestmentClock(s,Number(key),now);
 for(const p of activePorts)s.automaticInvestments[p.id]=automaticLedgerAt(s,p.id,now);
 for(const key of Object.keys(s.invested)){
  const port=Number(key),c=ensureInvestmentClock(s,port,now),due=Math.max(0,Math.floor((now-c.epoch)/INVESTMENT_WEEK_MS));
  if(due<=c.weeks)continue;
  const before=s.invested[port];let after=before;
  for(let n=c.weeks;n<due&&after>0;n++)after=Math.floor(after*9/10);
  s.invested[port]=after;let credit=s.royalInvestmentCredits[port]||0;for(let n=c.weeks;n<due&&credit>0;n++)credit=Math.floor(credit*9/10);if(credit||s.royalInvestmentCredits[port])s.royalInvestmentCredits[port]=Math.min(after,credit);c.weeks=due;
  const buckets=s.nationalInvestments[port]??{'독립':before},entries=Object.entries(buckets),sum=entries.reduce((n,[,v])=>n+v,0);
  const scaled=entries.map(([nation,value])=>{const exact=sum?value*after/sum:0;return {nation,value:Math.floor(exact),fraction:exact%1};});
  let extra=after-scaled.reduce((n,r)=>n+r.value,0);
  scaled.sort((a,b)=>b.fraction-a.fraction||a.nation.localeCompare(b.nation));
  for(const r of scaled){if(extra>0){r.value++;extra--;}buckets[r.nation]=r.value;}
  if(!entries.length&&after)buckets['독립']=after;
  s.nationalInvestments[port]=buckets;
  s.investments[port]=Math.min(3,investmentLevel(after));
 }
 for(const p of activePorts){const ledger=s.automaticInvestments[p.id],cap=portAutomaticCap(s,p.id);if(ledger.balance>=cap){ledger.balance=cap;ledger.remainder=0;}}
}
// A separate spectator balance accrues continuously and loses 10% at each
// Monday reset. It never controls unlocks, dividends, or player rank.
export function aiInvestmentBalance(s:Game,port:number,now:number){
 return Math.floor(automaticLedgerAt(s,port,now).balance);
}
