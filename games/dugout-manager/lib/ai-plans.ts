import {feeFor,onSigned} from './fa-rights';
// Backlog AI-01 (baseball adapter of the shared club-plan module): every computer-run club keeps a three-season
// roster and money plan, rebuilt every half season: needs by role group (ageing regulars, contracts running out,
// quality below the club's target, thin depth), wage room, a trade-cash budget, players to sell and to renew, and an
// age band. The weekly AI market (ai-market.ts) uses it to pick sellers, targets and buyers; AI clubs renew the
// plan's players before contracts run out and sign free agents for their first needs during the year. They pay the
// same prices and asks the user pays (player-market-value / fa-offers) and pass the same registration, payroll-budget
// and competitive-balance-tax checks. No hidden ability bonus.
import {makePlan,planFit,planStale,GOAL_LABEL,WHY_LABEL,type ClubPlan,type PlanClub} from './club-plan';
import type {Game,Player,Team} from './baseball-types';
import {overall,money} from './rules';
import {finance} from './world';
import {payroll,cbtTax} from './finances';
import {canParticipate,configureSignedContract} from './contracts';
import {recordCash} from './accounting';
import {logTransaction} from './world';
import {desk} from './club-desk';
import {groupOf,GROUP_TARGET,peakEnd,baseValue,extensionAsk,type RoleGroup} from './player-market-value';
import {faAsk} from './fa-offers';
export {planFit,GOAL_LABEL,WHY_LABEL};
export type {ClubPlan};
const top=(g:Game,team:string)=>g.players.filter(p=>p.team===team&&p.contract?.status!=='restricted').sort((a,b)=>overall(b)-overall(a)||a.id.localeCompare(b.id));
export const aiClubs=(g:Game)=>g.teams.filter(t=>t.league!=='NAT'&&(g.career.mode==='owner'||t.id!==g.career.clubJob));
function goalFor(g:Game,t:Team,level:number,levels:Map<string,number>):PlanClub['goal']{
 const f=finance(g,t),rank=[...levels.entries()].filter(([id])=>g.teams.find(x=>x.id===id)?.league===t.league).sort((a,b)=>b[1]-a[1]).findIndex(([id])=>id===t.id);
 if(t.budget<payroll(g,t.id)*.15)return 'survive';if(f.approach==='rebuild')return 'develop';
 if(f.approach==='contend')return rank<3?'title':'contend';return level>0&&rank<2?'contend':'mid';
}
const levelOf=(g:Game,team:string)=>{const ps=top(g,team).slice(0,26);return ps.length?ps.reduce((a,p)=>a+overall(p),0)/ps.length:50;};
export function buildPlan(g:Game,t:Team,levels:Map<string,number>):ClubPlan{
 const ps=top(g,t.id).slice(0,30),f=finance(g,t),wages=payroll(g,t.id)/52,level=levels.get(t.id)||50;
 return makePlan({id:t.id,level,cash:t.budget,income:f.payrollBudget/52/.7,wages,goal:goalFor(g,t,level,levels),roles:GROUP_TARGET,
  players:ps.map(p=>({id:p.id,role:groupOf(p.pos),age:p.age,ability:overall(p),potential:Math.round(p.potential),wage:p.salary/52,contractEnd:`${p.contractEnd+1}-02-28`,peakEnd:peakEnd(p),value:baseValue(p)}))},g.day,g.year);
}
/** Plans of every AI club, rebuilt when missing or older than half a year. */
export function ensurePlans(g:Game):Record<string,ClubPlan>{
 const clubs=aiClubs(g),d=desk(g),old=d.plans||{};
 if(clubs.every(t=>!planStale(old[t.id],g.day))&&Object.keys(old).length===clubs.length)return old;
 const levels=new Map(g.teams.filter(t=>t.league!=='NAT').map(t=>[t.id,levelOf(g,t.id)]));
 const out:Record<string,ClubPlan>={};for(const t of clubs)out[t.id]=planStale(old[t.id],g.day)?buildPlan(g,t,levels):old[t.id];
 d.plans=out;return out;
}
export const planOf=(g:Game,team:string)=>g.desk?.plans?.[team];
/** Plan score of a player for an AI club (wage weekly, `fee` = cash the club would pay). */
export function fitFor(plan:ClubPlan|undefined,p:Player,fee:number){if(!plan)return -Infinity;return planFit(plan,{role:groupOf(p.pos),age:p.age,ability:overall(p),potential:Math.round(p.potential),wage:p.salary/52,fee});}
const roomFor=(g:Game,t:Team,extra:number)=>{const f=finance(g,t),now=payroll(g,t.id);return now+extra<=f.payrollBudget&&(t.league!=='GLB'||t.budget-cbtTax(now+extra,f.cbtYears,f.surchargeYears).tax>=-20e6);};
/** Before contracts run out (season rollover): AI clubs re-sign the players their plan keeps, at the ask a user pays. */
export function aiRenewals(g:Game){
 const plans=ensurePlans(g);let n=0;
 for(const t of aiClubs(g)){const plan=plans[t.id];if(!plan)continue;
  for(const id of plan.renew){const p=g.players.find(p=>p.id===id&&p.team===t.id);if(!p||p.contractEnd>g.year||p.internationalOnly||!canParticipate(p)||p.contract?.status==='restricted')continue;
   const years=p.age<29?3:p.age<32?2:1,salary=extensionAsk(g,p,years),fee=salary*years*.04;
   if(t.budget<fee||!roomFor(g,t,salary-p.salary))continue;
   t.budget-=fee;recordCash(g,-fee,'agents',p.name,true,t.id);p.salary=salary;p.contractAav=salary;p.contractEnd=g.year+years;n++;}}
 return n;
}
/** Weekly during the year: an AI club with an open need and roster room signs the free agent that fits its plan best,
 * at the free agent's asking salary (the same ask the user's offer is answered against). */
export function aiPlanSignings(g:Game){
 const plans=ensurePlans(g),fas=g.players.filter(p=>p.team==='FA'&&canParticipate(p)&&!p.internationalOnly&&p.injuryUntil<=g.day);if(!fas.length)return 0;
 const userTargets=new Set((g.offerBook?.offers||[]).filter(o=>o.seller==='FA'&&o.status==='agreed').map(o=>o.target));let n=0;
 for(const t of aiClubs(g)){const plan=plans[t.id];if(!plan||!plan.needs.some(x=>x.when===0))continue;
  const count=g.players.filter(p=>p.team===t.id).length;if(count>=(t.league==='GLB'?62:58))continue;
  const best=fas.filter(p=>p.team==='FA'&&!userTargets.has(p.id)&&(p.nation===t.nation||t.league==='GLB'||p.salary<300000)).map(p=>({p,s:fitFor(plan,{...p,salary:faAsk(p)},0)})).filter(x=>Number.isFinite(x.s)&&x.s>0).sort((a,b)=>b.s-a.s)[0];
  if(!best)continue;const p=best.p,salary=faAsk(p),years=p.age<30?2:1,cost=salary+salary*years*.04;
  if(t.budget<cost+feeFor(g,p.id,t)||!roomFor(g,t,salary))continue;
  try{configureSignedContract(g,p,t,t.league==='GLB'?'minor':'standard');}catch{continue;}
  onSigned(g,p,t);t.budget-=cost;recordCash(g,-salary,'players',p.name,true,t.id);recordCash(g,-(cost-salary),'agents',p.name,true,t.id);
  p.team=t.id;p.salary=salary;p.contractAav=salary;p.contractEnd=g.year+years-1+(g.day.slice(5)>='11-01'?1:0);p.level=t.league==='GLB'?'AAA':'reserve';p.returnDate='';
  logTransaction(g,{kind:'fa',from:'FA',to:t.id,players:[p.id],names:[p.name],cash:salary,ai:true});
  const need=plan.needs.find(x=>x.role===groupOf(p.pos));if(need&&need.why==='depth')need.priority=Math.max(0,need.priority-2);
  n++;}
 return n;
}
export function planSummary(g:Game,team:string){const p=planOf(g,team);if(!p)return null;return {goal:GOAL_LABEL[p.goal],needs:p.needs.slice(0,4).map(x=>({role:x.role as RoleGroup,why:WHY_LABEL[x.why],when:x.when})),budget:money(p.transferBudget),wageRoom:money(p.wageRoom*52),made:p.made};}
