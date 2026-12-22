import {createSim,step,neutralInput,MAX_TICKS,type BattleConfig,type Input,type Sim} from './engine';
import * as legacy from './engine-legacy';

export type ReplayJob={config:BattleConfig;events:Input[];ticks:number;kind:'checkpoint'|'returnToPort'|'finish'|'recovery';requestedAt:number;returnTick?:number;snapshot?:Sim|legacy.Sim;cursor:number;input?:Input};
export type BattleResume={snapshot?:Sim;events:Input[];ticks:number};
function demand(ok:unknown,message:string):asserts ok{if(!ok)throw new Error(message);}

/** Accept commands, never client-provided positions, damage, or results. */
export function checkBattleRecord(c:BattleConfig,a:Record<string,any>){
 demand(c.id===a.battleId,'전투가 변경되었습니다.');
 demand(Number.isInteger(a.ticks)&&a.ticks>0&&a.ticks<=MAX_TICKS,'전투 시간을 확인하십시오.');
 demand(Array.isArray(a.events)&&a.events.length<=MAX_TICKS,'전투 기록을 확인하십시오.');
 let previous=-1;
 for(const ev of a.events){
  demand(ev&&Number.isInteger(ev.t)&&ev.t>=0&&ev.t<a.ticks&&ev.t>previous,'전투 기록 순서가 잘못되었습니다.');previous=ev.t;
  demand(['throttle','turn','x','y'].every(k=>Number.isFinite(ev[k])),'좌표를 확인하십시오.');
  demand(Math.abs(ev.throttle)<=1&&Math.abs(ev.turn)<=1&&ev.x>=-100&&ev.x<=2500&&ev.y>=-100&&ev.y<=1700,'조작 범위를 확인하십시오.');
  demand((c.engineVersion===2?[0,1,2,3,4]:[0,1]).includes(ev.weapon)&&(c.engineVersion===2?[0,1,2,3,4]:[0,1,2,3]).includes(ev.ability)&&['AP','HE'].includes(ev.ammo)&&typeof ev.fire==='boolean'&&typeof ev.auto==='boolean','무장 기록을 확인하십시오.');
  if(c.engineVersion===2)demand(typeof ev.autopilot==='boolean'&&Number.isInteger(ev.autoMask)&&ev.autoMask>=0&&ev.autoMask<=31&&Number.isInteger(ev.focus)&&ev.focus>=-1&&ev.focus<20&&(ev.retreat===undefined||typeof ev.retreat==='boolean'),'자동 조작 기록을 확인하십시오.');
 }
 demand(Date.now()-c.startedAt>=a.ticks*100-5000,'전투 기록이 아직 완료되지 않았습니다.');
}
export function recordBattle(c:BattleConfig,a:Record<string,any>,old?:ReplayJob):ReplayJob{
 checkBattleRecord(c,a);
 // A retried/late checkpoint is harmless. Commands already accepted by the
 // server are immutable, including ticks for which the input did not change.
 if(old){
  const through=Math.min(old.ticks,a.ticks),prior=old.events.filter(e=>e.t<through),next=(a.events as Input[]).filter(e=>e.t<through);
  demand(JSON.stringify(prior)===JSON.stringify(next),'저장된 전투 기록과 일치하지 않습니다. 작전에 재입장하십시오.');
  if(a.action==='checkpoint'&&a.ticks<=old.ticks)return old;
  demand(a.ticks>=old.ticks,'최신 전투 기록을 다시 보내십시오.');
 }
 const job:ReplayJob=old||{config:c,events:[],ticks:0,kind:'checkpoint',requestedAt:Date.now(),cursor:0};
 job.events=structuredClone(a.events);job.ticks=a.ticks;
 if(a.action!=='checkpoint'&&job.kind==='checkpoint'){job.kind=a.action;job.requestedAt=Date.now();}
 return job;
}

/** Restores only ephemeral caches; all deterministic navigation state is JSON. */
export function restoreSim<T extends Sim|legacy.Sim>(sim:T):T{sim.sight=new Map();sim.sightTick=-1;return sim;}
export function advanceReplay(job:ReplayJob,maxTicks:number,deadline:number){
 const c=job.config,s=job.snapshot??(c.engineVersion===2?createSim(c):legacy.createSim(c));
 if(!(s.sight instanceof Map))restoreSim(s);
 let input=job.input??(c.engineVersion===2?neutralInput():legacy.neutralInput()) as Input;
 const target=job.returnTick!==undefined||job.kind==='recovery'?MAX_TICKS:job.ticks,start=s.tick;
 while(s.tick<target&&!s.result&&s.tick-start<maxTicks&&performance.now()<deadline){
  while(job.cursor<job.events.length&&job.events[job.cursor].t<=s.tick)input=job.events[job.cursor++];
  if(c.engineVersion===2)step(s as Sim,input);else legacy.step(s as legacy.Sim,input as legacy.Input);
  input={...input,ability:0};
 }
 job.input=input;job.snapshot=s;return s.tick-start;
}
export function resumeBattle(config:BattleConfig,resume?:BattleResume){
 const s=resume?.snapshot?restoreSim(structuredClone(resume.snapshot)):createSim(config),events=resume?.events??[];
 let index=0,input=neutralInput();
 while(index<events.length&&events[index].t<s.tick){input=events[index++];input={...input,ability:0};}
 while(s.tick<(resume?.ticks??0)&&!s.result){while(index<events.length&&events[index].t<=s.tick)input=events[index++];step(s,input);input={...input,ability:0};}
 return {sim:s,events:structuredClone(events),input};
}
