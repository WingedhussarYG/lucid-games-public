// Backlog DV-01 (football adapter of the shared development-plan module): for each role group of the current
// formation — starters now, gaps this season and next (contract end, past peak, loan return, long injury, depth),
// internal successors with an estimated time to readiness, and the suggested action.
import {successionPlan,GAP_LABEL,ACTION_LABEL,PATH_LABEL,type RolePlayer,type RolePlan} from './development-plan';
import {primeEnd} from './football-career-market';
import {canonicalPosition} from './formations';
import {tacticRoles} from './formations';
import {injuryFor,injuryDay} from './injury-status';
import {role,type Game} from './game';
export {GAP_LABEL,ACTION_LABEL,PATH_LABEL};
// Role groups follow the game's own position groups (many source players only carry a broad position).
export const ROLE_GROUPS:[string,string][]=[['GK','골키퍼'],['DF','수비수'],['MF','미드필더'],['FW','공격수']];
const groupOf=(pos:string)=>role(canonicalPosition(pos));
const addDays=(d:string,n:number)=>new Date(Date.parse(d+'T12:00:00Z')+n*86400000).toISOString().slice(0,10);
export function clubSuccession(g:Game):RolePlan[]{
 const positions:string[]=(()=>{try{return tacticRoles(g.tactics);}catch{return [];}})();
 const slots=ROLE_GROUPS.map(([id,label])=>({role:id,label,starters:Math.max(id==='GK'?1:0,positions.filter(p=>groupOf(p)===id).length)})).filter(s=>s.starters>0);
 const contracts=new Map((g.finance?.contracts||[]).filter(c=>c.club===g.teamId).map(c=>[c.player,c]));
 const today=injuryDay(g);
 const players:RolePlayer[]=g.players.filter(p=>p.teamId===g.teamId).map(p=>{const c=contracts.get(p.id),inj=injuryFor(g,p);const days=inj?Math.max(0,inj.until-today):p.injury||0;
  return {id:p.id,role:groupOf(p.pos),age:p.age,ability:p.rating,potential:p.potential,contractEnd:c&&!c.loan?c.end:undefined,loanUntil:c?.loan?.until,injuredUntil:days?addDays(g.day,days):undefined,peakEnd:primeEnd(p)};});
 const year=Number(g.day.slice(0,4)),month=Number(g.day.slice(5,7)),endYear=month>=7?year+1:year;
 return successionPlan(players,slots.length?slots:ROLE_GROUPS.map(([id,label])=>({role:id,label,starters:1})),{today:g.day,seasonEnd:`${endYear}-06-30`,nextEnd:`${endYear+1}-06-30`,growthPerYear:3});
}
