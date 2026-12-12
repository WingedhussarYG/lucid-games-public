// Backlog DV-01 (football adapter of the shared development-plan successionPlan): for each position of the base sets —
// who starts, what goes missing this season and next (AGL: contracts ending at the new league year on 11 March;
// college: players whose eligibility ends or who will declare for the draft; both: players past the position's prime,
// long injuries, too few players), internal successors with the estimated time to readiness and the growth path, and
// the suggested action. Extension ('재계약 검토') is done here too: AGL players under contract can be extended at the
// market salary for their rating with a 30% signing bonus, inside the cap — the same terms computer clubs use (AI-01).
import {successionPlan,GAP_LABEL,ACTION_LABEL,PATH_LABEL,type RolePlayer,type RolePlan} from './development-plan';
import type {Game,Player,Position} from './football-types';
import {POSITIONS,money,news,teamOf} from './football-common';
import {capBreakdown,capLimit,capYear} from './football-cap';
import {checkWages} from './board-room';
import {recordCash} from './accounting';
import {PEAK,STARTERS,marketSalary} from './football-roles';
import {activePromise,addPromise,promiseDiscount,promiseTrust} from './promises';
export {GAP_LABEL,ACTION_LABEL,PATH_LABEL};
export type {RolePlan};
/** Typical yearly rating gain of a young player under the default plan (DV-02 calibration). */
export const GROWTH_PER_YEAR=3;
function leaves(g:Game,p:Player){
 const t=teamOf(g);
 if(t.league==='AGL')return `${p.contractEnd+1}-03-10`;
 // College: eligibility ends at the January exit; a fourth-year player rated 83+ declares for the draft.
 const early=p.year>=3&&p.rating>=80?1:p.eligibility;return `${g.year+Math.max(1,early)}-01-25`;
}
export function clubSuccession(g:Game):RolePlan[]{
 const t=teamOf(g),agl=t.league==='AGL';
 const players:RolePlayer[]=g.players.filter(p=>p.team===t.id).map(p=>({id:p.id,role:p.pos,age:p.age,ability:Math.round(p.rating),potential:p.potential,contractEnd:leaves(g,p),injuredUntil:p.injuryUntil&&p.injuryUntil>g.day?p.injuryUntil:undefined,peakEnd:PEAK[p.pos][1]}));
 const seasonEnd=agl?`${capYear(g)+1}-03-10`:`${g.year+1}-01-31`,nextEnd=agl?`${capYear(g)+2}-03-10`:`${g.year+2}-01-31`;
 return successionPlan(players,POSITIONS.map(pos=>({role:pos,label:pos,starters:STARTERS[pos]})),{today:g.day,seasonEnd,nextEnd,growthPerYear:GROWTH_PER_YEAR});
}
/** Extension terms the player asks: market salary for his rating (never a cut), 30% bonus; a role promise lowers it,
 * a broken promise raises it. */
export function extensionTerms(g:Game,p:Player,years:number,promise?:'starter'|'rotation'){
 const base=Math.max(p.salary,marketSalary(p.rating)),trust=promiseTrust(g,p.id),salary=Math.round(base*(1-promiseDiscount(promise))*(trust<0?1.2:1)/10000)*10000;
 return {salary,bonus:Math.round(salary*.3),years,contractEnd:p.contractEnd+years};
}
export const canExtend=(g:Game,p:Player)=>teamOf(g).league==='AGL'&&p.team===g.teamId&&p.contractEnd<=capYear(g)+1&&p.age<=35;
export function extendContract(g:Game,pid:string,years:number,promise?:'starter'|'rotation'):Game{
 if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(g.career.mode==='owner')throw Error('구단 운영 모드에서는 선수 영입을 감독과 스카우트진에 맡기세요.');
 if(!g.career.job||g.career.job!==g.teamId)throw Error('먼저 팀에 부임하세요.');
 const p=g.players.find(x=>x.id===pid);if(!p||!canExtend(g,p))throw Error('계약 만료가 1년 이내인 AGL 소속 선수만 연장할 수 있습니다.');
 if(!Number.isInteger(years)||years<1||years>4)throw Error('계약 기간은 1~4년입니다.');
 if(promise&&activePromise(g,pid))throw Error('이미 이행 중인 약속이 있습니다.');
 const x=extensionTerms(g,p,years,promise),t=teamOf(g),bonus=p.bonus+x.bonus,left=x.contractEnd-capYear(g)+1;
 const after={...p,salary:x.salary,bonus,bonusAnnual:bonus/Math.min(5,left),contractEnd:x.contractEnd};
 if(!g.career.sandbox&&capBreakdown(g,t.id,[p.id],[after]).total>capLimit(g,t.id))throw Error('연봉 상한 공간이 부족합니다.');
 if(!g.career.sandbox&&t.budget<x.bonus)throw Error('계약금 예산이 부족합니다.');
 checkWages(g.office?.board,g.players.filter(q=>q.team===t.id).reduce((n,q)=>n+q.salary,0),x.salary-p.salary,g.career.sandbox);
 if(!g.career.sandbox){t.budget-=x.bonus;recordCash(g,-x.bonus,'signing',p.name,true);}
 Object.assign(p,{salary:x.salary,bonus,bonusAnnual:after.bonusAnnual,contractEnd:x.contractEnd,guarantee:x.salary*.5});
 news(g,`${p.name} 계약 연장 · ${years}년 · 연봉 ${money(x.salary)}`);if(promise)addPromise(g,p,promise,'extension');return g;
}
export const positionLabel=(pos:Position)=>pos;
