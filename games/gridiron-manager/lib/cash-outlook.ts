// Backlog CM-07 (and the cash part of MK-03): 12-month cash outlook and 3-season contract burden from the save as it is
// now, adapted from the touchline design to the football calendar (monthly payroll, league year from 11 March).
// Every line says what kind of number it is, and nothing that has not been signed is booked as certain:
// - 확정 (confirmed): active sponsor contracts, parent-company sponsor instalments, player salaries under contract (until
//   the league year in which the contract ends), staff salaries (monthly, while employed).
// - 가정 (assumed): college NIL support, which follows the current budget setting rather than a contract.
// - 추정 (estimated): other operating income and costs, averaged from the club's own cash book (up to 6 closed months).
// Sponsor offers not accepted, free agents not signed and future trades are not counted at all.
// "대사" compares last month's confirmed lines with what the cash book actually recorded.
import type {Game} from './football-types';
import {teamOf} from './football-common';
import {baseCap,capYear} from './football-cap';
import type {CashBook} from './accounting';
import {openOffers} from './offer-ledger';

export type OutlookKind='confirmed'|'conditional'|'reserved'|'assumed'|'estimated';
export type OutlookLine={id:string;label:string;kind:OutlookKind;months:number[];total:number};
export type SeasonBurden={season:string;players:number;salaries:number;bonus:number;capLimit:number;staff:number;assumed:number};
export const KIND_LABEL:Record<OutlookKind,string>={confirmed:'확정분',conditional:'조건부',reserved:'예약',assumed:'가정',estimated:'추정'};
const monthKey=(d:Date)=>d.toISOString().slice(0,7);
const monthsFrom=(day:string,n:number)=>{const d=new Date(day.slice(0,7)+'-01T12:00:00Z');return [...Array(n)].map((_,i)=>{const x=new Date(d);x.setUTCMonth(d.getUTCMonth()+i);return monthKey(x);});};
const monthEnd=(m:string)=>{const [y,mo]=m.split('-').map(Number);return new Date(Date.UTC(y,mo,0)).toISOString().slice(0,10);};
const monthStart=(m:string)=>m+'-01';
/** Share of month `m` from `today` to its end (1 for later months). */
function rest(m:string,today:string){if(m>today.slice(0,7))return 1;const days=new Date(Date.parse(monthEnd(m))).getUTCDate();return Math.max(0,(Date.parse(monthEnd(m))-Date.parse(today))/86400000+1)/days;}
/** First day a contract ending in season `end` no longer pays: the league-year rollover. */
const contractStops=(end:number)=>`${end+1}-03-11`;
const book=(g:Game):CashBook|undefined=>{const b=g.managerFeatures?.accounts as CashBook|undefined;return b&&b.team===g.teamId?b:undefined;};
const ESTIMATED_SKIP=new Set(['sponsor','players','staff','capital','dividend','debt','playerSales','playerPurchases','loans','facilities','legacy','reconciliation','contracts','signing','agents','severance']);

export function cashOutlook(g:Game){
 const months=monthsFrom(g.day,12),lines:OutlookLine[]=[],today=g.day,blank=()=>months.map(()=>0),t=teamOf(g),agl=t.league==='AGL';
 const push=(id:string,label:string,kind:OutlookKind,values:number[])=>{const v=values.map(x=>Math.round(x));const total=v.reduce((a,b)=>a+b,0);if(v.some(x=>x))lines.push({id,label,kind,months:v,total});};
 // The club office books sponsor income and staff salaries on the 1st of each month; the football side books player
 // pay when a month is first entered. A month already settled is not counted again.
 const officeBooked=(m:string)=>!!g.office?.lastMonth&&g.office.lastMonth>=m;
 const payBooked=(m:string)=>(g.management?.policies[t.id]?.lastMonth||'')>=m;
 const office=g.office?.teamId===t.id?g.office:undefined;
 const sponsors=(office?.sponsors||[]).filter(s=>s.status==='active'&&s.end>today);
 push('sponsors','스폰서 계약 수입','confirmed',months.map(m=>officeBooked(m)?0:sponsors.reduce((a,s)=>a+(s.start<=monthStart(m)&&s.end>monthStart(m)?s.annual/12:0),0)));
 // parent-company sponsor deals pay one instalment when a new season opens (1 August)
 const parent=blank();for(const d of g.parentSupport?.sponsors||[]){if(d.team!==t.id)continue;let y=Math.max(d.lastYear,g.year-1)+1;for(let k=d.paidYears;k<d.years;k++,y++){const i=months.indexOf(`${y}-08`);if(i>=0)parent[i]+=d.payments[k]??0;}}
 push('parent','모기업 계열사 스폰서 분할금','confirmed',parent);
 const squad=g.players.filter(p=>p.team===t.id),salaries=blank(),nil=blank();
 months.forEach((m,i)=>{if(payBooked(m))return;if(agl)salaries[i]-=squad.filter(p=>monthStart(m)<contractStops(p.contractEnd)).reduce((a,p)=>a+p.salary,0)/12;else nil[i]-=t.nilBudget/12;});
 push('salaries','선수 급여(계약 기간 안)','confirmed',salaries);
 push('nil','선수 NIL 지원(현재 예산 기준)','assumed',nil);
 // MK-01/03: open free-agent offers reserve their bonus (paid at signing) and, if signed, add salary from the next month
 const open=openOffers(g.faOffers,{club:t.id}),bonusRes=blank(),salaryRes=blank();
 for(const o of open){bonusRes[0]-=o.reserve.cash;months.forEach((m,i)=>{if(i>0&&!payBooked(m)&&monthStart(m)<contractStops(capYear(g)+o.terms.years-1))salaryRes[i]-=o.terms.wage/12;});}
 push('offer-bonus','진행 중 제안의 계약금(예약)','reserved',bonusRes);
 push('offer-salary','진행 중 제안의 연봉(서명 시)','reserved',salaryRes);
 const staffMonthly=(office?.staff||[]).reduce((a,s)=>a+s.salary/12,0);
 push('staff','직원 급여','confirmed',months.map(m=>officeBooked(m)?0:-staffMonthly));
 // the club's own record for everything else (closed months only)
 const b=book(g),closed=(b?.months||[]).filter(x=>x.month<today.slice(0,7)&&x.month>b!.from.slice(0,7)).slice(0,6);
 if(closed.length){let inc=0,exp=0;for(const x of closed){for(const [k,v] of Object.entries(x.income))if(!ESTIMATED_SKIP.has(k))inc+=v||0;for(const [k,v] of Object.entries(x.expenses))if(!ESTIMATED_SKIP.has(k))exp+=v||0;}
  push('estimated-income','기타 운영 수입(최근 장부 평균)','estimated',months.map(m=>inc/closed.length*rest(m,today)));
  push('estimated-costs','기타 운영 비용(최근 장부 평균)','estimated',months.map(m=>-exp/closed.length*rest(m,today)));}
 const sum=(kinds:OutlookKind[])=>months.map((_,i)=>lines.filter(l=>kinds.includes(l.kind)).reduce((a,l)=>a+l.months[i],0));
 const run=(flow:number[])=>{let cash=t.budget;return flow.map(x=>cash+=x);};
 const firm=sum(['confirmed']),all=sum(['confirmed','conditional','reserved','assumed','estimated']);
 // Without a closed ledger month there is no income estimate; a projection would show only the cost side, so none is given.
 const projected=closed.length?run(all):null;
 return {months,lines,balance:t.budget,confirmedEnd:run(firm),projectedEnd:projected,lowest:projected?Math.min(...projected):null,estimatedMonths:closed.length,sandbox:g.career.sandbox};
}
/** Salary commitments and cap room by league year for this one and the next two (AGL), NIL budget for college. */
export function contractBurden(g:Game):SeasonBurden[]{
 const t=teamOf(g),squad=g.players.filter(p=>p.team===t.id),staffYear=(g.office?.teamId===t.id?g.office.staff:[]).reduce((a,s)=>a+s.salary,0),first=capYear(g);
 return [0,1,2].map(k=>{const y=first+k,live=t.league==='AGL'?squad.filter(p=>p.contractEnd>=y):[];
  const salaries=live.reduce((a,p)=>a+p.salary,0),bonus=live.reduce((a,p)=>a+Math.min(p.bonus,p.bonusAnnual??0),0)+(t.league==='AGL'?(k===0?t.deadCap:k===1?t.deadCapNext??0:0):0);
  return {season:String(y),players:live.length,salaries:Math.round(salaries),bonus:Math.round(bonus),capLimit:t.league==='AGL'?Math.round(baseCap({...g,processed:{...g.processed,aglContracts:y}})+(k?0:t.capCarry??0)):0,staff:k?0:Math.round(staffYear),assumed:t.league==='CFB'?Math.round(t.nilBudget):0};});
}
/** Forecast against the record: the office lines of the month the office settled last, and player pay of the last
 * month that was settled, each compared with what the cash book recorded for that month. */
export function lastMonthCheck(g:Game){
 const b=book(g);if(!b)return null;const t=teamOf(g),settled=g.office?.teamId===t.id?g.office.lastMonth:undefined;
 const rows:{id:string;label:string;month:string;expected:number;actual:number}[]=[];
 const office=settled&&b.from.slice(0,7)<settled?b.months.find(x=>x.month===settled):undefined;
 if(office&&settled&&g.office){const day=monthStart(settled);
  rows.push({id:'sponsor',label:'스폰서 계약 수입',month:settled,expected:Math.round(g.office.sponsors.filter(s=>(s.status==='active'||s.status==='expired')&&s.start<=day&&s.end>day).reduce((a,s)=>a+s.annual/12,0)),actual:Math.round(office.income.sponsor||0)});
  rows.push({id:'staff',label:'직원 급여',month:settled,expected:Math.round(g.office.staff.reduce((a,s)=>a+s.salary/12,0)),actual:Math.round(office.expenses.staff||0)});}
 const paid=g.management?.policies[t.id]?.lastMonth,row=paid&&b.from.slice(0,7)<paid?b.months.find(x=>x.month===paid):undefined;
 if(row&&paid&&t.league==='AGL')rows.push({id:'players',label:'선수 급여',month:paid,expected:Math.round(g.players.filter(p=>p.team===t.id).reduce((a,p)=>a+p.salary,0)/12),actual:Math.round(row.expenses.players||0)});
 return rows.length?{rows}:null;
}
