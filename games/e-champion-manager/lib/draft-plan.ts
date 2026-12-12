// Draft and match planning shared by every match path (auto-progress, quick result, spectated match).
//   ES-03  pick order is separate from position: each pick is assigned to one of the five roles, picks can be swapped,
//          and the final assignment must give every role one champion whose main or second role it is.
//   ES-04  player x champion mastery and role familiarity (sparse in the save, derived defaults for everything else).
//   ES-05  draft AI that scores each candidate from the line-ups, both drafts, the plan and the champions left;
//          the reason it shows is built from the same terms that decided the choice.
//   ES-06  vision, rotation (joining), objective set-up and teamfight events whose odds and costs come from
//          abilities, champion types and the plan.
//   ES-07  per-set review data (plan, execution, gold trail, key moments) and the adjustments between sets.
// Every random draw goes through the battle seed, so the same inputs still give the same series on every path.
import {ROLES,hero,DRAFT_ORDER} from './heroes';
import type {Battle,GameState,Hero,Player,Role,Tactics} from './types';

const clamp=(n:number,a=0,b=100)=>Math.max(a,Math.min(b,n));
function rnd(s:{seed:number}){let x=s.seed|0;x^=x<<13;x^=x>>>17;x^=x<<5;s.seed=x>>>0;return (s.seed>>>0)/4294967296;}
function hash(text:string){let h=2166136261;for(let i=0;i<text.length;i++){h^=text.charCodeAt(i);h=Math.imul(h,16777619);}return h>>>0;}

/* ---------- ES-04: mastery and role familiarity ---------- */
/** Champions kept per player in the save; the rest fall back to the derived value. */
export const MASTERY_KEEP=10;
/** Mastery a player starts with on a champion, before any games in this career. Deterministic: the same player
 * and champion always give the same number, so saves from before this system read exactly like new careers.
 * Main-role champions sit around the player's champion pool skill, a few "signature" champions higher,
 * second-role champions lower and off-role champions low. */
export function baseMastery(p:Pick<Player,'id'|'role'|'skills'>,h:Pick<Hero,'id'|'role'|'secondary'>){
 const fit=h.role===p.role?1:h.secondary===p.role?.62:.22,sig=hash(p.id+':'+h.id)%100;
 return Math.round(clamp(18+(p.skills?.pool??60)*.5*fit+(fit>=.6&&sig<14?16:0)+(sig%15)-7,5,95));
}
/** Familiarity with playing a champion whose main role is `role` (100 for the player's own role). */
export function baseFamiliarity(p:Pick<Player,'id'|'role'>,role:Role){return p.role===role?100:38+hash(p.id+'@'+role)%23;}
type MasteryBook=Record<string,Record<string,number>>;
const book=(s?:Pick<GameState,'mastery'>|null):MasteryBook|undefined=>s?.mastery&&typeof s.mastery==='object'?s.mastery:undefined;
export function masteryOf(s:Pick<GameState,'mastery'>|null|undefined,p:Player,heroId:string){const v=book(s)?.[p.id]?.[heroId];const h=heroOf(heroId);return Number.isFinite(v)?clamp(v!):h?baseMastery(p,h):40;}
export function familiarityOf(s:Pick<GameState,'mastery'>|null|undefined,p:Player,role:Role){const v=book(s)?.[p.id]?.['@'+role];return Number.isFinite(v)?clamp(v!):baseFamiliarity(p,role);}
/** How well this player plays this champion in this role, as a strength adjustment (0 for an average fit). */
export function draftFit(s:Pick<GameState,'mastery'>|null|undefined,p:Player,h:Hero,role:Role){
 const roleFit=h.role===role?1.5:h.secondary===role?-.5:-6;
 const fam=h.role===p.role?100:familiarityOf(s,p,h.role);
 return roleFit+(masteryOf(s,p,h.id)-60)*.08+(fam-100)*.03;
}
/** After a set: the champion a player used gains mastery (more when it is new to them), off-role play builds familiarity. */
export function growMastery(s:GameState,cast:[string,string][]){
 if(!cast?.length)return;const m:MasteryBook=s.mastery&&typeof s.mastery==='object'?s.mastery:(s.mastery={});
 for(const [pid,hid] of cast){const p=s.players.find(x=>x.id===pid),h=heroOf(hid);if(!p||!h)continue;
  const own=m[pid]||(m[pid]={}),now=masteryOf(s,p,hid);own[hid]=Math.round(Math.min(100,now+Math.max(.4,(100-now)*.035))*10)/10;
  if(h.role!==p.role){const f=familiarityOf(s,p,h.role);own['@'+h.role]=Math.round(Math.min(100,f+Math.max(.3,(100-f)*.03))*10)/10;}
  const heroes=Object.keys(own).filter(k=>!k.startsWith('@'));if(heroes.length>MASTERY_KEEP){heroes.sort((a,b)=>own[b]-own[a]);for(const k of heroes.slice(MASTERY_KEEP))delete own[k];}
 }
}
/** Save check for the optional mastery book (absent in saves from before ES-04). */
export function validMastery(v:unknown){if(v===undefined)return true;if(!v||typeof v!=='object'||Array.isArray(v))return false;return Object.values(v as object).every(row=>row&&typeof row==='object'&&!Array.isArray(row)&&Object.values(row).every(n=>typeof n==='number'&&Number.isFinite(n)));}
/** A player's best champions for the UI (derived and learned together). */
export function topMastery(s:Pick<GameState,'mastery'>,p:Player,pool:Hero[],n=3){return pool.map(h=>({id:h.id,value:masteryOf(s,p,h.id)})).sort((a,b)=>b.value-a.value||a.id.localeCompare(b.id)).slice(0,n);}

/* ---------- ES-03: roles of the picks ---------- */
export const canPlay=(h:Pick<Hero,'role'|'secondary'>|undefined,role:Role)=>!!h&&(h.role===role||h.secondary===role);
let heroCache:Map<string,Hero>|null=null;
/** Same as heroOf(), with a map instead of a list search (the draft AI asks many times per pick). */
const heroOf=(id:string):Hero=>{if(!heroCache)heroCache=new Map();let h=heroCache.get(id);if(!h){h=hero(id);if(h)heroCache.set(id,h);}return h!;};
const roleMask=(id:string,relaxed:boolean)=>{if(relaxed)return 31;const h=heroOf(id);return h?(1<<ROLES.indexOf(h.role))|(1<<ROLES.indexOf(h.secondary)):0;};
/** Whether these champions can take distinct roles within `free` (bit mask of roles). */
function matchable(heroes:string[],free:number,relaxed:boolean):boolean{
 if(!heroes.length)return true;const [first,...rest]=heroes;const m=roleMask(first,relaxed)&free;
 for(let r=0;r<5;r++)if(m&(1<<r)&&matchable(rest,free&~(1<<r),relaxed))return true;return false;
}
const picksOf=(b:Battle,side:number)=>side===0?b.draft.home:b.draft.away;
/** Role of each pick (same order as the picks). Battles without the field use the old fixed order. */
export function pickRoles(b:Battle,side:number):Role[]{const picks=picksOf(b,side),r=b.draft.roles?.[side];return r&&r.length===picks.length?r:ROLES.slice(0,picks.length);}
/** Champions of one side in role order (TOP, JGL, MID, ADC, SUP); '' where the role is still open. */
export function heroesByRole(b:Battle,side:number):string[]{const picks=picksOf(b,side),roles=pickRoles(b,side);return ROLES.map(r=>{const i=roles.indexOf(r);return i<0?'':picks[i]||'';});}
function permutations(n:number,k:number):number[][]{const out:number[][]=[];const walk=(cur:number[])=>{if(cur.length===k){out.push(cur.slice());return;}for(let i=0;i<n;i++)if(!cur.includes(i)){cur.push(i);walk(cur);cur.pop();}};walk([]);return out;}
const PERMS=Array.from({length:6},(_,k)=>permutations(5,k));
/** Best assignment of these champions to distinct roles they can play (null when impossible). `keep` roles are honoured when possible. */
export function assignRoles(heroes:string[],score?:(heroId:string,role:Role)=>number,keep?:(Role|undefined)[],relaxed=false):Role[]|null{
 let best:Role[]|null=null,bestScore=-Infinity;
 for(const perm of PERMS[heroes.length]){const roles=perm.map(i=>ROLES[i]);const off=roles.filter((r,i)=>!canPlay(heroOf(heroes[i]),r)).length;if(off&&!relaxed)continue;
  const v=roles.reduce((n,r,i)=>n+(score?score(heroes[i],r):heroOf(heroes[i]).role===r?1:0)+(keep?.[i]===r?1000:0),0)-off*10000;if(v>bestScore){bestScore=v;best=roles;}}
 return best;
}
const relaxedSide=(b:Battle,side:number)=>!!b.draft.relaxed?.[side];
/** ES-03 rule used at every pick: the side must still be able to give each champion its own role. */
export function pickFits(b:Battle,side:number,heroId:string){return matchable([...picksOf(b,side),heroId],31,relaxedSide(b,side));}
/** Hard fearless with a 64-champion pool can run out of champions for a role late in a long series. Only then
 * (no champion left that fits any open role) the side may place a champion off its roles, at the off-role cost. */
export function relaxIfExhausted(b:Battle,side:number,available:Pick<Hero,'id'>[]){
 if(relaxedSide(b,side)||available.some(h=>pickFits(b,side,h.id)))return false;
 b.draft.relaxed=b.draft.relaxed||[false,false];b.draft.relaxed[side]=true;return true;
}
/** Re-assigns roles after a pick, keeping the roles already chosen (including the user's swaps) where possible. */
export function settleRoles(b:Battle,side:number,score?:(heroId:string,role:Role)=>number){
 const picks=picksOf(b,side),prev=b.draft.roles?.[side]||[],keep=picks.map((_,i)=>prev[i]);
 const roles=assignRoles(picks,score,keep,relaxedSide(b,side))||ROLES.slice(0,picks.length);
 b.draft.roles=b.draft.roles||[pickRoles(b,0),pickRoles(b,1)];b.draft.roles[side]=roles;
}
/** User swap: move pick `index` of `side` to `role`; a pick already on that role takes the vacated one. */
export function assignRole(b:Battle,side:number,index:number,role:Role){
 if(b.phase!=='draft')throw Error('포지션은 경기 시작 전에만 바꿀 수 있습니다.');
 const picks=picksOf(b,side),roles=[...pickRoles(b,side)];if(!picks[index]||!ROLES.includes(role))throw Error('바꿀 챔피언을 선택하세요.');
 const from=roles[index],other=roles.indexOf(role);
 if(!canPlay(heroOf(picks[index]),role)&&!relaxedSide(b,side))throw Error('이 챔피언은 그 포지션을 맡을 수 없습니다. 주 포지션이나 보조 포지션만 가능합니다.');
 if(other>=0&&other!==index){if(!canPlay(heroOf(picks[other]),from)&&!relaxedSide(b,side))throw Error('맞바꿀 챔피언이 원래 포지션을 맡을 수 없습니다.');roles[other]=from;}
 roles[index]=role;b.draft.roles=b.draft.roles||[pickRoles(b,0),pickRoles(b,1)];b.draft.roles[side]=roles;
}
/** Final check before a set starts: five roles, each champion on its main or second role, no repeats, fearless respected. */
export function draftErrors(b:Battle):string[]{
 const e:string[]=[],all=[...b.draft.home,...b.draft.away,...b.draft.bans];
 if(new Set(all).size!==all.length)e.push('같은 챔피언이 두 번 선택되었습니다.');
 if(all.some(id=>b.used.includes(id)))e.push('피어리스 규칙: 이전 세트에 사용한 챔피언은 다시 쓸 수 없습니다.');
 for(const side of [0,1]){const picks=picksOf(b,side),roles=pickRoles(b,side);
  if(picks.length!==5||new Set(roles).size!==5||!ROLES.every(r=>roles.includes(r)))e.push('각 팀은 다섯 포지션에 챔피언을 한 명씩 배정해야 합니다.');
  else if(!relaxedSide(b,side)&&picks.some((id,i)=>!canPlay(heroOf(id),roles[i])))e.push('주 포지션이나 보조 포지션이 아닌 자리에 배정된 챔피언이 있습니다.');}
 return [...new Set(e)];
}

/* ---------- ES-05: draft AI ---------- */
export type DraftNote={step:number;side:number;hero:string;type:'ban'|'pick';role?:Role;why:string[]};
export type DraftContext={s:GameState;lineups:[Player[],Player[]];/** AI-02 champion changes of the series' patch. */meta?:Record<string,number>;patch?:string};
const ROLE_LABEL:Record<Role,string>={TOP:'탑',JGL:'정글',MID:'미드',ADC:'바텀',SUP:'서포터'};
const STYLE_LABEL:Record<Tactics['style'],string>={balanced:'균형',aggressive:'초반 압박',scaling:'후반 성장',split:'사이드 운영'};
type Term={v:number;why:string};
function curveTerm(h:Hero,style:Tactics['style']):Term{
 if(style==='aggressive')return {v:(h.early-72)*.14,why:`계획(${STYLE_LABEL[style]})에 맞는 초반 강세`};
 if(style==='scaling')return {v:(h.late-72)*.14,why:`계획(${STYLE_LABEL[style]})에 맞는 후반 성장`};
 if(style==='split')return {v:((h.role==='TOP'?h.late:0)-60)*.05+(h.range<=175?.6:0),why:`계획(${STYLE_LABEL[style]})에 맞는 사이드 챔피언`};
 return {v:((h.early+h.late)/2-72)*.08,why:'고른 성장 곡선'};
}
/** Scores every candidate for the current turn; returns the choice and its reason (the terms that decided it). */
export function draftChoice(b:Battle,available:Hero[],ctx?:DraftContext|null):{id:string;role?:Role;why:string[]}|null{
 const turn=b.draft.step,order=DRAFT_ORDER[turn];if(!order||!available.length)return null;if(order.type==='pick')relaxIfExhausted(b,order.side,available);
 const side=order.side,enemy=1-side,own=picksOf(b,side),opp=picksOf(b,enemy),plan=b.tactics?.[side]?.style||'balanced',enemyPlan=b.tactics?.[enemy]?.style||'balanced';
 const lineup=(sd:number,r:Role)=>ctx?.lineups[sd]?.find(p=>p.role===r)||ctx?.lineups[sd]?.[ROLES.indexOf(r)];
 const m=(sd:number,r:Role,h:Hero)=>{const p=lineup(sd,r);return p?masteryOf(ctx!.s,p,h.id):50;};
 const openOf=(sd:number)=>{const taken=pickRoles(b,sd);return ROLES.filter(r=>!taken.includes(r));},openOwn=openOf(side),openEnemy=openOf(enemy);
 // free roles for the rest of our side when one role is taken by the candidate (same for every candidate)
 const relaxedOwn=relaxedSide(b,side),restFits=Object.fromEntries(openOwn.map(r=>[r,matchable(own,31&~(1<<ROLES.indexOf(r)),relaxedOwn)])) as Record<Role,boolean>;
 const mine=own.map(id=>heroOf(id)).filter(Boolean),oppHeroes=opp.map(id=>heroOf(id)).filter(Boolean);
 const roleLeft=Object.fromEntries(ROLES.map(r=>[r,available.filter(h=>canPlay(h,r)).length])) as Record<Role,number>;
 const left=(r:Role,except?:string)=>roleLeft[r]-(except&&canPlay(heroOf(except),r)?1:0);
 let best:{id:string;role?:Role;score:number;terms:Term[]}|null=null;
 for(const h of available){
  const terms:Term[]=[];let role:Role|undefined;
  if(order.type==='pick'){
   if(!pickFits(b,side,h.id))continue;const relaxed=relaxedSide(b,side);
   // best open role for this champion that keeps the rest of the side assignable
   let bestRole:Role|undefined,roleScore=-Infinity;
   for(const r of openOwn){if(!canPlay(h,r)&&!relaxed)continue;if(!restFits[r])continue;const v=(m(side,r,h)-50)*.25+(h.role===r?1.5:canPlay(h,r)?0:-6);if(v>roleScore){roleScore=v;bestRole=r;}}
   if(!bestRole)continue;role=bestRole;
   const p=lineup(side,role);terms.push({v:roleScore,why:p?`${p.handle} 숙련 ${Math.round(m(side,role,h))}`:`${ROLE_LABEL[role]} 주 포지션`});
   const countered=oppHeroes.filter(x=>x.kind===h.counter),threat=oppHeroes.filter(x=>x.counter===h.kind);
   if(countered.length)terms.push({v:countered.length*3.2,why:`상대 ${countered[0].name} 견제`});
   if(threat.length)terms.push({v:-threat.length*2.6,why:`상대 ${threat[0].name}에게 약함`});
   const magic=mine.filter(x=>x.damage==='마법').length,phys=mine.length-magic;
   if(mine.length>=2&&(h.damage==='마법'?magic===0:phys===0))terms.push({v:3,why:h.damage==='마법'?'조합: 마법 피해 보완':'조합: 물리 피해 보완'});
   const cc=mine.reduce((n,x)=>n+x.cc,0)/Math.max(1,mine.length);if(mine.length>=2&&cc<52&&h.cc>=65)terms.push({v:2.4,why:'조합: 군중 제어 보강'});
   terms.push(curveTerm(h,plan));
   const ms=ctx?.meta?.[h.id];if(ms)terms.push({v:ms*1.1,why:ms>0?`패치 ${ctx!.patch} 상향`:`패치 ${ctx!.patch} 하향`});
   // champions left: secure a role whose remaining options are scarce (fearless series especially)
   const scarce=left(role);if(scarce<=6)terms.push({v:(7-scarce)*.9,why:`남은 ${ROLE_LABEL[role]} 챔피언 ${scarce}명 확보`});
  }else{
   // ban: what this champion would give the opponent, and what it would take from us
   let threatScore=-Infinity,threatRole:Role|undefined;
   for(const r of openEnemy){if(!canPlay(h,r))continue;const v=(m(enemy,r,h)-50)*.25+(h.role===r?1.5:0);if(v>threatScore){threatScore=v;threatRole=r;}}
   if(!threatRole)continue;
   const p=lineup(enemy,threatRole);terms.push({v:threatScore,why:p?`상대 ${p.handle} 숙련 ${Math.round(m(enemy,threatRole,h))}`:`상대 ${ROLE_LABEL[threatRole]} 위협`});
   const hurts=mine.filter(x=>x.kind===h.counter);if(hurts.length)terms.push({v:hurts.length*3,why:`우리 ${hurts[0].name} 카운터 차단`});
   terms.push({...curveTerm(h,enemyPlan),why:`상대 계획(${STYLE_LABEL[enemyPlan]}) 견제`});
   const bs=ctx?.meta?.[h.id];if(bs&&bs>0)terms.push({v:bs*.8,why:`패치 ${ctx!.patch} 상향 견제`});
   const scarce=left(threatRole,h.id);if(scarce<=5)terms.push({v:(6-scarce)*.8,why:`상대 ${ROLE_LABEL[threatRole]} 선택지 축소`});
  }
  // a small seeded tie-break; it never outweighs the terms above by more than about one point
  const noise=rnd(b)*1.2;const score=terms.reduce((n,t)=>n+t.v,0)+noise;
  if(!best||score>best.score)best={id:h.id,role,score,terms};
 }
 if(!best)return null;
 const why=best.terms.filter(t=>t.v>0.3).sort((a,c)=>c.v-a.v).slice(0,3).map(t=>t.why);
 return {id:best.id,role:best.role,why:why.length?why:[best.terms[0]?.why||'남은 챔피언 중 최선']};
}

/* ---------- ES-06: tactical events ---------- */
export type SetOps={vision:[number,number];joins:[number,number];fights:[number,number];spent:[number,number];sight:number;setup:number;trail:number[];moments:{t:number;kind:string;side:number;swing:number}[]};
export const newOps=():SetOps=>({vision:[0,0],joins:[0,0],fights:[0,0],spent:[0,0],sight:-1,setup:-1,trail:[],moments:[]});
type EventUnit={player:string;hero:string;role:Role;side:number;k:number;d:number;a:number;cs:number;gold:number;hp:number;respawn:number;x:number;y:number};
type Ctx={players:Map<string,Player>;s:GameState};
const avg=(xs:number[])=>xs.length?xs.reduce((a,b)=>a+b,0)/xs.length:0;
const kindCount=(units:EventUnit[],side:number,kind:string)=>units.filter(u=>u.side===side&&heroOf(u.hero)?.kind===kind).length;
/** Edge for objective rolls (positive favours side 0): set-up from a won rotation, then vision control. */
export function objectiveEdge(ops:SetOps|undefined){if(!ops)return 0;return (ops.setup===0?.12:ops.setup===1?-.12:0)+(ops.sight===0?.06:ops.sight===1?-.06:0);}
/** Runs the vision, rotation and teamfight events for one 15-second step. `power` is the step's team power. */
// Stable preferences affect decisions, never the result directly.
export function decisionStyle(id:string){return (['lane','rotate','ward','safe'] as const)[hash(id+':decision')%4];}
export function joinsRotation(id:string,role:Role,seconds:number,tempo:number,sight:boolean){
 const style=decisionStyle(id);
 const chance=(role==='JGL'||role==='SUP'?72:role==='MID'?55:28)+(tempo-50)*.4+
   (style==='rotate'?24:style==='lane'?-25:style==='safe'?(sight?8:-33):6);
 return hash(id+'@'+seconds)%100<chance;
}
export function tacticalStep(b:Battle&{units:EventUnit[]},ctx:Ctx,power:number[],minute:number,log:(text:string,side:number,kind:string)=>void,teams:[string,string]){
 const ops=b.ops||(b.ops=newOps()),U=b.units as EventUnit[],live=(side:number)=>U.filter(u=>u.side===side&&u.respawn<=0);
 const P=(u:EventUnit)=>ctx.players.get(u.player)!;const M=(u:EventUnit)=>masteryOf(ctx.s,P(u),u.hero);
 const role=(side:number,r:Role)=>U.find(u=>u.side===side&&u.role===r);
 if(b.seconds%60===0)ops.trail.push(b.gold[0]-b.gold[1]);
 const moment=(kind:string,side:number,swing:number)=>{ops.moments.push({t:b.seconds,kind,side,swing:Math.round(swing)});if(ops.moments.length>14)ops.moments.sort((a,c)=>Math.abs(c.swing)-Math.abs(a.swing)).splice(14);};
 // vision: abilities, the support's champion, guardians on the team and the plan's vision budget; wards cost gold
 if(minute>=3&&b.seconds%120===0){
  const score=[0,1].map(side=>{const us=U.filter(u=>u.side===side),sup=role(side,'SUP');return us.filter(u=>u.respawn<=0&&decisionStyle(u.player)==='ward').length*2+avg(us.map(u=>P(u).skills.vision))*.5+b.tactics[side].vision*.35+(sup?M(sup):50)*.15+kindCount(U,side,'수호자')*4;});
  for(const side of [0,1]){const cost=Math.round(b.tactics[side].vision*2.2+live(side).filter(u=>decisionStyle(u.player)==='ward').length*12);ops.spent[side]+=cost;for(const r of ['SUP','JGL'] as Role[]){const u=role(side,r);if(u)u.gold=Math.max(0,u.gold-cost/2);}}
  const w=rnd(b)<clamp(1/(1+Math.exp(-(score[0]-score[1])/7)),.15,.85)?0:1;ops.vision[w]++;ops.sight=w;
  log(`${teams[w]} 시야 장악`,w,'vision');
 }
 // rotation before an objective: macro, the jungler's champion, trackers and tempo decide who arrives first;
 // the roaming players give up farm either way
 if(minute>=4&&b.seconds%300===240){
  const rotating=U.filter(u=>u.respawn<=0&&joinsRotation(u.player,u.role,b.seconds,b.tactics[u.side].tempo,ops.sight===u.side));
  const score=[0,1].map(side=>{const us=live(side),jgl=role(side,'JGL');return avg(us.map(u=>P(u).skills.macro))*.6+(jgl?M(jgl):50)*.25+b.tactics[side].tempo*.15+(ops.sight===side?6:0)+kindCount(U,side,'추적자')*3+(us.length-5)*6+(rotating.filter(u=>u.side===side).length-3)*3;});
  for(const u of rotating){u.cs=Math.max(0,u.cs-2);u.gold=Math.max(0,u.gold-32);}
  const w=rnd(b)<clamp(1/(1+Math.exp(-(score[0]-score[1])/7)),.15,.85)?0:1;ops.joins[w]++;ops.setup=w;
  log(`${teams[w]} 오브젝트 합류 선점`,w,'rotate');
 }
 // teamfights from mid game: teamfight skill, crowd control, initiators and burst mages, the champions' curve,
 // the plan and vision decide the winner; the winner pays too when the fight is close
 if(minute>=14&&b.seconds%180===90){
  const late=minute>=24;
  const score=[0,1].map(side=>{const us=live(side);if(!us.length)return -99;const hs=us.map(u=>heroOf(u.hero));const style=b.tactics[side].style;
   return avg(us.map(u=>P(u).skills.teamfight))*.45+avg(us.map(M))*.15+hs.reduce((n,h)=>n+h.cc,0)/25+kindCount(us,side,'선봉대')*3+kindCount(us,side,'비전술사')*2+avg(hs.map(h=>late?h.late:h.early))*.2+(style==='aggressive'&&!late?3:style==='scaling'&&late?3:style==='split'?-2:0)+(ops.sight===side?4:0)+power[side]*.25+(us.length-5)*7;});
  const diff=score[0]-score[1],w=rnd(b)<clamp(1/(1+Math.exp(-diff/6)),.1,.9)?0:1,l=1-w;
  const winners=live(w),losers=live(l);
  if(winners.length&&losers.length){
   const close=Math.abs(diff)<4;const kills=Math.min(losers.length,2+Math.floor(rnd(b)*2)+(Math.abs(diff)>8?1:0)),deaths=close?Math.min(winners.length-1,1):0;
   const before=b.gold[0]-b.gold[1];
   const fight=(killers:EventUnit[],victims:EventUnit[],n:number,side:number)=>{for(let i=0;i<n;i++){const alive=victims.filter(u=>u.respawn<=0);if(!alive.length||!killers.length)break;
    const killer=killers[Math.floor(rnd(b)*killers.length)],victim=alive[Math.floor(rnd(b)*alive.length)];
    killer.k++;killer.gold+=300;victim.d++;victim.hp=0;victim.respawn=15+Math.floor(minute/5)*7;b.kills[side]++;
    for(const u of killers)if(u!==killer){u.a++;u.gold+=75;}}};
   fight(winners,losers,kills,w);if(deaths)fight(losers.filter(u=>u.respawn<=0),winners,deaths,l);
   ops.fights[w]++;
   b.gold=[0,1].map(side=>Math.round(U.filter(u=>u.side===side).reduce((n,u)=>n+u.gold,0))) as [number,number];
   moment('fight',w,(b.gold[0]-b.gold[1])-before+(w===0?400:-400));
   log(`${teams[w]} 한타 승리 ${kills}:${deaths}`,w,'fight');
  }
 }
}
/** Called when an objective was taken: the set-up is used up. */
export function objectiveTaken(b:Battle,kind:string,side:number){kind=kind.replace(/s$/,"");const ops=b.ops||(b.ops=newOps());ops.setup=-1;ops.moments.push({t:b.seconds,kind,side,swing:kind==='titan'?1500:500});if(ops.moments.length>14)ops.moments.sort((a,c)=>Math.abs(c.swing)-Math.abs(a.swing)).splice(14);}

/* ---------- ES-07: set review and adjustments between sets ---------- */
export type SetReview={plan:[Tactics['style'],Tactics['style']];vision:[number,number];joins:[number,number];fights:[number,number];spent:[number,number];trail:number[];moments:{t:number;kind:string;side:number}[]};
export function setReview(b:Battle):SetReview{const o=b.ops||newOps();return {plan:[b.tactics[0].style,b.tactics[1].style],vision:[...o.vision] as [number,number],joins:[...o.joins] as [number,number],fights:[...o.fights] as [number,number],spent:[...o.spent] as [number,number],trail:o.trail.slice(0,60),moments:[...o.moments].sort((a,c)=>a.t-c.t).map(({t,kind,side})=>({t,kind,side}))};}
/** Where the set was lost for `side`: the minute the gold trail turned against it for good (or the steepest
 * three-minute drop), with the recorded moments around it. Null when the side led throughout. */
export function failurePoint(r:SetReview,side:number){
 const sign=side===0?1:-1,trail=r.trail.map(v=>v*sign);if(trail.length<3)return null;
 let turn=-1;for(let i=trail.length-1;i>=0;i--){if(trail[i]>=0){turn=i+1;break;}}
 if(turn===-1)turn=0;
 if(turn>=trail.length){let worst=0,at=-1;for(let i=3;i<trail.length;i++){const drop=trail[i]-trail[i-3];if(drop<worst){worst=drop;at=i-3;}}if(at<0||worst>-1500)return null;turn=at;}
 const minute=turn+1,moments=r.moments.filter(m=>m.side!==side&&Math.abs(m.t/60-minute)<=3);
 return {minute,moments};
}
/** Plan versus execution for one side, from the recorded counts. */
export function execution(r:SetReview,side:number){const share=(x:[number,number])=>x[0]+x[1]?Math.round(x[side]/(x[0]+x[1])*100):50;return {vision:share(r.vision),joins:share(r.joins),fights:share(r.fights)};}
/** A coach's change for the next set after reviewing this one (AI sides and owner-mode coaches). */
export function coachAdjust(r:SetReview,side:number,t:Tactics,won:boolean):{tactics:Tactics;why:string[]}{
 const next={...t},why:string[]=[],e=execution(r,side);if(won)return {tactics:next,why:['이긴 계획 유지']};
 if(e.vision<45&&next.vision<85){next.vision=Math.min(90,next.vision+15);why.push('시야 투자 확대');}
 if(e.fights<40){if(next.style==='aggressive'){next.style='scaling';why.push('후반 성장으로 전환');}else if(e.joins>=50){next.style='aggressive';why.push('초반 압박으로 전환');}}
 if(e.joins<40){next.tempo=Math.min(80,next.tempo+10);why.push('합류 속도 높임');}
 if(!why.length)why.push('계획 유지 · 실행 보완');
 return {tactics:next,why};
}
