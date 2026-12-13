import {train,crewStats,service,drill} from './crew';
import {healthDay,healthExposure} from './health-adapter';
import {ensureRosters} from './game';
import {captainEffects} from './manager-features';
import {coachProfile} from './coaching-profiles';
import type {Car,Game,PracticeInsight,PracticeProgram,QualifyingResult,Race,RaceCar,RaceResult,Strategy,Track,Tyre} from './types';
import {carScore,chassisWear} from './circuit';
import {TYRES,defaultStrategy} from './data';
import {addDays,clamp,driverControl,driverOf,news,random,staffSkill,teamOf,trackOf} from './common';
export const SIM_SECONDS_PER_REAL_SECOND=12;
export const qualifyingAdvancers=(entrants:number)=>Math.min(entrants,10+Math.ceil(Math.max(0,entrants-10)/2));
export function prepareWeekend(g:Game){
 if(g.round>=g.calendar.length)throw Error('시즌이 끝났습니다. 다음 시즌을 준비하세요.');
 if(g.weekend&&g.weekend.stage!=='complete')throw Error('진행 중인 주말을 먼저 마치세요.');
 healthDay(g);ensureRosters(g);
 const track=trackOf(g),sprint=g.calendar[g.round].sprint,wet=random(g)<track.rainChance*.5,tyres:Record<string,Record<Tyre,number>>={},strategies:Record<string,Strategy>={};
 for(const t of g.teams)for(const id of t.drivers){tyres[id]={S:sprint?6:8,M:sprint?4:3,H:2,I:sprint?6:5,W:2};strategies[id]=defaultStrategy(track.laps,false,wet);}
 // GP-03: the weekend's true tyre wear varies; every team only knows its practice estimate of it.
 const wearFactor=Math.round((.88+random(g)*.24)*1000)/1000;
 g.weekend={round:g.round,stage:'practice',practiceDone:false,setup:[55,55],grid:[],sprintGrid:[],practiceTimes:[],tyres,strategies,wet,race:null,wearFactor};
 news(g,`${track.name} 주말에 도착했습니다.`);
}
/** Lap time lost to an imperfect setup. Weekends saved before the shared rule keep the old behaviour until they end. */
export function setupLoss(w:{setup:[number,number];setups?:Record<string,[number,number]>},team:string,seat:number,own:boolean){const value=w.setups?w.setups[team]?.[seat]??w.setup[seat]:own?w.setup[seat]:100;return (100-value)*.02;}
// GP-02: the car's areas are weighed by the circuit (lib/circuit.ts); the same rule for every team.
export function paceTime(g:Game,id:string,qualifying=false){const d=driverOf(g,id),t=teamOf(g,d.team!),tr=trackOf(g),car=t.car;const skill=qualifying?d.qualifying:d.pace;const score=carScore(car,tr)+skill*.1;return tr.lapTime+(95-score)*.17+(95-skill)*.07+(100-d.fitness)*.018+(100-d.sharpness)*.012;}
/** GP-03 practice programmes. One table for every team: what the programme buys (setup, tyre information, sharpness) and what it costs (tyre sets, fitness, car wear). */
export const PRACTICE:Record<PracticeProgram,{setup:number;confidence:number;sharpness:number;fitness:number;condition:number;extra:Partial<Record<Tyre,number>>}>={
 balanced:{setup:0,confidence:.55,sharpness:4,fitness:2,condition:0,extra:{}},
 setup:{setup:4,confidence:.35,sharpness:4,fitness:3,condition:1,extra:{}},
 longRun:{setup:-2,confidence:.9,sharpness:4,fitness:4,condition:3,extra:{M:1}},
 qualifying:{setup:0,confidence:.3,sharpness:8,fitness:2,condition:0,extra:{S:1}},
};
export const PRACTICE_PROGRAMS=Object.keys(PRACTICE) as PracticeProgram[];
/** Rivals (and an owner's hired director) choose by the circuit and their engineer, then pay the same costs. */
export function aiPracticeProgram(track:Track,engineer:number):PracticeProgram{return track.tyreWear>=1.7?'longRun':track.overtaking<.45?'qualifying':engineer<72?'setup':'balanced';}
/** Wear-factor uncertainty left after practice: the true factor lies within estimate ± this share. */
export const wearSpread=(confidence:number)=>(1-confidence)*.25;
export function insightOf(w:{insight?:Record<string,PracticeInsight>},team:string):PracticeInsight{return w.insight?.[team]??{program:'balanced',tyreConfidence:0,wearEstimate:1};}
export function practice(g:Game){const w=g.weekend;if(!w||w.stage!=='practice')throw Error('연습 세션이 아닙니다.');
 for(const t of g.teams){if(t.id!==g.teamId)drill(t).mode=(t.crewDrill?.fatigue||0)>52?'rest':g.round%2?'speed':'precision';train(t,g.day);}
 w.practiceTimes=g.teams.flatMap(t=>t.drivers.map(id=>({driver:id,time:paceTime(g,id)+random(g)*1.8}))).sort((a,b)=>a.time-b.time);
 const t=teamOf(g),tr=trackOf(g),programOf=(team:typeof t)=>team.id===t.id?w.practicePlan??'balanced':aiPracticeProgram(tr,staffSkill(g,team,'engineer')),truth=w.wearFactor??1;
 const setupValue=(skill:number,team:typeof t)=>Math.min(99,Math.round(78+skill*.16+random(g)*5+PRACTICE[programOf(team)].setup));
 const skill=staffSkill(g,t,'engineer');w.setup=[setupValue(skill,t),setupValue(skill,t)];
 // Same rule for every team: the race engineer's skill plus the same spread. The user's cars are no longer the only ones with a setup loss.
 w.setups={};w.insight={};for(const team of g.teams){const s=staffSkill(g,team,'engineer');w.setups[team.id]=team.id===t.id?[w.setup[0],w.setup[1]]:[setupValue(s,team),setupValue(s,team)];
  const program=programOf(team),p=PRACTICE[program];w.insight[team.id]={program,tyreConfidence:p.confidence,wearEstimate:Math.round(truth*(1+(random(g)*2-1)*wearSpread(p.confidence))*1000)/1000};
  team.drivers.forEach((_,seat)=>{team.car.condition[seat]=clamp(team.car.condition[seat]-p.condition);});}
 for(const id of Object.keys(w.tyres)){const supply=w.tyres[id];if(g.calendar[g.round].sprint){supply.S-=1;supply.M-=1;}else{supply.S-=4;supply.M-=1;supply.H-=1;}const d=driverOf(g,id),p=PRACTICE[w.insight[d.team??'']?.program??'balanced'];for(const [tyre,n] of Object.entries(p.extra))supply[tyre as Tyre]=Math.max(1,supply[tyre as Tyre]-(n??0));d.sharpness=clamp(d.sharpness+p.sharpness);d.fitness=clamp(d.fitness-p.fitness);}
 w.practiceDone=true;w.stage=g.calendar[g.round].sprint?'sprintQualifying':'qualifying';if(!g.calendar[g.round].sprint)g.day=addDays(g.calendar[g.round].date,-1);healthDay(g);news(g,'주행 데이터를 확보했습니다. 엔지니어가 두 차량의 기본 세팅을 조정했습니다.');
}
export function qualify(g:Game){const w=g.weekend;if(!w||!['qualifying','sprintQualifying'].includes(w.stage))throw Error('예선 순서가 아닙니다.');const sprint=w.stage==='sprintQualifying';healthDay(g);ensureRosters(g);
 const rows:QualifyingResult[]=g.teams.flatMap(t=>t.drivers.map((id,seat)=>{const d=driverOf(g,id);return {driver:id,team:t.id,q1:Math.round((paceTime(g,id,true)+(100-d.consistency)*random(g)*.035+(w.wet?12+(100-d.wet)*.12:0))*1000)/1000,q2:null,q3:null,position:0,penalty:sprint?0:t.car.gridPenalty[seat],eligible:true};}));
 const q2Count=qualifyingAdvancers(rows.length);rows.sort((a,b)=>a.q1-b.q1);for(const r of rows.slice(0,q2Count)){const d=driverOf(g,r.driver);r.q2=Math.round((paceTime(g,d.id,true)-.2+(100-d.consistency)*random(g)*.035+(w.wet?11+(100-d.wet)*.12:0))*1000)/1000;}
 const q2=rows.slice(0,q2Count).sort((a,b)=>a.q2!-b.q2!);for(const r of q2.slice(0,10)){const d=driverOf(g,r.driver);r.q3=Math.round((paceTime(g,d.id,true)-.35+(100-d.consistency)*random(g)*.035+(w.wet?10+(100-d.wet)*.12:0))*1000)/1000;}
 const sorted=[...q2.slice(0,10).sort((a,b)=>a.q3!-b.q3!),...q2.slice(10),...rows.slice(q2Count)];sorted.forEach((r,i)=>r.position=i+1);
 if(!sprint){for(const row of sorted){row.eligible=w.wet||row.q1<=rows[0].q1*1.07||!!w.practiceTimes.find(p=>p.driver===row.driver&&p.time<=rows[0].q1*1.07);const d=driverOf(g,row.driver);for(const stat of [d.stats,d.career,teamOf(g,row.team).stats]){stat.qualifyingFinishes??=[];stat.qualifyingFinishes[row.position-1]=(stat.qualifyingFinishes[row.position-1]??0)+1;}if(!row.eligible)news(g,`${d.name} · 107% 기준 초과로 그랑프리 출전 불가`);}const pole=driverOf(g,sorted[0].driver);pole.stats.poles++;pole.career.poles++;const poles=teamOf(g,sorted[0].team);poles.stats.poles++;}
 // Preserve qualifying positions; grid order below incorporates engine penalties.
 if(sprint){w.sprintGrid=sorted;w.stage='sprint';g.day=addDays(g.calendar[g.round].date,-1);}else{w.grid=sorted;w.stage='race';}
 for(const row of sorted){const stock=w.tyres[row.driver];if(sprint){stock.M=Math.max(1,stock.M-1);if(row.q3!==null)stock.S=Math.max(1,stock.S-1);}else stock.S=Math.max(1,stock.S-2);}
 news(g,`${sprint?'스프린트 예선':'예선'} 1위: ${driverOf(g,sorted[0].driver).name} · ${sorted[0].q3?.toFixed(3)}초`);
}
export function startRace(g:Game,now=Date.now(),seed?:number){const w=g.weekend;if(!w||!['sprint','race'].includes(w.stage)||w.race)throw Error('출발할 레이스가 없습니다.');
 const tr=trackOf(g),kind=w.stage as 'sprint'|'race',laps=kind==='sprint'?Math.ceil(100000/tr.length):tr.laps;
 g.day=kind==='race'?g.calendar[g.round].date:addDays(g.calendar[g.round].date,-1);healthDay(g);ensureRosters(g);
 const grid=[...(kind==='sprint'?w.sprintGrid:w.grid)].sort((a,b)=>(a.position+a.penalty)-(b.position+b.penalty)||a.position-b.position);
 const initialSeed=seed??Math.floor(random(g)*4294967295),rng={seed:initialSeed};const wetness=w.wet?.58:0;
 const cars:RaceCar[]=grid.map((q,i)=>{const t=teamOf(g,q.team),seat=t.drivers.indexOf(q.driver),stock=structuredClone(w.tyres[q.driver]);let tyre:Tyre=wetness>.25?'I':kind==='sprint'?'M':i%6===0?'S':'M';
  const controlled=t.id===g.teamId&&driverControl(g);if(controlled)tyre=w.strategies[q.driver].startTyre;if(stock[tyre]<=0)tyre=(['M','H','S','I','W'] as Tyre[]).find(x=>stock[x]>0)??'H';stock[tyre]--;const strategy=structuredClone(w.strategies[q.driver]);if(kind==='sprint')strategy.plan=[];if(!controlled){const skill=staffSkill(g,t,'principal'),head=t.id===g.teamId?g.office?.staff.find(p=>p.role==='manager'):undefined,profile=coachProfile(head?.name||g.staff.find(s=>s.team===t.id&&s.role==='principal')?.name,head?.style);const estimate=clamp(insightOf(w,t.id).wearEstimate,.8,1.25);strategy.plan=kind==='sprint'?[]:[{lap:clamp(Math.round(laps*(.48-(profile.risk-.5)*.16+(100-skill)*.0015)/estimate),4,laps-3),tyre:tyre==='H'?'M':'H'}];strategy.pace=profile.risk>.7?'push':profile.risk<.35?'save':'balanced';strategy.energy=profile.risk>.75?'deploy':'balanced';strategy.autoPit=true;}
  if(kind==='race'&&tyre==='S'&&t.id!==g.teamId)strategy.plan=[{lap:Math.round(laps*.28),tyre:'H'},{lap:Math.round(laps*.72),tyre:'M'}];
  return {driver:q.driver,team:q.team,seat,grid:i+1,distance:-i*8-4,previousDistance:-i*8-4,speed:0,lap:0,lapStarted:0,lastLap:0,bestLap:0,sectors:[],tyre,wear:100,used:[tyre],stock,setsUsed:1,stintLaps:0,stops:0,pit:null,penalty:0,penaltyServed:0,status:q.eligible===false?'dns':'running',reason:q.eligible===false?'107% 예선 기준 초과':'',finishTime:null,energy:100,fuel:kind==='race'?100:35,damage:Math.max(0,50-t.car.condition[seat]),strategy,overtakeReady:false,line:i%2===0?-4:4,nextLine:0};});
 w.race={kind,seed:rng.seed,initialSeed,elapsed:0,wallTime:now,fraction:0,speed:4,paused:false,finished:false,applied:false,cars,events:[{time:0,lap:1,text:'소등. 레이스가 시작됐습니다.',kind:'race'}],weather:{wetness,target:wetness,nextChange:500+random(rng)*1000},flag:'green',flagUntil:0,redTotal:0,greenLaps:0,greenStreak:0,greenLapClean:true,leaderLaps:0,targetLaps:laps,checkered:false,results:[],checkpoint:structuredClone(cars),initialWetness:wetness};
}
/** Lap time added by the tyre: compound pace plus the wear cliff. Shared by raceTick and the strategy outlook. */
export function tyreLoss(tyre:Tyre,wear:number){return TYRES[tyre].pace+Math.max(0,75-wear)*.05+Math.max(0,25-wear)*.2;}
export const paceOffset=(pace:Strategy['pace'])=>pace==='push'?-.65:pace==='save'?.95:0;
/** Tyre wear per simulated second. Shared by raceTick and the strategy outlook; `factor` is the weekend's wear factor (or a team's estimate of it). */
export function wearRate(tr:Track,car:Pick<Car,'chassis'>,tyre:Tyre,tyreManagement:number,pace:Strategy['pace'],factor:number,wet=0,sc=false){return 100/(TYRES[tyre].life*tr.lapTime)*tr.tyreWear/1.5*(1+(100-tyreManagement)*.006)*(pace==='push'?1.3:pace==='save'?.75:1)*(sc?.5:1)*(tyre==='I'&&wet<.15||tyre==='W'&&wet<.4?2.5:1)*factor*chassisWear(car,tr);}
/** Seconds lost to a pit stop compared with staying out (the same terms as the pit duration in raceTick). */
export function pitStopLoss(g:Game,team:string){const t=teamOf(g,team),tr=trackOf(g),v=Math.min(98,tr.length/tr.lapTime);return crewStats(g,t).mean+tr.pitLoss+(100-staffSkill(g,t,'pit'))*.045-(t.facilities.pitCentre-3)*.2+Math.max(0,v-80/3.6)**2/14/v;}
// (the last term: pulling away from the 80 km/h pit exit at the race's acceleration limit of 7 m/s per second)
function event(r:Race,text:string,kind:'race'|'pit'|'flag'|'penalty'|'weather'='race'){r.events.unshift({time:r.elapsed,lap:r.leaderLaps+1,text,kind});if(r.events.length>120)r.events.length=120;}
export function raceOrder(r:Race){return [...r.cars].sort((a,b)=>{if(a.status==='dsq'&&b.status!=='dsq')return 1;if(b.status==='dsq'&&a.status!=='dsq')return -1;if(a.status==='finished'&&b.status==='finished')return a.finishTime!-b.finishTime!;return b.distance-a.distance;});}
function availableTyre(c:Pick<RaceCar,'stock'>,target:Tyre):Tyre|null{if(c.stock[target]>0)return target;return (['H','M','S','I','W'] as Tyre[]).find(t=>c.stock[t]>0&&((target==='I'||target==='W')?t==='I'||t==='W':t==='S'||t==='M'||t==='H'))??null;}
export function wetPenalty(tyre:Tyre,wet:number){
 return tyre==='I'?(wet<.12?8:wet>.8?5:0):tyre==='W'?(wet<.4?13:wet<.7?5:0):wet*35;
}
export const queueDelay=(arrival:number,free:number)=>Math.max(0,free-arrival);
export function choosePit(c:Pick<RaceCar,'strategy'|'tyre'|'lap'|'stock'|'stintLaps'|'used'|'wear'>,r:{weather:{wetness:number};targetLaps:number;kind:string;flag:string},tr:ReturnType<typeof trackOf>):Tyre|null{
 if(c.strategy.pitNext)return availableTyre(c,c.strategy.pitNext);
 if(!c.strategy.autoPit)return null;
 const wet=r.weather.wetness,required:Tyre=wet>.75?'W':wet>.22?'I':c.lap>r.targetLaps*.7?'S':'M';
 if((wet>.28&&c.tyre!=='I'&&c.tyre!=='W')||(wet<.13&&(c.tyre==='I'||c.tyre==='W'))||(wet>.82&&c.tyre==='I')||(wet<.5&&c.tyre==='W'))return availableTyre(c,required);
 const plan=c.strategy.plan.find(p=>p.lap<=c.lap+1&&p.lap>c.lap-c.stintLaps+1);
 if(plan&&r.kind==='race'&&wet<.2&&c.stintLaps>4)return availableTyre(c,plan.tyre);
 const different=c.used.every(x=>x===c.used[0])&&!c.used.some(x=>x==='I'||x==='W');
 if(r.kind==='race'&&different&&c.lap>=r.targetLaps-3)return availableTyre(c,c.tyre==='H'?'M':'H');
 if(c.wear<24&&r.targetLaps-c.lap>3&&c.stintLaps>3)return availableTyre(c,wet>.22?required:r.targetLaps-c.lap<15?'S':'H');
 if(r.flag!=='green'&&c.stintLaps>12&&c.wear<65&&r.targetLaps-c.lap>7)return availableTyre(c,wet>.22?required:'H');
 return null;
}
export function raceTick(g:Game){const r=g.weekend?.race;if(!r||r.finished)return;const tr=trackOf(g);r.elapsed++;
 if(r.elapsed>=r.weather.nextChange){r.weather.nextChange=r.elapsed+650+random(r)*1500;const before=r.weather.target;r.weather.target=random(r)<tr.rainChance?clamp(random(r)*1.1,0,1):0;if(Math.abs(before-r.weather.target)>.2)event(r,r.weather.target>.2?'빗방울이 굵어집니다. 젖은 노면 전략을 확인하세요.':'비가 잦아들고 노면이 마르기 시작합니다.','weather');}
 r.weather.wetness+=clamp(r.weather.target-r.weather.wetness,-.0008,.0015);
 if(r.flag!=='green'&&r.elapsed>=r.flagUntil){event(r,'그린 플래그. 레이스가 재개됩니다.','flag');r.flag='green';}
 // A weather interruption belongs to the track, irrespective of how many drivers are still running.
 if(r.weather.wetness<.82&&r.weather.interrupted)delete r.weather.interrupted;
 if(r.flag==='green'&&r.weather.wetness>.92&&!r.weather.interrupted&&random(r)<.0008){
  r.weather.interrupted=true;r.flag='red';r.greenLapClean=false;r.greenStreak=0;r.flagUntil=r.elapsed+150;
  event(r,'폭우로 레드 플래그. 레이스 일시 중단.','flag');
 }
 if(r.flag==='red'){r.redTotal++;if(r.elapsed>=(r.kind==='sprint'?5400:10800))finishRace(g,true);return;}
 const prior=[...r.cars].filter(c=>c.status==='running').sort((a,b)=>b.distance-a.distance),old=new Map(r.cars.map(c=>[c.driver,c.distance]));
 for(let index=0;index<prior.length;index++){
  const c=prior[index],d=driverOf(g,c.driver),t=teamOf(g,c.team);c.previousDistance=c.distance;c.nextLine=0;
  if(c.pit){const p=c.pit;p.elapsed++;const travel=p.duration-3;const entryRun=p.ready??travel*.5;
   if(p.elapsed>=entryRun&&!p.serviced){c.tyre=p.tyre;c.used.push(p.tyre);c.stock[p.tyre]--;c.wear=100;c.stintLaps=0;c.setsUsed++;c.stops++;c.damage=Math.max(0,c.damage-25);p.serviced=true;}
   let f=p.elapsed<entryRun?p.elapsed/travel:p.elapsed<entryRun+3?.5:(p.elapsed-3)/travel;c.distance=p.entry+(p.exit-p.entry)*clamp(f,0,1);c.speed=p.elapsed>=entryRun&&p.elapsed<entryRun+3?0:80/3.6;
   if(p.elapsed>=p.duration){c.distance=p.exit;c.pit=null;event(r,`${d.short} 피트 아웃 · ${TYRES[c.tyre].name}`,'pit');}
  }else{
   const frac=((Math.max(0,c.distance)%tr.length)/tr.length),profile=tr.profile[Math.floor(frac*tr.profile.length)%tr.profile.length];
   const wet=r.weather.wetness,wetLoss=wetPenalty(c.tyre,wet);
   const own=c.team===g.teamId;const pace=paceOffset(c.strategy.pace);
   let lap=paceTime(g,c.driver)+tyreLoss(c.tyre,c.wear)+wetLoss+pace+c.damage*.045+setupLoss(g.weekend!,c.team,c.seat,own)+(c.fuel/100)*1.4;
   const leadership=captainEffects(g,c.team,g.drivers.filter(d=>d.team===c.team),r.cars.filter(x=>x.team===c.team&&x.status==='running').map(x=>x.driver)).leadership;let desired=(tr.length/lap)*profile*(1+leadership*.000035);const ahead=prior[index-1];const gap=ahead?(old.get(ahead.driver)!-old.get(c.driver)!)/Math.max(25,c.speed):10;
   // Detection is sampled at the final part of each lap, rather than granting a permanent boost.
   if(frac>.97)c.overtakeReady=gap>0&&gap<=1&&r.leaderLaps>=2&&r.flag==='green';
   const straight=profile>1.12;
   if(c.strategy.energy==='deploy'&&c.energy>5){desired*=1.025;c.energy-=straight?.25:.06;}else if(c.strategy.energy==='harvest'){desired*=.98;c.energy+=.3;}else c.energy+=straight?-.035:.1;
   if(c.overtakeReady&&straight&&c.energy>5&&r.flag==='green'){desired*=1.035;c.energy-=.1;c.nextLine=3;}
   c.energy=clamp(c.energy);
   if(r.flag==='SC')desired=32;else if(r.flag==='VSC')desired*=.6;
   c.speed=clamp(desired,c.speed-8,c.speed+7);c.speed=clamp(c.speed,5,98);
   const oldDistance=c.distance;let next=c.distance+c.speed;
   if(ahead&&!ahead.pit&&ahead.status==='running'){
    const front=ahead.distance;const close=old.get(ahead.driver)!-oldDistance;
    if(close>0&&next>front-6){
     const permitted=r.flag==='green'&&(straight||tr.overtaking>.65)&&c.strategy.teamOrder!=='hold';
     const teammate=ahead.team===c.team;const chance=.012+tr.overtaking*.05+(d.racecraft-driverOf(g,ahead.driver).racecraft)*.001+(c.wear-ahead.wear)*.001+(c.overtakeReady?.02:0)+(teammate&&ahead.strategy.teamOrder==='swap'?.5:0);
     if(permitted&&random(r)<chance){next=Math.max(next,front+5);c.nextLine=5;const recent=r.events.filter(e=>r.elapsed-e.time<=18&&e.text.startsWith(d.short+' →')).length;
 event(r,`${d.short} → ${driverOf(g,ahead.driver).short} 추월! 안쪽 라인을 지켜냅니다.`);
 if(recent>=1&&!r.events.some(e=>r.elapsed-e.time<18&&e.text.includes('[대역전]')&&e.text.includes(d.short)))event(r,`[대역전] ${d.short}, 짧은 순간 ${recent+1}대를 연속 추월합니다!`);}else{next=Math.min(next,front-7);c.speed=Math.max(5,next-oldDistance);c.nextLine=-2;}
    }
   }
   // Blue flags: a backmarker leaves a separate line and yields to a faster lead-lap car.
   for(const other of r.cars){if(other.driver===c.driver||other.status!=='running'||other.pit||other.distance-c.distance<tr.length*.8)continue;const local=((other.distance-c.distance)%tr.length+tr.length)%tr.length;if(local>tr.length-45){c.nextLine=-5;c.speed*=.88;next=Math.min(next,c.distance+c.speed);break;}}
   c.distance=Math.max(oldDistance,next);
   const wearPerSecond=wearRate(tr,t.car,c.tyre,d.tyreManagement,c.strategy.pace,g.weekend!.wearFactor??1,wet,r.flag==='SC');c.wear=clamp(c.wear-wearPerSecond);
   c.fuel=Math.max(0,c.fuel-100/(tr.laps*tr.lapTime)*(c.strategy.pace==='push'?1.015:.98));
   const hazard=(1+(100-t.car.reliability)*.04+c.damage*.08+Math.max(0,t.car.engineUses[c.seat]-5)*.4)*(c.strategy.pace==='push'?1.35:.85)*(wet>.2?1.4:1);
   if(r.flag==='green'&&random(r)<.000007*hazard){c.status='retired';c.reason=random(r)<.5?'기계 고장':'충돌';c.speed=0;event(r,`${d.short} 리타이어 · ${c.reason}`,'flag');if(random(r)<.7){r.flag=random(r)<.68?'SC':'VSC';r.flagUntil=r.elapsed+(r.flag==='SC'?130:65);r.greenLapClean=false;r.greenStreak=0;event(r,r.flag==='SC'?'세이프티카 출동 · 추월 금지':'버추얼 세이프티카 · 감속','flag');}continue;}
   if(r.flag==='green'&&random(r)<.000003*(c.strategy.pace==='push'?2:1)){c.penalty+=5;event(r,`${d.short} 트랙 리밋 위반 · 5초 페널티`,'penalty');}
   if(frac<.88&&((c.distance%tr.length)/tr.length)>=.88&&!r.checkered){const tyre=choosePit(c,r,tr);if(tyre){const lapIndex=Math.floor(c.distance/tr.length),entry=lapIndex*tr.length+tr.length*.88,exit=(lapIndex+1)*tr.length+tr.length*.06;const normal=(exit-entry)/(tr.length/Math.max(70,tr.lapTime));const crew=staffSkill(g,t,'pit');const pending=c.penalty-c.penaltyServed;let duration=normal+tr.pitLoss+(100-crew)*.045-(t.facilities.pitCentre-3)*.2+pending;const serviceDelta=service(g,t,r.initialSeed,c.seat,c.stops);
     const arrival=(duration-pending-3)*.5,stall=r.cars.find(o=>o.team===c.team&&o.driver!==c.driver&&o.pit)?.pit;
     const wait=stall?queueDelay(arrival,(stall.ready??(stall.duration-3)*.5)+3-stall.elapsed):0;
     duration=Math.round(duration+wait+serviceDelta);
     c.pit={elapsed:0,duration,entry,exit,tyre,serviced:false,ready:arrival+pending+wait+serviceDelta};c.distance=entry;c.penaltyServed=c.penalty;c.strategy.pitNext=null;event(r,`${d.short} 피트 인 · ${TYRES[tyre].name}${pending?` · 페널티 ${pending}초 이행`:''}`,'pit');}}
  }
  c.line+=(c.nextLine-c.line)*.22;
  const lap=Math.floor(Math.max(0,c.distance)/tr.length);
  if(lap>c.lap){const crossed=r.elapsed-Math.max(0,c.distance-lap*tr.length)/Math.max(5,c.speed);const time=crossed-c.lapStarted;c.lastLap=time;c.lapStarted=crossed;if(!c.pit&&r.flag==='green'&&(c.bestLap===0||time<c.bestLap))c.bestLap=time;c.lap=lap;c.stintLaps++;
   if(lap>r.leaderLaps){r.leaderLaps=lap;if(r.flag==='green'&&r.greenLapClean){r.greenStreak++;r.greenLaps=Math.max(r.greenLaps,r.greenStreak);}else r.greenStreak=0;r.greenLapClean=r.flag==='green';if(lap>=r.targetLaps||r.elapsed-r.redTotal>=(r.kind==='sprint'?3600:7200))r.checkered=true;}
   if(r.checkered){c.status='finished';c.finishTime=crossed;c.speed=0;}
  }
 }
 if(r.elapsed>=(r.kind==='sprint'?5400:10800)||!r.cars.some(c=>c.status==='running'))finishRace(g,r.elapsed>=(r.kind==='sprint'?5400:10800));
}
export function championshipPoints(kind:'race'|'sprint',completed:number,scheduled:number,greenLaps:number){if(greenLaps<2)return [];
 const ratio=completed/scheduled;if(kind==='sprint')return ratio>=.5?[8,7,6,5,4,3,2,1]:[];
 if(ratio<.25)return [6,4,3,2,1];if(ratio<.5)return [13,10,8,6,5,4,3,2,1];if(ratio<.75)return [19,14,12,10,8,6,4,3,2,1];return [25,18,15,12,10,8,6,4,2,1];}
export function finishRace(g:Game,early=false){const r=g.weekend?.race;if(!r||r.finished)return;const winnerLaps=Math.max(...r.cars.map(c=>c.lap));
 for(const c of r.cars){if(c.status==='running'){c.status='finished';c.finishTime=r.elapsed;}if(r.kind==='race'&&!c.used.some(t=>t==='I'||t==='W')&&new Set(c.used).size<2&&c.status==='finished'){if(early){c.penalty+=30;event(r,`${driverOf(g,c.driver).short} 타이어 규정 · 30초 가산`,'penalty');}else{c.status='dsq';c.reason='서로 다른 드라이 타이어 미사용';event(r,`${driverOf(g,c.driver).short} 타이어 규정 위반 · 실격`,'penalty');}}}
 const order=[...r.cars].sort((a,b)=>(a.status==='dsq'?1:0)-(b.status==='dsq'?1:0)||b.lap-a.lap||(a.finishTime??1e9)+(a.penalty-a.penaltyServed)-((b.finishTime??1e9)+(b.penalty-b.penaltyServed))||b.distance-a.distance);
 const valid=order.filter(c=>c.status!=='dsq'&&c.status!=='dns'&&c.lap>=Math.floor(winnerLaps*.9));const fastest=order.filter(c=>c.bestLap>0&&c.status!=='dsq').sort((a,b)=>a.bestLap-b.bestLap)[0];const points=championshipPoints(r.kind,winnerLaps,r.targetLaps,r.greenLaps);const winTime=(valid[0]?.finishTime??r.elapsed)+(valid[0]?.penalty??0)-(valid[0]?.penaltyServed??0);
 r.results=order.map((c,i)=>{const classified=valid.includes(c),pos=classified?valid.indexOf(c)+1:i+1,time=(c.finishTime??r.elapsed)+c.penalty-c.penaltyServed;return {driver:c.driver,team:c.team,position:pos,grid:c.grid,time,gap:c.status==='dsq'?'DSQ':!classified?'NC':i===0?'WINNER':c.lap<winnerLaps?`+${winnerLaps-c.lap} LAP`:`+${Math.max(0,time-winTime).toFixed(3)}`,laps:c.lap,points:classified?(points[pos-1]??0):0,status:c.status,classified,stops:c.stops,fastest:fastest?.driver===c.driver,bestLap:c.bestLap,penalty:c.penalty,tyres:c.used};});
 r.finished=true;r.paused=true;event(r,'체커드 플래그. 결과를 확인하고 확정하세요.','flag');
}
export function advanceRealtime(g:Game,now=Date.now()){const r=g.weekend?.race;if(!r||r.finished)return g;const elapsed=Math.max(0,now-r.wallTime);r.wallTime=now;if(r.paused)return g;const ticks=elapsed/1000*SIM_SECONDS_PER_REAL_SECOND*r.speed+r.fraction;const whole=Math.min(11000,Math.floor(ticks));r.fraction=ticks-Math.floor(ticks);for(let i=0;i<whole&&!r.finished;i++)raceTick(g);return g;}
export function instantRace(g:Game){const r=g.weekend?.race;if(!r)throw Error('시작한 레이스가 없습니다.');for(let i=0;i<11000&&!r.finished;i++)raceTick(g);if(!r.finished)finishRace(g,true);}
export function restartRace(g:Game,now=Date.now()){const w=g.weekend,r=w?.race;if(!w||!r||r.applied)throw Error('결과를 확정하기 전에만 다시 시작할 수 있습니다.');const cars=structuredClone(r.checkpoint),seed=Math.floor(random(g)*4294967295);w.race={...r,seed,initialSeed:seed,elapsed:0,wallTime:now,fraction:0,paused:false,finished:false,applied:false,cars,events:[{time:0,lap:1,text:'새로운 출발. 레이스를 다시 시작합니다.',kind:'race'}],weather:{wetness:r.initialWetness,target:r.initialWetness,nextChange:700},flag:'green',flagUntil:0,redTotal:0,greenLaps:0,greenStreak:0,greenLapClean:true,leaderLaps:0,checkered:false,results:[]};}
export function confirmRace(g:Game){const w=g.weekend,r=w?.race;if(!w||!r||!r.finished||r.applied)throw Error('확정할 결과가 없습니다.');
 for(const row of r.results){const d=driverOf(g,row.driver),t=teamOf(g,row.team);for(const s of [d.stats,d.career,t.stats]){s.points+=row.points;if(r.kind==='race'){if(row.status!=='dns')s.starts++;if(row.classified){s.finishes[row.position-1]=(s.finishes[row.position-1]||0)+1;if(row.position===1)s.wins++;if(row.position<=3)s.podiums++;}if(row.status==='retired')s.dnfs++;if(row.fastest)s.fastest++;}else if(row.position===1&&row.classified)s.sprintWins++;}
  const car=r.cars.find(c=>c.driver===d.id)!;w.tyres[d.id]=car.stock;if(row.status==='dns')continue;d.fitness=clamp(d.fitness-(r.kind==='race'?8:3));d.sharpness=clamp(d.sharpness+5);d.morale=clamp(d.morale+(row.position<row.grid?2:-1));t.car.condition[car.seat]=clamp(t.car.condition[car.seat]-(r.kind==='race'?9:3)-(row.status==='retired'?20:0));if(r.kind==='race'){t.car.engineUses[car.seat]++;t.car.gridPenalty[car.seat]=0;}}
 g.day=r.kind==='sprint'?addDays(g.calendar[g.round].date,-1):g.calendar[g.round].date;g.calendar[g.round].results[r.kind]=structuredClone(r.results);r.applied=true;
 for(const c of r.cars){
  const t=teamOf(g,c.team),rec=drill(t);
  for(let j=0;j<c.stops;j++){
   const delta=service(g,t,r.initialSeed,c.seat,j);
   rec.count=(rec.count||0)+1;rec.sum=(rec.sum||0)+delta;
   if(delta>=2)rec.slow=(rec.slow||0)+1;
  }
 }
 for(const t of g.teams){const d=drill(t);d.fatigue=Math.min(100,d.fatigue+4);d.date=g.day;}
 news(g,`${r.kind==='race'?'그랑프리':'스프린트'} 우승: ${driverOf(g,r.results.find(x=>x.classified)?.driver??r.results[0].driver).name}`);
 healthDay(g);for(const car of r.cars)if(car.reason==='충돌')healthExposure(g,driverOf(g,car.driver),'collision:'+g.calendar[g.round].date+':'+r.kind,1,.22,'collision');
 if(r.kind==='sprint'){w.stage='qualifying';w.race=null;}else{w.stage='complete';g.calendar[g.round].done=true;g.day=g.calendar[g.round].date;g.round++;}
}
