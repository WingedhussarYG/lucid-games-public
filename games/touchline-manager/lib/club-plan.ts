// Backlog AI-01 — computer-run clubs keep a multi-year squad and finance plan instead of reacting week by week.
// Shared by the five club games; no imports. Copy to <game>/lib/club-plan.ts.
// The game feeds each AI club's roster summary, money and ambition; the plan says which roles to replace this year and
// next (age, contract end, quality against the club's target level), what it may spend (wage room and transfer budget
// that keep the club solvent over `years`), which players to sell (surplus, old, expensive bench) and which to renew.
// AI clubs get no hidden bonus: the plan only orders their choices, the game's own signing checks still apply.

export type PlanPlayer={id:string;role:string;age:number;ability:number;potential:number;wage:number;contractEnd?:string;peakEnd:number;value:number};
/** Money units are the game's own; `income` and `wages` are WEEKLY amounts, `cash` is the balance now. */
export type PlanClub={id:string;level:number;cash:number;income:number;wages:number;
 /** title / contend / mid / survive / develop */
 goal:'title'|'contend'|'mid'|'survive'|'develop';
 roles:Record<string,number>;players:PlanPlayer[]};
export type ClubPlan={club:string;made:string;years:number;goal:PlanClub['goal'];targetLevel:number;
 needs:{role:string;when:0|1|2;why:'age'|'contract'|'quality'|'depth';priority:number}[];
 sell:string[];renew:string[];wageRoom:number;transferBudget:number;minAge:number;maxAge:number};
export const GOAL_LABEL:Record<PlanClub['goal'],string>={title:'우승 도전',contend:'상위권',mid:'중위권 안정',survive:'잔류',develop:'유망주 육성'};
export const WHY_LABEL:Record<ClubPlan['needs'][number]['why'],string>={age:'노쇠화 대비',contract:'계약 만료 대비',quality:'전력 보강',depth:'선수층 보강'};
const yearOf=(d:string)=>Number(d.slice(0,4));

/** Build (or rebuild) a plan. `today` ISO day; `seasonYear` = the year the current season ends in. */
export function makePlan(c:PlanClub,today:string,seasonYear:number,years=3):ClubPlan{
 const goal=c.goal,lift=goal==='title'?6:goal==='contend'?3:goal==='develop'?-2:0,targetLevel=c.level+lift;
 const needs:ClubPlan['needs']=[];
 for(const [role,target] of Object.entries(c.roles)){
  const pool=c.players.filter(p=>p.role===role).sort((a,b)=>b.ability-a.ability);
  const starters=pool.slice(0,Math.max(1,Math.round(target/2)));
  if(pool.length<target)needs.push({role,when:0,why:'depth',priority:(target-pool.length)*2});
  for(const [when,yr] of [[0,seasonYear],[1,seasonYear+1],[2,seasonYear+2]] as [0|1|2,number][]){
   const ageing=starters.filter(p=>p.age+when>p.peakEnd+1).length,leaving=starters.filter(p=>p.contractEnd&&yearOf(p.contractEnd)<=yr).length;
   if(ageing)needs.push({role,when,why:'age',priority:ageing*(3-when)});
   if(leaving)needs.push({role,when,why:'contract',priority:leaving*(3-when)});
  }
  const weakest=starters.length?Math.min(...starters.map(p=>p.ability)):0;
  if(weakest<targetLevel-4)needs.push({role,when:0,why:'quality',priority:Math.min(6,(targetLevel-weakest)/3)*(goal==='develop'?.5:1)});
 }
 // Money: keep wages under ~70% of income (55% for 'survive'), and never plan a transfer spend that leaves less than
 // three months of wages in cash.
 // A club can always replace one average wage (a departure frees it), even when it should not grow its wage bill.
 const share=goal==='survive'?.55:goal==='title'?.8:.7,wageRoom=Math.max(0,c.income*share-c.wages,c.players.length?c.wages/c.players.length:0);
 // Up to 80% of what is left after the wage reserve may go on fees this season (the rest carries into the plan).
 const transferBudget=Math.max(0,c.cash-c.wages*13/52*(goal==='survive'?1.5:1))*(years>1?.8:1);
 const renew:string[]=[],sell:string[]=[];
 for(const p of c.players){
  const end=p.contractEnd?yearOf(p.contractEnd):Infinity,useful=p.age<=p.peakEnd+1&&p.ability>=targetLevel-6;
  if(end<=seasonYear+1&&useful)renew.push(p.id);
  const surplus=c.players.filter(x=>x.role===p.role&&x.ability>p.ability).length>=(c.roles[p.role]||0);
  if((surplus&&p.wage>wageRoom/6)||(p.age>p.peakEnd+3&&p.ability<targetLevel-2))sell.push(p.id);
 }
 const minAge=goal==='develop'?17:goal==='title'?22:19,maxAge=goal==='develop'?24:goal==='title'?31:30;
 // One line per role and reason: the earliest season it bites, with the summed priority.
 const merged=new Map<string,ClubPlan['needs'][number]>();for(const n of needs){const k=n.role+'|'+n.why,m=merged.get(k);if(!m)merged.set(k,{...n});else{m.priority+=n.priority;m.when=Math.min(m.when,n.when) as 0|1|2;}}
 return {club:c.id,made:today,years,goal,targetLevel,needs:[...merged.values()].sort((a,b)=>b.priority-a.priority||a.when-b.when).slice(0,8),sell:sell.slice(0,4),renew:renew.slice(0,6),wageRoom:Math.round(wageRoom),transferBudget:Math.round(transferBudget),minAge,maxAge};
}
/** Score a candidate for an AI club against its plan (higher is better; -Infinity = does not fit the plan). */
export function planFit(plan:ClubPlan,p:{role:string;age:number;ability:number;potential:number;wage:number;fee:number}){
 const need=plan.needs.find(n=>n.role===p.role);if(!need)return -Infinity;
 if(p.wage>plan.wageRoom)return -Infinity;
 if(p.fee>plan.transferBudget)return -Infinity;
 // Age band is soft: up to 3 years outside costs 2 points a year, beyond that the player does not fit the plan.
 const ageOff=Math.max(0,plan.minAge-p.age,p.age-plan.maxAge);if(ageOff>3)return -Infinity;
 const quality=need.why==='quality'?p.ability-plan.targetLevel:Math.min(p.ability,p.potential)-plan.targetLevel+ (need.when>0?(p.potential-p.ability)*.5:0);
 if(quality<-8)return -Infinity;
 return need.priority*2+quality-ageOff*2-(p.fee/Math.max(1,plan.transferBudget))*3;
}
/** Plans are rebuilt once per season (or when stale); this decides when. */
export const planStale=(plan:ClubPlan|undefined,today:string)=>!plan||(Date.parse(today)-Date.parse(plan.made))/86400000>=180;
