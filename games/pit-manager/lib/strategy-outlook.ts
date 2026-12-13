import {forecastField} from './field-outlook';
// Pit / tyre / weather / traffic strategy outlook (backlog GP-04).
// It drives the same lap and wear functions as the race (race.ts tyreLoss, wearRate, paceOffset, pitStopLoss, setupLoss)
// over a dry race, with the team's own practice estimate of tyre wear — never the hidden true value — and reports a
// range, not a promise. Rain, safety cars and traffic are shown as separate allowances.
import {wetPenalty,choosePit,queueDelay} from './race';
import {crewStats} from './crew';
import type {CompoundPlan,Game,Tyre} from './types';
import {driverOf,teamOf,trackOf} from './common';
import {insightOf,paceOffset,paceTime,pitStopLoss,setupLoss,tyreLoss,wearRate,wearSpread} from './race';
export type OutlookOption={expected?:number;queue?:number;joint?:number;rainTime?:number;scTime?:number;vscTime?:number;wait?:number;teamLoss?:number;key:string;start:Tyre;plan:CompoundPlan[];stops:number;/** Race time (s) with the central wear estimate. */time:number;low:number;high:number;/** Lowest tyre condition reached with the slow wear estimate. */minWear:number;/** false: the race would call the car in for an extra stop the plan does not list. */valid:boolean};
export type Outlook={driver:string;options:OutlookOption[];best:number;confidence:number;wearEstimate:number;spread:number;rain:number;safetyCar:number;traffic:number;pitLoss:number;wet:boolean};
const SEQUENCES:Tyre[][]=[['M','H'],['H','M'],['S','H'],['S','M'],['M','H','M'],['S','M','H'],['S','H','M'],['M','H','H'],['H','M','S']];
/** Three-stop plans from the sets this driver still has, only tried when no plan above gets through the race
 * without an extra stop (very high wear with a small race allocation). */
function threeStop(stock:Record<Tyre,number>){const out:Tyre[][]=[],seen=new Set<string>();const walk=(seq:Tyre[],left:Record<string,number>)=>{if(out.length>=12)return;if(seq.length===4){const k=seq.join('');if(new Set(seq).size>1&&!seen.has(k)){seen.add(k);out.push(seq);}return;}for(const t of DRY)if(left[t]>0)walk([...seq,t],{...left,[t]:left[t]-1});};walk([],{H:stock.H??0,M:stock.M??0,S:stock.S??0});return out;}
/** Chance that at least one safety car or virtual safety car comes out (the race's retirement hazard × 0.7). */
const SAFETY_CAR=.5;
const DRY:Tyre[]=['H','M','S'];
function available(stock:Record<Tyre,number>,target:Tyre):Tyre|null{if(stock[target]>0)return target;return DRY.find(t=>stock[t]>0)??null;}
/** Lap-by-lap dry race with the race's own automatic pit rules (race.ts choosePit, dry branches): the planned stop
 * after more than four laps on the set, the two-compound rule near the end, and the early call when the tyre falls
 * below 24 %. A plan that the race would override therefore costs here what it costs in the race. */
function raceTime(g:Game,id:string,start:Tyre,plan:CompoundPlan[],factor:number,base:number,stopLoss:number,profile:number,stock0:Record<Tyre,number>,trace?:{lap:number;tyre:Tyre;wear:number;time:number}[]){
 const d=driverOf(g,id),t=teamOf(g,d.team!),tr=trackOf(g),pace=g.weekend!.strategies[id]?.pace??'balanced',L=tr.laps,stock={...stock0};
 let tyre=start,wear=100,time=0,min=100,stint=0,stops=0,forced=0;const used=[start];stock[start]--;
 for(let lap=1;lap<=L;lap++){
  const fuel=Math.max(0,1-(lap-1)/L)*1.4,sec=(base+tyreLoss(tyre,wear)+fuel)/profile;time+=sec;wear=Math.max(0,wear-wearRate(tr,t.car,tyre,d.tyreManagement,pace,factor)*sec);min=Math.min(min,wear);trace?.push({lap,tyre,wear,time:sec});
  const done=lap-1;let next:Tyre|null=null;
  const planned=plan.find(p=>p.lap<=done+1&&p.lap>done-stint+1);
  if(planned&&stint>4)next=available(stock,planned.tyre);
  else if(used.every(x=>x===used[0])&&done>=L-3)next=available(stock,tyre==='H'?'M':'H');
  else if(wear<24&&L-done>3&&stint>3){next=available(stock,L-done<15?'S':'H');if(next)forced++;}
  if(next&&lap<L){time+=stopLoss;stock[next]--;used.push(next);tyre=next;wear=100;stint=0;stops++;}else stint++;
 }
 return {time,min,stops,forced};
}
export type Scenario={rain?:[number,number,number];flag?:[number,number,'SC'|'VSC'];gap?:number;trafficGap?:number};
/** Deterministic alternatives. No race RNG, actual future weather or hidden track factor is read. */
export function scenarioPlan(g:Game,id:string,start:Tyre,plan:CompoundPlan[],event:Scenario={}){
 const w=g.weekend!,d=driverOf(g,id),t=teamOf(g,d.team!),tr=trackOf(g),L=tr.laps;
 const seat=t.drivers.indexOf(id),strategy={...w.strategies[id],autoPit:true,pitNext:null,plan};
 const info=insightOf(w,t.id),factor=info.tyreConfidence?info.wearEstimate:1;
 const base=paceTime(g,id)+paceOffset(strategy.pace)+setupLoss(w,t.id,Math.max(0,seat),d.team===g.teamId);
 const profile=tr.profile.reduce((a,b)=>a+b,0)/tr.profile.length||1;
 const crew=3+crewStats(g,t).mean,loss=pitStopLoss(g,t.id),traffic=(1-tr.overtaking)*3;
 const mate=t.drivers.find(x=>x!==id),partner=mate?w.strategies[mate]?.plan:undefined;
 const c={strategy,tyre:start,wear:100,stintLaps:0,stock:{...w.tyres[id]},used:[start],lap:0};
 c.stock[start]--;let time=0,wait=0,teamLoss=0;
 const stops:{lap:number;tyre:Tyre;wait:number}[]=[];
 for(let lap=1;lap<=L;lap++){
  c.lap=lap-1;
  const wet=event.rain&&lap>=event.rain[0]&&lap<=event.rain[1]?event.rain[2]:0;
  const flag=event.flag&&lap>=event.flag[0]&&lap<=event.flag[1]?event.flag[2]:'green';
  const dry=(base+tyreLoss(c.tyre,c.wear)+wetPenalty(c.tyre,wet)+Math.max(0,1-c.lap/L)*1.4)/profile;
  const sec=flag==='SC'?Math.max(dry,tr.length/32):flag==='VSC'?dry/.6:dry;
  time+=sec;c.wear=Math.max(0,c.wear-wearRate(tr,t.car,c.tyre,d.tyreManagement,strategy.pace,factor,wet,flag==='SC')*sec);
  const next=choosePit(c,{weather:{wetness:wet},targetLaps:L,kind:'race',flag},tr);
  if(!next||lap===L){c.stintLaps++;continue;}
  const together=partner?.some(p=>p.lap===lap),gap=event.gap??(seat===1?1:-1);
  const delay=together?queueDelay(Math.abs(gap),crew):0,own=gap>=0?delay:0;
  const rejoin=traffic*Math.max(0,1-(event.trafficGap??0)/3);
  const cost=Math.max(0,loss-(sec-dry)*.18)+rejoin;
  wait+=own;teamLoss+=cost+delay;time+=cost+own;
  stops.push({lap,tyre:next,wait:own});c.stock[next]--;c.used.push(next);c.tyre=next;c.wear=100;c.stintLaps=0;
 }
 return {time,wait,teamLoss,stops};
}
/** The outlook's own lap-by-lap projection of one plan with the team's central wear estimate (for tests and the detail view). */
export function projectPlan(g:Game,id:string,start:Tyre,plan:CompoundPlan[],factor?:number){const w=g.weekend!,d=driverOf(g,id),tr=trackOf(g),info=insightOf(w,d.team!),seat=teamOf(g,d.team!).drivers.indexOf(id),base=paceTime(g,id)+paceOffset(w.strategies[id]?.pace??'balanced')+setupLoss(w,d.team!,Math.max(0,seat),d.team===g.teamId),profile=tr.profile.reduce((a,b)=>a+b,0)/tr.profile.length||1,trace:{lap:number;tyre:Tyre;wear:number;time:number}[]=[];const r=raceTime(g,id,start,plan,factor??(info.tyreConfidence?info.wearEstimate:1),base,pitStopLoss(g,d.team!)+(1-tr.overtaking)*3,profile,{...(w.tyres[id]??{S:0,M:0,H:0,I:0,W:0})},trace);return {...r,trace};}
export function strategyOutlook(g:Game,id:string):Outlook|null{
 const w=g.weekend;if(!w||w.stage!=='race')return null;const d=driverOf(g,id);if(!d.team)return null;
 const tr=trackOf(g),info=insightOf(w,d.team),spread=info.tyreConfidence?wearSpread(info.tyreConfidence):.25,estimate=info.tyreConfidence?info.wearEstimate:1;
 const seat=teamOf(g,d.team).drivers.indexOf(id),base=paceTime(g,id)+paceOffset(w.strategies[id]?.pace??'balanced')+setupLoss(w,d.team,Math.max(0,seat),d.team===g.teamId);
 const profile=tr.profile.reduce((a,b)=>a+b,0)/tr.profile.length||1,stock=w.tyres[id]??{S:0,M:0,H:0,I:0,W:0} as Record<Tyre,number>;
 const traffic=(1-tr.overtaking)*3,stopLoss=pitStopLoss(g,d.team)+traffic;
 const options:OutlookOption[]=[],team=d.team;
 const consider=(seq:Tyre[])=>{
  const need:Record<string,number>={};for(const t of seq)need[t]=(need[t]??0)+1;if(Object.entries(need).some(([t,n])=>(stock[t as Tyre]??0)<n))return;
  let best:{laps:number[];time:number;min:number;forced:number}|null=null;const L=tr.laps,step=seq.length>2?2:1,planOf=(laps:number[])=>laps.map((lap,i)=>({lap,tyre:seq[i+1]}));
  const tryLaps=(laps:number[])=>{const r=raceTime(g,id,seq[0],planOf(laps),estimate,base,stopLoss,profile,stock);if(r.stops<seq.length-1)return;const score=r.time+r.forced*1e4;if(!best||score<best.time+best.forced*1e4)best={laps,time:r.time,min:r.min,forced:r.forced};};
  if(seq.length===2)for(let a=5;a<=L-5;a+=step)tryLaps([a]);
  else if(seq.length===3)for(let a=5;a<=L-10;a+=step)for(let b=a+5;b<=L-5;b+=step)tryLaps([a,b]);
  else for(let a=5;a<=L-15;a+=3)for(let b=a+5;b<=L-10;b+=3)for(let c=b+5;c<=L-5;c+=3)tryLaps([a,b,c]);
  if(!best)return;const chosen=best as {laps:number[];time:number;min:number;forced:number},plan=planOf(chosen.laps);
  const fast=raceTime(g,id,seq[0],plan,estimate*(1-spread),base,stopLoss,profile,stock),slow=raceTime(g,id,seq[0],plan,estimate*(1+spread),base,stopLoss,profile,stock);
  const stops=seq.length-1,sc=stops*pitStopLoss(g,team)*.45*SAFETY_CAR;
  options.push({key:seq.join('-'),start:seq[0],plan,stops,time:chosen.time,low:Math.min(chosen.time,fast.time)-sc-traffic*stops,high:Math.max(chosen.time,slow.time)+tr.rainChance*25+traffic*stops,minWear:Math.min(chosen.min,slow.min),valid:!chosen.forced});
 };
 for(const seq of SEQUENCES)consider(seq);
 if(!options.some(o=>o.valid))for(const seq of threeStop(stock))consider(seq);
 options.sort((a,b)=>Number(b.valid)-Number(a.valid)||a.time-b.time);
 const field=forecastField(g,id);
 for(const option of options.slice(0,5)){
  const trial=(event:Scenario)=>scenarioPlan(g,id,option.start,option.plan,event);
  const L=tr.laps,mid=option.plan[0]?.lap??Math.round(L/2);
  const rain=trial({rain:[w.wet?1:Math.max(2,Math.round(.3*L)),Math.round(.65*L),w.wet?.85:.55]});
  const sc=trial({flag:[mid,mid+1,'SC'],trafficGap:3});
  const vsc=trial({flag:[mid,mid,'VSC'],trafficGap:2}),stack=trial({});
  Object.assign(option,{rainTime:rain.time,scTime:sc.time,vscTime:vsc.time,wait:stack.wait,teamLoss:stack.teamLoss});
  const projection=field.estimate(option.start,option.plan);
  option.expected=projection.expected;option.queue=projection.queue;option.joint=projection.joint;
  option.low=Math.min(projection.lower,option.time-traffic*option.stops);
  option.high=Math.max(projection.upper,option.time,sc.time,vsc.time,stack.time);
 }
 const recommended=options.slice(0,5);
 return {driver:id,options:recommended,best:recommended[0]?.expected??0,confidence:info.tyreConfidence,wearEstimate:estimate,spread,rain:tr.rainChance,safetyCar:field.flagRate,traffic,pitLoss:pitStopLoss(g,d.team),wet:w.wet};
}
