// Backlog DV-01 (baseball adapter of the shared development-plan module): for every fielding position and the two
// pitching roles — regulars now, gaps this season and next (contract year ends, past the prime window, long injury,
// thin depth), internal successors from the whole organisation (minor leaguers included) with the years they need to
// be ready, the growth path (ready / develop / play in the minors / convert a player who has the position as a
// secondary one) and the suggested action. The current season runs to the end of February (contracts expire then).
import {successionPlan,GAP_LABEL,ACTION_LABEL,PATH_LABEL,type RolePlayer,type RolePlan} from './development-plan';
import type {Game,Player,Position} from './baseball-types';
import {overall} from './rules';
import {peakEnd} from './player-market-value';
export {GAP_LABEL,ACTION_LABEL,PATH_LABEL};
export type {RolePlan};
export const SUCCESSION_ROLES:[Position,number,string][]=[['C',1,'포수'],['1B',1,'1루수'],['2B',1,'2루수'],['3B',1,'3루수'],['SS',1,'유격수'],['LF',1,'좌익수'],['CF',1,'중견수'],['RF',1,'우익수'],['SP',5,'선발 투수'],['RP',4,'필승조·마무리']];
const seasonEnd=(year:number)=>`${year+1}-02-28`;
export function clubSuccession(g:Game,team=g.career.clubJob||g.teamId):RolePlan[]{
 const mine=g.players.filter(p=>p.team===team&&p.contract?.status!=='restricted');
 const players:RolePlayer[]=mine.map(p=>({id:p.id,role:p.pos,age:p.age,ability:overall(p),potential:Math.round(p.potential),contractEnd:p.internationalOnly?undefined:seasonEnd(p.contractEnd),injuredUntil:p.injuryUntil||undefined,peakEnd:peakEnd(p)}));
 const plans=successionPlan(players,SUCCESSION_ROLES.map(([role,starters,label])=>({role,starters,label})),{today:g.day,seasonEnd:seasonEnd(g.year),nextEnd:seasonEnd(g.year+1),growthPerYear:2.5});
 // A player who already lists the position as a secondary one is a conversion candidate when the role has no successor.
 for(const plan of plans)if(plan.successors.length<2){const bar=plan.starters.length?Math.min(...plan.starters.map(id=>overall(mine.find(p=>p.id===id)!))):55;
  for(const p of mine.filter(p=>p.pos!==plan.role&&p.secondary.includes(plan.role as Position)&&!plan.starters.includes(p.id)).sort((a,b)=>overall(b)-overall(a)).slice(0,2-plan.successors.length))
   plan.successors.push({id:p.id,now:overall(p),potential:Math.round(p.potential),age:p.age,readyIn:overall(p)>=bar-3?0:Math.min(3,Math.ceil((bar-3-overall(p))/2.5)),path:'convert'});}
 return plans;
}
export const playerOf=(g:Game,id:string):Player|undefined=>g.players.find(p=>p.id===id);
