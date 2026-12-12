// Backlog CM-07 / MK-03 (e-Champion): 12-month cash outlook and 3-season contract burden from the save as it is now.
// Adapted from Touchline's cash-outlook. Every line says what kind of number it is, and nothing unsigned is certain:
// - 확정 (confirmed): active sponsor contracts, group sponsor instalments, player wages under a contract with an end
//   date (until it ends), staff salaries under contract (until they end).
// - 예약 (reserved): fees of open transfer offers (MK-01); the cash has not moved yet.
// - 조건부 (conditional): the wage rise of open offers (only if they are accepted).
// - 가정 (assumed): wages without a contract date (to season end), the current marketing plan and fixed running costs
//   (operations, facility upkeep, spending levy) as they are today.
// - 추정 (estimated): league and digital distribution, and fan income averaged from the club's last weekly reports.
// Prize money, sponsor offers not signed and future signings are not counted. "대사" compares the last weekly report
// with what the current contracts say that week should have been.
import type {GameState} from './types';
import {ensureFinance,financeDay,weeklyForecast} from './finance';
import {clubPayout} from './club-payout';
import {pendingOffers} from './market-offers';

export type OutlookKind='confirmed'|'reserved'|'conditional'|'assumed'|'estimated';
export type OutlookLine={id:string;label:string;kind:OutlookKind;months:number[];total:number};
export const KIND_LABEL:Record<OutlookKind,string>={confirmed:'확정분',reserved:'예약',conditional:'조건부',assumed:'가정',estimated:'추정'};
const tickDate=(t:number)=>new Date(Date.UTC(2026+Math.floor(t/365),0,1+t%365)).toISOString().slice(0,10);
const own=(s:GameState)=>s.players.filter(p=>p.team===s.club);
const FAN=['content','merchandise','membership','events'] as const;

export function cashOutlook(s:GameState){
 const f=ensureFinance(s),today=financeDay(s),start=tickDate(today),months:string[]=[];
 for(let t=today;t<today+365;t++){const m=tickDate(t).slice(0,7);if(!months.includes(m))months.push(m);}
 const lines:OutlookLine[]=[],blank=()=>months.map(()=>0);
 const acc:Record<string,{label:string;kind:OutlookKind;months:number[]}>={};
 const put=(id:string,label:string,kind:OutlookKind,t:number,n:number)=>{if(!n)return;const l=acc[id]||(acc[id]={label,kind,months:blank()});l.months[months.indexOf(tickDate(t).slice(0,7))]+=n;};
 const forecast=weeklyForecast(s),annual=(n:number)=>n/365;
 const fixed=forecast.expenses.operations+forecast.expenses.facilities+forecast.expenses.levy,marketing=forecast.spend;
 const payout=clubPayout(s),reports=f.reports.slice(0,8),fanWeekly=reports.length?reports.reduce((a,r)=>a+FAN.reduce((b,k)=>b+(r.categories[k]||0),0),0)/reports.length:0;
 const sponsors=f.contracts.filter(c=>c.status==='active'&&c.end>today);
 for(let t=today;t<today+365;t++){const date=tickDate(t);
  for(const c of sponsors)if(t>=c.start&&t<c.end)put('sponsors','후원 계약 수입','confirmed',t,c.weekly*(f.marketing.content<c.content?.75:1)/7);
  for(const p of own(s)){if(p.loan&&t>=(s.year-2026)*365+p.loan.until)continue;
   if(p.contractEnd){if(date<=p.contractEnd)put('wages','선수 급여(계약 기간 안)','confirmed',t,-annual(p.salary));}
   else if(date.slice(0,4)===String(s.year))put('wages-assumed','선수 급여(계약일 미확인, 시즌 말까지)','assumed',t,-annual(p.salary));}
  for(const p of s.staff.filter(x=>x.team===s.club)){if(p.contractEnd){if(date<=p.contractEnd)put('staff','스태프 급여(계약 기간 안)','confirmed',t,-annual(p.salary));}else if(date.slice(0,4)===String(s.year))put('staff-assumed','스태프 급여(계약일 미확인, 시즌 말까지)','assumed',t,-annual(p.salary));}
  put('fixed','운영비·시설 유지비·균형지출 부담금(현재 구성 유지)','assumed',t,-fixed/7);
  if(marketing)put('marketing','마케팅 예산(현재 계획 유지)','assumed',t,-marketing/7);
  put('league','리그·디지털 배분금','estimated',t,annual(payout.annualMedia+payout.annualDigital));
  if(fanWeekly)put('fans','팬 수입(최근 운영보고 평균)','estimated',t,fanWeekly/7);
 }
 // group sponsor instalments are paid when a new season starts (1 January)
 for(const d of s.supportDeals||[])for(let i=d.paid,y=s.year+1;i<d.payments.length;i++,y++){const k=months.indexOf(y+'-01');if(k>=0){const l=acc.group||(acc.group={label:'모기업 계열사 스폰서 분할금',kind:'confirmed',months:blank()});l.months[k]+=d.payments[i];}}
 for(const o of pendingOffers(s)){const k=0;(acc.reserved||(acc.reserved={label:'답변 대기 제안의 예약 이적료·계약금',kind:'reserved',months:blank()})).months[k]-=o.fee;
  if(o.wage){const l=acc.offerWage||(acc.offerWage={label:'답변 대기 제안이 수락되면 늘어나는 연봉',kind:'conditional',months:blank()});for(let t=Math.max(today,(s.year-2026)*365+o.respondBy),n=0;t<today+365&&n<365*o.years;t++,n++)l.months[months.indexOf(tickDate(t).slice(0,7))]-=annual(o.wage);}}
 for(const [id,l] of Object.entries(acc)){const v=l.months.map(Math.round),total=v.reduce((a,b)=>a+b,0);if(v.some(x=>x))lines.push({id,label:l.label,kind:l.kind,months:v,total});}
 const order:OutlookKind[]=['confirmed','reserved','conditional','assumed','estimated'];lines.sort((a,b)=>order.indexOf(a.kind)-order.indexOf(b.kind));
 const sum=(kinds:OutlookKind[])=>months.map((_,i)=>lines.filter(l=>kinds.includes(l.kind)).reduce((a,l)=>a+l.months[i],0));
 const run=(flow:number[])=>{let cash=s.cash;return flow.map(x=>cash+=x);};
 const firm=run(sum(['confirmed','reserved'])),all=run(sum(order));
 return {start,months,lines,cash:s.cash,confirmedEnd:firm,projectedEnd:all,lowest:Math.min(...all),lowestMonth:months[all.indexOf(Math.min(...all))],estimatedWeeks:reports.length,sandbox:!!s.sandbox,excluded:['대회 상금','서명하지 않은 후원 제안','앞으로의 영입·매각']};
}
export type SeasonBurden={season:number;players:number;wages:number;staff:number;conditional:number;assumed:number};
/** Wage commitments by season (calendar year) for this season and the next two. */
export function contractBurden(s:GameState):SeasonBurden[]{
 const days=(from:string,to:string)=>Math.max(0,(Date.parse(to)-Date.parse(from))/86400000+1);
 const today=tickDate(financeDay(s));
 return [0,1,2].map(k=>{const y=s.year+k,from=k?`${y}-01-01`:today,to=`${y}-12-31`;
  const live=own(s).filter(p=>p.contractEnd&&p.contractEnd>=from&&!p.loan);
  const wages=live.reduce((a,p)=>a+p.salary*days(from,[p.contractEnd!,to].sort()[0])/365,0);
  const staff=s.staff.filter(p=>p.team===s.club&&p.contractEnd&&p.contractEnd>=from).reduce((a,p)=>a+p.salary*days(from,[p.contractEnd!,to].sort()[0])/365,0);
  const assumed=k?0:own(s).filter(p=>!p.contractEnd).reduce((a,p)=>a+p.salary*days(from,to)/365,0);
  const conditional=pendingOffers(s).filter(o=>o.year+o.years-1>=y).reduce((a,o)=>a+o.wage*(k?1:days(from,to)/365),0);
  return {season:y,players:live.length,wages:Math.round(wages),staff:Math.round(staff),conditional:Math.round(conditional),assumed:Math.round(assumed)};});
}
/** Forecast against the record for the last settled week: what current contracts say the week should have cost or
 * paid, next to what the weekly report booked. Differences come from contracts that changed during the week. */
export function lastWeekCheck(s:GameState){
 const f=ensureFinance(s),r=f.reports[0];if(!r)return null;const w=weeklyForecast(s);
 const rows=[{id:'players',label:'선수 급여',expected:-w.expenses.players,actual:r.categories.players||0},{id:'staff',label:'스태프 급여',expected:-w.expenses.staff,actual:r.categories.staff||0},{id:'sponsor',label:'후원 계약 수입',expected:w.income.sponsor,actual:r.categories.sponsor||0}].map(x=>({...x,expected:Math.round(x.expected),actual:Math.round(x.actual),gap:Math.round(x.actual-x.expected)}));
 return {from:r.from,to:r.to,rows};
}
