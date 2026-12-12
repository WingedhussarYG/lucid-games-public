// Backlog CM-07 / MK-03: 12-month cash outlook and 3-season contract burden from the save as it is now.
// Every line says what kind of number it is, and nothing that has not been signed is booked as certain:
// - 확정 (confirmed): active sponsor contracts, parent-company sponsor instalments, scheduled transfer payments,
//   player wages under a recorded contract (until its end), staff salaries (monthly, while employed).
// - 조건부 (conditional): unpaid appearance/goal bonuses of recorded contracts (paid only if the target is reached).
// - 가정 (assumed): wages of squad players with no recorded contract, assumed to run to the end of this season only.
// - 추정 (estimated): other operating income and costs, averaged from the club's own cash book (up to 6 closed months).
// Sponsor offers not accepted, unsigned targets and future transfers are not counted at all.
// "대사" compares last month's confirmed lines with what the cash book actually recorded.
import type {Game} from './game';
import {mySquad} from './game';
import {sponsorInstalments} from './parent-support';
import type {CashBook} from './accounting';
import {reservedTotals} from './offer-ledger';

export type OutlookKind='confirmed'|'conditional'|'assumed'|'estimated'|'reserved';
export type OutlookLine={id:string;label:string;kind:OutlookKind;months:number[];total:number};
export type SeasonBurden={season:string;players:number;wages:number;staff:number;payments:number;assumed:number};
export const KIND_LABEL:Record<OutlookKind,string>={confirmed:'확정분',conditional:'조건부',assumed:'가정',estimated:'추정',reserved:'예약'};
const WEEKS_PER_MONTH=52/12;
const monthKey=(d:Date)=>d.toISOString().slice(0,7);
const monthsFrom=(day:string,n:number)=>{const d=new Date(day.slice(0,7)+'-01T12:00:00Z');return [...Array(n)].map((_,i)=>{const x=new Date(d);x.setUTCMonth(d.getUTCMonth()+i);return monthKey(x);});};
const monthEnd=(m:string)=>{const [y,mo]=m.split('-').map(Number);return new Date(Date.UTC(y,mo,0)).toISOString().slice(0,10);};
const monthStart=(m:string)=>m+'-01';
/** Share of month `m` covered by the closed interval [from, to] (0..1), counting from `today` for the current month. */
function cover(m:string,from:string,to:string,today:string){const a=[monthStart(m),from,today].sort().at(-1)!,b=[monthEnd(m),to].sort()[0];if(b<a)return 0;const days=new Date(Date.parse(monthEnd(m))).getUTCDate();return Math.min(1,(Date.parse(b)-Date.parse(a))/86400000/days+1/days);}
const seasonEnd=(g:Game)=>`${g.year+1}-06-30`;
const book=(g:Game):CashBook|undefined=>{const b=(g.managerFeatures as {accounts?:CashBook}|undefined)?.accounts;return b&&b.team===g.teamId?b:undefined;};
const ESTIMATED_SKIP=new Set(['sponsor','players','staff','capital','dividend','debt','playerSales','playerPurchases','loans','facilities','legacy','reconciliation','contracts','signing','agents','severance']);

export function cashOutlook(g:Game){
 const months=monthsFrom(g.day,12),lines:OutlookLine[]=[],today=g.day,blank=()=>months.map(()=>0);
 const push=(id:string,label:string,kind:OutlookKind,values:number[])=>{const v=values.map(x=>Math.round(x));const total=v.reduce((a,b)=>a+b,0);if(v.some(x=>x))lines.push({id,label,kind,months:v,total});};
 // The club office books sponsor income and staff salaries on the 1st of each month (sponsors whose contract runs on
 // that day); the current month is already booked once the office has settled it.
 const booked=(m:string)=>!!g.office?.lastMonth&&g.office.lastMonth>=m;
 const sponsors=(g.office?.sponsors||[]).filter(s=>s.status==='active'&&s.end>today);
 push('sponsors','스폰서 계약 수입','confirmed',months.map(m=>booked(m)?0:sponsors.reduce((a,s)=>a+(s.start<=monthStart(m)&&s.end>monthStart(m)?s.annual/12:0),0)));
 const parent=blank();for(const d of g.parentSupport?.sponsors||[]){const pays=sponsorInstalments(d.total,d.years);let day=d.nextDay;for(let y=d.paidYears;y<d.years;y++){const i=months.indexOf(day.slice(0,7));if(i>=0&&day>=today)parent[i]+=pays[y];day=new Date(Date.parse(day)+365*86400000).toISOString().slice(0,10);}}
 push('parent','모기업 계열사 스폰서 분할금','confirmed',parent);
 // transfer instalments already agreed
 const pay=blank();for(const p of g.finance?.payments||[]){if(p.paid||p.due<today)continue;const i=months.indexOf(p.due.slice(0,7));if(i<0)continue;pay[i]+=p.club===g.teamId?-p.amount:p.to===g.teamId?p.amount:0;}
 push('payments','이적료 분할 지급·수령','confirmed',pay);
 // wages: recorded contracts are confirmed until they end; the rest of the squad is an assumption to season end
 const squad=mySquad(g),contracts=new Map((g.finance?.contracts||[]).filter(c=>c.club===g.teamId&&c.end>=today).map(c=>[c.player,c]));
 const signed=blank(),assumed=blank(),bonus=blank();
 for(const p of squad){const c=contracts.get(p.id),weekly=c?.wage||p.wage;months.forEach((m,i)=>{if(c)signed[i]-=weekly*WEEKS_PER_MONTH*cover(m,today,c.end,today);else assumed[i]-=p.wage*WEEKS_PER_MONTH*cover(m,today,seasonEnd(g),today);});
  if(c&&!c.loan){const open=(c.appearancePaid?0:c.appearance)+(c.goalPaid?0:c.goal);const i=months.indexOf(([seasonEnd(g),c.end].sort()[0]).slice(0,7));if(open&&i>=0)bonus[i]-=open;}}
 push('wages','선수 급여(계약 기록 있음)','confirmed',signed);
 push('wages-assumed','선수 급여(계약 기록 없음, 이번 시즌 말까지)','assumed',assumed);
 // MK-01: cash due at signing for offers still open (not confirmed: the offer may be refused, withdrawn or expire).
 if(!g.career?.sandbox)push('reserved','영입 제안 예약(서명 시 지급)','reserved',months.map((_,i)=>i===0?-reservedTotals(g.offers,g.teamId).cash:0));
 push('bonus','출전·득점 보너스(목표 달성 시)','conditional',bonus);
 const staffMonthly=(g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0);
 push('staff','직원 급여','confirmed',months.map(m=>booked(m)?0:-staffMonthly));
 // the club's own record for everything else (closed months only)
 const b=book(g),closed=(b?.months||[]).filter(x=>x.month<today.slice(0,7)).slice(-6);
 if(closed.length){let inc=0,exp=0;for(const x of closed){for(const [k,v] of Object.entries(x.income))if(!ESTIMATED_SKIP.has(k))inc+=v||0;for(const [k,v] of Object.entries(x.expenses))if(!ESTIMATED_SKIP.has(k))exp+=v||0;}
  push('estimated-income','기타 운영 수입(최근 장부 평균)','estimated',months.map(m=>inc/closed.length*cover(m,today,monthEnd(m),today)));
  push('estimated-costs','기타 운영 비용(최근 장부 평균)','estimated',months.map(m=>-exp/closed.length*cover(m,today,monthEnd(m),today)));}
 const sum=(kinds:OutlookKind[])=>months.map((_,i)=>lines.filter(l=>kinds.includes(l.kind)).reduce((a,l)=>a+l.months[i],0));
 const run=(flow:number[])=>{let cash=g.balance;return flow.map(x=>cash+=x);};
 const firm=sum(['confirmed']),all=sum(['confirmed','conditional','assumed','estimated']);
 // Without a closed ledger month there is no income estimate; a projection would show only the cost side, so none is given.
 const projected=closed.length?run(all):null;
 return {months,lines,balance:g.balance,confirmedEnd:run(firm),projectedEnd:projected,lowest:projected?Math.min(...projected):null,estimatedMonths:closed.length,sandbox:!!g.career?.sandbox};
}
/** Wage and payment commitments by season (July to June) for this season and the next two. */
export function contractBurden(g:Game):SeasonBurden[]{
 const contracts=(g.finance?.contracts||[]).filter(c=>c.club===g.teamId&&c.end>=g.day),squad=mySquad(g),withContract=new Set(contracts.map(c=>c.player));
 const staffYear=(g.office?.staff||[]).reduce((a,s)=>a+s.salary,0);
 return [0,1,2].map(k=>{const y=g.year+k,from=k?`${y}-07-01`:g.day,to=`${y+1}-06-30`,days=(a:string,b:string)=>Math.max(0,(Date.parse(b)-Date.parse(a))/86400000+1);
  const live=contracts.filter(c=>c.end>=from);
  const wages=live.reduce((a,c)=>a+c.wage*days(from,[c.end,to].sort()[0])/7,0);
  const assumed=k?0:squad.filter(p=>!withContract.has(p.id)).reduce((a,p)=>a+p.wage*days(from,to)/7,0);
  const payments=(g.finance?.payments||[]).filter(p=>!p.paid&&p.club===g.teamId&&p.due>=from&&p.due<=to).reduce((a,p)=>a+p.amount,0);
  return {season:`${y}/${String(y+1).slice(-2)}`,players:live.length,wages:Math.round(wages),staff:k?0:Math.round(staffYear*days(from,to)/365),payments:Math.round(payments),assumed:Math.round(assumed)};});
}
/** Forecast against the record: the office lines of the month the office settled last, and player wages of the last
 * month that has fully passed, each compared with what the cash book recorded for that month. */
export function lastMonthCheck(g:Game){
 const b=book(g);if(!b)return null;const d=new Date(g.day.slice(0,7)+'-01T12:00:00Z');d.setUTCMonth(d.getUTCMonth()-1);const prev=monthKey(d),settled=g.office?.lastMonth;
 const rows:{id:string;label:string;month:string;expected:number;actual:number}[]=[];
 const office=settled&&b.months.find(x=>x.month===settled)&&b.from.slice(0,7)<settled?b.months.find(x=>x.month===settled):undefined;
 if(office&&settled){const day=monthStart(settled);
  rows.push({id:'sponsor',label:'스폰서 계약 수입',month:settled,expected:Math.round((g.office?.sponsors||[]).filter(s=>(s.status==='active'||s.status==='expired')&&s.start<=day&&s.end>day).reduce((a,s)=>a+s.annual/12,0)),actual:Math.round(office.income.sponsor||0)});
  rows.push({id:'staff',label:'직원 급여',month:settled,expected:Math.round((g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0)),actual:Math.round(office.expenses.staff||0)});}
 const past=b.from.slice(0,7)<prev?b.months.find(x=>x.month===prev):undefined;
 if(past){const days=new Date(Date.parse(monthEnd(prev))).getUTCDate();rows.push({id:'players',label:'선수 급여',month:prev,expected:Math.round(mySquad(g).reduce((a,p)=>a+p.wage,0)/7*days),actual:Math.round(past.expenses.players||0)});}
 return rows.length?{rows}:null;
}
