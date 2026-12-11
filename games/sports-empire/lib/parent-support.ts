// Parent-company support (plan A): when the group has been profitable for two straight seasons and holds enough cash,
// it books a once-a-season support payment to each linked owner career. Everything here lives in Sports Empire's own
// state: the linked club gains SE-internal value and brand/sponsor income that flows back to the group. Sports Empire
// never writes another game's save, so the other game's budget is unchanged.
import type {State,Link} from './empire-game';
export const SUPPORT_RULES={periodWeeks:52,periods:2,seasonWeeks:52,share:.2,reserveWeeks:26,minReserve:25e6,capShare:.2,capFloor:5e6,capCeiling:500e6,weeklyReturn:.0025,history:60};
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
// The trigger, from the weekly history the game already keeps (profit per week) and the finance counters.
export function supportStatus(s:State){
 const R=SUPPORT_RULES,f=s.finance,weeks=s.history.filter(h=>h.week>1).slice(-R.periodWeeks*R.periods);
 const quarters:number[]=[];for(let i=weeks.length;i>=R.periodWeeks&&quarters.length<R.periods;i-=R.periodWeeks)quarters.push(weeks.slice(i-R.periodWeeks,i).reduce((n,h)=>n+h.profit,0));
 let streak=0;for(const q of quarters){if(q>0)streak++;else break;}
 // Club income is seasonal (most of it lands in one quarter), so the test is whole 52-week seasons, not quarters.
 const yearProfit=weeks.slice(-R.periodWeeks).reduce((n,h)=>n+h.profit,0),weekly=100000+s.clubs.length*25000+(f?.lastInterest||0),reserve=Math.max(R.minReserve,weekly*R.reserveWeeks);
 const crisis=!!f?.gameOver||!!f?.distress&&!s.sandbox||!!s.governance?.dismissed||!!f?.liquidityWeeks||!!f?.insolvencyWeeks||(f?.lossWeeks||0)>=4;
 const reserveOk=!!s.sandbox||s.cash>=reserve,eligible=streak>=R.periods&&yearProfit>0&&!crisis&&reserveOk;
 const pool=eligible?Math.max(0,Math.round(Math.min(yearProfit*R.share,s.sandbox?Infinity:s.cash-reserve))):0;
 return {streak,yearProfit,reserve,reserveOk,crisis,eligible,pool,season:supportSeason(s.week)};
}
// Weekly: income from the support already given (SE-internal brand and sponsor uplift of the linked club). Paused while a link is flagged.
export function supportReturns(s:State,book:(label:string,amount:number)=>void){
 if(!s.support)return 0;const p=ensureSupport(s);let total=0;
 for(const l of s.links){const r=p.links[l.id];if(!r||!r.value||l.status)continue;const n=Math.round(r.value*SUPPORT_RULES.weeklyReturn);if(n<=0)continue;r.returned+=n;p.returned+=n;total+=n;book(l.snapshot.name+' 모기업 지원 브랜드·스폰서 배당',n);}
 return total;
}
// At most once a season per club, after the weekly settlement: the pool is split evenly and capped per club.
export function payParentSupport(s:State,book:(label:string,amount:number)=>void,report:(text:string)=>void){
 if(!s.links.length)return 0;const st=supportStatus(s);if(!st.eligible||st.pool<=0)return 0;const p=ensureSupport(s);
 const due=s.links.filter(l=>{const r=p.links[l.id];return supportActive(l,r)&&r?.season!==st.season;});if(!due.length)return 0;
 const share=st.pool/due.length;let paid=0;
 for(const l of due){const r=p.links[l.id]??={paid:0,value:0,returned:0};const amount=Math.round(Math.min(share,supportCap(l)));if(amount<=0)continue;
  const value=Math.round(amount*supportEfficiency(l,r.paid));r.paid+=amount;r.value+=value;r.season=st.season;paid+=amount;
  book(l.snapshot.name+' 모기업 재정 지원',-amount);p.history.unshift({week:s.week,link:l.id,name:l.snapshot.name,amount,value});}
 p.history=p.history.slice(0,SUPPORT_RULES.history);
 if(paid)report(`모기업 재정 지원 · 시즌 ${st.season} · 연동 구단 ${due.length}곳 ${'$'+(paid/1e6).toFixed(2)+'M'} (스포츠 엠파이어 내부 장부)`);
 return paid;
}
export function setSupportPolicy(s:State,id:unknown,value:unknown){
 const l=s.links.find(x=>x.id===id);if(!l||!['auto','off'].includes(value as string))throw Error('연결된 구단과 지원 방식을 선택하세요.');
 const p=ensureSupport(s),r=p.links[l.id]??={paid:0,value:0,returned:0};if(value==='off')r.policy='off';else delete r.policy;
}
// Unlinking ends support: the club's SE-internal value leaves the group's books; payment history stays.
export function dropSupport(s:State,id:string){if(s.support?.links)delete s.support.links[id];}
