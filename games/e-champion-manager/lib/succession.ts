// Backlog DV-01 (e-Champion adapter of the shared development-plan module): for each of the five roles — the starter,
// gaps this season and next (contract end, loan return, long injury, past peak, depth), bench successors with an
// estimated time to readiness, and the suggested action. The season is the calendar year (day 0 = 1 January).
import {successionPlan,GAP_LABEL,ACTION_LABEL,PATH_LABEL,type RolePlayer,type RolePlan} from './development-plan';
import {ROLES,ROLE_NAMES} from './heroes';
import biographies from './data/biographies.json';
import type {GameState,Player} from './types';
export {GAP_LABEL,ACTION_LABEL,PATH_LABEL};
/** Esports careers peak early: reaction speed falls from the mid-twenties. */
export const PEAK_END=25;
const dateOf=(s:Pick<GameState,'year'>,day:number)=>new Date(Date.UTC(s.year,0,1+day)).toISOString().slice(0,10);
/** Age from the recorded birth date, or undefined when it is not known (no age gap is assumed then). */
export function ageOf(s:Pick<GameState,'year'>,p:Player):number|undefined{const born=p.birthDate||(biographies as Record<string,{birthDate?:string}>)[p.id]?.birthDate;return born&&/^\d{4}-/.test(born)?Math.max(15,s.year-Number(born.slice(0,4))):undefined;}
/** Room the player still has: the training bonus he has not built yet (as in the scouting truth). */
export const potentialOf=(p:Player)=>Number.isFinite(p.potential)?Math.round(p.potential!):Math.min(99,Math.round(p.rating+Math.max(0,7-p.growth)));
export function clubSuccession(s:GameState):(RolePlan&{ages:Record<string,number|undefined>})[]{
 const own=s.players.filter(p=>p.team===s.club),ages:Record<string,number|undefined>={};
 const players:RolePlayer[]=own.map(p=>{const age=ageOf(s,p);ages[p.id]=age;const onLoan=!!p.loan&&p.loan.owner!==s.club;
  return {id:p.id,role:p.role,age:age??22,ability:Math.round(p.rating),potential:potentialOf(p),contractEnd:onLoan?undefined:p.contractEnd||undefined,loanUntil:onLoan?dateOf(s,p.loan!.until):undefined,injuredUntil:p.injuredUntil>s.day?dateOf(s,p.injuredUntil):undefined,peakEnd:age===undefined?99:PEAK_END};});
 const today=dateOf(s,s.day);
 return successionPlan(players,ROLES.map(r=>({role:r,label:ROLE_NAMES[r],starters:1})),{today,seasonEnd:`${s.year}-12-31`,nextEnd:`${s.year+1}-12-31`,growthPerYear:3}).map(r=>({...r,ages}));
}
/** Roles with a gap this season or next, most urgent first: for the work home and tests. */
export const successionGaps=(s:GameState)=>clubSuccession(s).filter(r=>r.severity>0).sort((a,b)=>b.severity-a.severity);
