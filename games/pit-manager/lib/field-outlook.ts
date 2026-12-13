import {coachProfile} from './coaching-profiles';
import {captainEffects} from './manager-features';
import type {Game,Tyre,CompoundPlan} from './types';
import {driverOf,teamOf,trackOf,clamp} from './common';
import {choosePit,insightOf,paceOffset,paceTime,pitStopLoss,queueDelay,setupLoss,tyreLoss,wearRate,wearSpread,wetPenalty} from './race';
import {crewStats} from './crew';

// Low-discrepancy samples. These are independent of the race's generator, seed and hidden wear factor.
function sample(n:number,base:number){
 let out=0,unit=1/base;
 while(n){out+=(n%base)*unit;n=Math.floor(n/base);unit/=base;}
 return out;
}
// A clean run from the grid. Integrating speed each second matters on tracks with
// tight linked corners. Use the same public wear estimate for every entrant.
function cleanRun(g:Game,key:string,pace:number,factor:number,slot:number,start:Tyre,plan:CompoundPlan[],captain:number,mode:'push'|'save'|'balanced'='balanced',boost=false){
 const w=g.weekend!,tr=trackOf(g),L=tr.laps,d=driverOf(g,key),t=teamOf(g,d.team!);
 const strategy={...w.strategies[key],autoPit:true,pitNext:null,plan};
 if(t.id!==g.teamId){strategy.pace=mode;strategy.energy=boost?'deploy':'balanced';}
 const c={strategy,tyre:start,wear:100,stintLaps:0,stock:{...w.tyres[key]},used:[start],lap:0};
 c.stock[start]--;
 let fuel=100,distance=-slot*8-4,v=0,ticks=0,energy=100;
 const pit=pitStopLoss(g,t.id),maxV=Math.min(98,tr.length/tr.lapTime);
 const lane=Math.round(.18*Math.max(70,tr.lapTime)+pit-Math.max(0,maxV-80/3.6)**2/14/maxV);
 const rate=(tyre:Tyre)=>wearRate(tr,t.car,tyre,d.tyreManagement,strategy.pace,factor);
 let loss=rate(start);
 while(c.lap<L&&ticks<10800){
  const frac=(Math.max(0,distance)%tr.length)/tr.length;
  const p=tr.profile[Math.floor(frac*tr.profile.length)%tr.profile.length]||1;
  let speed=tr.length/(pace+tyreLoss(c.tyre,c.wear)+.014*fuel)*p*captain;
  if(strategy.energy==='deploy'&&energy>5){speed*=1.025;energy-=p>1.12?.25:.06;}
  else if(strategy.energy==='harvest'){speed*=.98;energy+=.3;}
  else energy+=p>1.12?-.035:.1;
  energy=clamp(energy);v=clamp(clamp(speed,v-8,v+7),5,98);
  distance+=v;ticks++;
  c.wear=clamp(c.wear-loss);
  fuel=Math.max(0,fuel-100/(L*tr.lapTime)*(strategy.pace==='push'?1.015:.98));
  if(frac<.88&&distance%tr.length>=.88*tr.length&&c.lap+1<L){
   const next=choosePit(c,{weather:{wetness:0},targetLaps:L,kind:'race',flag:'green'},tr);
   if(next){distance=(c.lap+1.06)*tr.length;ticks+=lane;v=80/3.6;
    c.tyre=next;c.used.push(next);c.stock[next]--;c.wear=100;c.stintLaps=0;loss=rate(next);}
  }
  const lap=Math.floor(Math.max(0,distance)/tr.length);
  if(lap>c.lap){c.lap=lap;c.stintLaps++;}
 }
 return ticks-(distance-tr.length*L)/Math.max(5,v);
}

export function forecastField(g:Game,id:string){
 const w=g.weekend!,tr=trackOf(g),L=tr.laps,driver=driverOf(g,id),team=teamOf(g,driver.team!),seat=team.drivers.indexOf(id);
 const insight=insightOf(w,team.id),wear=insight.tyreConfidence?insight.wearEstimate:1;
 const spread=insight.tyreConfidence?wearSpread(insight.tyreConfidence):.25;
 const me=w.strategies[id],crew=crewStats(g,team),mate=team.drivers.find(x=>x!==id);
 const grid=w.grid.filter(q=>q.eligible!==false);
 const pace=(key:string)=>{
  const d=driverOf(g,key),t=teamOf(g,d.team!),i=Math.max(0,t.drivers.indexOf(key));
  return paceTime(g,key)+setupLoss(w,t.id,i,t.id===g.teamId);
 };
 const base=pace(id)+paceOffset(me.pace);
 const startPos=grid.find(q=>q.driver===id)?.position??1;
 const rawLoss=pitStopLoss(g,team.id),straight=tr.profile.filter(p=>p>1.12).length/tr.profile.length;
 // Equal-distance sectors do not take equal times. Integrate speed limits and acceleration at the race tick rate.
 function factor(lap:number){
  let t=0,x=0,v=tr.length/lap;
  while(x<6*tr.length&&t<2000){
   const section=Math.floor((x%tr.length)/tr.length*tr.profile.length);
   const profile=tr.profile[section]||1;
   v=clamp(clamp(tr.length/lap*profile,v-8,v+7),5,98);x+=v;t++;
  }
  return (t-(x-6*tr.length)/v)/(6*lap);
 }
 const drag=(key:string)=>{
  const d=driverOf(g,key),t=teamOf(g,d.team!);
  return 1+captainEffects(g,t.id,g.drivers.filter(p=>p.team===t.id),t.drivers).leadership*.000035;
 };
 const shapeAt=(b:number)=>Array.from({length:10},(_,i)=>factor(b-.6+i*.38)).reduce((a,v)=>a+v,0)/10;
 const shape=shapeAt(base)/drag(id);
 const opening:CompoundPlan[]=[{lap:Math.round(L*.44),tyre:'H'}];
 const leader=Math.min(...grid.map((q,i)=>{
  const risk=coachProfile(g.staff.find(s=>s.team===q.team&&s.role==='principal')?.name).risk;
  const mode=q.team===g.teamId?w.strategies[q.driver].pace:risk>.7?'push':risk<.35?'save':'balanced';
  const soft=i%6===0&&q.team!==g.teamId;
  const stops:CompoundPlan[]=soft?[{lap:Math.round(L*.28),tyre:'H'},{lap:Math.round(L*.72),tyre:'M'}]:opening;
  return cleanRun(g,q.driver,pace(q.driver)+paceOffset(mode),wear,i,soft?'S':'M',stops,drag(q.driver),mode,risk>.75);
 }));
 const gridTime=(startPos*8-4)*base/tr.length+tr.length/base/14;
 const hazard=grid.reduce((sum,q)=>{
  const car=teamOf(g,q.team).car;
  return sum+.000007*(1+(100-car.reliability)*.04)*.85*.7;
 },0);
 const flagRate=1-Math.exp(-hazard*base*L);
 const perSec=Object.fromEntries((['S','M','H','I','W'] as Tyre[]).map(t=>[t,wearRate(tr,team.car,t,driver.tyreManagement,me.pace,1)])) as Record<Tyre,number>;
 const n=32;
 const paths=Array.from({length:n},(_,index)=>{
  const k=index+1;
  let wet=w.wet?.58:0,target=wet,next=500+1000*sample(k,2),end=0;
  let flag='green',until=0,exposure=0,threshold=-Math.log(1-sample(k,17)),count=0;
  let stopped=false;
  const laps=[];
  for(let lap=1;lap<=L;lap++){
   const sec=lap*base;
   if(sec>=next){
    const j=k+41*++end;
    target=sample(j,3)<tr.rainChance?Math.min(1,1.1*sample(j,5)):0;
    next+=650+1500*sample(j,7);
   }
   wet+=clamp(target-wet,-.0008*base,.0015*base);
   if(sec>=until){
    flag='green';
    exposure+=hazard*base*(wet>.2?1.4:1);
    if(exposure>=threshold){
     threshold-=Math.log(1-sample(k+43*++count,7));
     flag=sample(k+lap*43,13)<.68?'SC':'VSC';
     until=sec+(flag==='SC'?130:65);
    }
   }
   if(wet<.82)stopped=false;
   const pause=!stopped&&wet>.92&&sample(lap*43+k,13)<1-Math.exp(-.0008*base)?150:0;
   if(pause)stopped=true;
   laps.push({wet,flag,pause,share:flag==='green'?0:Math.min(1,(until-sec)/base)});
  }
  return {laps,scale:wear*(1+spread*(sample(k,5)*2-1)),traffic:sample(k,7)};
 });
 return {flagRate,estimate(start:Tyre,plan:CompoundPlan[]){
  const strategy={...me,autoPit:true,pitNext:null,plan};
  const clean=cleanRun(g,id,base,wear,startPos-1,start,plan,drag(id));
  const samples=paths.map(({laps,scale,traffic})=>{
   const c={strategy,tyre:start,wear:100,stintLaps:0,stock:{...w.tyres[id]},used:[start],lap:0};
   c.stock[start]--;
   let adjustment=0,elapsed=gridTime,fuel=100,energy=100,loss=0,delay=0;
   for(const {wet,flag,pause,share} of laps){
    const wetRate=c.tyre==='I'&&wet<.15||c.tyre==='W'&&wet<.4?2.5:1;
    const rate=perSec[c.tyre]*scale*wetRate*(1-share*(flag==='SC'?.5:0));
    const midWear=Math.max(0,c.wear-rate*base*.5);
    let lap=(base+tyreLoss(c.tyre,midWear)+wetPenalty(c.tyre,wet)+fuel*.014)*shape;
    if(me.energy==='harvest')lap/=.98;
    if(me.energy==='deploy'){
     const use=lap*(.06+.19*straight),fraction=Math.min(1,Math.max(0,energy-5)/use);
     lap/=1+.025*fraction;energy=clamp(energy-use*fraction+lap*(1-fraction)*(.1-.135*straight));
    }
    const slowed=flag==='SC'?Math.max(lap,tr.length/32):flag==='VSC'?lap/.6:lap;
    const duration=lap+base*share*(1-lap/slowed);
    adjustment+=duration-lap+pause+wetPenalty(c.tyre,wet)*shape;
    elapsed+=duration+pause;
    c.wear=Math.max(0,c.wear-rate*duration*.88);
    const next=choosePit(c,{weather:{wetness:wet},targetLaps:L,kind:'race',flag},tr);
    const stop=next&&c.lap<L-1;
    fuel=Math.max(0,fuel-duration*(stop?.82:1)*100/(L*tr.lapTime)*(me.pace==='push'?1.015:.98));
    if(next&&stop){
     const same=mate&&w.strategies[mate]?.plan.some(p=>p.lap===c.lap+1);
     const wait=same?queueDelay(1,3+crew.mean):0;
     // Replace the .88 to .06 part of the lap with the time spent in the pit lane.
     const cost=rawLoss+.18*(Math.max(70,tr.lapTime)-duration)+traffic*6*(1-tr.overtaking);
     if(wet>.22||c.tyre==='W'||c.tyre==='I')adjustment+=cost*.6;
     elapsed+=cost+(seat===1?wait:0);loss+=cost+wait;delay+=wait;
     c.stock[next]--;c.tyre=next;c.used.push(next);c.wear=100;c.stintLaps=0;
    }else{c.wear=Math.max(0,c.wear-rate*duration*.12);c.stintLaps++;}
    c.lap++;
   }
   // Lapped cars are classified at their first crossing after the winner. Use the field's qualifying
   // pace gap, without inspecting the future order, other crews' plans or actual race events.
   const finish=Math.min(clean,leader)+adjustment;
   const crossing=elapsed/L;
   const classified=elapsed-Math.floor(Math.max(0,elapsed-finish)/crossing)*crossing;
   // Use the actual lap crossings estimate for the dry baseline. Wet tyre changes introduce
   // a different path, where the first crossing after the projected leader is more useful.
   const clear=clean-Math.floor(Math.max(0,clean-leader)/(clean/L))*clean/L;
   const time=Math.min(finish+crossing,Math.max(finish,.5*(clear+adjustment)+.5*classified));
   return {time,loss,delay};
  }).sort((a,b)=>a.time-b.time);
  const mean=(k:'loss'|'delay')=>samples.reduce((s,v)=>s+v[k],0)/n;
  return {expected:(samples[15].time+samples[16].time)/2,lower:Math.min(samples[1].time,leader),upper:samples[30].time,joint:mean('loss')+(mate?w.strategies[mate]?.plan.length??0:0)*(rawLoss+3*(1-tr.overtaking)),queue:mean('delay')};
 }};
}
