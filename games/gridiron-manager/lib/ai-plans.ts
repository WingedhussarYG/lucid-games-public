// Backlog AI-01 (football adapter of the shared club-plan module): every computer-run AGL club keeps a three-season
// roster and cap plan, rebuilt twice a year. The plan orders what the club does with the same tools the user has:
// trade targets (planFit ranks them; the price is the MK-04 trade price the user also pays), which players to offer
// (the plan's sell list first) and which expiring contracts to extend before the new league year (under the cap and
// with the signing bonus paid from the club's cash, like a user extension). No hidden ability or money bonus.
// Money: football clubs live under the salary cap, so the plan's weekly "income" is the cap / 52 (scaled so the
// 'title' share reaches the full cap) and "wages" are the current cap charges / 52; cash is the club's operating budget.
import {makePlan,planFit,planStale,GOAL_LABEL,WHY_LABEL,type ClubPlan,type PlanClub} from './club-plan';
import type {Game,Player,Team} from './football-types';
import {news,teamOf} from './football-common';
import {capBreakdown,capLimit,capUsed,capYear} from './football-cap';
import {PEAK,ROSTER_SHARE,marketSalary} from './football-roles';
import {tradePrice} from './trade-value';
export {planFit,GOAL_LABEL,WHY_LABEL};
export type {ClubPlan};

const aiClubs=(g:Game)=>g.teams.filter(t=>t.league==='AGL'&&!(g.career.mode==='manager'&&t.id===g.career.job));
function goalFor(g:Game,t:Team,roster:Player[]):PlanClub['goal']{
 const league=g.teams.filter(x=>x.league==='AGL').sort((a,b)=>b.strength-a.strength||a.id.localeCompare(b.id)),rank=league.findIndex(x=>x.id===t.id),n=league.length;
 const age=roster.length?roster.reduce((a,p)=>a+p.age,0)/roster.length:26;
 if(rank<2)return 'title';if(rank<n/4)return 'contend';if(rank>=n*.75)return age<26.5?'develop':'survive';return 'mid';
}
export function buildPlan(g:Game,t:Team):ClubPlan{
 const roster=g.players.filter(p=>p.team===t.id),cap=capLimit(g,t.id);
 return makePlan({id:t.id,level:t.strength,cash:Math.max(0,t.budget),income:cap/52/.8,wages:capUsed(g,t.id)/52,goal:goalFor(g,t,roster),roles:ROSTER_SHARE,
  players:roster.map(p=>({id:p.id,role:p.pos,age:p.age,ability:p.rating,potential:p.potential,wage:p.salary/52,contractEnd:`${p.contractEnd+1}-03-10`,peakEnd:PEAK[p.pos][1],value:tradePrice(g,p).value}))},g.day,g.year+1);
}
/** Plans for every computer-run AGL club, rebuilt when missing or half a year old. */
export function ensurePlans(g:Game):Record<string,ClubPlan>{
 const old=g.clubPlans||{},clubs=aiClubs(g);
 if(clubs.every(t=>!planStale(old[t.id],g.day))&&Object.keys(old).length===clubs.length)return old;
 const out:Record<string,ClubPlan>={};for(const t of clubs)out[t.id]=planStale(old[t.id],g.day)?buildPlan(g,t):old[t.id];
 g.clubPlans=out;return out;
}
/** Plan score of a trade target for `club` (no fee in football trades; the wage is his salary per week). */
export const targetFit=(plan:ClubPlan,p:Player)=>planFit(plan,{role:p.pos,age:p.age,ability:p.rating,potential:p.potential,wage:p.salary/52,fee:0});
/**
 * Before the new league year (from 1 March) each computer-run club extends the expiring players its plan wants to keep:
 * market salary for his rating, two or three years, a 30% signing bonus from the club's cash, under next year's cap.
 * Runs once per club and year; deterministic.
 */
export function aiExtensions(g:Game){
 const y=Number(g.day.slice(0,4));if(g.day<`${y}-03-01`||g.day>=`${y}-03-11`||capYear(g)>=y)return;
 const done=g.aiRenewed||0;if(done>=y)return;g.aiRenewed=y;
 const plans=ensurePlans(g);let total=0;
 for(const t of aiClubs(g)){
  const plan=plans[t.id];if(!plan)continue;const keep=new Set(plan.renew);
  const expiring=g.players.filter(p=>p.team===t.id&&p.contractEnd<y&&keep.has(p.id)).sort((a,b)=>b.rating-a.rating);
  for(const p of expiring){
   const salary=Math.max(p.salary,marketSalary(p.rating)),years=p.age<=28?3:2,bonus=Math.round(salary*.3);
   const after={...p,salary,bonus:p.bonus+bonus,bonusAnnual:(p.bonus+bonus)/Math.min(5,years+1),contractEnd:p.contractEnd+years};
   if(capBreakdown(g,t.id,[p.id],[after]).total>capLimit(g,t.id)||t.budget<bonus)continue;
   Object.assign(p,{salary,bonus:after.bonus,bonusAnnual:after.bonusAnnual,contractEnd:after.contractEnd,guarantee:salary*.5});t.budget-=bonus;total++;
  }
 }
 if(total)news(g,`AGL 계약 연장 · AI 구단 ${total}명 (다년 선수단 계획)`);
}
/** Short summary of one club's plan for the market screen. */
export function planSummary(g:Game,club:string){const p=g.clubPlans?.[club];if(!p)return;return {goal:GOAL_LABEL[p.goal],needs:p.needs.slice(0,4).map(n=>({role:n.role,why:WHY_LABEL[n.why],when:n.when})),team:teamOf(g,club).short,made:p.made};}
