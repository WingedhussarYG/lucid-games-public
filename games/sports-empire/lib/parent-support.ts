// Parent-company support (plan A): when the group has been profitable for two straight seasons and holds enough cash,
// it concludes once a season a capital support commitment with each linked owner career set to 'auto' (support-coupons.ts).
// This file keeps the trigger, the season pool, the per-club cap and the per-link records (setting, amounts given).
import type {State,Link} from './empire-game';
export const SUPPORT_RULES={periodWeeks:52,periods:2,seasonWeeks:52,share:.2,reserveWeeks:26,minReserve:25e6,capShare:.2,capFloor:5e6,capCeiling:500e6,history:60};
export type SupportRecord={policy?:'off';paid:number;value:number;returned:number;season?:number};
export type ParentSupport={links:Record<string,SupportRecord>;history:{week:number;link:string;name:string;amount:number;value:number}[];returned:number};
export function ensureSupport(s:State):ParentSupport{const p=s.support??={links:{},history:[],returned:0};p.links??={};p.history??=[];p.returned??=0;return p;}
export const supportSeason=(week:number)=>Math.floor((week-1)/SUPPORT_RULES.seasonWeeks)+1;
const capBase=(l:Link)=>Math.min(SUPPORT_RULES.capCeiling,Math.max(SUPPORT_RULES.capFloor,l.snapshot.budget||0));
export const supportCap=(l:Link)=>Math.round(capBase(l)*SUPPORT_RULES.capShare);
// Efficiency falls as cumulative support grows: 1 at the start, 1/2 once cumulative support equals the club's budget base.
export const supportEfficiency=(l:Link,paid:number)=>1/(1+paid/capBase(l));
export const supportActive=(l:Link,r?:SupportRecord)=>!l.status&&r?.policy!=='off';
export function supportValue(s:State){if(!s.support)return 0;let n=0;for(const l of s.links){const v=s.support.links?.[l.id]?.value;if(typeof v==='number'&&Number.isFinite(v))n+=v;}return n;}
// Support already committed this season through support commitments (pending or claimed). They come out of the same
// season pool as the internal payments, so the pool left for both is reduced by them.
export const seasonCommitted=(s:State,season:number)=>(s.coupons?.list||[]).reduce((n,c)=>n+(c.seasonKey==='S'+season&&(c.status==='pending'||c.status==='claimed')&&Number.isFinite(c.amount)?c.amount:0),0);
// The trigger, from the weekly history the game already keeps (profit per week) and the finance counters.
export function supportStatus(s:State){
 const R=SUPPORT_RULES,f=s.finance,weeks=s.history.filter(h=>h.week>1).slice(-R.periodWeeks*R.periods);
 const quarters:number[]=[];for(let i=weeks.length;i>=R.periodWeeks&&quarters.length<R.periods;i-=R.periodWeeks)quarters.push(weeks.slice(i-R.periodWeeks,i).reduce((n,h)=>n+h.profit,0));
 let streak=0;for(const q of quarters){if(q>0)streak++;else break;}
 // Club income is seasonal (most of it lands in one quarter), so the test is whole 52-week seasons, not quarters.
 const yearProfit=weeks.slice(-R.periodWeeks).reduce((n,h)=>n+h.profit,0),weekly=100000+s.clubs.length*25000+(f?.lastInterest||0),reserve=Math.max(R.minReserve,weekly*R.reserveWeeks);
 const crisis=!!f?.gameOver||!!f?.distress&&!s.sandbox||!!s.governance?.dismissed||!!f?.liquidityWeeks||!!f?.insolvencyWeeks||(f?.lossWeeks||0)>=4;
 const reserveOk=!!s.sandbox||s.cash>=reserve,eligible=streak>=R.periods&&yearProfit>0&&!crisis&&reserveOk;
 // The season budget (a share of last year's profit) less what commitments already took this season. The cash bound needs no
 // such deduction: committed amounts have already left the group's cash.
 const season=supportSeason(s.week),committed=seasonCommitted(s,season);
 const pool=eligible?Math.max(0,Math.round(Math.min(yearProfit*R.share-committed,s.sandbox?Infinity:s.cash-reserve))):0;
 return {streak,yearProfit,reserve,reserveOk,crisis,eligible,pool,committed,season};
}
// The weekly 0.25% 'brand and sponsor return' on internal support and the internal season payment itself were replaced
// (2026-12-12): plan A is now concluded as support commitments (autoCommitments in support-coupons.ts), and money comes back
// only as the clubs' own season dividends (creditDividends). Saved records (paid, value, returned, history) are kept as they are.
export function setSupportPolicy(s:State,id:unknown,value:unknown){
 const l=s.links.find(x=>x.id===id);if(!l||!['auto','off'].includes(value as string))throw Error('연결된 구단과 지원 방식을 선택하세요.');
 const p=ensureSupport(s),r=p.links[l.id]??={paid:0,value:0,returned:0};if(value==='off')r.policy='off';else delete r.policy;
}
// Unlinking ends support: the club's SE-internal value leaves the group's books; payment history stays.
export function dropSupport(s:State,id:string){if(s.support?.links)delete s.support.links[id];}
