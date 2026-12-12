// Backlog AI-01 (football adapter of the shared club-plan module): every computer-run club keeps a three-season
// squad and money plan, rebuilt once a season. The weekly AI market (ai-market.ts) buys for the plan's first need,
// ranks candidates with planFit, and pays the same asking price the user pays (market-value.ts). No hidden bonus.
// AI clubs have no full income model: weekly income is taken as the current wage bill / 0.65 plus the yearly allotment
// the market already gives (/52), i.e. a club is assumed to be sustainable at its present wages.
import {makePlan,planFit,planStale,GOAL_LABEL,WHY_LABEL,type ClubPlan,type PlanClub} from './club-plan';
import {primeEnd,playingClub} from './football-career-market';
import {role,reputation,type Game,type Player,type Team} from './game';
export {planFit,GOAL_LABEL,WHY_LABEL};
export type {ClubPlan};
export const ROLE_TARGETS:Record<string,number>={GK:3,DF:8,MF:8,FW:6};
const allotment=(t:Team)=>Math.max(1e6,(reputation(t)-38)**2*18000);
function goalFor(t:Team,clubs:Team[],players:Player[]):PlanClub['goal']{
 const league=clubs.filter(x=>x.league===t.league).sort((a,b)=>reputation(b)-reputation(a)||a.id.localeCompare(b.id)),rank=league.findIndex(x=>x.id===t.id),n=Math.max(1,league.length);
 const ages=players.map(p=>p.age),avg=ages.length?ages.reduce((a,b)=>a+b,0)/ages.length:26;
 if(rank<2)return 'title';if(rank<n/4)return 'contend';if(rank>=n*.75)return 'survive';return avg<24?'develop':'mid';
}
export function buildPlan(g:Game,t:Team,cash:number,clubs:Team[],byClub:Map<string,Player[]>):ClubPlan{
 const players=byClub.get(t.id)||[],contracts=new Map((g.finance?.contracts||[]).filter(c=>c.club===t.id).map(c=>[c.player,c.end]));
 const wages=players.reduce((a,p)=>a+p.wage,0);
 const year=Number(g.day.slice(0,4)),seasonYear=Number(g.day.slice(5,7))>=7?year+1:year;
 // `cash` here is the market budget the AI already spends from, plus the wage reserve makePlan keeps back.
 return makePlan({id:t.id,level:reputation(t),cash:cash+wages*13/52*1.5,income:wages/.65+allotment(t)/52,wages,goal:goalFor(t,clubs,players),roles:ROLE_TARGETS,
  players:players.map(p=>({id:p.id,role:role(p.pos),age:p.age,ability:p.rating,potential:p.potential,wage:p.wage,contractEnd:contracts.get(p.id),peakEnd:primeEnd(p),value:p.value}))},g.day,seasonYear);
}
/** Plans for every playing AI club, rebuilt when missing or older than half a year. */
export function ensurePlans(g:Game,budgets:Record<string,number>):Record<string,ClubPlan>{
 const clubs=g.teams.filter(t=>t.id!==g.teamId&&playingClub(t)),old=g.clubPlans||{};
 if(clubs.every(t=>!planStale(old[t.id],g.day)))return old;
 const byClub=new Map<string,Player[]>();for(const p of g.players){const l=byClub.get(p.teamId);if(l)l.push(p);else byClub.set(p.teamId,[p]);}
 const out:Record<string,ClubPlan>={};
 for(const t of clubs)out[t.id]=planStale(old[t.id],g.day)?buildPlan(g,t,budgets[t.id]||0,clubs,byClub):old[t.id];
 return out;
}
