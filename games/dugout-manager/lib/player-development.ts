// Backlog DV-02 (ability-specific growth, finite training time and recovery) and DV-03 (limited special development
// programmes) for baseball, on the shared development-plan module.
// DV-02: once a week every player under contract — the user's and every AI club's — goes through developWeek() with a
// 12-hour plan (training hours by ability + recovery). Only trained abilities grow, scaled by the ability's own age
// curve (power, speed, stuff and stamina peak and fall first; contact, fielding and control later; the batting eye
// last), by room to potential and by fatigue; games played add a little to the eye (experience); past the prime window
// abilities decline whatever the training (training only slows it). The plan of a player comes from his individual
// focus or the team's training (recovery / practice); the user may set the hours by hand. Heavy plans tire players,
// recovery hours take fatigue off. The game's old growth paths (daily focus gains, the monthly minor-league bump and
// the random yearly jump/decline) are replaced by this, so training, games and ageing are separate and reported.
// DV-03: a club runs at most 1 + training facility level programmes (max 4) at once; each costs money up front, takes
// hours from the player's weekly plan for its length (the opportunity cost), reports progress every week and ends in
// success, a partial gain or no change. The outcome is fixed by the save seed, so reloading does not re-roll it.
import {developWeek,validateWeek,WEEKLY_HOURS,KIND_LABEL,type AbilityKind,type GrowthCurve} from './development-plan';
import type {Game,Player,Team} from './baseball-types';
import {isPitcher,clamp,money,addDays} from './rules';
import {recordCash} from './accounting';
import {desk,trimDesk,type DevWeek,type Program,type ProgramKind} from './club-desk';
export {WEEKLY_HOURS,KIND_LABEL};
export const ABILITY_KIND:Record<string,AbilityKind>={contact:'technical',power:'physical',eye:'mental',speed:'physical',fielding:'technical',stuff:'physical',control:'technical',stamina:'physical'};
export const ABILITY_LABEL:Record<string,string>={contact:'컨택',power:'파워',eye:'선구안',speed:'주력',fielding:'수비',stuff:'구위',control:'제구',stamina:'체력'};
export const HITTER_KEYS=['contact','power','eye','speed','fielding'] as const;
export const PITCHER_KEYS=['stuff','control','stamina'] as const;
type Key=typeof HITTER_KEYS[number]|typeof PITCHER_KEYS[number];
export const keysOf=(p:Player):Key[]=>isPitcher(p)?[...PITCHER_KEYS]:[...HITTER_KEYS];
/** Baseball growth curve: points per 10 focused hours for a young player with room, prime windows, yearly decline. */
export const BASEBALL_CURVE:GrowthCurve={peak:{physical:[23,28],technical:[25,30],mental:[27,33]},rate:.42,decline:{physical:1.5,technical:1.1,mental:.6}};
const FOCUS_KEYS:Partial<Record<string,Key[]>>={contact:['contact','eye'],power:['power'],fielding:['fielding','speed'],pitching:['stuff','control']};
const split=(keys:Key[],hours:number)=>Object.fromEntries(keys.map(k=>[k,Math.round(hours/keys.length*10)/10]));
/** The week plan a player follows: the user's hand-set plan, else his individual focus, else the team's training. */
export function planFor(g:Game,p:Player,team?:Team):DevWeek{
 const own=g.desk?.dev?.plans[p.id];if(own&&p.team===g.career.clubJob)return own;
 const keys=keysOf(p),focus=p.training?.focus||'team';
 if(focus==='recovery')return {hours:split(keys,4),recovery:8};
 if(focus==='practice')return {hours:split(keys,8),recovery:2};
 const f=FOCUS_KEYS[focus]?.filter(k=>keys.includes(k));
 if(f?.length)return {hours:{...split(keys,2),...split(f,8)},recovery:2};
 return (team?.training||'recovery')==='practice'?{hours:split(keys,9),recovery:3}:{hours:split(keys,6),recovery:6};
}
export function setDevPlan(g:Game,id:string,plan:DevWeek|null):Game{
 if(g.match)throw Error('경기 결과를 확정한 후 훈련을 변경하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독과 코치진이 훈련을 결정합니다.');
 const p=g.players.find(p=>p.id===id&&p.team===g.career.clubJob);if(!p)throw Error('관리할 수 있는 선수가 아닙니다.');
 const d=desk(g),dev=d.dev||(d.dev={week:'',plans:{},last:{}});
 if(!plan){delete dev.plans[id];return g;}
 const keys=keysOf(p),hours=Object.fromEntries(keys.map(k=>[k,Math.max(0,Math.round((plan.hours[k]||0)*2)/2)])),recovery=Math.max(0,Math.round(plan.recovery*2)/2);
 validateWeek({hours,recovery},WEEKLY_HOURS-programHours(g,id));dev.plans[id]={hours,recovery};return g;
}
const coachFactor=(t?:Team)=>t?clamp(.8+t.facilities.training*.06+(t.staff.coach-60)/500,.7,1.35):.8;
const weekStart=(day:string)=>addDays(day,-6);
const programHours=(g:Game,id:string)=>(g.desk?.programs||[]).filter(x=>x.player===id&&x.status==='active').reduce((a,x)=>a+x.hours,0);
/** One development week for one player (pure apart from the player object). Returns the per-source breakdown. */
export function developPlayer(g:Game,p:Player,team:Team|undefined,day:string){
 const keys=keysOf(p),injured=p.injuryUntil>day,base=team&&!injured?planFor(g,p,team):{hours:{},recovery:WEEKLY_HOURS};
 // a running programme takes its hours from the plan: the other hours shrink to fit the 12-hour week
 const prog=programHours(g,p.id),room=WEEKLY_HOURS-prog-base.recovery,total=Object.values(base.hours).reduce((a,b)=>a+b,0),scale=total>room&&total>0?Math.max(0,room)/total:1;
 const week={hours:Object.fromEntries(Object.entries(base.hours).map(([k,v])=>[k,v*scale])),recovery:base.recovery};
 const f=coachFactor(team),curve={...BASEBALL_CURVE,rate:BASEBALL_CURVE.rate*f};
 const played=!!p.lastAppearance&&p.lastAppearance>=weekStart(day)&&p.lastAppearance<=day;
 const abilities=Object.fromEntries(keys.map(k=>[k,p[k]]));
 const r=developWeek({abilities,potential:p.potential,age:p.age,fatigue:p.fatigue,matchMinutes:played?(p.level==='active'?45:25):0},ABILITY_KIND,week,curve);
 for(const k of keys){const old=p[k],next=r.state.abilities[k];p[k]=Math.round(clamp(next>old?Math.min(next,Math.max(old,p.potential)):next,1,100)*100)/100;}
 const trained=Object.values(week.hours).reduce((a,b)=>a+b,0);
 // heavier weeks tire, recovery hours refresh (the game's daily fatigue model keeps running on top)
 p.fatigue=clamp(p.fatigue+clamp((trained+prog-8)*1.2-(week.recovery-2)*1.5,-8,6),0,100);
 return {training:r.sources.training,match:r.sources.match,ageing:r.sources.ageing,hours:Math.round((trained+prog)*10)/10,recovery:week.recovery};
}
/** Called for every completed day (advancePlayerDay); the development week closes on Sundays, once. */
export function developmentDay(g:Game,day:string){
 if(new Date(day+'T12:00:00Z').getUTCDay()!==0)return;
 const d=desk(g),dev=d.dev||(d.dev={week:'',plans:{},last:{}});if(dev.week>=day)return;dev.week=day;
 const teams=new Map(g.teams.map(t=>[t.id,t])),club=g.career.clubJob,last:typeof dev.last={};
 for(const p of g.players){if(p.contract?.status==='restricted')continue;
  const t=p.team==='FA'?undefined:teams.get(p.team),s=developPlayer(g,p,t,day);
  if(club&&p.team===club)last[p.id]={week:day,training:Math.round(s.training*100)/100,match:Math.round(s.match*100)/100,ageing:Math.round(s.ageing*100)/100,program:0,hours:s.hours,recovery:s.recovery};}
 dev.last=last;for(const id of Object.keys(dev.plans))if(g.players.find(p=>p.id===id)?.team!==club)delete dev.plans[id];
 programWeek(g,day);trimDesk(d);
}

// ---------- DV-03: special development programmes ----------
export const PROGRAMS:Record<ProgramKind,{label:string;keys:Key[];weeks:number;hours:number;pitcher:boolean;note:string}>={
 swing:{label:'타격 메커니즘 재정립',keys:['contact','eye'],weeks:8,hours:4,pitcher:false,note:'스윙 궤적과 타이밍을 다시 잡습니다.'},
 power:{label:'근력·장타 프로그램',keys:['power'],weeks:10,hours:4,pitcher:false,note:'근력과 타구 속도를 끌어올립니다.'},
 speed:{label:'주루·수비 특화 캠프',keys:['speed','fielding'],weeks:6,hours:3,pitcher:false,note:'첫발과 수비 범위를 넓힙니다.'},
 pitch:{label:'신구종 개발',keys:['stuff'],weeks:12,hours:5,pitcher:true,note:'새 구종을 익혀 구위를 높입니다.'},
 command:{label:'제구 교정',keys:['control'],weeks:8,hours:4,pitcher:true,note:'투구 동작을 고쳐 제구를 안정시킵니다.'},
};
const LEAGUE_COST:Record<string,number>={GLB:250000,JDL:80000,KDL:40000,TDL:20000};
export const programCost=(t:Team,kind:ProgramKind)=>Math.round((LEAGUE_COST[t.league]??20000)*PROGRAMS[kind].weeks/8);
export const programCapacity=(t:Team)=>Math.min(4,1+Math.max(0,Math.round(t.facilities.training)));
function hash(s:string){let h=2166136261;for(let i=0;i<s.length;i++){h^=s.charCodeAt(i);h=Math.imul(h,16777619);}return h>>>0;}
/** Chance of a full success (shown as a range: the staff's estimate, not a promise). */
export function programChance(g:Game,p:Player,kind:ProgramKind){
 const t=g.teams.find(t=>t.id===p.team),keys=PROGRAMS[kind].keys,room=keys.reduce((a,k)=>a+Math.max(0,p.potential-p[k]),0)/keys.length;
 return clamp(.3+Math.min(1,room/15)*.3+((t?.staff.coach||60)-60)/200+((t?.facilities.training||2)-2)*.03-Math.max(0,p.age-27)*.04,.05,.8);
}
export const activePrograms=(g:Game,team=g.career.clubJob)=>(g.desk?.programs||[]).filter(x=>x.status==='active'&&g.players.find(p=>p.id===x.player)?.team===team);
export function startProgram(g:Game,id:string,kind:ProgramKind):Game{
 if(g.match)throw Error('경기 결과를 확정한 후 진행하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독과 코치진이 훈련을 결정합니다.');
 const t=g.teams.find(t=>t.id===g.career.clubJob),p=g.players.find(p=>p.id===id&&p.team===t?.id),spec=PROGRAMS[kind];
 if(!t||!p)throw Error('관리할 수 있는 선수가 아닙니다.');if(!spec)throw Error('프로그램을 선택하세요.');
 if(spec.pitcher!==isPitcher(p))throw Error(spec.pitcher?'투수만 참가할 수 있는 프로그램입니다.':'야수만 참가할 수 있는 프로그램입니다.');
 if(p.injuryUntil>g.day)throw Error('부상 회복 후 참가할 수 있습니다.');
 const active=activePrograms(g,t.id);if(active.some(x=>x.player===id))throw Error('이미 프로그램에 참가 중인 선수입니다.');
 if(active.length>=programCapacity(t))throw Error(`동시에 운영할 수 있는 프로그램은 ${programCapacity(t)}개입니다. 훈련 시설을 확충하면 늘어납니다.`);
 const plan=g.desk?.dev?.plans[id];if(plan&&Object.values(plan.hours).reduce((a,b)=>a+b,0)+plan.recovery+spec.hours>WEEKLY_HOURS)setDevPlan(g,id,null);
 const cost=programCost(t,kind);if(!g.career.sandbox){if(t.budget<cost)throw Error(`프로그램 비용 ${money(cost)}을 낼 예산이 부족합니다.`);t.budget-=cost;recordCash(g,-cost,'academy',`${spec.label} · ${p.name}`,true);}
 const d=desk(g);d.programs=[...(d.programs||[]),{id:`prog-${p.id}-${g.day}-${kind}`,player:p.id,kind,started:g.day,weeks:spec.weeks,done:0,cost,hours:spec.hours,status:'active',reports:[]}];
 g.news.unshift({date:g.day,text:`특별 육성 시작 · ${p.name} · ${spec.label} · ${spec.weeks}주`});return g;
}
export function cancelProgram(g:Game,progId:string):Game{const x=g.desk?.programs?.find(x=>x.id===progId&&x.status==='active');if(!x||g.players.find(p=>p.id===x.player)?.team!==g.career.clubJob)throw Error('진행 중인 프로그램이 아닙니다.');x.status='cancelled';x.reports.push({week:g.day,text:'중단 · 비용은 돌려받지 못합니다.'});return g;}
function programWeek(g:Game,day:string){
 for(const x of g.desk?.programs||[]){if(x.status!=='active')continue;const p=g.players.find(p=>p.id===x.player);
  if(!p||p.team==='FA'||p.injuryUntil>day){x.reports.push({week:day,text:p&&p.injuryUntil>day?'부상으로 이번 주 쉬었습니다.':'선수가 팀을 떠나 중단되었습니다.'});if(!p||p.team==='FA')x.status='cancelled';x.reports=x.reports.slice(-12);continue;}
  x.done++;const spec=PROGRAMS[x.kind],roll=hash(`${g.seed}|${x.id}`)/4294967295,chance=programChance(g,p,x.kind);
  // interim signal: how the staff read the adaptation so far (it points the right way more often than not)
  const sign=(roll<chance)!==(hash(`${g.seed}|${x.id}|${x.done}`)%5===0);
  if(x.done<x.weeks){x.reports.push({week:day,text:`${x.done}/${x.weeks}주 · ${sign?'적응이 순조롭습니다':'아직 변화가 뚜렷하지 않습니다'}`});x.reports=x.reports.slice(-12);continue;}
  const gain=roll<chance?2.5:roll<chance+.3?1:0,result:Record<string,number>={};
  for(const k of spec.keys){const before=p[k],after=Math.round(Math.min(Math.max(before,p.potential),before+gain)*100)/100;p[k]=after;result[k]=Math.round((after-before)*100)/100;}
  const total=Object.values(result).reduce((a,b)=>a+b,0);x.status=gain>=2.5&&total>0?'success':total>0?'partial':'none';x.result=result;
  x.reports.push({week:day,text:x.status==='success'?'완료 · 목표 능력이 크게 올랐습니다':x.status==='partial'?'완료 · 일부만 올랐습니다':'완료 · 변화가 없었습니다'});x.reports=x.reports.slice(-12);
  if(p.team===g.career.clubJob)g.news.unshift({date:day,text:`특별 육성 종료 · ${p.name} · ${spec.label} · ${x.status==='success'?'성공':x.status==='partial'?'부분 성공':'변화 없음'}`});
 }
}
export const PROGRAM_STATUS:Record<Program['status'],string>={active:'진행 중',success:'성공',partial:'부분 성공',none:'변화 없음',cancelled:'중단'};
