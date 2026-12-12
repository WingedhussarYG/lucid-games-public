import type {Game,Team} from './types';
import {staffSkill,teamOf,trackOf} from './common';
export type Drill={mode:'speed'|'precision'|'rest';fatigue:number;date:string;reserve?:number;count?:number;slow?:number;sum?:number};
export const drill=(t:Team):Drill=>t.crewDrill??={mode:'precision',fatigue:0,date:''};
export function train(t:Team,date:string){
 const d=drill(t),days=d.date?Math.max(0,(Date.parse(date)-Date.parse(d.date))/86400000):30;
 if(d.date===date)return;
 d.fatigue=Math.min(100,Math.max(0,Math.max(0,d.fatigue-days*1.65)+(d.mode==='rest'?-24:d.mode==='speed'?25:16)));
 d.date=date;
}
export function crewStats(g:Game,t:Team){
 const d=t.crewDrill,mode=d?.mode||'precision',f=(d?.fatigue||0)/100;
 const competence=staffSkill(g,t,'pit');
 const risk=Math.max(.006,(100-competence)*.001+.2*f*f+(mode==='precision'?-.019:mode==='speed'?.015:0));
 const base=(mode==='speed'?-.65:mode==='rest'?.26:0)+.8*f*f;
 return {base,risk,spread:.2+.65*f,mean:base+3.5*risk};
}
// Derive independent service draws, keeping the race's weather RNG intact.
export function service(g:Game,t:Team,seed:number,seat:number,n:number){
 const s=crewStats(g,t);
 const draw=(j:number)=>{let h=seed;for(const c of t.id+'|'+seat+'|'+n+'|'+j)h=Math.imul(h^c.charCodeAt(0),16777619);
 h=Math.imul(h^(h>>>16),0x85ebca6b);return ((h^(h>>>13))>>>0)/4294967296;};
 return s.base+(draw(1)*2-1)*s.spread+(draw(2)<s.risk?2+draw(3)*3:0);
}
export function pairOutlook(g:Game,expected:number){
 const r=g.weekend?.race,t=teamOf(g),s=crewStats(g,t),wet=r?.weather.wetness??0;
 const loss=t.drivers.map(id=>{
  const car=r?.cars.find(x=>x.driver===id);
  if(car&&car.status!=='running')return null;
  const mismatch=car?(['I','W'].includes(car.tyre)?Math.max(0,.26-wet):Math.max(0,wet-.2)):0;
  return (car?.damage||0)*.18+mismatch*10+(car?.wear||0)*.012;
 });
 if(loss.some(v=>v===null))return [];
 const [a,b]=loss as number[],uncertainty=2*s.spread+Math.abs((r?.weather.target??wet)-wet)*5+s.risk*7;
 // Compare both services over a two-lap horizon; deferral retains the second service liability.
 return [3,b,a,2*b,2*a].map((wait,i)=>{
  const total=2*expected+wait;
  return {i,total,low:Math.max(0,total-uncertainty),high:total+uncertainty+(s.risk>.1?3:0)};
 });
}
