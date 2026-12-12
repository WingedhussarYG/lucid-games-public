// Backlog HR-01 for Pit Manager: a measurable race-seat promise made in a contract offer.
// "At least N Grand Prix starts in the first W rounds" from the contract start. Every completed round is booked once:
// a start, an excused round (the driver could not race: injury or no medical clearance — not the team's choice), or a
// missed round. Excused rounds lower what is owed. If the target can no longer be reached the team gets one grace
// extension of two rounds; after that the promise is broken (morale falls) and can be renegotiated (new target, recorded).
// Every step is written to the promise's own record, so the screen shows what happened and why.
import type {Game} from './types';
import {clamp,news} from './common';
import {selectionHealthy} from './injury-status';

export type PromiseStatus='active'|'kept'|'broken'|'renegotiated'|'void';
export type RolePromise={id:string;team:string;driver:string;season:number;fromRound:number;window:number;target:number;
 /** rounds already booked (index into the season calendar) */
 booked:number;starts:number;excused:number;missed:number;grace:boolean;status:PromiseStatus;made:string;log:{day:string;text:string}[]};
export const PROMISE_STATUS:Record<PromiseStatus,string>={active:'이행 중',kept:'이행 완료',broken:'약속 불이행',renegotiated:'재협상됨',void:'계약 종료로 소멸'};
/** Window = target + 2 rounds (at least 4), so a promise always leaves some room for the team. */
export const promiseWindow=(target:number)=>Math.max(4,target+2);
export function startPromise(g:Game,team:string,driver:string,target:number,season:number,fromRound:number){
 const list=g.promises??=[];for(const p of list)if(p.driver===driver&&p.status==='active'){p.status='void';p.log.push({day:g.day,text:'새 약속으로 대체'});}
 const window=promiseWindow(target);
 list.unshift({id:`pr-${driver}-${season}-${fromRound}`,team,driver,season,fromRound,window,target,booked:fromRound,starts:0,excused:0,missed:0,grace:false,status:'active',made:g.day,log:[{day:g.day,text:`약속: ${fromRound+1}라운드부터 ${window}라운드 중 ${target}회 이상 결승 출전`}]});
 g.promises=list.slice(0,30);
}
export const owed=(p:RolePromise)=>Math.max(0,p.target-p.excused);
export const roundsLeft=(p:RolePromise)=>Math.max(0,p.fromRound+p.window-p.booked);
/** Book every completed round since the last review. Runs after each confirmed race and once a day. */
export function reviewPromises(g:Game){
 for(const p of g.promises||[]){if(p.status!=='active')continue;const d=g.drivers.find(x=>x.id===p.driver);
  if(!d||d.retiredYear||(d.team!==p.team&&d.nextContract?.team!==p.team)){p.status='void';p.log.push({day:g.day,text:'계약 종료로 소멸'});continue;}
  if(g.year!==p.season)continue;
  while(p.booked<g.round&&p.booked<p.fromRound+p.window){const round=g.calendar[p.booked],rows=round?.results.race||[],row=rows.find(r=>r.driver===p.driver);
   if(row&&row.status!=='dns'){p.starts++;p.log.push({day:round.date,text:`${p.booked+1}라운드 출전`});}
   else if(!selectionHealthy(g,d)){p.excused++;p.log.push({day:round?.date||g.day,text:`${p.booked+1}라운드 부상 예외`});}
   else{p.missed++;p.log.push({day:round?.date||g.day,text:`${p.booked+1}라운드 미출전`});}
   p.booked++;}
  if(p.starts>=owed(p)){p.status='kept';p.log.push({day:g.day,text:'약속 이행 완료'});if(p.team===g.teamId)news(g,`${d.name} 출전 약속 이행 완료`);continue;}
  if(p.starts+roundsLeft(p)<owed(p)){
   if(!p.grace){p.grace=true;p.window+=2;p.log.push({day:g.day,text:'유예: 2라운드 연장'});if(p.team===g.teamId)news(g,`${d.name} 출전 약속 유예 · 2라운드 연장`);}
   else{p.status='broken';d.morale=clamp(d.morale-12);p.log.push({day:g.day,text:'약속 불이행 · 사기 하락 · 재협상 가능'});if(p.team===g.teamId)news(g,`${d.name} 출전 약속 불이행 · 재협상하세요.`);}
  }
 }
}
/** Renegotiate a broken (or at-risk) promise: the old one is closed as renegotiated, a new target starts now. */
export function renegotiatePromise(g:Game,id:string,target:number){
 const p=(g.promises||[]).find(x=>x.id===id);if(!p||p.team!==g.teamId||(p.status!=='broken'&&p.status!=='active'))throw Error('재협상할 약속을 찾을 수 없습니다.');
 if(!Number.isInteger(target)||target<1||target>12)throw Error('출전 약속 횟수를 확인하세요.');
 const d=g.drivers.find(x=>x.id===p.driver);if(!d||d.team!==g.teamId)throw Error('계약된 드라이버만 재협상할 수 있습니다.');
 p.status='renegotiated';p.log.push({day:g.day,text:`재협상: 새 목표 ${target}회`});d.morale=clamp(d.morale+4);
 startPromise(g,p.team,p.driver,target,g.year,g.round);news(g,`${d.name} 출전 약속 재협상 · ${target}회`);
}
export const promisesOf=(g:Game)=>(g.promises||[]).filter(p=>p.team===g.teamId);
