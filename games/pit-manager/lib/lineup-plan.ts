// Backlog CM-06 for Pit Manager: the user's long-term line-up stays as planned when a race driver has to be replaced for
// one weekend. The plan is what the user set (seat 1, seat 2, reserve). When injury or a missing medical clearance forces a
// replacement, the change is recorded as today's exception with its reason; as soon as the planned driver can race again
// (checked before every weekend) the planned seats come back. A manual line-up change replaces the plan.
import type {Game} from './types';
import {news,teamOf} from './common';
import {injuryFor,selectionHealthy} from './injury-status';
import {recordRaceSeat} from './player-event-facts';

export type LineupException={driver:string;replacement:string;seat:number;reason:'injury'|'clearance'|'left';day:string};
export type LineupPlan={drivers:[string,string];reserve:string;set:string;exceptions:LineupException[]};
export const EXCEPTION_LABEL:Record<LineupException['reason'],string>={injury:'부상',clearance:'의료진 복귀 승인 대기',left:'팀을 떠남'};
/** Store the line-up the user just chose as the plan. */
export function setLineupPlan(g:Game){const t=teamOf(g);g.lineupPlan={drivers:[t.drivers[0],t.drivers[1]],reserve:t.reserve,set:g.day,exceptions:[]};}
/** After the automatic roster check: note every planned seat that is filled by someone else, with the reason. */
export function noteExceptions(g:Game){
 const p=g.lineupPlan;if(!p||g.career.mode==='owner')return;const t=teamOf(g);
 p.exceptions=p.drivers.flatMap((id,seat)=>{if(t.drivers.includes(id))return [];const d=g.drivers.find(x=>x.id===id);
  const reason:LineupException['reason']=!d||d.team!==t.id||d.retiredYear?'left':injuryFor(g,d)?'injury':'clearance';
  const old=p.exceptions.find(e=>e.driver===id);return [{driver:id,replacement:t.drivers.find(x=>!p.drivers.includes(x))||'',seat,reason,day:old?.day||g.day}];});
 // a planned driver who left the team ends the plan for that seat: the current seat becomes the plan
 for(const e of p.exceptions.filter(e=>e.reason==='left'))p.drivers[e.seat]=e.replacement||t.drivers[e.seat];
 p.exceptions=p.exceptions.filter(e=>e.reason!=='left');
}
/** Before a weekend: put planned drivers who can race again back in their seats. */
export function restorePlan(g:Game){
 const p=g.lineupPlan;if(!p||g.career.mode==='owner'||!p.exceptions.length)return;const t=teamOf(g);
 const ok=(id:string)=>{const d=g.drivers.find(x=>x.id===id);return !!d&&d.team===t.id&&!d.retiredYear&&d.superLicence&&selectionHealthy(g,d);};
 const back=p.exceptions.filter(e=>ok(e.driver));if(!back.length)return;
 const extras=t.drivers.filter(x=>!p.drivers.includes(x)),seats=p.drivers.map(id=>ok(id)?id:extras.shift()||t.drivers.find(x=>x!==id&&!p.drivers.includes(x))||'');
 if(seats.some(x=>!x))return;
 for(const id of t.drivers)if(!seats.includes(id)){const c=g.drivers.find(x=>x.id===id);if(c){c.role='reserve';t.reserve=c.id;}}
 t.drivers=[seats[0],seats[1]];for(const id of seats){const d=g.drivers.find(x=>x.id===id)!;d.role='race';recordRaceSeat(g,t,d);}
 p.exceptions=p.exceptions.filter(e=>!back.includes(e));news(g,'원래 선발 계획 복귀');
}
