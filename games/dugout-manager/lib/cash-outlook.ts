// Backlog CM-07 / MK-03 (baseball): 12-month cash outlook and 3-season contract burden from the save as it is now,
// following the Touchline design. Every line says what kind of number it is, and nothing unsigned is booked as certain:
// - 확정 (confirmed): active sponsor contracts, parent-company sponsor instalments, salaries of guaranteed player
//   contracts (paid monthly until the contract year ends when the next season opens), staff salaries.
// - 가정 (assumed): salaries of non-guaranteed contracts (minor, development, unguaranteed), assumed kept on the books
//   to the end of their contract year; development and game-operation costs of the current business plan.
// - 추정 (estimated): other operating income and costs averaged from the club's own cash book (up to 6 closed
//   months), and the competitive-balance tax worked out from today's payroll.
// Sponsor offers not accepted, free agents not signed and future trades are not counted at all.
// "대사" compares last month's confirmed lines with what the cash book actually recorded.
import type {Game,Player,Team} from './baseball-types';
import type {CashBook} from './accounting';
import {payroll,cbtTax} from './finances';
import {sponsorSchedule} from './support-ledger';
import {openOffers,reservedTotals} from './offer-ledger';
import {faCost} from './fa-offers';
import {talkKind,packageOf} from './trade-talks';

export type OutlookKind='reserved'|'confirmed'|'conditional'|'assumed'|'estimated';
export type OutlookLine={id:string;label:string;kind:OutlookKind;months:number[];total:number};
export type SeasonBurden={season:string;players:number;wages:number;assumed:number;staff:number;tax:number|null};
export const KIND_LABEL:Record<OutlookKind,string>={reserved:'예약액',confirmed:'확정분',conditional:'조건부',assumed:'가정',estimated:'추정'};
const monthKey=(d:Date)=>d.toISOString().slice(0,7);
const monthsFrom=(day:string,n:number)=>{const d=new Date(day.slice(0,7)+'-01T12:00:00Z');return [...Array(n)].map((_,i)=>{const x=new Date(d);x.setUTCMonth(d.getUTCMonth()+i);return monthKey(x);});};
const LEAGUE_SCALE:Record<string,number>={GLB:16e6,JDL:3.4e6,KDL:1.5e6};
const scaleOf=(t:Team)=>LEAGUE_SCALE[t.league]??.65e6;
/** The month a contract year's last salary is paid: contracts ending in year Y are paid through February of Y+1. */
const lastPaidMonth=(end:number)=>`${end+1}-02`;
const paid=(p:Player)=>p.contract?.status!=='restricted';
const guaranteed=(p:Player)=>!!p.contract?.guaranteed;
export const outlookClub=(g:Game)=>{const id=g.career.clubJob,t=id?g.teams.find(t=>t.id===id):undefined;return t&&t.league!=='NAT'?t:undefined;};
const book=(g:Game,t:Team):CashBook|undefined=>{const b=(g.managerFeatures as {accounts?:CashBook}|undefined)?.accounts;return b&&b.team===t.id?b:undefined;};
const clubFinance=(g:Game,t:Team)=>g.world?.finances?.[t.id];
/** Categories the outlook models line by line; the cash-book estimate leaves them out so nothing is counted twice. */
const ESTIMATED_SKIP=new Set(['sponsor','players','staff','academy','travel','tax','capital','dividend','debt','playerSales','playerPurchases','loans','facilities','legacy','reconciliation','contracts','signing','agents','severance']);

export function cashOutlook(g:Game){
 const t=outlookClub(g);if(!t)return null;
 const months=monthsFrom(g.day,12),lines:OutlookLine[]=[],today=g.day,blank=()=>months.map(()=>0);
 const push=(id:string,label:string,kind:OutlookKind,values:number[])=>{const v=values.map(x=>Math.round(x));const total=v.reduce((a,b)=>a+b,0);if(v.some(x=>x))lines.push({id,label,kind,months:v,total});};
 // The club office books sponsors and staff on the 1st of each month; monthly operations book salaries the same day.
 const officeBooked=(m:string)=>!!g.office?.lastMonth&&g.office.lastMonth>=m,f=clubFinance(g,t),opsBooked=(m:string)=>!!f?.lastMonthly&&f.lastMonthly>=m;
 const sponsors=(g.office?.sponsors||[]).filter(s=>s.status==='active'&&s.end>today);
 push('sponsors','스폰서 계약 수입','confirmed',months.map(m=>officeBooked(m)?0:sponsors.reduce((a,s)=>a+(s.start<=m+'-01'&&s.end>m+'-01'?s.annual/12:0),0)));
 // parent-company sponsor instalments are paid when the season of their year opens
 const parent=blank();for(const x of sponsorSchedule(g)){const i=months.indexOf(`${x.year}-03`);if(i>=0&&x.year>g.year)parent[i]+=x.amount;}
 push('parent','모기업 계열사 스폰서 분할금','confirmed',parent);
 const squad=g.players.filter(p=>p.team===t.id&&paid(p)),signed=blank(),assumed=blank();
 for(const p of squad){const last=lastPaidMonth(p.contractEnd);months.forEach((m,i)=>{if(opsBooked(m)||m>last)return;if(guaranteed(p))signed[i]-=p.salary/12;else assumed[i]-=p.salary/12;});}
 push('wages','선수 연봉(보장 계약)','confirmed',signed);
 push('wages-assumed','선수 연봉(보장 없는 계약, 계약 연도 말까지 유지 가정)','assumed',assumed);
 // Reservations restrict spending now. They never change projected cash flow.
 const held=reservedTotals(g.offerBook,t.id).cash;
 const pending=openOffers(g.offerBook,{club:t.id}).filter(o=>o.status!=='agreed');
 const blocked=blank();blocked[0]=-pending.reduce((n,o)=>n+o.reserve.cash,0);
 push('held','답변 대기 · 역제안','reserved',blocked);
 // MK-03: deals agreed but not yet signed are conditional (they happen only if the user signs before the deadline)
 const agreed=(g.offerBook?.offers||[]).filter(o=>o.club===t.id&&o.status==='agreed'),once=blank(),cond=blank();
 for(const o of agreed){const kind=talkKind(o);if(kind==='fa'){once[0]-=faCost(o.terms.wage,o.terms.years)-o.terms.wage;const last=lastPaidMonth(g.year+o.terms.years-1);months.forEach((m,i)=>{if(!opsBooked(m)&&m<=last)cond[i]-=o.terms.wage/12;});}
  else if(kind==='trade'){const d=packageOf(g,o);once[0]-=d?.cash||0;const delta=(d?.in||[]).reduce((a,id)=>a+(g.players.find(p=>p.id===id)?.salary||0),0)-(d?.out||[]).reduce((a,id)=>a+(g.players.find(p=>p.id===id)?.salary||0),0);months.forEach((m,i)=>{if(!opsBooked(m))cond[i]-=delta/12;});}
  else{const p=g.players.find(p=>p.id===o.target);once[0]-=o.terms.wage*o.terms.years*.04;if(p)months.forEach((m,i)=>{if(opsBooked(m))return;if(m<=lastPaidMonth(p.contractEnd))cond[i]-=(o.terms.wage-p.salary)/12;else if(m<=lastPaidMonth(Math.max(g.year,p.contractEnd)+o.terms.years))cond[i]-=o.terms.wage/12;});}}
 push('agreed-once','합의한 계약의 서명 시 지급(현금·수수료)','conditional',once);
 push('agreed-wages','합의한 계약의 연봉 변화','conditional',cond);
 const staffMonthly=(g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0);
 push('staff','직원 급여','confirmed',months.map(m=>officeBooked(m)?0:-staffMonthly));
 const scale=scaleOf(t),development=f?.development??2;
 push('plan','육성·경기 운영비(현재 경영 계획 유지)','assumed',months.map(m=>opsBooked(m)?0:-(development*scale*.035+scale*.15)));
 // competitive-balance tax: settled before the next season opens from the season's average payroll
 let taxEstimate:number|null=null;
 if(t.league==='GLB'&&!(f&&f.settledYear>=g.year)){taxEstimate=cbtTax(payroll(g,t.id),f?.cbtYears||0,f?.surchargeYears||0).tax;const i=months.indexOf(`${g.year+1}-02`);if(taxEstimate&&i>=0){const v=blank();v[i]=-taxEstimate;push('tax','경쟁균형세(현재 연봉 총액 기준)','estimated',v);}}
 // the club's own record for everything else (closed months only)
 const b=book(g,t),closed=(b?.months||[]).filter(x=>x.month<today.slice(0,7)&&x.month>=(b?.from||'').slice(0,7)).sort((a,c)=>a.month.localeCompare(c.month)).slice(-6);
 if(closed.length){let inc=0,exp=0;for(const x of closed){for(const [k,v] of Object.entries(x.income))if(!ESTIMATED_SKIP.has(k))inc+=v||0;for(const [k,v] of Object.entries(x.expenses))if(!ESTIMATED_SKIP.has(k))exp+=v||0;}
  // the current month counts only its remaining days
  const [y,mo,d]=today.split('-').map(Number),days=new Date(Date.UTC(y,mo,0)).getUTCDate(),share=(i:number)=>i?1:(days-d+1)/days;
  push('estimated-income','기타 운영 수입(최근 장부 평균)','estimated',months.map((_,i)=>inc/closed.length*share(i)));
  push('estimated-costs','기타 운영 비용(최근 장부 평균)','estimated',months.map((_,i)=>-exp/closed.length*share(i)));}
 const sum=(kinds:OutlookKind[])=>months.map((_,i)=>lines.filter(l=>kinds.includes(l.kind)).reduce((a,l)=>a+l.months[i],0));
 const run=(flow:number[])=>{let cash=t.budget;return flow.map(x=>cash+=x);};
 // Without a closed ledger month there is no income estimate; a projection would show only the cost side, so none is given.
 const projected=closed.length?run(sum(['confirmed','conditional','assumed','estimated'])):null;
 return {months,lines,held,available:t.budget-held,balance:t.budget,conditionalEnd:run(sum(['confirmed','conditional'])),confirmedEnd:run(sum(['confirmed'])),projectedEnd:projected,lowest:projected?Math.min(...projected):null,estimatedMonths:closed.length,sandbox:!!g.career.sandbox,taxEstimate};
}
/** Salary commitments by contract year (March to February) for this year and the next two. */
export function contractBurden(g:Game):SeasonBurden[]{
 const t=outlookClub(g);if(!t)return [];
 const now=g.day.slice(0,7),f=clubFinance(g,t),squad=g.players.filter(p=>p.team===t.id&&paid(p)),staffMonthly=(g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0);
 const opsBooked=!!f?.lastMonthly&&f.lastMonthly>=now;
 return [0,1,2].map(k=>{const y=g.year+k,yearMonths=monthsFrom(`${y}-03-01`,12).filter(m=>k||(m>now||m===now&&!opsBooked));
  const live=squad.filter(p=>p.contractEnd>=y),share=yearMonths.length/12;
  const wages=live.filter(guaranteed).reduce((a,p)=>a+p.salary*share,0),assumed=live.filter(p=>!guaranteed(p)).reduce((a,p)=>a+p.salary*share,0);
  const tax=t.league==='GLB'?(k?null:f&&f.settledYear>=g.year?0:cbtTax(payroll(g,t.id),f?.cbtYears||0,f?.surchargeYears||0).tax):null;
  return {season:String(y),players:live.length,wages:Math.round(wages),assumed:Math.round(assumed),staff:k?0:Math.round(staffMonthly*yearMonths.length),tax};});
}
/** MK-03: executed deals — the cash the deal was announced to move against what the club balance moved when it ran. */
export function dealChecks(g:Game){return (g.desk?.checks||[]).slice(-8).reverse();}
/** Forecast against the record: the office lines of the month the office settled last, and player salaries of the last
 * month the club's monthly operations booked, each compared with what the cash book recorded for that month. */
export function lastMonthCheck(g:Game){
 const t=outlookClub(g),b=t&&book(g,t);if(!t||!b)return null;
 const rows:{id:string;label:string;month:string;expected:number;actual:number}[]=[],settled=g.office?.lastMonth,from=b.from.slice(0,7);
 const office=settled&&from<settled?b.months.find(x=>x.month===settled):undefined;
 if(office&&settled){const day=settled+'-01';
  rows.push({id:'sponsor',label:'스폰서 계약 수입',month:settled,expected:Math.round((g.office?.sponsors||[]).filter(s=>(s.status==='active'||s.status==='expired')&&s.start<=day&&s.end>day).reduce((a,s)=>a+s.annual/12,0)),actual:Math.round(office.income.sponsor||0)});
  rows.push({id:'staff',label:'직원 급여',month:settled,expected:Math.round((g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0)),actual:Math.round(office.expenses.staff||0)});}
 const ops=clubFinance(g,t)?.lastMonthly,month=ops&&from<ops?b.months.find(x=>x.month===ops):undefined;
 if(month&&ops)rows.push({id:'players',label:'선수 연봉',month:ops,expected:Math.round(g.players.filter(p=>p.team===t.id&&paid(p)).reduce((a,p)=>a+p.salary,0)/12),actual:Math.round(month.expenses.players||0)});
 return rows.length?{rows}:null;
}
