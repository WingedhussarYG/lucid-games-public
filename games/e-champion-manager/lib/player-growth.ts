// Backlog DV-02 (ability-specific growth, finite training time, recovery) and DV-03 (limited special development
// programmes), e-Champion adapter of the shared development-plan module.
// DV-02  Every signed player (user club and AI clubs alike, same function and the same inputs) develops once a week:
//        the club's training plan spends at most WEEKLY_HOURS (12) hours on the six skills and recovery; trained skills
//        grow by age (esports curve: mechanics peak first), room to potential and tiredness; series played add a little
//        to the mental skills (experience) and cost fitness; past the peak window skills decline whatever the training.
//        The rating follows the mean change of the skills. The user club keeps a season report split into training,
//        match and ageing parts. Free agents keep practising on their own (half the hours).
// DV-03  A club can run a few special programmes at once (1 seat, +1 at academy 3 and 5). A programme takes 4 of the
//        player's 12 weekly hours for several weeks (the opportunity cost: less general training), costs money up front
//        and reports progress every week. At the end it either works (a lasting gain in the target skills and a little
//        more potential) or brings no extra change; the outcome is decided by the player's age, room and fitness with
//        a draw fixed by the save, so reloading never re-rolls it.
import {developWeek,validateWeek,WEEKLY_HOURS,KIND_LABEL,type AbilityKind,type GrowthCurve,type TrainingWeek} from './development-plan';
import {ageAt} from './people';
import {money,log} from './engine';
import type {GameState,Player,Skills,Tactics} from './types';

export {WEEKLY_HOURS,KIND_LABEL};
export const SKILLS=['laning','mechanics','teamfight','vision','macro','pool'] as const;
export type SkillKey=typeof SKILLS[number];
export const SKILL_LABEL:Record<SkillKey,string>={laning:'라인전',mechanics:'피지컬',teamfight:'교전',vision:'시야',macro:'운영',pool:'챔피언 폭'};
/** Reaction speed (mechanics) peaks first; game knowledge (vision, macro) last. */
export const SKILL_KIND:Record<SkillKey,AbilityKind>={mechanics:'physical',laning:'technical',teamfight:'technical',pool:'technical',vision:'mental',macro:'mental'};
export const ESPORTS_CURVE:GrowthCurve={peak:{physical:[17,21],technical:[18,23],mental:[20,26]},rate:.45,decline:{physical:1.92,technical:.96,mental:.33}};
const clamp=(n:number,a=0,b=100)=>Math.max(a,Math.min(b,n));
const r2=(n:number)=>Math.round(n*100)/100;
function draw(token:string){let h=2166136261;for(let i=0;i<token.length;i++){h^=token.charCodeAt(i);h=Math.imul(h,16777619);}h^=h>>>16;h=Math.imul(h,0x85ebca6b);return ((h^(h>>>13))>>>0)/4294967296;}

/* ---------- training plans: the five training choices as weekly hours ---------- */
type Training=Tactics['training'];
export const TRAINING_WEEKS:Record<Training,TrainingWeek>={
 balanced:{hours:{laning:1.6,mechanics:1.6,teamfight:1.6,vision:1.6,macro:1.6,pool:1.6},recovery:2.4},
 laning:{hours:{laning:4,mechanics:3,pool:2},recovery:3},
 teamfight:{hours:{teamfight:4,mechanics:2,macro:2,vision:1},recovery:3},
 vision:{hours:{vision:4,macro:4,pool:1},recovery:3},
 rest:{hours:{},recovery:12},
};
for(const w of Object.values(TRAINING_WEEKS))validateWeek(w);
/** The plan an AI coach picks for a club: rest when the squad is tired, otherwise all-round training. */
export function coachTraining(ps:Player[]):Training{const fit=ps.length?ps.reduce((a,p)=>a+p.fitness,0)/ps.length:100;return fit<65?'rest':'balanced';}

/* ---------- age and potential ---------- */
const hashInt=(t:string)=>Math.floor(draw(t)*1e9);
/** Age for development: the recorded birth date when there is one; otherwise a game estimate from the player's
 *  experience (games played) fixed per player. The estimate is only used for growth and is never shown as an age. */
export function devAge(s:Pick<GameState,'year'|'day'>,p:Player){const real=ageAt(p,s);if(real!==null)return real;return 17+hashInt(p.id+':age')%9+Math.min(4,Math.floor((p.stats?.games||0)/100))+(s.year-2026);}
export const stageOf=(age:number)=>age<=20?'유망주':age<=24?'전성기':age<=27?'노련':'후반기';
/** Potential is fixed the first time a player develops (rating, the old training room and youth). */
export function potentialOf(p:Player,s?:Pick<GameState,'year'|'day'>){if(Number.isFinite(p.potential))return p.potential!;const age=s?devAge(s,p):22;return Math.min(99,Math.round(p.rating+Math.max(0,7-p.growth)*.6+Math.max(0,22-age)*1.5));}

/* ---------- state ---------- */
export type ProgramKind='mechanics'|'pool'|'shotcalling';
export const PROGRAMS:Record<ProgramKind,{label:string;skills:SkillKey[];weeks:number;hours:number;cost:number}>={
 mechanics:{label:'반응 속도 특강',skills:['mechanics','laning'],weeks:6,hours:4,cost:40000},
 pool:{label:'챔피언 폭 확장 캠프',skills:['pool'],weeks:8,hours:4,cost:30000},
 shotcalling:{label:'오더·운영 집중 과정',skills:['macro','vision'],weeks:8,hours:4,cost:35000},
};
export type ProgramStatus='active'|'success'|'nochange'|'cancelled';
export const PROGRAM_STATUS:Record<ProgramStatus,string>={active:'진행 중',success:'성공 · 효과 확인',nochange:'종료 · 추가 효과 없음',cancelled:'중단'};
export type Program={id:string;player:string;handle:string;kind:ProgramKind;year:number;day:number;weeks:number;done:number;status:ProgramStatus;cost:number;base:number;gain:number;chance:number;notes:number[]};
export type GrowthRow=[training:number,match:number,ageing:number];
export type Development={v:1;programs:Program[];report:{year:number;rows:Record<string,GrowthRow>};last?:{year:number;rows:Record<string,GrowthRow>}};
export function development(s:GameState):Development{const d=s.development;if(d&&d.v===1&&Array.isArray(d.programs)&&d.report)return d;return (s.development={v:1,programs:[],report:{year:s.year,rows:{}}});}
export function validDevelopment(v:unknown){if(v===undefined)return true;const d=v as Development;return !!d&&d.v===1&&Array.isArray(d.programs)&&d.programs.length<=40&&d.programs.every(p=>typeof p.id==='string'&&typeof p.player==='string'&&p.kind in PROGRAMS&&Number.isFinite(p.done)&&Number.isFinite(p.weeks))&&!!d.report&&typeof d.report.rows==='object';}
export const programSeats=(s:GameState)=>1+(s.facilities.academy>=3?1:0)+(s.facilities.academy>=5?1:0);
export const activePrograms=(s:GameState)=>(s.development?.programs||[]).filter(p=>p.status==='active');

/* ---------- one week ---------- */
const meanSkill=(sk:Skills)=>SKILLS.reduce((a,k)=>a+sk[k],0)/SKILLS.length;
/** Rate multiplier from the club's facilities and coaches: the same formula for every club (AI clubs have level 1). */
function clubRate(s:GameState,team:string,age:number){
 const fac=team===s.club?s.facilities:{training:1,academy:1};
 const coach=s.staff.some(x=>x.team===team&&['코치','수석코치'].includes(x.job)),academy=s.staff.some(x=>x.team===team&&x.job==='아카데미 코치');
 return 1+(fac.training-1)*.08+(coach?.1:0)+(academy&&age<=20?.1:0)+(age<=20?(fac.academy-1)*.03:0);
}
/** A week for one player: the club plan, with a programme's hours taken out of general training. */
export function weekFor(plan:TrainingWeek,program?:Program):TrainingWeek{
 if(!program)return plan;const def=PROGRAMS[program.kind];
 const trained=Object.values(plan.hours).reduce((a,b)=>a+b,0),keep=Math.max(0,trained-def.hours),scale=trained?keep/trained:0;
 const hours:Record<string,number>=Object.fromEntries(Object.entries(plan.hours).map(([k,v])=>[k,r2(v*scale)]));
 // a rest week still frees the programme hours from recovery
 let recovery=plan.recovery;if(!trained)recovery=Math.max(0,recovery-def.hours);
 for(const k of def.skills)hours[k]=r2((hours[k]||0)+def.hours/def.skills.length);
 return {hours,recovery};
}
export function developPlayer(s:GameState,p:Player,plan:TrainingWeek,rate=1){
 const age=devAge(s,p);if(!Number.isFinite(p.potential))p.potential=potentialOf(p,s);
 const before=meanSkill(p.skills);
 const res=developWeek({abilities:{...p.skills},potential:p.potential!,age,fatigue:100-p.fitness,matchMinutes:p.dvMin||0},SKILL_KIND,plan,{...ESPORTS_CURVE,rate:ESPORTS_CURVE.rate*rate});
 for(const k of SKILLS)p.skills[k]=res.state.abilities[k];
 const delta=meanSkill(p.skills)-before;p.rating=r2(clamp(p.rating+delta,30,99));
 const trained=Object.values(plan.hours).reduce((a,b)=>a+b,0);
 p.fitness=clamp(p.fitness-trained*.45+plan.recovery*.9-(p.dvMin||0)*.02);
 if(plan.recovery>=8)p.morale=clamp(p.morale+2);else if(trained)p.form=clamp(p.form+.5,35,100);
 delete p.dvMin;
 return res.sources;
}
/** Weekly step (engine.dayEconomy). */
export function developmentWeek(s:GameState){
 const d=development(s);if(d.report.year!==s.year){d.last=d.report;d.report={year:s.year,rows:{}};}
 const byTeam=new Map<string,Player[]>();for(const p of s.players){const k=p.team||'';if(!byTeam.has(k))byTeam.set(k,[]);byTeam.get(k)!.push(p);}
 // Consume pending practice time once, including practices on the last days of a season.
 let practice=0;
 for(const x of s.meta?.scrims||[])if(x.training===2){practice+=2;delete x.training;}
 const programs=new Map(activePrograms(s).map(x=>[x.player,x]));
 for(const [team,ps] of byTeam){
  const training:Training|'self'=!team?'self':team===s.club?s.tactics.training:coachTraining(ps);
  const base=training==='self'?{hours:Object.fromEntries(SKILLS.map(k=>[k,.8])),recovery:7.2}:TRAINING_WEEKS[training];
  for(const p of ps){
   if(p.injuredUntil>s.day){delete p.dvMin;continue;}
   const prog=team===s.club?programs.get(p.id):undefined,age=devAge(s,p);
   const plan=weekFor(base,prog);
   const scale=team===s.club?Math.max(0,1-practice/WEEKLY_HOURS):1;
   const effective=scale===1?plan:{hours:Object.fromEntries(Object.entries(plan.hours).map(([k,v])=>[k,v*scale])),recovery:plan.recovery*scale};
   const src=developPlayer(s,p,effective,team?clubRate(s,team,age):1);
   if(team===s.club){const row=d.report.rows[p.id]||(d.report.rows[p.id]=[0,0,0]);row[0]=r2(row[0]+src.training);row[1]=r2(row[1]+src.match);row[2]=r2(row[2]+src.ageing);}
   if(prog)programWeek(s,p,prog);
  }
 }
 // rows of players who left the club are not kept
 for(const id of Object.keys(d.report.rows))if(!s.players.some(p=>p.id===id&&p.team===s.club))delete d.report.rows[id];
}
/** Match exposure for the week (engine.recordResult): minutes of the sets the player played. */
export function noteMatchMinutes(p:Player,minutes:number){p.dvMin=Math.min(600,(p.dvMin||0)+minutes);}

/* ---------- DV-03 programmes ---------- */
const targetMean=(p:Player,k:ProgramKind)=>PROGRAMS[k].skills.reduce((a,x)=>a+p.skills[x],0)/PROGRAMS[k].skills.length;
/** Success chance shown before the start: young players with room and fresh legs respond best. */
export function programChance(s:GameState,p:Player,k:ProgramKind){
 const age=devAge(s,p),room=clamp((potentialOf(p,s)-p.rating)/10,0,1);
 return Math.round(clamp(.3+room*.4+(age<=21?.15:age>=26?-.15:0)-(p.fitness<50?.15:0)-(targetMean(p,k)>=85?.1:0),.1,.85)*100)/100;
}
export function startProgram(s:GameState,id:string,k:ProgramKind){
 if(s.mode!=='manager')throw Error('육성 프로그램은 감독이 배정합니다.');
 const def=PROGRAMS[k];if(!def)throw Error('프로그램을 선택하세요.');
 const p=s.players.find(x=>x.id===id);if(!p||p.team!==s.club)throw Error('우리 구단 선수만 배정할 수 있습니다.');
 if(p.loan&&p.loan.owner!==s.club)throw Error('임대 선수는 육성 프로그램에 배정할 수 없습니다.');
 if(p.injuredUntil>s.day)throw Error('부상 중인 선수는 배정할 수 없습니다.');
 const act=activePrograms(s);if(act.some(x=>x.player===id))throw Error('이미 프로그램을 진행 중인 선수입니다.');
 const seats=programSeats(s);if(act.length>=seats)throw Error(`동시에 진행할 수 있는 프로그램은 ${seats}개입니다. 아카데미 시설을 올리면 늘어납니다.`);
 if(!s.sandbox&&s.cash<def.cost)throw Error('프로그램 비용이 부족합니다.');
 const d=development(s),prog:Program={id:`${s.year}-${s.day}-${p.id}-${k}`,player:p.id,handle:p.handle,kind:k,year:s.year,day:s.day,weeks:def.weeks,done:0,status:'active',cost:def.cost,base:r2(targetMean(p,k)),gain:0,chance:programChance(s,p,k),notes:[]};
 d.programs=[prog,...d.programs].slice(0,12);
 money(s,-def.cost,p.handle+' 특별 육성 프로그램','operations');log(s,`${p.handle} 육성 프로그램 시작 · ${def.label} · ${def.weeks}주`);
 return prog;
}
export function cancelProgram(s:GameState,id:string){const prog=activePrograms(s).find(x=>x.id===id);if(!prog)throw Error('진행 중인 프로그램이 아닙니다.');prog.status='cancelled';log(s,`${prog.handle} 육성 프로그램 중단 · ${PROGRAMS[prog.kind].label}`);}
function programWeek(s:GameState,p:Player,prog:Program){
 prog.done++;prog.notes=[...prog.notes,r2(targetMean(p,prog.kind)-prog.base)].slice(-12);
 if(prog.done<prog.weeks)return;
 const ok=draw(s.id+':programme:'+prog.id)<prog.chance;
 if(ok){for(const k of PROGRAMS[prog.kind].skills)p.skills[k]=r2(clamp(p.skills[k]+1.5));p.rating=r2(clamp(p.rating+1.5*PROGRAMS[prog.kind].skills.length/SKILLS.length,30,99));p.potential=Math.min(99,potentialOf(p,s)+1);}
 prog.status=ok?'success':'nochange';prog.gain=r2(targetMean(p,prog.kind)-prog.base);
 log(s,`${p.handle} 육성 프로그램 종료 · ${PROGRAMS[prog.kind].label} · ${ok?'효과 확인':'추가 효과 없음'}`);
}
/** Programmes of players who left the club end (the cost is not refunded). */
export function closeLeftPrograms(s:GameState){for(const prog of activePrograms(s)){const p=s.players.find(x=>x.id===prog.player);if(!p||p.team!==s.club)prog.status='cancelled';}}
