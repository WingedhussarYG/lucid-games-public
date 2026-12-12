// Backlog DV-02 (ability-specific growth, finite training time, recovery) and DV-03 (limited special development
// programmes), football adapter of the shared development-plan module.
// DV-02 — every rostered player of every AGL club and playable college programme develops once a week by the same
// function (developWeek): the club's weekly plan spreads at most 12 hours over speed, power, technique and film study
// (the mental side) plus recovery. Hours grow only the trained ability, scaled by age (each ability kind has its own
// prime: physical first), room to potential and fatigue; game snaps add a little mental growth and fatigue; past the
// prime, abilities decline whatever the training (training only slows it). The overall rating moves by the position's
// ability weights (football-roles ABILITY_WEIGHT) and never rises above potential. The user's plan is the only
// difference between clubs; computer clubs use the default plan. Per-source totals (training / games / age) are kept
// for the user's players this season. Individual 'skill' training days bank extra technique hours inside the same
// 12-hour week (taken from recovery first), so they no longer add rating on top of the budget.
// DV-03 — a few players at a time (1 + training facility / 2 slots) can join a six-week programme on one ability:
// it costs cash up front, takes four of the player's weekly hours away from the rest of the plan and some fitness
// each week, reports progress weekly, and ends in measurable success or no change (deterministic from the save seed).
import {z} from 'zod';
import {developWeek,validateWeek,WEEKLY_HOURS,KIND_LABEL,type AbilityKind,type GrowthCurve,type TrainingWeek} from './development-plan';
import type {Game,Player,Position} from './football-types';
import {clamp,daysBetween,hash,news,teamOf} from './football-common';
import {recordCash} from './accounting';
import {ABILITY_WEIGHT,PEAK} from './football-roles';
export {WEEKLY_HOURS,KIND_LABEL};

export const ABILITIES=['speed','power','skill','iq'] as const;
export type Ability=typeof ABILITIES[number];
export const ABILITY_LABEL:Record<Ability,string>={speed:'스피드',power:'근력',skill:'기술',iq:'전술 이해(영상)'};
const KINDS:Record<Ability,AbilityKind>={speed:'physical',power:'physical',skill:'technical',iq:'mental'};
export type TeamPlan=Record<Ability,number>&{recovery:number};
export type Program={id:string;player:string;ability:Ability;start:string;weeks:number;done:number;status:'active'|'success'|'nochange'|'cancelled';cost:number;gain:number;log:{day:string;note:string}[]};
export type Development={v:1;plan:TeamPlan;week:string;season:Record<string,[number,number,number]>;programs:Program[];seq:number};
export const DEFAULT_PLAN:TeamPlan={speed:2.5,power:2.5,skill:2.5,iq:2.5,recovery:2};
const hours=z.number().finite().min(0).max(WEEKLY_HOURS);
export const developmentSchema=z.object({v:z.literal(1),plan:z.object({speed:hours,power:hours,skill:hours,iq:hours,recovery:hours}),week:z.string().max(10),season:z.record(z.tuple([z.number().finite(),z.number().finite(),z.number().finite()])),
 programs:z.array(z.object({id:z.string().max(60),player:z.string().max(150),ability:z.enum(ABILITIES),start:z.string().max(10),weeks:z.number().int().min(1).max(20),done:z.number().int().min(0).max(20),status:z.enum(['active','success','nochange','cancelled']),cost:z.number().finite().min(0),gain:z.number().finite(),log:z.array(z.object({day:z.string().max(10),note:z.string().max(200)})).max(30)})).max(40),seq:z.number().int().min(0)});
export const devState=(g:Game):Development=>g.development||{v:1,plan:{...DEFAULT_PLAN},week:'',season:{},programs:[],seq:0};
const week=(p:TeamPlan):TrainingWeek=>({hours:{speed:p.speed,power:p.power,skill:p.skill,iq:p.iq},recovery:p.recovery});
/** The sport's growth curve, per position: physical prime ends two years before the position's prime, film study lasts longest. */
export function curveFor(pos:Position):GrowthCurve{const [a,b]=PEAK[pos];return {rate:.3,peak:{physical:[a-2,b-2],technical:[a,b],mental:[a,b+3]},decline:{physical:3,technical:1.5,mental:.5}};}
export function setPlan(g:Game,plan:TeamPlan):Game{
 if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(!g.career.job||g.career.job!==g.teamId)throw Error('부임한 팀에서만 훈련할 수 있습니다.');
 const clean=Object.fromEntries(Object.entries(plan).map(([k,v])=>[k,Math.max(0,Math.round(Number(v)*2)/2)])) as TeamPlan;
 validateWeek(week(clean));g.development={...devState(g),plan:clean};return g;
}
/** Programme slots of the user's club. */
export const programSlots=(g:Game)=>1+Math.floor(teamOf(g).facilities.training/2);
export const programCost=(g:Game)=>teamOf(g).league==='AGL'?1500000:150000;
export const PROGRAM_WEEKS=6,PROGRAM_HOURS=4;
/** Planned week for one player: the club plan, his banked individual technique hours and an active programme's hours. */
function playerWeek(base:TeamPlan,p:Player,program?:Program):TrainingWeek{
 const w=week(base),bank=Math.min(4,p.training?.xp||0);
 const take=(n:number,except:string)=>{const fromRec=Math.min(w.recovery,n);w.recovery-=fromRec;let left=n-fromRec;const keys=Object.keys(w.hours).filter(k=>k!==except),total=keys.reduce((a,k)=>a+w.hours[k],0);if(left>0&&total>0)for(const k of keys)w.hours[k]=Math.max(0,w.hours[k]-left*w.hours[k]/total);};
 if(bank>0){take(bank,'skill');w.hours.skill+=bank;}
 if(program){const k=program.ability,n=Math.min(PROGRAM_HOURS,WEEKLY_HOURS);const keys=Object.keys(w.hours).filter(x=>x!==k),total=keys.reduce((a,x)=>a+w.hours[x],0);const moved=Math.min(n,total);for(const x of keys)w.hours[x]=Math.max(0,w.hours[x]-moved*w.hours[x]/Math.max(total,1e-9));w.hours[k]+=moved;}
 return w;
}
/** Game snaps in the last seven days, as 'minutes' for developWeek (a full game ≈ 70 snaps ≈ 90). */
function recentSnaps(g:Game,from:string){const out=new Map<string,number>();for(const f of g.fixtures)if(f.done&&f.box&&f.date>from&&f.date<=g.day)for(const [id,s] of Object.entries(f.box))out.set(id,(out.get(id)||0)+(s.snaps||0));return out;}
/** One development week for one player (pure apart from the player object). Returns the rating change by source. */
export function growPlayer(p:Player,w:TrainingWeek,snaps:number){
 const before={speed:p.speed,power:p.power,skill:p.skill,iq:p.rating},avg=(before.speed+before.power+before.skill+before.iq)/4;
 const r=developWeek({abilities:before,potential:p.potential-p.rating+avg,age:p.age,fatigue:100-p.fitness,matchMinutes:Math.min(90,snaps*1.3)},KINDS,w,curveFor(p.pos));
 const a=r.state.abilities,wt=ABILITY_WEIGHT[p.pos];
 const delta=wt.speed*(a.speed-before.speed)+wt.power*(a.power-before.power)+wt.skill*(a.skill-before.skill)+wt.iq*(a.iq-before.iq);
 p.speed=clamp(a.speed);p.power=clamp(a.power);p.skill=clamp(a.skill);
 const old=p.rating;p.rating=Math.round(clamp(delta>0?Math.min(Math.max(p.potential,old),old+delta):old+delta)*100)/100;
 p.fitness=clamp(p.fitness+(100-p.fitness-r.state.fatigue)*.5);
 const moved=p.rating-old,s=r.sources,total=Math.abs(s.training)+Math.abs(s.match)+Math.abs(s.ageing)||1;
 return [moved*Math.abs(s.training)/total*Math.sign(s.training||1),moved*Math.abs(s.match)/total*Math.sign(s.match||1),moved*Math.abs(s.ageing)/total*Math.sign(s.ageing||1)].map(x=>Math.round(x*1000)/1000) as [number,number,number];
}
const developing=(g:Game)=>{const teams=new Set(g.teams.filter(t=>t.league==='AGL'||t.playable).map(t=>t.id));return g.players.filter(p=>teams.has(p.team));};
/** Daily hook: runs the development week when seven days have passed. */
export function developmentDay(g:Game){
 const d=devState(g);if(!d.week){g.development={...d,week:g.day};return;}
 if(daysBetween(d.week,g.day)<7)return;
 const snaps=recentSnaps(g,d.week),season={...d.season},active=new Map(d.programs.filter(x=>x.status==='active').map(x=>[x.player,x]));
 for(const p of developing(g)){
  const mine=p.team===g.teamId&&g.career.job===g.teamId,program=mine?active.get(p.id):undefined;
  const src=growPlayer(p,playerWeek(mine?d.plan:DEFAULT_PLAN,p,program),snaps.get(p.id)||0);
  if(mine){const s=season[p.id]||[0,0,0];season[p.id]=[s[0]+src[0],s[1]+src[1],s[2]+src[2]].map(x=>Math.round(x*1000)/1000) as [number,number,number];}
  if(p.training?.xp)p.training.xp=0;
 }
 g.development={...d,week:g.day,season,programs:d.programs.map(x=>({...x,log:[...x.log]}))};
 programWeek(g);
}
// ---------- DV-03 ----------
export function startProgram(g:Game,pid:string,ability:Ability):Game{
 if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(!g.career.job||g.career.job!==g.teamId)throw Error('부임한 팀에서만 훈련할 수 있습니다.');
 const p=g.players.find(x=>x.id===pid&&x.team===g.teamId);if(!p)throw Error('우리 팀 선수를 선택하세요.');if(!ABILITIES.includes(ability))throw Error('훈련 능력을 확인하세요.');
 const d=devState(g),active=d.programs.filter(x=>x.status==='active');
 if(active.some(x=>x.player===pid))throw Error('이미 특별 육성 프로그램에 참가 중입니다.');
 if(active.length>=programSlots(g))throw Error(`특별 육성 정원(${programSlots(g)}명)이 찼습니다.`);
 if(p.injuryUntil&&p.injuryUntil>g.day)throw Error('부상 중인 선수는 참가할 수 없습니다.');
 const t=teamOf(g),cost=programCost(g);if(!g.career.sandbox&&t.budget<cost)throw Error('운영 자본이 부족합니다.');
 if(!g.career.sandbox){t.budget-=cost;recordCash(g,-cost,'academy',`특별 육성 프로그램 · ${p.name}`,true);}
 const id=`dv-${d.seq+1}`;g.development={...d,seq:d.seq+1,programs:[...d.programs,{id,player:pid,ability,start:g.day,weeks:PROGRAM_WEEKS,done:0,status:'active' as const,cost,gain:0,log:[{day:g.day,note:'시작'}]}].slice(-40)};
 news(g,`특별 육성 프로그램 시작 · ${p.name} · ${ABILITY_LABEL[ability]} · ${PROGRAM_WEEKS}주`);return g;
}
export function cancelProgram(g:Game,id:string):Game{const d=devState(g),x=d.programs.find(p=>p.id===id);if(!x||x.status!=='active')throw Error('진행 중인 프로그램이 아닙니다.');g.development={...d,programs:d.programs.map(p=>p.id===id?{...p,status:'cancelled' as const,log:[...p.log,{day:g.day,note:'중단 · 비용은 돌려받지 못합니다'}]}:p)};return g;}
/** Chance of success: young players with room and a good staff and facility succeed more often; never certain. */
export function programChance(g:Game,p:Player){const t=teamOf(g),room=Math.max(0,p.potential-p.rating);return clamp(.25+Math.min(.3,room/40)+(p.age<=24?.15:p.age<=28?.05:-.1)+t.facilities.training*.03+t.staff.coach/1000,.1,.85,);}
function programWeek(g:Game){
 const d=devState(g);let changed=false;
 for(const x of d.programs){if(x.status!=='active')continue;const p=g.players.find(q=>q.id===x.player);
  if(!p||p.team!==g.teamId){x.status='cancelled';x.log.push({day:g.day,note:'선수 이적 · 중단'});changed=true;continue;}
  x.done++;p.fitness=clamp(p.fitness-2);changed=true;
  if(x.done<x.weeks){x.log.push({day:g.day,note:`${x.done}/${x.weeks}주 · 추가 ${PROGRAM_HOURS}시간 ${ABILITY_LABEL[x.ability]} 훈련`});continue;}
  const roll=hash(`${g.seed}|${x.id}|${x.player}`)%1000/1000,ok=roll<programChance(g,p);
  if(ok){const before=x.ability==='iq'?p.rating:p[x.ability],gain=3+hash(x.id+p.id)%4;
   if(x.ability==='iq')p.rating=Math.min(Math.max(p.potential,p.rating),p.rating+gain*ABILITY_WEIGHT[p.pos].iq*2);else{p[x.ability]=clamp(p[x.ability]+gain);p.rating=Math.min(Math.max(p.potential,p.rating),p.rating+gain*ABILITY_WEIGHT[p.pos][x.ability]);}
   x.gain=Math.round(((x.ability==='iq'?p.rating:p[x.ability])-before)*10)/10;x.status=x.gain>0?'success':'nochange';}
  else{x.status='nochange';x.gain=0;}
  x.log.push({day:g.day,note:x.status==='success'?`완료 · ${ABILITY_LABEL[x.ability]} +${x.gain}`:'완료 · 뚜렷한 변화 없음'});
  news(g,`특별 육성 프로그램 종료 · ${p.name} · ${x.status==='success'?`${ABILITY_LABEL[x.ability]} +${x.gain}`:'변화 없음'}`);
 }
 if(changed)g.development={...d};
}
/** Report rows for the user's players: this season's rating change by source. */
export function growthReport(g:Game){const s=devState(g).season;return g.players.filter(p=>p.team===g.teamId).map(p=>({p,src:s[p.id]||[0,0,0] as [number,number,number]})).sort((a,b)=>(b.src[0]+b.src[1]+b.src[2])-(a.src[0]+a.src[1]+a.src[2]));}
export const resetSeason=(g:Game)=>{if(g.development)g.development={...g.development,season:{}};};
