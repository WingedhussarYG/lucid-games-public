// BB-03 + CM-06: the lineup for one game (left/right plan, depth chart, rest and injury exceptions) and the bench
// moves during a game (pinch hitter, defensive fix, late defensive replacement).
// The saved lineup is the long-term plan and is never rewritten by a game-day exception: gameDayLineup() returns
// the order for this game plus the reason for every change, and only a note of those changes is stored.
// Every club uses the same rules; the plan a club the user runs starts from is the one the user saved.
import type {Game,Match,Player,Team,Position,Lineup,DayChange} from './baseball-types';
import {isPitcher} from './rules';
import {selectionHealthy} from './injury-status';
import {selectionScore} from './training';
import {userManaged,autoLineup} from './roster';

export const FIELD_POSITIONS:Position[]=['C','1B','2B','3B','SS','LF','CF','RF'];
/** A position player this tired sits out the game (his slot goes to the depth-chart backup). */
export const REST_FATIGUE=70;
export const fits=(p:Player,pos:Position)=>pos==='DH'||p.pos===pos||p.secondary.includes(pos);
/** Throwing hand a batter faces; a switch pitcher throws to the batter's weaker side, as in the engine. */
export const facingHand=(pitcher:Player,batter:Player):'L'|'R'=>pitcher.throws==='S'?(batter.bats==='L'?'L':'R'):pitcher.throws==='L'?'L':'R';
/** Platoon edge used for choosing batters (the engine gives +3 contact with the advantage, -2 without). */
export const platoon=(p:Player,hand?:'L'|'R')=>!hand?0:p.bats==='S'?2:p.bats!==hand?3:-2;
export const batValue=(p:Player,hand?:'L'|'R')=>p.contact*.55+p.power*.3+p.eye*.15+platoon(p,hand)*2-(isPitcher(p)?30:0);
const fieldFit=(p:Player,pos:Position)=>selectionScore(p)+(pos==='DH'?0:p.pos===pos?28:p.secondary.includes(pos)?24:0);
const subsAuto=(g:Game,t:Team)=>!userManaged(g,t.id)||t.lineup.subs!=='manual';
function validPlan(plan:{order:string[];positions:Position[]}|undefined,ids:Set<string>){
 return !!plan&&plan.order.length===9&&plan.positions.length===9&&new Set(plan.order).size===9&&plan.order.every(id=>ids.has(id))&&new Set(plan.positions).size===9;
}
/** Backup for each fielding position: the saved choice for a club the user runs, otherwise the best fit off the lineup. */
export function depthChart(g:Game,t:Team,available:Player[],starters:string[]):Partial<Record<Position,string>>{
 const bench=available.filter(p=>!isPitcher(p)&&!starters.includes(p.id)),saved=userManaged(g,t.id)?t.lineup.depth||{}:{},out:Partial<Record<Position,string>>={};
 for(const pos of FIELD_POSITIONS){const want=saved[pos];if(want&&bench.some(p=>p.id===want)){out[pos]=want;continue;}
  const best=bench.filter(p=>fits(p,pos)).sort((a,b)=>fieldFit(b,pos)-fieldFit(a,pos)||a.id.localeCompare(b.id))[0];if(best)out[pos]=best.id;}
 return out;
}
export type GameDay={order:string[];positions:Position[];plan:'main'|'vsL'|'auto';changes:DayChange[]};
/**
 * This game's lineup. `hand` is the opposing starter's throwing hand. A club the user runs plays its saved plan
 * (the left-handed plan against a left-hander when one is saved); other clubs build theirs for the matchup.
 * A planned player who is injured, off the active roster or too tired is replaced by the depth-chart backup for his
 * position (or the best fit) and the reason is returned; the saved plan itself is untouched.
 */
export function gameDayLineup(g:Game,t:Team,available:Player[],hand?:'L'|'R'):GameDay|null{
 const batters=available.filter(p=>!isPitcher(p)),ids=new Set(batters.map(p=>p.id)),own=userManaged(g,t.id);
 let base:{order:string[];positions:Position[]}=t.lineup,plan:GameDay['plan']='main';
 if(own){if(hand==='L'&&t.lineup.vsL&&t.lineup.vsL.order.length===9){base=t.lineup.vsL;plan='vsL';}}
 else{const built=autoLineup(available,t.lineup.strategy,hand);if(validPlan(built,ids)){base=built;plan='auto';}}
 if(base.order.length!==9||base.positions.length!==9)return null;
 const byId=new Map(g.players.map(p=>[p.id,p])),order=base.order.slice(),positions=base.positions.slice(),changes:DayChange[]=[];
 const why=(id:string)=>{const p=byId.get(id);if(!p||!id)return '선수 없음';if(!selectionHealthy(g,p))return '부상';if(p.team!==t.id&&t.league!=='NAT')return '팀 이탈';if(!ids.has(id))return '1군 제외';if(p.fatigue>=REST_FATIGUE)return '피로 휴식';return '';};
 const out=order.map(id=>why(id));
 // a tired player still plays when nobody is left to replace him
 const keep=new Set(order.filter((id,i)=>!out[i]));
 const depth=depthChart(g,t,available,[...keep]);
 for(let i=0;i<9;i++){if(!out[i])continue;const pos=positions[i];
  const pool=batters.filter(p=>!keep.has(p.id)&&p.fatigue<REST_FATIGUE),backup=pos!=='DH'?depth[pos]:undefined;
  let pick=backup&&pool.some(p=>p.id===backup)?pool.find(p=>p.id===backup)!:pool.slice().sort((a,b)=>fieldFit(b,pos)+platoon(b,hand)*2-fieldFit(a,pos)-platoon(a,hand)*2||a.id.localeCompare(b.id))[0];
  if(!pick&&out[i]==='피로 휴식'){out[i]='';keep.add(order[i]);continue;}
  if(!pick)pick=batters.filter(p=>!keep.has(p.id)).sort((a,b)=>fieldFit(b,pos)-fieldFit(a,pos)||a.id.localeCompare(b.id))[0];
  if(!pick)return null;
  changes.push({slot:i,planned:order[i],used:pick.id,reason:out[i]});order[i]=pick.id;keep.add(pick.id);
 }
 return {order,positions,plan,changes};
}
/** Lineup plan against left-handed starters, built with the platoon edge (the user can then edit it). */
export function buildVsLeft(g:Game,team:string,available:Player[]):Lineup['vsL']{const t=g.teams.find(t=>t.id===team)!,built=autoLineup(available,t.lineup.strategy,'L');return {order:built.order,positions:built.positions};}
function guard(g:Game,team:string){
 if(g.match)throw Error('경기 결과를 확정한 후 라인업을 변경하세요.');if(g.career.mode==='owner')throw Error('구단주 모드에서는 감독이 라인업을 결정합니다.');
 const t=g.teams.find(t=>t.id===team);if(!t||!userManaged(g,team))throw Error('지휘 중인 팀이 아닙니다.');return t;
}
export function setVsLeft(g:Game,team:string,available:Player[],on:boolean){const t=guard(g,team);if(on)t.lineup.vsL=buildVsLeft(g,team,available);else delete t.lineup.vsL;return g;}
export function setVsLeftSlot(g:Game,team:string,index:number,id:string,available:Player[]){
 const t=guard(g,team),plan=t.lineup.vsL;if(!plan)throw Error('좌완 선발 상대 라인업을 먼저 만드세요.');
 if(!available.some(p=>p.id===id&&!isPitcher(p)))throw Error('출전 가능한 타자를 선택하세요.');
 const previous=plan.order.indexOf(id);if(previous>=0)[plan.order[previous],plan.order[index]]=[plan.order[index],id];else plan.order[index]=id;return g;
}
export function setVsLeftPosition(g:Game,team:string,index:number,pos:Position){
 const t=guard(g,team),plan=t.lineup.vsL;if(!plan)throw Error('좌완 선발 상대 라인업을 먼저 만드세요.');
 const old=plan.positions[index],other=plan.positions.indexOf(pos);if(other>=0)plan.positions[other]=old;plan.positions[index]=pos;return g;
}
export function setDepth(g:Game,team:string,pos:Position,id:string,available:Player[]){
 const t=guard(g,team);if(!FIELD_POSITIONS.includes(pos))throw Error('수비 위치를 선택하세요.');
 if(id&&!available.some(p=>p.id===id&&!isPitcher(p)))throw Error('1군 타자를 선택하세요.');
 const depth={...(t.lineup.depth||{})};if(id)depth[pos]=id;else delete depth[pos];t.lineup.depth=depth;return g;
}
export function setSubsMode(g:Game,team:string,mode:'auto'|'manual'){const t=guard(g,team);if(mode==='manual')t.lineup.subs='manual';else delete t.lineup.subs;return g;}

// ---- in-game bench moves (called from the engine before each pitch) ---------------------------------------
type Engine={roster:(team:string)=>Player[];player:(id:string)=>Player|undefined;batting:(team:string,id:string,index:number)=>void;fielding:(team:string,id:string,index:number,reason:string)=>void;relieve:(team:string)=>void};
const MAX_PINCH=3;
/** Pinch hitter for the batter due up: late, close (tied or behind by up to 3) and a clearly better bat on the bench. */
export function pinchHitter(g:Game,m:Match,side:0|1,e:Engine){
 const t=g.teams.find(t=>t.id===(side===0?m.home:m.away));if(!t||!subsAuto(g,t))return;
 const last=m.regulationInnings??9,behind=m.score[1-side]-m.score[side];if(m.inning<last-2||behind<0||behind>3||m.balls||m.strikes)return;
 if((m.moves||[]).filter(x=>x.side===side&&x.kind==='ph').length>=MAX_PINCH)return;
 const index=m.next[side],batter=e.player(m.orders[side][index]),pitcher=e.player(m.pitchers[1-side]);if(!batter||!pitcher)return;
 const hand=pitcher.throws==='S'?undefined:pitcher.throws as 'L'|'R';
 const bench=e.roster(t.id).filter(p=>!isPitcher(p)&&!m.used[side].includes(p.id)&&!m.orders[side].includes(p.id)&&selectionHealthy(g,p));
 const best=bench.sort((a,b)=>batValue(b,hand)-batValue(a,hand)||a.id.localeCompare(b.id))[0];if(!best)return;
 const gain=batValue(best,hand)-batValue(batter,hand);if(gain<(isPitcher(batter)?0:10))return;
 const reason=isPitcher(batter)?'투수 타석':platoon(best,hand)>platoon(batter,hand)?'좌우 상성':'타격 우위';
 try{e.batting(t.id,best.id,index);}catch{return;}
 (m.moves??=[]).push({side,inning:m.inning,kind:'ph',id:best.id,out:batter.id,reason});(m.ph??=[]).push(best.id);
}
/**
 * At the start of a fielding half. Without the DH a pitcher who was hit for leaves the game (that is a rule, applied
 * whatever the bench setting). Then a pinch hitter or runner left at a position he cannot play is replaced, and late
 * with a small lead one clear defensive upgrade is made. Positions the manager chose for starters are not touched.
 */
export function defensiveMoves(g:Game,m:Match,side:0|1,key:number,e:Engine){
 const t=g.teams.find(t=>t.id===(side===0?m.home:m.away));if(!t||m.outs||m.balls||m.strikes)return;
 const marks=m.benchCheck??=[-1,-1];if(marks[side]===key)return;marks[side]=key;
 if(!m.dh&&!m.orders[side].includes(m.pitchers[side]))e.relieve(t.id);
 if(!subsAuto(g,t))return;
 const bench=()=>e.roster(t.id).filter(p=>!isPitcher(p)&&!m.used[side].includes(p.id)&&!m.orders[side].includes(p.id)&&selectionHealthy(g,p));
 const starters=m.orders[side].filter(Boolean),depth=depthChart(g,t,e.roster(t.id),starters),entered=new Set((m.moves||[]).filter(x=>x.side===side&&x.kind!=='def').map(x=>x.id));
 for(let i=0;i<9;i++){const pos=m.positions[side][i];if(pos==='DH'||pos==='SP'||pos==='RP')continue;const p=e.player(m.orders[side][i]);if(!p||!entered.has(p.id)||fits(p,pos))continue;
  const options=bench().filter(x=>fits(x,pos)),choice=options.find(x=>x.id===depth[pos])||options.sort((a,b)=>b.fielding-a.fielding||a.id.localeCompare(b.id))[0];
  if(choice){try{e.fielding(t.id,choice.id,i,'포지션 보정');(m.moves??=[]).push({side,inning:m.inning,kind:'def',id:choice.id,out:p.id,reason:'포지션 보정'});}catch{/* the slot stays as it is */}}
 }
 const last=m.regulationInnings??9,lead=m.score[side]-m.score[1-side];
 if(m.inning<last||lead<1||lead>3||(m.moves||[]).some(x=>x.side===side&&x.kind==='def'&&x.reason==='수비 강화'))return;
 let best:{i:number;id:string;out:string;gain:number}|null=null;
 for(let i=0;i<9;i++){const pos=m.positions[side][i];if(!FIELD_POSITIONS.includes(pos))continue;const p=e.player(m.orders[side][i]);if(!p||p.fielding>=50)continue;
  const sub=bench().filter(x=>fits(x,pos)).sort((a,b)=>b.fielding-a.fielding||a.id.localeCompare(b.id))[0];if(!sub)continue;const gain=sub.fielding-p.fielding;if(gain>=15&&(!best||gain>best.gain))best={i,id:sub.id,out:p.id,gain};}
 if(best){try{e.fielding(t.id,best.id,best.i,'수비 강화');(m.moves??=[]).push({side,inning:m.inning,kind:'def',id:best.id,out:best.out,reason:'수비 강화'});}catch{/* keep the starter */}}
}
