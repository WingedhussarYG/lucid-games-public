// Backlog DV-01 (succession per seat), DV-02 (ability-specific growth with finite training time and recovery) and
// DV-03 (limited special development programmes) for Pit Manager, on the shared development-plan module.
// DV-02: every week (Monday) each driver develops through developWeek(): the hours spent on each ability grow only that
// ability (scaled by age against the ability's own peak window and the room left to his potential), Grand Prix starts
// add experience to consistency, and past the peak window abilities decline (raw speed first). The user's team follows
// the user's weekly plan (12 hours including recovery); every other team and free agents follow the same rule with the
// team's default plan (their two weakest abilities first). Recovery hours restore fitness day by day, training costs it.
// DV-03: a programme takes 4 of a driver's weekly hours for 6 weeks, costs money, has a limited number of places (2),
// reports progress every week and ends in success, a small gain or no change (decided from the career seed, so the same
// save gives the same outcome).
import {successionPlan,developWeek,validateWeek,WEEKLY_HOURS,GAP_LABEL,ACTION_LABEL,PATH_LABEL,KIND_LABEL,type AbilityKind,type GrowthCurve,type TrainingWeek,type RolePlan} from './development-plan';
import type {Driver,Game,Team} from './types';
import {addDays,clamp,news,teamOf} from './common';
import {currentAbility,DRIVER_SKILLS} from './driver-development';
import {injuryDay,injuryFor} from './injury-status';
import {spend} from './game';
export {WEEKLY_HOURS,GAP_LABEL,ACTION_LABEL,PATH_LABEL,KIND_LABEL};
export type {TrainingWeek};
type Skill=(typeof DRIVER_SKILLS)[number];
export const SKILL_KIND:Record<Skill,AbilityKind>={pace:'physical',qualifying:'physical',racecraft:'technical',tyreManagement:'technical',wet:'technical',consistency:'mental'};
/** Racing curve: raw speed peaks earliest, race craft and tyre feel later, consistency last. */
export const RACING_CURVE:GrowthCurve={peak:{physical:[23,30],technical:[25,33],mental:[27,36]},rate:.5,decline:{physical:1.1,technical:.7,mental:.3}};
/** Old single-choice focus mapped to a plan (older saves and the quick presets). */
export const FOCUS_PLAN:Record<'recovery'|'simulator'|'racecraft',TrainingWeek>={
 recovery:{hours:{pace:1,qualifying:1,racecraft:1,tyreManagement:1,wet:1,consistency:1},recovery:6},
 simulator:{hours:{pace:3,qualifying:3,racecraft:1,tyreManagement:1,wet:1,consistency:1},recovery:2},
 racecraft:{hours:{pace:1,qualifying:1,racecraft:4,tyreManagement:2,wet:1,consistency:1},recovery:2}};
export const userPlan=(g:Game):TrainingWeek=>g.training.plan??FOCUS_PLAN[g.training.focus]??FOCUS_PLAN.recovery;
/** The default plan of every other team: the driver's two weakest abilities first, 2 hours of recovery. */
export function defaultPlan(d:Driver):TrainingWeek{const weak=[...DRIVER_SKILLS].sort((a,b)=>d[a]-d[b]).slice(0,2);return {hours:Object.fromEntries(DRIVER_SKILLS.map(k=>[k,weak.includes(k)?3:1])) as Record<string,number>,recovery:2};}
export function setTrainingPlan(g:Game,input:unknown){
 const raw=(input&&typeof input==='object'?input:{}) as {hours?:Record<string,unknown>;recovery?:unknown};
 const hours:Record<string,number>={};for(const k of DRIVER_SKILLS){const v=Number(raw.hours?.[k]??0);if(!Number.isFinite(v)||v<0||v>8)throw Error('훈련 시간을 확인하세요.');hours[k]=Math.round(v*2)/2;}
 const recovery=Number(raw.recovery);if(!Number.isFinite(recovery)||recovery<0||recovery>WEEKLY_HOURS)throw Error('회복 시간을 확인하세요.');
 const plan={hours,recovery:Math.round(recovery*2)/2};validateWeek(plan);g.training.plan=plan;news(g,`주간 훈련 계획 변경 · 훈련 ${trainingHours(plan)}시간 · 회복 ${plan.recovery}시간`);
}
export const trainingHours=(w:TrainingWeek)=>Object.values(w.hours).reduce((a,b)=>a+b,0);
/** A programme takes hours out of the driver's week: the plan's training hours shrink in proportion. */
function weekFor(g:Game,d:Driver):TrainingWeek{
 const base=d.team===g.teamId&&g.career.mode!=='owner'?userPlan(g):defaultPlan(d),prog=activeProgramme(g,d.id);if(!prog)return base;
 const total=trainingHours(base),left=Math.max(0,total-PROGRAMME_HOURS),k=total?left/total:0;
 return {hours:Object.fromEntries(Object.entries(base.hours).map(([a,h])=>[a,Math.round(h*k*10)/10])),recovery:base.recovery};
}
/** Daily condition from the plan: recovery restores fitness, training costs a little; pace/qualifying sim work keeps sharpness. */
export function conditionDay(g:Game,t:Team,d:Driver){
 const w=weekFor(g,d),train=trainingHours(w)+(activeProgramme(g,d.id)?PROGRAMME_HOURS:0),sim=(w.hours.pace||0)+(w.hours.qualifying||0);
 d.fitness=clamp(d.fitness+.5+w.recovery*.35-train*.08);d.sharpness=clamp(d.sharpness-.14+sim/6*(.35+t.facilities.simulator*.12));
}
const mondayOf=(day:string)=>{const t=Date.parse(day+'T12:00:00Z'),w=(new Date(t).getUTCDay()+6)%7;return new Date(t-w*86400000).toISOString().slice(0,10);};
/** Grand Prix starts of a driver in the 7 days up to `day` (race experience for the weekly development). */
function startsLastWeek(g:Game,id:string){const from=new Date(Date.parse(g.day+'T12:00:00Z')-7*86400000).toISOString().slice(0,10);return g.calendar.filter(r=>r.date>from&&r.date<=g.day).reduce((n,r)=>n+((r.results.race||[]).some(x=>x.driver===id&&x.status!=='dns')?1:0),0);}
/** DV-02 weekly step for every active driver (user, AI teams and free agents through the same function). */
export function developmentWeek(g:Game){
 const week=mondayOf(g.day);if(g.training.week===week)return;g.training.week=week;
 for(const d of g.drivers){if(d.retiredYear||injuryFor(g,d))continue;
  const abilities=Object.fromEntries(DRIVER_SKILLS.map(k=>[k,d[k]])) as Record<string,number>;
  const r=developWeek({abilities,potential:d.potential,age:d.age,fatigue:100-d.fitness,matchMinutes:startsLastWeek(g,d.id)*90},SKILL_KIND,weekFor(g,d),RACING_CURVE);
  for(const k of DRIVER_SKILLS)d[k]=clamp(r.state.abilities[k]);
 }
 programmesWeek(g);
}

// ---------- DV-03: special programmes ----------
export type ProgrammeKind='wet'|'tyre'|'quali'|'racecraft';
export type Programme={id:string;driver:string;kind:ProgrammeKind;start:string;weeks:number;done:number;cost:number;status:'running'|'success'|'partial'|'none'|'cancelled';gain:number;reports:{day:string;text:string}[]};
export const PROGRAMMES:Record<ProgrammeKind,{label:string;skill:Skill;cost:number}>={wet:{label:'우천 주행 집중 과정',skill:'wet',cost:9e5},tyre:{label:'타이어 관리 집중 과정',skill:'tyreManagement',cost:8e5},quali:{label:'예선 랩 집중 과정',skill:'qualifying',cost:1.1e6},racecraft:{label:'추월·방어 집중 과정',skill:'racecraft',cost:1e6}};
export const PROGRAMME_STATUS:Record<Programme['status'],string>={running:'진행 중',success:'성공',partial:'소폭 향상',none:'변화 없음',cancelled:'중단'};
export const PROGRAMME_SLOTS=2,PROGRAMME_WEEKS=6,PROGRAMME_HOURS=4;
export const activeProgramme=(g:Game,driver:string)=>(g.training.programmes||[]).find(p=>p.driver===driver&&p.status==='running');
export const runningProgrammes=(g:Game)=>(g.training.programmes||[]).filter(p=>p.status==='running');
function hash(s:string){let h=2166136261;for(let i=0;i<s.length;i++){h^=s.charCodeAt(i);h=Math.imul(h,16777619);}return (h>>>0)/4294967295;}
/** Chance of a clear gain: room to potential and youth help, age past 30 hurts. Shown to the user before starting. */
export function programmeChance(d:Driver){const room=clamp((d.potential-currentAbility(d))/20,0,1);return clamp(.3+room*.35+(d.age<=24?.15:d.age>30?-.15:0),.1,.85);}
export function startProgramme(g:Game,driverId:string,kind:string){
 if(!(kind in PROGRAMMES))throw Error('육성 프로그램을 선택하세요.');const d=g.drivers.find(x=>x.id===driverId),t=teamOf(g);
 if(!d||d.team!==t.id||d.retiredYear)throw Error('계약된 드라이버만 참가할 수 있습니다.');
 if(runningProgrammes(g).length>=PROGRAMME_SLOTS)throw Error(`특별 육성 프로그램 정원(${PROGRAMME_SLOTS}명)이 찼습니다.`);
 if(activeProgramme(g,d.id))throw Error('이미 프로그램에 참가 중입니다.');
 const p=PROGRAMMES[kind as ProgrammeKind];spend(g,t,g.career.sandbox?0:p.cost,`${d.name} ${p.label}`,false,'training');
 (g.training.programmes??=[]).unshift({id:`dp-${d.id}-${g.day}`,driver:d.id,kind:kind as ProgrammeKind,start:g.day,weeks:PROGRAMME_WEEKS,done:0,cost:g.career.sandbox?0:p.cost,status:'running',gain:0,reports:[{day:g.day,text:`시작 · 주간 훈련 ${PROGRAMME_HOURS}시간 사용 · 성공 가능성 약 ${Math.round(programmeChance(d)*100)}%`}]});
 g.training.programmes=g.training.programmes.slice(0,12);news(g,`${d.name} ${p.label} 시작 · ${PROGRAMME_WEEKS}주`);
}
export function cancelProgramme(g:Game,id:string){const p=(g.training.programmes||[]).find(x=>x.id===id&&x.status==='running');if(!p)throw Error('진행 중인 프로그램을 찾을 수 없습니다.');p.status='cancelled';p.reports.push({day:g.day,text:'중단 · 비용은 환급되지 않습니다.'});news(g,`${PROGRAMMES[p.kind].label} 중단`);}
function programmesWeek(g:Game){
 for(const p of runningProgrammes(g)){const d=g.drivers.find(x=>x.id===p.driver);if(!d||d.team!==g.teamId||d.retiredYear){p.status='cancelled';p.reports.push({day:g.day,text:'드라이버 이탈로 중단'});continue;}
  p.done++;const info=PROGRAMMES[p.kind],roll=hash(`${g.seed}|${g.id}|${p.id}`),chance=programmeChance(d);
  // Weekly progress report: what the instructors see so far (the outcome is fixed at the start, the reports reveal it).
  const trend=roll<chance?'기대 이상':roll<chance+.25?'보통':'반응 미미';
  if(p.done<p.weeks){p.reports.push({day:g.day,text:`${p.done}/${p.weeks}주 · 진행 평가 ${trend}`});continue;}
  const room=Math.max(0,d.potential-d[info.skill]),gain=roll<chance?Math.min(room,2.5+hash(p.id)*1.5):roll<chance+.25?Math.min(room,1):0;
  d[info.skill]=clamp(d[info.skill]+gain);p.gain=Math.round(gain*10)/10;p.status=gain>=2?'success':gain>0?'partial':'none';
  p.reports.push({day:g.day,text:`종료 · ${PROGRAMME_STATUS[p.status]}${gain?` · +${p.gain}`:''}`});news(g,`${d.name} ${info.label} 종료 · ${PROGRAMME_STATUS[p.status]}`);
 }
 g.training.programmes=(g.training.programmes||[]).slice(0,12);
}

// ---------- DV-01: succession of the race seats ----------
export type SeatPlan=RolePlan&{nextSeason:{contracted:string[];open:number}};
/** Race seats now and next season: who drives, what goes missing (contract end, past the peak, long injury, too few
 * drivers), internal successors (reserves) with the time to be ready, and suggested actions. */
export function seatSuccession(g:Game,teamId=g.teamId):SeatPlan{
 const t=teamOf(g,teamId),own=g.drivers.filter(d=>d.team===t.id&&!d.retiredYear);
 const injured=(d:Driver)=>{const i=injuryFor(g,d);return i?addDays(g.day,Math.max(0,i.until-injuryDay(g))):undefined;};
 const players=own.map(d=>({id:d.id,role:'race',age:d.age,ability:currentAbility(d)+(t.drivers.includes(d.id)?.01:0),potential:d.potential,contractEnd:d.nextContract?.team===t.id?`${d.nextContract.end}-12-31`:`${d.contractEnd}-12-31`,injuredUntil:injured(d),peakEnd:32}));
 const [plan]=successionPlan(players,[{role:'race',starters:2,label:'정규 드라이버'}],{today:g.day,seasonEnd:`${g.year}-12-31`,nextEnd:`${g.year+1}-12-31`,growthPerYear:2});
 const contracted=g.drivers.filter(d=>!d.retiredYear&&((d.team===t.id&&d.role==='race'&&d.contractEnd>=g.year+1&&!d.nextContract)||(d.nextContract?.team===t.id&&d.nextContract.role==='race'))).map(d=>d.id);
 return {...plan,nextSeason:{contracted,open:Math.max(0,2-contracted.length)}};
}
