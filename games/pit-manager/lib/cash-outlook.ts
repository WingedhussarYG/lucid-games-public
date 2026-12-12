// Backlog CM-07 / MK-03 for Pit Manager: 12-month cash outlook and 3-season contract burden from the save as it is now.
// Every line says what kind of number it is; nothing that has not been signed is booked as certain:
// - 확정분 (confirmed): driver salaries under contract (paid weekly on Mondays until the contract's last season ends, and
//   next-season contracts already agreed), office staff salaries (monthly), active sponsor contracts (monthly), active
//   partnerships (daily cost / support / revenue until they end), research staff and factory running costs this season
//   while the cost cap has room (they stop at the cap, as the weekly settlement does), parent-company sponsor instalments.
// - 가정 (assumed): research staff and factory costs in a season that has not started (current head count).
// - 추정 (estimated): other income and costs, averaged from the team's own cash book (up to 6 closed months).
// - 예약 (reserved, MK-01/03): cash held by open driver/staff offers until they are signed or closed. It is shown apart:
//   the confirmed balance does not include it; a second balance line subtracts it. Wages of open offers appear only in
//   the 3-season table as conditional (they become confirmed when the contract is signed).
// Sponsor offers, unsigned drivers, prize money of races not yet run and future development orders are not counted.
import {openOffers} from './offer-ledger';
import type {Game} from './types';
import type {CashBook} from './accounting';
import {teamOf} from './common';
import {CAP} from './data';

export type OutlookKind='confirmed'|'conditional'|'reserved'|'assumed'|'estimated';
export type OutlookLine={id:string;label:string;kind:OutlookKind;months:number[];total:number};
export type SeasonBurden={season:string;drivers:number;driverWages:number;conditionalWages:number;staff:number;research:number;partnerships:number;parentIncome:number};
export const KIND_LABEL:Record<OutlookKind,string>={confirmed:'확정분',conditional:'조건부',reserved:'예약',assumed:'가정',estimated:'추정'};
const RESEARCHER_YEAR=135000,FACTORY_YEAR=12e6;
const day0=(s:string)=>Date.parse(s+'T12:00:00Z');
const iso=(t:number)=>new Date(t).toISOString().slice(0,10);
const monthsFrom=(day:string,n:number)=>{const d=new Date(day.slice(0,7)+'-01T12:00:00Z');return [...Array(n)].map((_,i)=>{const x=new Date(d);x.setUTCMonth(d.getUTCMonth()+i);return x.toISOString().slice(0,7);});};
const monthEnd=(m:string)=>{const [y,mo]=m.split('-').map(Number);return new Date(Date.UTC(y,mo,0)).toISOString().slice(0,10);};
/** Days after `today` up to the end of the 12th month, each with its month index. */
function days(today:string,months:string[]){const out:{day:string;i:number;monday:boolean}[]=[];const end=day0(monthEnd(months.at(-1)!));for(let t=day0(today)+86400000;t<=end;t+=86400000){const day=iso(t);out.push({day,i:months.indexOf(day.slice(0,7)),monday:new Date(t).getUTCDay()===1});}return out;}
const book=(g:Game):CashBook|undefined=>{const b=(g.managerFeatures as {accounts?:CashBook}|undefined)?.accounts;return b&&b.team===g.teamId?b:undefined;};
const ESTIMATED_SKIP=new Set(['sponsor','players','staff','research','maintenance','affiliate','manufacturing','capital','dividend','debt','playerSales','playerPurchases','loans','facilities','legacy','reconciliation','contracts','signing','agents','severance']);
/** Annual salary a driver of this team is owed for season `y` (current contract, or an agreed next contract). */
function salaryIn(g:Game,d:Game['drivers'][number],y:number){const t=g.teamId;if(d.nextContract?.team===t&&d.nextContract.start<=y&&d.nextContract.end>=y)return d.salary&&d.team===t&&d.contractEnd>=y?d.salary:d.nextContract.salary;return d.team===t&&!d.retiredYear&&d.contractEnd>=y?d.salary:0;}

export function cashOutlook(g:Game){
 const t=teamOf(g),months=monthsFrom(g.day,12),today=g.day,lines:OutlookLine[]=[],blank=()=>months.map(()=>0),cal=days(today,months);
 const push=(id:string,label:string,kind:OutlookKind,values:number[])=>{const v=values.map(x=>Math.round(x));const total=v.reduce((a,b)=>a+b,0);if(v.some(x=>x))lines.push({id,label,kind,months:v,total});};
 const booked=(m:string)=>!!g.office?.lastMonth&&g.office.lastMonth>=m;
 // drivers: weekly on Mondays
 const drivers=g.drivers.filter(d=>(d.team===t.id&&!d.retiredYear)||d.nextContract?.team===t.id),wages=blank();
 for(const x of cal)if(x.monday){const y=Number(x.day.slice(0,4));for(const d of drivers)wages[x.i]-=salaryIn(g,d,y)/52;}
 push('drivers','드라이버 급여(계약 기록)','confirmed',wages);
 // research staff and factory: weekly, inside the cost cap; the cap resets with each season
 const firm=blank(),assumed=blank();let capLeft=Math.max(0,CAP-t.capSpent);
 for(const x of cal)if(x.monday){const cost=(t.hiredResearch*RESEARCHER_YEAR+FACTORY_YEAR)/52;if(Number(x.day.slice(0,4))===g.year){const paid=Math.min(cost,capLeft);capLeft-=paid;firm[x.i]-=paid;}else assumed[x.i]-=cost;}
 push('factory','연구진 급여·공장 운영비(이번 시즌, 비용 상한 안)','confirmed',firm);
 push('factory-next','연구진 급여·공장 운영비(다음 시즌, 현재 인원 기준)','assumed',assumed);
 // office: staff salaries and sponsor income on the 1st of each month
 const staffMonthly=(g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0);
 push('staff','직원 급여','confirmed',months.map(m=>booked(m)?0:-staffMonthly));
 const sponsors=(g.office?.sponsors||[]).filter(s=>s.status==='active'&&s.end>today);
 push('sponsors','스폰서 계약 수입','confirmed',months.map(m=>booked(m)?0:sponsors.reduce((a,s)=>a+(s.start<=m+'-01'&&s.end>m+'-01'?s.annual/12:0),0)));
 // partnerships: daily while active
 const pCost=blank(),pIn=blank();
 for(const p of (g.business?.contracts||[]).filter(p=>p.status==='active'))for(const x of cal)if(p.start<=x.day&&p.end>=x.day){pCost[x.i]-=p.annualCost/365;pIn[x.i]+=(p.annualSupport+p.annualRevenue)/365;}
 push('partner-cost','제휴 운영비','confirmed',pCost);
 push('partner-income','제휴 지원금·사업 수입','confirmed',pIn);
 // parent-company sponsor instalments: next one when the new season opens
 const parent=blank(),opening=`${g.year+1}-02`,pi=months.indexOf(opening);
 if(pi>=0)for(const s of g.parentSupport?.sponsors||[])parent[pi]+=s.remaining[0]||0;
 push('parent','모기업 계열사 스폰서 분할금(새 시즌 시작 시)','confirmed',parent);
 // everything else from the team's own record (closed months only)
 const b=book(g),closed=(b?.months||[]).filter(x=>x.month<today.slice(0,7)).slice(-6);
 if(closed.length){let inc=0,exp=0;for(const x of closed){for(const [k,v] of Object.entries(x.income))if(!ESTIMATED_SKIP.has(k))inc+=v||0;for(const [k,v] of Object.entries(x.expenses))if(!ESTIMATED_SKIP.has(k))exp+=v||0;}
  const share=(m:string,i:number)=>i?1:(day0(monthEnd(m))-day0(today))/86400000/Number(monthEnd(m).slice(8));
  push('estimated-income','기타 수입(최근 장부 평균: 배분금·상금·상업)','estimated',months.map((m,i)=>inc/closed.length*share(m,i)));
  push('estimated-costs','기타 비용(최근 장부 평균: 정비·이동·마케팅)','estimated',months.map((m,i)=>-exp/closed.length*share(m,i)));}
 // open offers: cash due at signing, held now (month 0)
 const held=openOffers(g.offers,{club:t.id}).reduce((a,o)=>a+o.reserve.cash,0);push('reserved','진행 중인 계약 제안 예약(서명 시 지급)','reserved',months.map((_,i)=>i?0:-held));
 const sum=(kinds:OutlookKind[])=>months.map((_,i)=>lines.filter(l=>kinds.includes(l.kind)).reduce((a,l)=>a+l.months[i],0));
 const run=(flow:number[])=>{let cash=t.budget;return flow.map(x=>cash+=x);};
 // Without a closed ledger month there is no income estimate; a projection would show only the cost side, so none is given.
 const projected=closed.length?run(sum(['confirmed','conditional','assumed','estimated'])):null;
 return {months,lines,balance:t.budget,reserved:held,confirmedEnd:run(sum(['confirmed'])),reservedEnd:held?run(sum(['confirmed','reserved'])):null,projectedEnd:projected,lowest:projected?Math.min(...projected):null,estimatedMonths:closed.length,sandbox:!!g.career.sandbox};
}
/** Commitments for this season and the next two (calendar-year seasons). */
export function contractBurden(g:Game):SeasonBurden[]{
 const t=teamOf(g),drivers=g.drivers.filter(d=>(d.team===t.id&&!d.retiredYear)||d.nextContract?.team===t.id),staffYear=(g.office?.staff||[]).reduce((a,s)=>a+s.salary,0);
 return [0,1,2].map(k=>{const y=g.year+k,from=k?`${y}-01-01`:g.day,share=Math.max(0,(day0(`${y}-12-31`)-day0(from))/86400000+1)/365;
  const owed=drivers.map(d=>salaryIn(g,d,y)).filter(x=>x>0);
  const partnerships=(g.business?.contracts||[]).filter(p=>p.status==='active').reduce((a,p)=>{const a0=[p.start,from].sort()[1],b0=[p.end,`${y}-12-31`].sort()[0];return a+(b0<a0?0:p.annualCost*((day0(b0)-day0(a0))/86400000+1)/365);},0);
  const conditional=openOffers(g.offers,{club:t.id}).filter(o=>!o.target.startsWith('staff:')).reduce((a,o)=>{const first=o.terms.extra?.next?(o.terms.extra.season??g.year)+1:(o.terms.extra?.season??g.year),last=first+o.terms.years-1;return a+(y>=first&&y<=last?o.terms.wage*share:0);},0);
  const parentIncome=k===0?0:(g.parentSupport?.sponsors||[]).reduce((a,s)=>a+(s.remaining[k-1]||0),0);
  return {season:String(y),drivers:owed.length,driverWages:Math.round(owed.reduce((a,b)=>a+b,0)*share),conditionalWages:Math.round(conditional),staff:Math.round(staffYear*share),research:Math.round((t.hiredResearch*RESEARCHER_YEAR+FACTORY_YEAR)*share),partnerships:Math.round(partnerships),parentIncome:Math.round(parentIncome)};});
}
/** Forecast against the record: last settled office month (sponsors, staff) and driver wages of the last full month. */
export function lastMonthCheck(g:Game){
 const b=book(g);if(!b)return null;const d=new Date(g.day.slice(0,7)+'-01T12:00:00Z');d.setUTCMonth(d.getUTCMonth()-1);const prev=d.toISOString().slice(0,7),settled=g.office?.lastMonth;
 const rows:{id:string;label:string;month:string;expected:number;actual:number}[]=[];
 const office=settled&&b.from.slice(0,7)<settled?b.months.find(x=>x.month===settled):undefined;
 if(office&&settled){const day=settled+'-01';
  rows.push({id:'sponsor',label:'스폰서 계약 수입',month:settled,expected:Math.round((g.office?.sponsors||[]).filter(s=>(s.status==='active'||s.status==='expired')&&s.start<=day&&s.end>day).reduce((a,s)=>a+s.annual/12,0)),actual:Math.round(office.income.sponsor||0)});
  rows.push({id:'staff',label:'직원 급여',month:settled,expected:Math.round((g.office?.staff||[]).reduce((a,s)=>a+s.salary/12,0)),actual:Math.round(office.expenses.staff||0)});}
 const past=b.from.slice(0,7)<prev?b.months.find(x=>x.month===prev):undefined;
 if(past){let mondays=0;for(let t=day0(prev+'-01');t<=day0(monthEnd(prev));t+=86400000)if(new Date(t).getUTCDay()===1)mondays++;
  rows.push({id:'drivers',label:'드라이버 급여',month:prev,expected:Math.round(g.drivers.filter(x=>x.team===g.teamId&&!x.retiredYear).reduce((a,x)=>a+x.salary,0)/52*mondays),actual:Math.round(past.expenses.players||0)});}
 return rows.length?{rows}:null;
}
/** MK-03: after signing, what the offer reserved against what the signing actually took from the budget (this season). */
export function offerReconciliation(g:Game){
 return (g.offers?.offers||[]).filter(o=>o.club===g.teamId&&o.status==='completed').map(o=>{const e=o.history.find(h=>h.event==='completed'),paid=Number(/paid:(\d+)/.exec(e?.note||'')?.[1]??NaN);return {id:o.id,target:o.target,day:e?.day||'',expected:o.reserve.cash,actual:paid};}).filter(r=>Number.isFinite(r.actual)&&r.day.startsWith(String(g.year))).slice(0,8);
}
