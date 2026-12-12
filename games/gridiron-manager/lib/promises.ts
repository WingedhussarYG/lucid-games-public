// Backlog HR-01: measurable playing-time and role promises.
// A promise is made when signing a free agent (MK-02 offer terms), when extending a contract (DV-01) or directly to a
// rostered player. It is measured on real game records: over the promised number of the club's games, a 'starter'
// promise needs 25+ snaps in at least 75% of the games he could play, a 'rotation' promise 10+ snaps in at least 50%.
// Games he misses injured, on injured reserve or on the practice squad by his own injury are excused (recorded, not
// counted). At the end a promise is kept, or — if he is within 20 points of the target and no grace was used — gets a
// three-game grace period (유예), otherwise broken. The user may renegotiate once (lower the role or add four games);
// every step is logged. Kept promises raise the player's trust, broken ones lower it: a player with negative trust
// asks 20% more salary to extend, and a broken promise is announced. A player who leaves the club voids his promise.
import {z} from 'zod';
import type {Game,Player} from './football-types';
import {news} from './football-common';
export type PromiseKind='starter'|'rotation';
export type RolePromise={id:string;player:string;kind:PromiseKind;source:'fa'|'extension'|'direct';made:string;games:number;counted:number;met:number;excused:number;last:string;grace:boolean;renegotiated:boolean;status:'active'|'grace'|'kept'|'broken'|'void';log:{day:string;note:string}[]};
export type Promises={v:1;seq:number;list:RolePromise[];trust:Record<string,number>};
export const promisesSchema=z.object({v:z.literal(1),seq:z.number().int().min(0),trust:z.record(z.number().finite().min(-10).max(10)),list:z.array(z.object({id:z.string().max(40),player:z.string().max(150),kind:z.enum(['starter','rotation']),source:z.enum(['fa','extension','direct']),made:z.string().max(10),games:z.number().int().min(1).max(40),counted:z.number().int().min(0).max(60),met:z.number().int().min(0).max(60),excused:z.number().int().min(0).max(60),last:z.string().max(10),grace:z.boolean(),renegotiated:z.boolean(),status:z.enum(['active','grace','kept','broken','void']),log:z.array(z.object({day:z.string().max(10),note:z.string().max(160)})).max(30)})).max(80)});
export const PROMISE_LABEL:Record<PromiseKind,string>={starter:'주전 약속',rotation:'로테이션 출전 약속'};
export const PROMISE_STATUS:Record<RolePromise['status'],string>={active:'이행 중',grace:'유예 중',kept:'이행 완료',broken:'불이행',void:'무효(이적·방출)'};
export const RULE:Record<PromiseKind,{snaps:number;share:number;games:number}>={starter:{snaps:25,share:.75,games:8},rotation:{snaps:10,share:.5,games:8}};
/** How much a promise is worth to a player in negotiation (FA offer value) and the salary discount on an extension. */
export const promiseValue=(k?:PromiseKind|number)=>k==='starter'||k===2?.1:k==='rotation'||k===1?.04:0;
export const promiseDiscount=(k?:PromiseKind)=>k==='starter'?.08:k==='rotation'?.03:0;
const state=(g:Game):Promises=>g.promises||{v:1,seq:0,list:[],trust:{}};
export const promiseTrust=(g:Game,pid:string)=>state(g).trust[pid]||0;
export const promisesOf=(g:Game)=>state(g).list.filter(x=>x.status==='active'||x.status==='grace'||x.made>=`${g.year}-01-01`);
export const activePromise=(g:Game,pid:string)=>state(g).list.find(x=>x.player===pid&&(x.status==='active'||x.status==='grace'));
export function addPromise(g:Game,p:Player,kind:PromiseKind,source:RolePromise['source']){
 const s=state(g);if(activePromise(g,p.id))throw Error('이미 이행 중인 약속이 있습니다.');
 const x:RolePromise={id:`pr-${s.seq+1}`,player:p.id,kind,source,made:g.day,games:RULE[kind].games,counted:0,met:0,excused:0,last:g.day,grace:false,renegotiated:false,status:'active',log:[{day:g.day,note:`${PROMISE_LABEL[kind]} · ${RULE[kind].games}경기`}]};
 g.promises={...s,seq:s.seq+1,list:[...s.list,x].slice(-80)};news(g,`${p.name}에게 ${PROMISE_LABEL[kind]} (${RULE[kind].games}경기)`);return x;
}
export function promiseDirect(g:Game,pid:string,kind:PromiseKind):Game{
 if(g.match)throw Error('진행 중인 경기를 먼저 확정하세요.');if(g.career.mode==='owner'||g.career.job!==g.teamId)throw Error('부임한 팀의 감독만 약속할 수 있습니다.');
 const p=g.players.find(x=>x.id===pid&&x.team===g.teamId);if(!p)throw Error('우리 팀 선수를 선택하세요.');addPromise(g,p,kind,'direct');return g;
}
/** One renegotiation per promise: lower a starter promise to rotation, or add four games to the period. */
export function renegotiate(g:Game,id:string,change:'lower'|'extend'):Game{
 const s=state(g),x=s.list.find(p=>p.id===id);if(!x||(x.status!=='active'&&x.status!=='grace'))throw Error('이행 중인 약속이 아닙니다.');if(x.renegotiated)throw Error('이미 한 번 재협상했습니다.');
 if(change==='lower'&&x.kind!=='starter')throw Error('주전 약속만 낮출 수 있습니다.');
 const list=s.list.map(p=>p.id!==id?p:{...p,kind:change==='lower'?'rotation' as const:p.kind,games:change==='extend'?p.games+4:p.games,renegotiated:true,log:[...p.log,{day:g.day,note:change==='lower'?'재협상 · 로테이션 출전으로 변경':'재협상 · 기간 4경기 연장'}]});
 g.promises={...s,list,trust:{...s.trust,[x.player]:(s.trust[x.player]||0)-.5}};return g;
}
/** Daily: count the club's finished games since each promise's last check and settle promises at the end of their period. */
export function promisesDay(g:Game){
 const s=state(g);if(!s.list.some(x=>x.status==='active'||x.status==='grace'))return;
 const trust={...s.trust};let changed=false;
 const list=s.list.map(x0=>{
  if(x0.status!=='active'&&x0.status!=='grace')return x0;const x={...x0,log:[...x0.log]};const p=g.players.find(q=>q.id===x.player);
  if(!p||p.team!==g.teamId){x.status='void';x.log.push({day:g.day,note:'선수 이적·방출로 무효'});changed=true;return x;}
  const games=g.fixtures.filter(f=>f.done&&f.date>x.last&&f.date<=g.day&&f.stage!=='preseason'&&(f.home===g.teamId||f.away===g.teamId)).sort((a,b)=>a.date.localeCompare(b.date));
  for(const f of games){if(x.counted>=x.games)break;x.counted++;x.last=f.date;changed=true;
   const snaps=f.box?.[p.id]?.snaps||0;
   if(snaps>=RULE[x.kind].snaps)x.met++;else if(p.status==='IR'||(p.injuryUntil&&p.injuryUntil>=f.date)){x.excused++;x.log.push({day:f.date,note:'부상으로 결장 · 예외'});}}
  if(x.counted>=x.games){const played=x.counted-x.excused,share=played>0?x.met/played:1,target=RULE[x.kind].share;
   if(share>=target){x.status='kept';trust[x.player]=Math.min(10,(trust[x.player]||0)+1);x.log.push({day:g.day,note:`이행 · ${x.met}/${played}경기`});}
   else if(!x.grace&&share>=target-.2){x.status='grace';x.grace=true;x.games+=3;x.log.push({day:g.day,note:`유예 3경기 · 현재 ${x.met}/${played}경기`});news(g,`${p.name} 측이 출전 약속 이행을 요구합니다 · 유예 3경기`);}
   else{x.status='broken';trust[x.player]=Math.max(-10,(trust[x.player]||0)-2);x.log.push({day:g.day,note:`불이행 · ${x.met}/${played}경기`});news(g,`${p.name} 출전 약속 불이행 · 선수가 불만을 표했습니다. 다음 계약 협상에서 더 높은 연봉을 요구합니다.`);}
   changed=true;}
  return x;});
 if(changed)g.promises={...s,list,trust};
}
/** Progress of an open promise: games met / counted, excused, games left and whether it can still be kept. */
export function promiseProgress(x:RolePromise){const played=x.counted-x.excused,left=x.games-x.counted,need=Math.ceil(RULE[x.kind].share*(played+left))-x.met;return {played,left,need:Math.max(0,need),atRisk:need>left};}

