// BB-04: bullpen roles, recent workload and the reliever choice. One rule set for every club: the user's bullpen,
// AI clubs and assistant-run games all go through chooseReliever(); only the role plan of a club the user runs comes
// from the saved lineup (team.lineup.bullpen), every other club gets the same plan built from ratings.
import type {Game,Match,Player,Team,BullpenRole} from './baseball-types';
import {isPitcher,addDays} from './rules';
import {selectionHealthy} from './injury-status';
import {selectionScore} from './training';
import {userManaged} from './roster';

export const BULLPEN_ROLES:BullpenRole[]=['closer','setup','middle','long'];
export const ROLE_LABEL:Record<BullpenRole,string>={closer:'마무리',setup:'셋업',middle:'중간 계투',long:'롱릴리프'};
/** Workload limits a reliever must meet to be used (the starter's own rest rules live in roster.ts starterBlock). */
export const RELIEF_RULES={backToBack:2,heavyDay:30,threeDays:60,starterRest:4,fatigue:70};
export const pitchesOn=(p:Player,day:string)=>(p.pitchUsage||[]).filter(x=>x.date===day).reduce((n,x)=>n+x.count,0);
/** Pitch counts of the three days before `day`, newest first. */
export const recentLoad=(p:Player,day:string)=>[1,2,3].map(n=>pitchesOn(p,addDays(day,-n)));
// Empty string: the pitcher can relieve on that day.
export function relieverBlock(g:Game,p:Player,day=g.day):string{
 if(!selectionHealthy(g,p))return '부상';
 const [d1,d2,d3]=recentLoad(p,day);
 if(d1>0&&d2>0)return '2일 연속 등판';
 if(d1>=RELIEF_RULES.heavyDay)return '전날 30구 이상';
 if(d1+d2+d3>=RELIEF_RULES.threeDays)return '최근 3일 60구 이상';
 if(p.lastPitch&&p.lastPitchCount>=50&&p.lastPitch<day&&p.lastPitch>=addDays(day,-RELIEF_RULES.starterRest))return '선발 등판 후 휴식';
 if(p.fatigue>=RELIEF_RULES.fatigue)return '피로 누적';
 return '';
}
const relief=(p:Player)=>p.stuff*.45+p.control*.35+selectionScore(p)*.2+(p.pos==='RP'?6:0);
const length=(p:Player)=>p.stamina*.6+relief(p)*.4;
export type BullpenPlan={closer:string;setup:string[];long:string[];middle:string[];role:Map<string,BullpenRole>};
/** Role of every pitcher in `pool` who is not in the starting rotation. */
export function bullpenPlan(g:Game,t:Team,pool:Player[]):BullpenPlan{
 const rotation=new Set(t.lineup.rotation),pen=pool.filter(p=>(isPitcher(p)||p.secondary.includes('SP'))&&!rotation.has(p.id));
 const ids=new Set(pen.map(p=>p.id)),saved=userManaged(g,t.id)?t.lineup.bullpen:undefined,taken=new Set<string>();
 const pick=(want:string[]|undefined,count:number,score:(p:Player)=>number)=>{
  const out=(want||[]).filter(id=>ids.has(id)&&!taken.has(id)).slice(0,count);out.forEach(id=>taken.add(id));
  // a club the user runs keeps exactly what was chosen; an empty saved slot stays empty only if the user cleared it
  if(!saved||want===undefined)for(const p of pen.filter(p=>!taken.has(p.id)).sort((a,b)=>score(b)-score(a)||a.id.localeCompare(b.id))){if(out.length>=count)break;out.push(p.id);taken.add(p.id);}
  return out;
 };
 const closer=pick(saved?.closer?[saved.closer]:undefined,1,relief)[0]||'',setup=pick(saved?.setup,2,relief),long=pick(saved?.long,2,length);
 const middle=pen.filter(p=>!taken.has(p.id)).sort((a,b)=>relief(b)-relief(a)||a.id.localeCompare(b.id)).map(p=>p.id);
 const role=new Map<string,BullpenRole>();if(closer)role.set(closer,'closer');setup.forEach(id=>role.set(id,'setup'));long.forEach(id=>role.set(id,'long'));middle.forEach(id=>role.set(id,'middle'));
 return {closer,setup,long,middle,role};
}
/** The role the game calls for right now, seen from the fielding side. */
export function reliefSituation(m:Match,side:0|1):BullpenRole{
 const last=m.regulationInnings??9,lead=m.score[side]-m.score[1-side];
 if(m.inning>=last&&lead>=1&&lead<=3)return 'closer';
 if(m.inning>=last-2&&lead>=0&&lead<=3)return 'setup';
 if(Math.abs(lead)>=5||m.inning<=Math.ceil(last/2))return 'long';
 return 'middle';
}
const FALLBACK:Record<BullpenRole,BullpenRole[]>={closer:['closer','setup','middle','long'],setup:['setup','middle','closer','long'],middle:['middle','long','setup','closer'],long:['long','middle','setup','closer']};
export type ReliefChoice={id:string;role:BullpenRole;wanted:BullpenRole;reason:string;skipped:{id:string;reason:string}[]};
/**
 * The next pitcher for `side`: the role the situation calls for first, then the fallback roles; blocked pitchers are
 * passed over with their reason. When the whole bullpen is blocked a rested rotation arm comes in, and only when
 * nobody at all is free does the least tired pitcher go anyway (the reason says so). `candidates` are the pitchers
 * still allowed in this game (not used yet, competition rest rules met).
 */
export function chooseReliever(g:Game,m:Match,side:0|1,t:Team,candidates:Player[]):ReliefChoice|null{
 if(!candidates.length)return null;
 const plan=bullpenPlan(g,t,candidates),wanted=reliefSituation(m,side),byId=new Map(candidates.map(p=>[p.id,p])),skipped:ReliefChoice['skipped']=[],seen=new Set<string>();
 const blocked=(p:Player)=>{const why=relieverBlock(g,p);if(why&&!seen.has(p.id)){seen.add(p.id);skipped.push({id:p.id,reason:why});}return !!why;};
 const order=(role:BullpenRole)=>(role==='closer'?[plan.closer]:role==='setup'?plan.setup:role==='long'?plan.long:plan.middle).map(id=>byId.get(id)).filter((p):p is Player=>!!p);
 const name=(id:string)=>byId.get(id)?.name||id;
 for(const role of FALLBACK[wanted]){
  // in a blowout the lowest-rated arm of the role pitches, saving the better ones
  const list=order(role),pool=wanted==='long'&&role==='middle'?list.slice().reverse():list;
  const p=pool.find(p=>!blocked(p));if(!p)continue;
  const first=skipped[0];
  const reason=role===wanted?'':first?`${ROLE_LABEL[wanted]} ${name(first.id)} 사용 불가(${first.reason}) · ${ROLE_LABEL[role]} ${p.name} 투입`:`${ROLE_LABEL[wanted]} 없음 · ${ROLE_LABEL[role]} ${p.name} 투입`;
  return {id:p.id,role,wanted,reason,skipped};
 }
 const spare=candidates.filter(p=>!plan.role.has(p.id)&&!blocked(p)).sort((a,b)=>relief(b)-relief(a)||a.id.localeCompare(b.id))[0];
 if(spare)return {id:spare.id,role:'long',wanted,reason:`불펜 전원 사용 불가 · 선발 자원 ${spare.name} 투입`,skipped};
 const forced=candidates.slice().sort((a,b)=>a.fatigue-b.fatigue||relief(b)-relief(a)||a.id.localeCompare(b.id))[0];
 return {id:forced.id,role:plan.role.get(forced.id)||'long',wanted,reason:`가용 투수 부족 · ${forced.name} 강행 등판`,skipped};
}
/** Roster screen: every bullpen arm with role, availability and the last three days of pitches. */
export function bullpenBoard(g:Game,t:Team,pool:Player[],day=g.day){
 const plan=bullpenPlan(g,t,pool);
 return [plan.closer,...plan.setup,...plan.long,...plan.middle].filter(Boolean).map(id=>{const p=pool.find(p=>p.id===id)!;return {p,role:plan.role.get(id)!,block:relieverBlock(g,p,day),load:recentLoad(p,day)};});
}
export function setBullpenRole(g:Game,team:string,role:'closer'|'setup'|'long',index:number,id:string,pool:Player[]){
 if(g.match)throw Error('경기 결과를 확정한 후 라인업을 변경하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');
 const t=g.teams.find(t=>t.id===team);if(!t||!userManaged(g,team))throw Error('지휘 중인 팀이 아닙니다.');
 const rotation=new Set(t.lineup.rotation);if(id&&!pool.some(p=>p.id===id&&(isPitcher(p)||p.secondary.includes('SP'))&&!rotation.has(p.id)))throw Error('로테이션에 없는 1군 투수를 선택하세요.');
 const plan=bullpenPlan(g,t,pool),next={closer:plan.closer,setup:plan.setup.slice(),long:plan.long.slice()};
 // a pitcher holds one role: taking him for this slot clears him elsewhere
 if(id){if(next.closer===id)next.closer='';next.setup=next.setup.filter(x=>x!==id);next.long=next.long.filter(x=>x!==id);}
 if(role==='closer')next.closer=id;else{const list=next[role];if(id)list.splice(Math.min(index,list.length),index<list.length?1:0,id);else list.splice(index,1);next[role]=list.slice(0,2);}
 t.lineup.bullpen={...(next.closer?{closer:next.closer}:{}),setup:next.setup,long:next.long};return g;
}
