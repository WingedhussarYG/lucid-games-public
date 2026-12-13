// Backlog CM-06: keep the long-term line-up apart from today's exceptions.
// coverToday() replaces only the starters who cannot play (injury, national duty, exhausted) with the best available
// registered player for that slot and records each change with its reason; the planned eleven is stored. Every day
// restorePlan() puts a planned player back as soon as he can play again, provided the user has not changed that slot
// since. Slots the user changes by hand become part of the plan. Delegated matches (career-calendar coachMatch) use the
// same cover instead of picking a whole new eleven.
import {role,mySquad,notify,type Game,type Player} from './game';
import {selectionHealthy} from './injury-status';
import {clubUnavailable,selectionScore} from './player-development';
import {registrationOf,validateLineup,eligibleXI} from './registration';
import {tacticRoles} from './formations';
export type ExceptionReason='injury'|'unavailable'|'fatigue';
export type LineupPlan={v:1;formation:string;xi:string[];exceptions:{slot:number;planned:string;sub:string;reason:ExceptionReason;day:string}[]};
export const REASON_TEXT:Record<ExceptionReason,string>={injury:'부상',unavailable:'대표팀 소집 등 출전 불가',fatigue:'체력 부족'};
// Never use a field player as cover for the keeper, or a keeper in the field.
function fitsSlot(p:Player|undefined,slot:number){return !!p&&(role(p.pos)==='GK')===(slot===0);}
const FATIGUE=45;
function reasonFor(g:Game,p:Player|undefined,day:string):ExceptionReason|undefined{
 if(!p||p.teamId!==g.teamId)return 'unavailable';
 if(!selectionHealthy(g,p)||p.injury>0)return 'injury';
 if(clubUnavailable(g,p,day))return 'unavailable';
 if(p.fitness<FATIGUE)return 'fatigue';
}
const planOf=(g:Game):LineupPlan=>g.lineupPlan&&g.lineupPlan.formation===g.tactics.formation&&g.lineupPlan.xi.length===g.tactics.lineup.length?g.lineupPlan:{v:1,formation:g.tactics.formation,xi:[...g.tactics.lineup],exceptions:[]};
/** Today's eleven from the plan: only unavailable planned starters are replaced. Returns the new game or, when no
 * valid cover exists, the same game with `ok:false`. */
export function coverToday(g:Game,day=g.day):{game:Game;changes:LineupPlan['exceptions'];ok:boolean}{
 const plan=planOf(g),byId=new Map(mySquad(g).map(p=>[p.id,p])),roles=tacticRoles(g.tactics);
 const lineup=[...g.tactics.lineup],changes:LineupPlan['exceptions']=[];
 let reg:Set<string>;try{reg=new Set(registrationOf(g).players);}catch{reg=new Set(byId.keys());}
 const used=new Set(lineup);
 plan.xi.forEach((planned,slot)=>{
  const current=lineup[slot],why=reg.has(current)&&fitsSlot(byId.get(current),slot)?reasonFor(g,byId.get(current),day):'unavailable';if(!why)return;
  // the planned player himself may be back already
  if(current!==planned&&fitsSlot(byId.get(planned),slot)&&reg.has(planned)&&!reasonFor(g,byId.get(planned),day)&&!used.has(planned)){used.delete(current);lineup[slot]=planned;used.add(planned);return;}
  const pos=roles[slot]||'CM',pool=[...byId.values()].filter(p=>fitsSlot(p,slot)&&!used.has(p.id)&&reg.has(p.id)&&!reasonFor(g,p,day));
  const best=pool.sort((a,b)=>selectionScore(b,pos)-selectionScore(a,pos))[0];if(!best)return;
  used.delete(current);used.add(best.id);lineup[slot]=best.id;changes.push({slot,planned,sub:best.id,reason:why,day});
 });
 // a slot nobody could cover is still unavailable: not a valid cover (the caller picks a fresh eleven)
 if(lineup.length!==11||new Set(lineup).size!==11||lineup.some((id,slot)=>!fitsSlot(byId.get(id),slot)))return {game:g,changes:[],ok:false};
 if(lineup.some(id=>{const why=reasonFor(g,byId.get(id),day);return why==='injury'||why==='unavailable';}))return {game:g,changes:[],ok:false};
 try{validateLineup(g,lineup);}catch{return {game:g,changes:[],ok:false};}
 if(!changes.length&&lineup.every((id,i)=>id===g.tactics.lineup[i]))return {game:g,changes,ok:true};
 const kept=plan.exceptions.filter(e=>!changes.some(c=>c.slot===e.slot)&&lineup[e.slot]===e.sub);
 return {game:{...g,tactics:{...g.tactics,lineup},lineupPlan:{...plan,exceptions:[...kept,...changes]}},changes,ok:true};
}
/** User action from the work home / tactics screen: cover today, keep the plan. */
export function keepPlanCoverToday(g:Game):Game{
 if(g.match)throw Error('경기 중에는 선발을 바꿀 수 없습니다.');
 const r=coverToday(g);
 if(!r.ok){const xi=eligibleXI(g);if(xi.length!==11)throw Error('대체할 수 있는 선수가 부족합니다.');return {...g,tactics:{...g.tactics,lineup:xi},lineupPlan:{...planOf(g),exceptions:[]}};}
 return r.game;
}
/** Daily: return planned players who can play again; forget exceptions the user overrode; adopt manual changes. */
export function restorePlan(g:Game):Game{
 const plan=g.lineupPlan;if(!plan||g.match)return g;
 if(plan.formation!==g.tactics.formation||plan.xi.length!==g.tactics.lineup.length){const {lineupPlan:_,...rest}=g;return rest as Game;}
 const byId=new Map(mySquad(g).map(p=>[p.id,p])),lineup=[...g.tactics.lineup],back:string[]=[],left:LineupPlan['exceptions']=[];
 const xi=plan.xi.map((id,slot)=>plan.exceptions.some(e=>e.slot===slot)?id:lineup[slot]);// manual changes outside exceptions become the plan
 for(const e of plan.exceptions){
  if(lineup[e.slot]!==e.sub||!byId.has(e.planned)){xi[e.slot]=lineup[e.slot];continue;}// user changed this slot (or the planned player left): exception ends
  if(fitsSlot(byId.get(e.planned),e.slot)&&!reasonFor(g,byId.get(e.planned),g.day)&&!lineup.includes(e.planned)){lineup[e.slot]=e.planned;back.push(e.planned);}else left.push(e);
 }
 // Validate the complete exchange first. Where registration, quota or cup
 // eligibility blocks one return, keep the other eligible starters. Revisit a
 // previously blocked return if a later swap releases a quota place.
 if(back.length){
  try{validateLineup(g,lineup);}catch{
   let todo=plan.exceptions.filter(e=>back.includes(e.planned));
   lineup.splice(0,lineup.length,...g.tactics.lineup);back.length=0;
   while(todo.length){
    const blocked:typeof todo=[];
    for(const e of todo){
     const prior=lineup[e.slot];lineup[e.slot]=e.planned;
     try{validateLineup(g,lineup);back.push(e.planned);}
     catch{lineup[e.slot]=prior;blocked.push(e);}
    }
    if(blocked.length===todo.length){left.push(...blocked.map(e=>({...e,reason:'unavailable' as const})));break;}
    todo=blocked;
   }
  }
 }
 const next={...g,tactics:{...g.tactics,lineup},lineupPlan:left.length?{...plan,xi,exceptions:left}:undefined} as Game;
 if(!left.length)delete (next as {lineupPlan?:LineupPlan}).lineupPlan;
 try{validateLineup(next);}catch{return g;}
 return back.length?notify(next,'원래 선발 계획 복귀',back.map(id=>byId.get(id)?.name||id).join(', ')):next;
}
export const planView=(g:Game)=>g.lineupPlan?.exceptions.map(e=>({...e,plannedName:g.players.find(p=>p.id===e.planned)?.name||e.planned,subName:g.players.find(p=>p.id===e.sub)?.name||e.sub,reasonText:REASON_TEXT[e.reason]}))||[];
