// Backlog AI-01 (multi-year squad and finance plans of the computer-run clubs), e-Champion adapter of club-plan.
// Every AI club keeps its own cash: a yearly income fixed when the plan starts (its payroll then, plus 15%), minus the
// wages it pays each week, plus or minus transfer fees. Its plan (rebuilt whenever it acts, from the save alone) sets
// a goal from its strength in its league, the roles to replace this season and the next two (age past the esports
// peak, contract end, quality below its target level, depth), the wage room and the transfer budget that keep it
// solvent, and which players to renew or let go. In the registration windows (the same windows the user signs in)
// each club acts on its first need: it signs the best free agent or the best player another AI club can spare
// (paying that club's asking fee, the same price function the user pays), within its budget and age band. Expiring
// contracts are renewed or released by the plan. No hidden bonus: the plan only orders choices, and the user's
// players and players the user is negotiating with are never touched.
import {makePlan,planFit,GOAL_LABEL,WHY_LABEL,type ClubPlan,type PlanClub} from './club-plan';
import {CLUBS,club} from './catalog';
import {ROLES} from './heroes';
import {askingFee,contractCost} from './market-value';
import {devAge,potentialOf} from './player-growth';
import {rememberDepartingClub} from './player-event-facts';
import type {GameState,Player,Role} from './types';

export {GOAL_LABEL,WHY_LABEL};
export const PEAK=25,MAX_SQUAD=9,MIN_SQUAD=5;
export type AiMove={deal?:string;y:number;d:number;id:string;handle:string;from:string;to:string;fee:number;kind:'sign'|'release'|'renew'};
export type AiClubs={v:1;cash:Record<string,number>;income:Record<string,number>;moves:AiMove[]};
export const MOVE_LABEL:Record<AiMove['kind'],string>={sign:'영입',release:'방출',renew:'재계약'};
const dateOf=(s:Pick<GameState,'year'|'day'>,day=s.day)=>new Date(Date.UTC(s.year,0,1+day)).toISOString().slice(0,10);
export const windowOpen=(day:number)=>day<13||day>=320||(day>=82&&day<92)||(day>=194&&day<202);
export const nextWindow=(day:number)=>windowOpen(day)?day:day<82?82:day<194?194:320;
const aiClubIds=(s:GameState)=>CLUBS.filter(c=>c.id!==s.club).map(c=>c.id);
const roster=(s:GameState,id:string)=>s.players.filter(p=>p.team===id&&!(p.loan&&p.loan.owner!==id));
const payroll=(s:GameState,id:string)=>roster(s,id).reduce((a,p)=>a+p.salary,0);
export function aiClubs(s:GameState):AiClubs{
 const a=s.aiClubs;if(a&&a.v===1&&a.cash&&a.income&&Array.isArray(a.moves))return a;
 const cash:Record<string,number>={},income:Record<string,number>={};
 for(const id of aiClubIds(s)){income[id]=Math.round(Math.max(350000,payroll(s,id)*1.15)/1000)*1000;cash[id]=Math.round(income[id]*.5);}
 return (s.aiClubs={v:1,cash,income,moves:[]});
}
export function validAiClubs(v:unknown){if(v===undefined)return true;const a=v as AiClubs;return !!a&&a.v===1&&typeof a.cash==='object'&&typeof a.income==='object'&&Array.isArray(a.moves)&&a.moves.length<=120&&Object.values(a.cash).every(Number.isFinite);}
const level=(ps:Player[])=>{const best=ROLES.map(r=>Math.max(0,...ps.filter(p=>p.role===r).map(p=>p.rating)));return best.reduce((a,b)=>a+b,0)/5;};
/** Goal from the club's strength in its own league (and a young squad builds). */
function goalOf(s:GameState,id:string):PlanClub['goal']{
 const c=club(id)!,mates=CLUBS.filter(x=>x.league===c.league).map(x=>({id:x.id,v:level(roster(s,x.id))})).sort((a,b)=>b.v-a.v),rank=mates.findIndex(x=>x.id===id),n=mates.length;
 const ps=roster(s,id),young=ps.length?ps.reduce((a,p)=>a+devAge(s,p),0)/ps.length:22;
 if(rank<=1)return 'title';if(rank<=3)return 'contend';if(rank>=n-2)return 'survive';return young<=21?'develop':'mid';
}
export function planFor(s:GameState,id:string):ClubPlan{
 const ai=aiClubs(s),ps=roster(s,id);
 const pc:PlanClub={id,level:level(ps),cash:ai.cash[id]??0,income:(ai.income[id]??350000)/52,wages:payroll(s,id)/52,goal:goalOf(s,id),roles:Object.fromEntries(ROLES.map(r=>[r,1])),
  players:ps.map(p=>({id:p.id,role:p.role,age:devAge(s,p),ability:p.rating,potential:potentialOf(p,s),wage:p.salary/52,contractEnd:p.contractEnd||undefined,peakEnd:PEAK,value:askingFee(s,p)}))};
 return makePlan(pc,dateOf(s),s.year,3);
}
function record(s:GameState,m:Omit<AiMove,'y'|'d'>){const a=aiClubs(s);a.moves=[{y:s.year,d:s.day,...m},...a.moves].slice(0,120);}
// A rival and a routine AI bid use the same live budget and roster checks.
export function aiQuote(s:GameState,p:Player,to:string,wage:number,kind:'transfer'|'loan'){
 const from=p.team,a=aiClubs(s),buyer=club(to);
 if(!buyer||p.id.startsWith("medicalreserve:")||to===s.club||from===to||from===s.club||p.loan||p.injuredUntil>s.day+28)return;
 if(!Number.isFinite(wage)||wage<Math.max(30000,Math.round(p.salary*.8))||wage>5e7)return;
 if(kind==='loan'&&(!from||s.day>=364))return;
 if(from&&(!Number.isFinite(a.cash[from])||!roster(s,from).some(q=>q.role===p.role&&q.id!==p.id&&!q.id.startsWith("medicalreserve:"))))return;
 const squad=s.players.filter(q=>q.team===to);
 if(squad.length>=MAX_SQUAD)return;
 const fee=contractCost(s,p,kind,wage,to),bill=squad.reduce((v,q)=>v+q.salary,0)+wage;
 if(!(fee>=0&&Number.isFinite(fee)&&a.cash[to]-fee>=bill/4&&bill<=a.income[to]))return;
 return {from,fee};
}
export function settleSigning(s:GameState,p:Player,to:string,wage:number,kind:'transfer'|'loan',deal?:string){
 const a=aiClubs(s);
 if(deal&&a.moves.some(m=>m.deal===deal))return false;
 const q=aiQuote(s,p,to,wage,kind);if(!q)return false;
 const {fee,from}=q;
 if(from)a.cash[from]+=fee;
 a.cash[to]-=fee;
 if(kind==='loan')p.loan={owner:from,until:Math.min(364,s.day+90),salary:p.salary,contractEnd:p.contractEnd,native:p.native};
 else rememberDepartingClub(p);
 p.team=to;p.salary=wage;p.contractEnd=(s.year+2)+'-11-16';p.contractLabel=p.contractEnd;
 p.native=p.homeRegion===club(to)?.league&&p.native;p.availableDay=nextWindow(s.day);
 record(s,{id:p.id,handle:p.handle,from,to,fee,kind:'sign',...(deal?{deal}:{})});
 return true;
}
/** Weekly money of every AI club (engine.dayEconomy, every 7th day). */
export function aiWeek(s:GameState){const a=aiClubs(s);for(const id of aiClubIds(s)){a.cash[id]=Math.round((a.cash[id]??0)+((a.income[id]??350000)-payroll(s,id))/52);
 // finance target: a club in the red with a wage bill above its income lets its most expensive spare player go
 if(a.cash[id]<0&&payroll(s,id)>(a.income[id]??350000)){const squad=roster(s,id);if(squad.length<=MIN_SQUAD)continue;
  const spare=squad.filter(p=>squad.some(q=>q.id!==p.id&&q.role===p.role&&q.rating>=p.rating-3)).sort((x,y)=>y.salary-x.salary)[0];
  if(spare){rememberDepartingClub(spare as Player&{lastClubId?:string});spare.team='';spare.contractEnd=null;spare.contractLabel='공개 계약 정보 미확인';record(s,{id:spare.id,handle:spare.handle,from:id,to:'',fee:0,kind:'release'});}}}}
const busyForUser=(s:GameState)=>new Set((s.offers?.list||[]).filter(o=>o.status==='pending').map(o=>o.player));
/** One AI market step in a registration window: each club acts on its most urgent need (at most one signing). */
export function aiMarketDay(s:GameState){
 if(!windowOpen(s.day)||s.day%7!==3)return 0;
 const a=aiClubs(s),busy=busyForUser(s),ids=aiClubIds(s);let moves=0;
 // a rotating order so the same club does not always pick first
 const order=ids.map((id,i)=>({id,k:(i*7919+s.day*104729+s.year)%ids.length})).sort((x,y)=>x.k-y.k).map(x=>x.id);
 const plans=new Map<string,ClubPlan>();const plan=(id:string)=>{let p=plans.get(id);if(!p){p=planFor(s,id);plans.set(id,p);}return p;};
 for(const id of order){
  const squad=roster(s,id);if(squad.length>=MAX_SQUAD)continue;
  const pl=plan(id),need=pl.needs.find(n=>n.when<=1);if(!need)continue;
  let best:{p:Player;fee:number;wage:number;score:number}|null=null;
  for(const p of s.players){
   if(p.id.startsWith("medicalreserve:")||p.role!==need.role||p.team===s.club||p.team===id||busy.has(p.id)||p.loan||p.injuredUntil>s.day+28)continue;
   if(p.team&&!club(p.team))continue;
   if(p.team){const sellerDepth=roster(s,p.team).filter(q=>q.role===p.role&&q.id!==p.id&&!q.id.startsWith("medicalreserve:")).length;if(sellerDepth<1)continue;if(!plan(p.team).sell.includes(p.id)&&sellerDepth<2)continue;}
   const wage=Math.round(Math.max(30000,p.salary*(p.team?1.1:1))/1000)*1000;
   // Preserve the club's domestic depth. Temporary medical cover cannot fill a long-term vacancy.
   const domestic=(q:Player)=>q.native&&!q.id.startsWith("medicalreserve:");
   if((!p.native||p.homeRegion!==club(id)?.league)&&!squad.some(q=>q.role===need.role&&domestic(q))&&new Set(squad.filter(domestic).map(q=>q.role)).size<3)continue;
   if(p.team&&p.native&&new Set(roster(s,p.team).filter(q=>q!==p&&domestic(q)).map(q=>q.role)).size<3)continue;
   const fee=contractCost(s,p,"transfer",wage,id);
   const sc=planFit(pl,{role:p.role,age:devAge(s,p),ability:p.rating,potential:potentialOf(p,s),wage:wage/52,fee});
   if(sc>-Infinity&&(!best||sc>best.score))best={p,fee,wage,score:sc};
  }
  if(!best)continue;
  const from=best.p.team;
  if(settleSigning(s,best.p,id,best.wage,'transfer')){moves++;plans.delete(id);plans.delete(from);}
 }
 return moves;
}
/** An AI player's contract has ended (engine.dayEconomy): renew by the plan or let him go to free agency. */
export function aiContractEnd(s:GameState,p:Player){
 const id=p.team,pl=planFor(s,id),others=roster(s,id).filter(q=>q.role===p.role&&q.id!==p.id&&!q.id.startsWith("medicalreserve:")),age=devAge(s,p);
 const keep=pl.renew.includes(p.id)||!others.length||(!pl.sell.includes(p.id)&&p.rating>=pl.targetLevel-8&&age<=PEAK+4);
 if(!keep&&roster(s,id).length>MIN_SQUAD){rememberDepartingClub(p as Player&{lastClubId?:string});p.team='';p.contractEnd=null;p.contractLabel='공개 계약 정보 미확인';record(s,{id:p.id,handle:p.handle,from:id,to:'',fee:0,kind:'release'});return false;}
 const over=payroll(s,id)>(aiClubs(s).income[id]??350000);p.salary=Math.round(Math.max(30000,p.salary*(1+Math.max(-.15,Math.min(over?0:.2,(p.rating-pl.targetLevel)*.02))))/1000)*1000;
 p.contractEnd=(s.year+(age<=PEAK?2:1))+'-11-16';p.contractLabel=p.contractEnd;
 record(s,{id:p.id,handle:p.handle,from:id,to:id,fee:0,kind:'renew'});return true;
}
/** Plans of the user's league rivals for the market screen. */
export function rivalPlans(s:GameState,limit=6){
 const me=club(s.club);return CLUBS.filter(c=>c.id!==s.club&&c.league===me?.league).slice(0,limit).map(c=>({club:c.id,plan:planFor(s,c.id),cash:aiClubs(s).cash[c.id]??0,moves:aiClubs(s).moves.filter(m=>m.to===c.id||m.from===c.id).slice(0,3)}));
}
export const roleOf=(r:string)=>r as Role;
